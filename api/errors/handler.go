package errors

import (
	"context"
	stderrors "errors"
	"fmt"
	"net/http"
	"runtime/debug"
	"strings"

	gosazerrors "github.com/gosaz-dev/gosaz/errors"
	"go.uber.org/zap"
)

// HandlerConfig configures the error handler
type HandlerConfig struct {
	// Sanitizer for error sanitization (required)
	Sanitizer *Sanitizer
	// Logger for error logging (optional)
	Logger *zap.Logger
	// TypeBaseURL is the base URL for problem type URIs
	TypeBaseURL            string
	IncludeRetryAfter      bool
	ProblemJSONContentType bool
	IncludeStackTrace      bool
	IncludeInternalDetails bool
	// IncludeLinkHeader includes Link header pointing to error documentation
	IncludeLinkHeader bool
	// LinkHeaderURL is the URL for the Link header
	LinkHeaderURL string
	// HandlePanics enables panic recovery
	HandlePanics bool
	// CustomMapper maps application errors to custom RFC 7807 problems (optional)
	CustomMapper func(err error, r *http.Request) *Problem
}

// DefaultHandlerConfig returns a default handler configuration
func DefaultHandlerConfig() *HandlerConfig {
	return &HandlerConfig{
		Sanitizer:              DefaultSanitizer(),
		Logger:                 nil,
		TypeBaseURL:            "https://api.example.com/problems",
		IncludeRetryAfter:      true,
		ProblemJSONContentType: true,
		IncludeLinkHeader:      true,
		LinkHeaderURL:          "https://api.example.com/docs/errors",
		HandlePanics:           true,
	}
}

// Handler is the centralized error handler
type Handler struct {
	config *HandlerConfig
	mapper *ErrorMapper
}

type requestHandlerKey struct{}

// NewHandler creates a new error handler
func NewHandler(config *HandlerConfig) *Handler {
	if config == nil {
		config = DefaultHandlerConfig()
	}
	cfg := *config
	if cfg.Sanitizer == nil {
		cfg.Sanitizer = DefaultSanitizer()
	}
	return &Handler{config: &cfg, mapper: NewErrorMapper(cfg.Sanitizer)}
}

// Middleware returns HTTP middleware that handles errors
func (h *Handler) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Explicit writers inside routes must use this server's configured
			// handler too; the middleware otherwise only handles panics.
			r = r.WithContext(context.WithValue(r.Context(), requestHandlerKey{}, h))
			// Create a response writer that captures errors
			rrw := &errorResponseWriter{
				ResponseWriter: w,
				handler:        h,
				request:        r,
			}

			// Handle panics if enabled
			if h.config.HandlePanics {
				defer func() {
					if rec := recover(); rec != nil {
						rrw.handlePanic(rec)
					}
				}()
			}

			// Call next handler
			next.ServeHTTP(rrw, r)
		})
	}
}

// HandleError handles an error and writes the response
func (h *Handler) HandleError(w http.ResponseWriter, r *http.Request, err error) {
	h.handleError(w, r, err, 1)
}

func (h *Handler) handleError(w http.ResponseWriter, r *http.Request, err error, stackSkip int) {
	if err == nil {
		return
	}

	var problem *Problem
	mappedByCustom := false
	if h.config.CustomMapper != nil {
		problem = h.config.CustomMapper(err, r)
		mappedByCustom = problem != nil
	}

	if problem == nil {
		// Get instance URI from request
		instance := r.URL.Path
		if r.URL.RawQuery != "" {
			instance += "?" + r.URL.RawQuery
		}

		// Map error to Problem Details
		problem = h.mapper.MapError(err, instance)
	}

	problem = problem.forHandler(h.config.TypeBaseURL)
	var explicitProblem *Problem
	if h.config.IncludeInternalDetails && problem.Code == CodeInternalError && !mappedByCustom && !stderrors.As(err, &explicitProblem) {
		problem.Detail = h.config.Sanitizer.SanitizeError(err)
	}
	stackedErr := err
	if problem.Status >= 500 {
		stackedErr = gosazerrors.WithStackSkip(err, stackSkip)
	}
	// When log.Middleware is active on the request, attach 5xx errors to the
	// request's error slot so the single access log line carries the real cause
	// without emitting a duplicate log line.
	if problem.Status >= 500 && HasErrorRecorder(r.Context()) {
		RecordRequestError(r.Context(), stackedErr)
	} else {
		// Log the error (with full details, including stack trace if available)
		h.logError(err, problem, r)
	}

	// Write response
	h.writeProblemWithError(w, r, problem, stackedErr)
}

// HandlePanic handles a panic and writes the response
func (h *Handler) HandlePanic(w http.ResponseWriter, r *http.Request, rec interface{}) {
	// Get instance URI from request
	instance := r.URL.Path
	if r.URL.RawQuery != "" {
		instance += "?" + r.URL.RawQuery
	}

	// Map panic to Problem Details
	problem := h.mapper.MapPanic(rec, instance).forHandler(h.config.TypeBaseURL)

	if !h.config.IncludeInternalDetails {
		problem.Detail = "An internal error occurred"
	}
	// Log the panic with stack trace
	h.logPanic(rec, problem, r)

	// Write response
	h.writeProblemWithError(w, r, problem, nil)
}

func (h *Handler) writeProblemWithError(w http.ResponseWriter, r *http.Request, problem *Problem, err error) {
	if h.config.IncludeStackTrace && problem.Status >= 500 {
		stack := gosazerrors.StackTrace(err)
		if stack == "" {
			stack = string(debug.Stack())
		}
		problem.WithMeta("stack_trace", stack)
	}
	if id := GetRequestIDFromRequest(r); id != "" {
		problem.WithRequestID(id).WithMeta("request_id", id)
	}

	// Set headers
	if h.config.IncludeLinkHeader && h.config.LinkHeaderURL != "" {
		w.Header().Set("Link", fmt.Sprintf("<%s>; rel=\"help\"", h.config.LinkHeaderURL))
	}

	// Add Retry-After header if it's a rate limit error
	if h.config.IncludeRetryAfter && problem.Status == http.StatusTooManyRequests {
		if retryAfter, ok := problem.Meta["retry_after_seconds"].(int); ok {
			w.Header().Set("Retry-After", fmt.Sprintf("%d", retryAfter))
		}
	}

	// Write problem response
	if err := problem.writeNegotiated(w, r, h.config.ProblemJSONContentType); err != nil {
		// Fallback to plain text if writing fails
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(problem.Status)
		fmt.Fprintf(w, "%s: %s", problem.Title, problem.Detail)
	}
}

func sanitizeLogString(s string) string {
	s = strings.ReplaceAll(s, "\n", "")
	s = strings.ReplaceAll(s, "\r", "")
	return s
}

// logError logs an error with full context
func (h *Handler) logError(err error, problem *Problem, r *http.Request) {
	if h.config.Logger == nil {
		return
	}

	fields := []zap.Field{
		zap.String("error_code", sanitizeLogString(problem.Code)),
		zap.String("error_type", sanitizeLogString(string(problem.Type))),
		zap.Int("http_status", problem.Status),
		zap.String("method", sanitizeLogString(r.Method)),
		zap.String("path", sanitizeLogString(r.URL.Path)),
		zap.String("instance", sanitizeLogString(problem.Instance)),
	}

	// Add request ID if available
	if requestID := GetRequestIDFromContext(r.Context()); requestID != "" {
		fields = append(fields, zap.String("request_id", sanitizeLogString(requestID)))
	}

	// Add error message (sanitized)
	fields = append(fields, zap.String("error_message", sanitizeLogString(problem.Detail)))

	// Log the original error; driver errors are reduced to their codes
	// and object names so row values stay out of the log.
	fields = append(fields, errorLogFields(err)...)

	// Log at appropriate level
	if problem.Status >= 500 {
		h.config.Logger.Error("Internal server error", fields...)
	} else if problem.Status >= 400 {
		h.config.Logger.Warn("Client error", fields...)
	} else {
		h.config.Logger.Info("Error occurred", fields...)
	}
}

// logPanic logs a panic with stack trace
func (h *Handler) logPanic(rec interface{}, problem *Problem, r *http.Request) {
	if h.config.Logger == nil {
		return
	}

	stack := debug.Stack()

	var panicField zap.Field
	if err, ok := rec.(error); ok {
		// A panic carrying an error is described like a returned error,
		// so a driver error's values are not logged either way.
		panicField = zap.Dict("panic", errorLogFields(err)...)
	} else {
		panicField = zap.Any("panic", rec)
	}

	fields := []zap.Field{
		panicField,
		zap.String("stack", sanitizeLogString(string(stack))),
		zap.String("error_code", sanitizeLogString(problem.Code)),
		zap.String("error_type", sanitizeLogString(string(problem.Type))),
		zap.Int("http_status", problem.Status),
		zap.String("method", sanitizeLogString(r.Method)),
		zap.String("path", sanitizeLogString(r.URL.Path)),
		zap.String("instance", sanitizeLogString(problem.Instance)),
	}

	// Add request ID if available
	if requestID := GetRequestIDFromContext(r.Context()); requestID != "" {
		fields = append(fields, zap.String("request_id", sanitizeLogString(requestID)))
	}

	h.config.Logger.Error("Panic recovered", fields...)
}

// errorResponseWriter wraps http.ResponseWriter to capture errors
type errorResponseWriter struct {
	http.ResponseWriter
	handler    *Handler
	request    *http.Request
	written    bool
	statusCode int
}

func (w *errorResponseWriter) WriteHeader(code int) {
	if !w.written {
		w.statusCode = code
		w.written = true
		w.ResponseWriter.WriteHeader(code)
	}
}

func (w *errorResponseWriter) Write(b []byte) (int, error) {
	if !w.written {
		w.written = true
		if w.statusCode == 0 {
			w.statusCode = http.StatusOK
		}
		w.ResponseWriter.WriteHeader(w.statusCode)
	}
	return w.ResponseWriter.Write(b)
}

// handlePanic handles panics
func (w *errorResponseWriter) handlePanic(rec interface{}) {
	if w.written {
		return
	}
	w.handler.HandlePanic(w, w.request, rec)
}

// NewWriter creates an error writer function using the provided handler configuration.
func NewWriter(cfg *HandlerConfig) func(http.ResponseWriter, *http.Request, error) {
	handler := NewHandler(cfg)
	return func(w http.ResponseWriter, r *http.Request, err error) {
		handler.handleError(w, r, err, 2)
	}
}

var defaultHandler = NewHandler(DefaultHandlerConfig())

// WriteError writes an error as an RFC 7807 problem response.
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	if handler, ok := r.Context().Value(requestHandlerKey{}).(*Handler); ok {
		handler.handleError(w, r, err, 2)
		return
	}
	defaultHandler.handleError(w, r, err, 2)
}
