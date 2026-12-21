package log

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gosaz-dev/gosaz/api/errors"
	gosazerrors "github.com/gosaz-dev/gosaz/errors"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var sensitiveQueryParams = map[string]struct{}{
	"api_key":       {},
	"apikey":        {},
	"key":           {},
	"token":         {},
	"access_token":  {},
	"refresh_token": {},
	"password":      {},
	"passwd":        {},
	"secret":        {},
	"signature":     {},
	"session":       {},
	"session_key":   {},
	"authorization": {},
}

func redactQuery(raw string) string {
	if raw == "" {
		return ""
	}
	prefix := ""
	if strings.HasPrefix(raw, "?") {
		prefix = "?"
		raw = raw[1:]
	}
	vals, err := url.ParseQuery(raw)
	if err != nil {
		return "[unparseable]"
	}
	hasSensitive := false
	for k := range vals {
		if _, ok := sensitiveQueryParams[strings.ToLower(k)]; ok {
			hasSensitive = true
			break
		}
	}
	if !hasSensitive {
		return prefix + raw
	}
	for k, vs := range vals {
		if _, ok := sensitiveQueryParams[strings.ToLower(k)]; ok {
			for i := range vs {
				vs[i] = "REDACTED"
			}
			vals[k] = vs
		}
	}
	return prefix + vals.Encode()
}

func sanitizeLogString(s string) string {
	s = strings.ReplaceAll(s, "\n", "")
	s = strings.ReplaceAll(s, "\r", "")
	return s
}

// Middleware creates a logging middleware that emits one access log line per
// request, attaching the real recorded error (and its error-site origin/stack
// in development) without ever attaching the logging middleware's own stack.
// Access-log options (quiet, skip_paths, fields) are read from logger's config
// when present.
func Middleware(logger *Logger) func(http.Handler) http.Handler {
	var access AccessLogConfig
	if logger != nil && logger.config != nil {
		access = logger.config.Access
	}
	return MiddlewareWithConfig(logger, access)
}

// MiddlewareWithConfig creates HTTP access logging middleware with explicit
// access-log options (quiet 2xx/3xx level, skip_paths, opt-in console fields).
func MiddlewareWithConfig(logger *Logger, access AccessLogConfig) func(http.Handler) http.Handler {
	if logger == nil || logger.Logger == nil {
		return func(next http.Handler) http.Handler { return next }
	}
	// Request logs are access logs, not error reports: never attach the
	// logging middleware's own caller or stack trace to them. Stack traces
	// belong to error sites and Recoverer. Build the derived logger once, not
	// per request.
	accessLogger := logger.WithOptions(zap.WithCaller(false), zap.AddStacktrace(zapcore.FatalLevel))
	compactDev := logger.config != nil && logger.config.Format == FormatConsole

	skipPaths := normalizeSkipPaths(access.SkipPaths)
	var includeBytes, includeIP, includeUserAgent bool
	for _, raw := range access.Fields {
		switch strings.ToLower(strings.TrimSpace(raw)) {
		case "bytes":
			includeBytes = true
		case "ip":
			includeIP = true
		case "user_agent":
			includeUserAgent = true
		}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Attach the request error slot and request-scoped zap logger
			// (with request_id bound when available) to the request context so
			// downstream handlers, services, and recovery middleware share them.
			requestID := errors.GetRequestIDFromContext(r.Context())
			reqLogger := logger.WithRequestID(requestID)
			ctx := errors.WithErrorRecorder(r.Context())
			ctx = WithLogger(ctx, reqLogger)
			r = r.WithContext(ctx)

			// Wrap response writer to capture status code
			ww := wrapResponseWriter(w)

			next.ServeHTTP(ww, r)

			statusCode := ww.status()
			if statusCode < http.StatusBadRequest && shouldSkipAccessPath(r.URL.Path, skipPaths) {
				return
			}

			duration := time.Since(start)

			// Re-check request ID in case downstream middleware populated it.
			if requestID == "" {
				requestID = errors.GetRequestIDFromContext(r.Context())
			}
			redactedQuery := sanitizeLogString(redactQuery(r.URL.RawQuery))

			var fields []zap.Field
			if compactDev {
				fields = []zap.Field{
					zap.String("method", sanitizeLogString(r.Method)),
					zap.String("path", sanitizeLogString(r.URL.Path)),
				}
				if redactedQuery != "" {
					fields = append(fields, zap.String("query", redactedQuery))
				}
				fields = append(fields, zap.Int("status", statusCode))
				if includeBytes {
					fields = append(fields, zap.Int("bytes", ww.written()))
				}
				fields = append(fields, zap.Duration("duration", duration))
				if includeIP {
					fields = append(fields, zap.String("ip", sanitizeLogString(r.RemoteAddr)))
				}
				if includeUserAgent {
					fields = append(fields, zap.String("user_agent", sanitizeLogString(r.UserAgent())))
				}
			} else {
				fields = []zap.Field{
					zap.String("method", sanitizeLogString(r.Method)),
					zap.String("path", sanitizeLogString(r.URL.Path)),
					zap.String("query", redactedQuery),
					zap.Int("status", statusCode),
					zap.Int("bytes", ww.written()),
					zap.Duration("duration", duration),
					zap.String("ip", sanitizeLogString(r.RemoteAddr)),
					zap.String("user_agent", sanitizeLogString(r.UserAgent())),
				}
			}

			// Add request ID if available
			if requestID != "" {
				fields = append(fields, zap.String("request_id", sanitizeLogString(requestID)))
			}

			// Include the real underlying error recorded by the handler (if any),
			// using ErrorLogFields so DB driver errors never leak row values,
			// along with its error-site origin and stack (captured at the error,
			// never here in the middleware).
			if reqErr := errors.RecordedRequestError(r.Context()); reqErr != nil {
				fields = append(fields, errors.ErrorLogFields(reqErr)...)
				if origin := gosazerrors.Origin(reqErr); origin != "" {
					fields = append(fields, zap.String("origin", sanitizeLogString(origin)))
				}
				if compactDev {
					if stack := gosazerrors.StackTrace(reqErr); stack != "" {
						fields = append(fields, zap.String("error_stack", stack))
					}
				}
			}

			// Log at appropriate level
			switch {
			case statusCode >= 500:
				accessLogger.Error("HTTP request", fields...)
			case statusCode >= 400:
				accessLogger.Warn("HTTP request", fields...)
			case access.Quiet:
				accessLogger.Debug("HTTP request", fields...)
			default:
				accessLogger.Info("HTTP request", fields...)
			}
		})
	}
}

func normalizeSkipPaths(paths []string) []string {
	out := make([]string, 0, len(paths))
	for _, raw := range paths {
		p := strings.TrimSpace(raw)
		if p == "" {
			continue
		}
		if !strings.HasPrefix(p, "/") {
			p = "/" + p
		}
		out = append(out, p)
	}
	return out
}

func shouldSkipAccessPath(reqPath string, skipPaths []string) bool {
	if len(skipPaths) == 0 {
		return false
	}
	for _, p := range skipPaths {
		if p == "/" {
			return true
		}
		trimmed := strings.TrimRight(p, "/")
		if reqPath == trimmed || strings.HasPrefix(reqPath, trimmed+"/") {
			return true
		}
	}
	return false
}

type loggingResponseWriter interface {
	http.ResponseWriter
	status() int
	written() int
	Unwrap() http.ResponseWriter
}

// responseWriter wraps http.ResponseWriter to capture response metadata and
// centralize optional HTTP writer capability forwarding.
type responseWriter struct {
	http.ResponseWriter
	statusCode   int
	bytesWritten int
	wroteHeader  bool
}

func (rw *responseWriter) WriteHeader(code int) {
	if rw.wroteHeader {
		return
	}
	rw.wroteHeader = true
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(p []byte) (int, error) {
	n, err := rw.ResponseWriter.Write(p)
	rw.bytesWritten += n
	return n, err
}

func (rw *responseWriter) status() int {
	if rw.statusCode == 0 {
		return http.StatusOK
	}
	return rw.statusCode
}

func (rw *responseWriter) written() int { return rw.bytesWritten }

func (rw *responseWriter) Unwrap() http.ResponseWriter {
	return rw.ResponseWriter
}

func (rw *responseWriter) Flush() {
	if flusher, ok := rw.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (rw *responseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if hijacker, ok := rw.ResponseWriter.(http.Hijacker); ok {
		return hijacker.Hijack()
	}
	return nil, nil, fmt.Errorf("hijacker not supported: %w", http.ErrNotSupported)
}

func (rw *responseWriter) Push(target string, opts *http.PushOptions) error {
	if pusher, ok := rw.ResponseWriter.(http.Pusher); ok {
		return pusher.Push(target, opts)
	}
	return http.ErrNotSupported
}

func wrapResponseWriter(w http.ResponseWriter) loggingResponseWriter {
	return &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
}
