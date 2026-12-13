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
func Middleware(logger *Logger) func(http.Handler) http.Handler {
	if logger == nil || logger.Logger == nil {
		return func(next http.Handler) http.Handler { return next }
	}
	// Request logs are access logs, not error reports: never attach the
	// logging middleware's own stack trace to them. Stack traces belong to
	// error sites and Recoverer. Build the derived logger once, not per request.
	accessLogger := logger.WithOptions(zap.AddStacktrace(zapcore.FatalLevel))
	compactDev := logger.config != nil && logger.config.Format == FormatConsole
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			// Attach the request error slot and zap logger to the request context
			// so downstream handlers and recovery middleware share them.
			ctx := errors.WithErrorRecorder(r.Context())
			ctx = WithLogger(ctx, logger)
			r = r.WithContext(ctx)

			// Wrap response writer to capture status code
			ww := wrapResponseWriter(w)

			next.ServeHTTP(ww, r)

			duration := time.Since(start)

			// Get request ID from context
			requestID := errors.GetRequestIDFromContext(r.Context())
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
				fields = append(fields,
					zap.Int("status", ww.status()),
					zap.Duration("duration", duration),
				)
			} else {
				fields = []zap.Field{
					zap.String("method", sanitizeLogString(r.Method)),
					zap.String("path", sanitizeLogString(r.URL.Path)),
					zap.String("query", redactedQuery),
					zap.Int("status", ww.status()),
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
			if ww.status() >= 500 {
				accessLogger.Error("HTTP request", fields...)
			} else if ww.status() >= 400 {
				accessLogger.Warn("HTTP request", fields...)
			} else {
				accessLogger.Info("HTTP request", fields...)
			}
		})
	}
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
