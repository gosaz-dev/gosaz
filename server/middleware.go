package server

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"

	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	apierrors "github.com/gosaz-dev/gosaz/api/errors"
	"github.com/gosaz-dev/gosaz/log"
	"github.com/gosaz-dev/gosaz/netutil"
	"go.uber.org/zap"
)

// Middleware is a function that wraps an http.Handler
type Middleware func(http.Handler) http.Handler

// DefaultMiddlewares returns the default middleware stack for the framework
func DefaultMiddlewares() []Middleware {
	return []Middleware{
		RequestID,
		RealIP,
		Logger,
		Recoverer,
		Timeout(60 * time.Second),
	}
}

// RequestID adds a request ID to each request
func RequestID(next http.Handler) http.Handler {
	return RequestIDMiddleware()(next)
}

// RealIP rewrites r.RemoteAddr to the client IP taken from X-Forwarded-For or
// X-Real-IP, but only when the direct peer is a trusted proxy
// (server.trusted_proxies, see netutil.SetTrustedProxies). Requests from any
// other peer keep their RemoteAddr, so clients cannot spoof their address by
// sending forwarding headers.
func RealIP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		trusted := netutil.TrustedProxies()
		if len(trusted) > 0 {
			// ClientIP returns the normalized peer address when the peer is
			// untrusted or sent no usable header; compare against that form
			// so RemoteAddr (and its port) is only replaced by a forwarded IP.
			peer := netutil.ClientIP(&http.Request{RemoteAddr: r.RemoteAddr, Header: http.Header{}}, nil)
			if addr, err := netip.ParseAddr(peer); err == nil {
				addr = addr.Unmap()
				peerTrusted := false
				for _, p := range trusted {
					if p.Contains(addr) {
						peerTrusted = true
						break
					}
				}
				if peerTrusted {
					if ip := netutil.ClientIP(r, trusted); ip != "" && ip != peer {
						r.RemoteAddr = ip
					}
					if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
						if comma := strings.Index(proto, ","); comma != -1 {
							proto = proto[:comma]
						}
						proto = strings.TrimSpace(proto)
						if proto != "" && r.URL != nil {
							r.URL.Scheme = strings.ToLower(proto)
						}
					}
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

var (
	fallbackZapOnce   sync.Once
	fallbackZapLogger *log.Logger
)

func defaultZapLogger() *log.Logger {
	fallbackZapOnce.Do(func() {
		// Console-only fallback so standalone middleware never creates logs/app.log on disk.
		cfg := log.DefaultLoggingConfig(false)
		cfg.Outputs = []log.OutputConfig{{
			Type:    log.OutputConsole,
			Enabled: true,
			Level:   log.LevelInfo,
			Format:  log.FormatJSON,
		}}
		l, err := log.NewLoggerFromConfig(cfg)
		if err != nil {
			l = log.NewNopLogger()
		}
		fallbackZapLogger = l
	})
	return fallbackZapLogger
}

func sanitizeMiddlewareLogField(s string) string {
	s = strings.ReplaceAll(s, "\n", "")
	s = strings.ReplaceAll(s, "\r", "")
	return s
}

// Recoverer recovers from panics, logs them through the request's zap logger
// (or a console-only fallback zap logger), and writes a JSON 500 error body including request_id.
func Recoverer(next http.Handler) http.Handler {
	return RecovererWithLogger(nil)(next)
}

// RecovererWithLogger returns panic recovery middleware that logs recovered
// panics (value, stack trace, method, path, request_id) to logger (falling back
// to the request context logger or a default zap logger) and returns a JSON
// 500 response containing request_id.
func RecovererWithLogger(logger *log.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ww := &panicTrackingResponseWriter{ResponseWriter: w}
			defer func() {
				rec := recover()
				if rec == nil {
					return
				}
				if rec == http.ErrAbortHandler {
					panic(rec)
				}
				target := logger
				if target == nil {
					target = log.FromContext(r.Context())
				}
				if target == nil {
					target = defaultZapLogger()
				}
				reqID := sanitizeMiddlewareLogField(apierrors.GetRequestIDFromContext(r.Context()))
				var panicField zap.Field
				if err, ok := rec.(error); ok {
					panicField = zap.Dict("panic", apierrors.ErrorLogFields(err)...)
				} else {
					panicField = zap.Any("panic", rec)
				}
				fields := []zap.Field{
					panicField,
					zap.String("method", sanitizeMiddlewareLogField(r.Method)),
					zap.String("path", sanitizeMiddlewareLogField(r.URL.Path)),
					zap.String("stack", string(debug.Stack())),
				}
				if reqID != "" {
					fields = append(fields, zap.String("request_id", reqID))
				}
				target.Error("Panic recovered", fields...)

				if ww.wroteHeader {
					return
				}
				problem := apierrors.NewProblem(
					apierrors.ErrorTypeInternal,
					apierrors.CodeInternalError,
					http.StatusInternalServerError,
					http.StatusText(http.StatusInternalServerError),
					"An internal error occurred",
				)
				respReqID := reqID
				if respReqID == "" {
					respReqID = apierrors.GetRequestIDFromRequest(r)
				}
				if respReqID != "" {
					problem.WithRequestID(respReqID).WithMeta("request_id", respReqID)
				}
				ww.Header().Set("Content-Type", "application/problem+json")
				ww.WriteHeader(http.StatusInternalServerError)
				_ = json.NewEncoder(ww).Encode(problem)
			}()
			next.ServeHTTP(ww, r)
		})
	}
}

type panicTrackingResponseWriter struct {
	http.ResponseWriter
	wroteHeader bool
}

func (w *panicTrackingResponseWriter) WriteHeader(code int) {
	w.wroteHeader = true
	w.ResponseWriter.WriteHeader(code)
}

func (w *panicTrackingResponseWriter) Write(p []byte) (int, error) {
	w.wroteHeader = true
	return w.ResponseWriter.Write(p)
}

func (w *panicTrackingResponseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *panicTrackingResponseWriter) Flush() {
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (w *panicTrackingResponseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if hijacker, ok := w.ResponseWriter.(http.Hijacker); ok {
		return hijacker.Hijack()
	}
	return nil, nil, fmt.Errorf("hijacker not supported: %w", http.ErrNotSupported)
}

func (w *panicTrackingResponseWriter) Push(target string, opts *http.PushOptions) error {
	if pusher, ok := w.ResponseWriter.(http.Pusher); ok {
		return pusher.Push(target, opts)
	}
	return http.ErrNotSupported
}

// Logger logs HTTP requests through Gosaz's structured zap access logger
// instead of chi's stdlib logger.
func Logger(next http.Handler) http.Handler {
	return log.Middleware(defaultZapLogger())(next)
}

// Timeout sets a timeout for request processing
func Timeout(timeout time.Duration) Middleware {
	return func(next http.Handler) http.Handler {
		return chimw.Timeout(timeout)(next)
	}
}

// Compress compresses response bodies with gzip
func Compress(level int) Middleware {
	if level < 1 || level > 9 {
		level = 5
	}
	return func(next http.Handler) http.Handler {
		return chimw.Compress(level)(next)
	}
}

// DefaultCompress uses default compression level (5)
func DefaultCompress(next http.Handler) http.Handler {
	return Compress(5)(next)
}

// StripSlashes removes trailing slashes from URLs
func StripSlashes(next http.Handler) http.Handler {
	return chimw.StripSlashes(next)
}

// RedirectSlashes redirects trailing slashes
func RedirectSlashes(next http.Handler) http.Handler {
	return chimw.RedirectSlashes(next)
}

// CORSOptions configures CORS middleware
type CORSOptions struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	ExposedHeaders   []string
	AllowCredentials bool
	MaxAge           int
}

// DefaultCORSOptions returns default CORS options
func DefaultCORSOptions() *CORSOptions {
	return &CORSOptions{
		AllowedOrigins:   []string{},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}
}

// CORS adds CORS headers using chi/cors package
func CORS(opts *CORSOptions) Middleware {
	if opts == nil {
		opts = DefaultCORSOptions()
	}

	c := cors.Options{
		AllowedOrigins:   opts.AllowedOrigins,
		AllowedMethods:   opts.AllowedMethods,
		AllowedHeaders:   opts.AllowedHeaders,
		ExposedHeaders:   opts.ExposedHeaders,
		AllowCredentials: opts.AllowCredentials,
		MaxAge:           opts.MaxAge,
	}
	if len(opts.AllowedOrigins) == 0 {
		c.AllowOriginFunc = func(r *http.Request, origin string) bool {
			return false
		}
	}

	return cors.Handler(c)
}

// SimpleCORS is a convenience function for simple CORS setup
func SimpleCORS(allowedOrigins, allowedMethods, allowedHeaders []string) Middleware {
	return CORS(&CORSOptions{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   allowedMethods,
		AllowedHeaders:   allowedHeaders,
		AllowCredentials: true,
		MaxAge:           300,
	})
}

// SecureHeadersOptions configures security headers
type SecureHeadersOptions struct {
	// HSTS (HTTP Strict Transport Security)
	HSTSMaxAge            int
	HSTSIncludeSubdomains bool
	HSTSPreload           bool

	// Content Security Policy
	CSP string

	// Cross-Origin policies
	CrossOriginOpenerPolicy   string
	CrossOriginEmbedderPolicy string

	// Other security headers
	XContentTypeOptions string
	XFrameOptions       string
	XXSSProtection      string
	ReferrerPolicy      string
	PermissionsPolicy   string
}

// DefaultSecureHeadersOptions returns default security header options
func DefaultSecureHeadersOptions() *SecureHeadersOptions {
	return &SecureHeadersOptions{
		HSTSMaxAge:                31536000, // 1 year
		HSTSIncludeSubdomains:     false,
		HSTSPreload:               false,
		CSP:                       "",
		CrossOriginOpenerPolicy:   "",
		CrossOriginEmbedderPolicy: "",
		XContentTypeOptions:       "nosniff",
		XFrameOptions:             "DENY",
		XXSSProtection:            "1; mode=block",
		ReferrerPolicy:            "strict-origin-when-cross-origin",
		PermissionsPolicy:         "",
	}
}

// SecureHeaders adds security headers to responses
func SecureHeaders(opts *SecureHeadersOptions) Middleware {
	if opts == nil {
		opts = DefaultSecureHeadersOptions()
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Only add HSTS for HTTPS requests
			if r.TLS != nil && opts.HSTSMaxAge > 0 {
				hsts := fmt.Sprintf("max-age=%d", opts.HSTSMaxAge)
				if opts.HSTSIncludeSubdomains {
					hsts += "; includeSubDomains"
				}
				if opts.HSTSPreload {
					hsts += "; preload"
				}
				w.Header().Set("Strict-Transport-Security", hsts)
			}

			if opts.CSP != "" {
				w.Header().Set("Content-Security-Policy", opts.CSP)
			}

			if opts.CrossOriginOpenerPolicy != "" {
				w.Header().Set("Cross-Origin-Opener-Policy", opts.CrossOriginOpenerPolicy)
			}

			if opts.CrossOriginEmbedderPolicy != "" {
				w.Header().Set("Cross-Origin-Embedder-Policy", opts.CrossOriginEmbedderPolicy)
			}

			if opts.XContentTypeOptions != "" {
				w.Header().Set("X-Content-Type-Options", opts.XContentTypeOptions)
			}

			if opts.XFrameOptions != "" {
				w.Header().Set("X-Frame-Options", opts.XFrameOptions)
			}

			if opts.XXSSProtection != "" {
				w.Header().Set("X-XSS-Protection", opts.XXSSProtection)
			}

			if opts.ReferrerPolicy != "" {
				w.Header().Set("Referrer-Policy", opts.ReferrerPolicy)
			}

			if opts.PermissionsPolicy != "" {
				w.Header().Set("Permissions-Policy", opts.PermissionsPolicy)
			}

			next.ServeHTTP(w, r)
		})
	}
}

// CacheControl sets cache control headers
func CacheControl(maxAge int) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "max-age="+strconv.Itoa(maxAge))
			next.ServeHTTP(w, r)
		})
	}
}

// NoCache disables caching for responses
func NoCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, private")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("Expires", "0")
		next.ServeHTTP(w, r)
	})
}

// Heartbeat provides a simple heartbeat endpoint
func Heartbeat(pattern string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == pattern {
				w.WriteHeader(http.StatusOK)
				w.Write([]byte("."))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// GetHead automatically converts HEAD requests to GET
func GetHead(next http.Handler) http.Handler {
	return chimw.GetHead(next)
}

// CleanPath cleans URL paths
func CleanPath(next http.Handler) http.Handler {
	return chimw.CleanPath(next)
}

// ContentCharset sets the content charset
func ContentCharset(charset string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if charset != "" {
				ct := w.Header().Get("Content-Type")
				if ct != "" && !strings.Contains(ct, "charset=") {
					w.Header().Set("Content-Type", ct+"; charset="+charset)
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequestSizeLimit limits the size of request bodies
func RequestSizeLimit(maxBytes int64) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.ContentLength > maxBytes {
				http.Error(w, "Request entity too large", http.StatusRequestEntityTooLarge)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
			next.ServeHTTP(w, r)
		})
	}
}

// ETagOptions configures ETag middleware
type ETagOptions struct {
	Weak bool
}

// ETag generates ETags for responses
func ETag(opts *ETagOptions) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Create a response writer that captures the body
			rrw := &etagResponseWriter{
				ResponseWriter: w,
				statusCode:     http.StatusOK,
				weak:           opts != nil && opts.Weak,
			}

			next.ServeHTTP(rrw, r)

			// Generate ETag if not already set
			if rrw.Header().Get("ETag") == "" && rrw.body.Len() > 0 {
				hash := sha256.Sum256(rrw.body.Bytes())
				etag := fmt.Sprintf(`"%x"`, hash)
				if rrw.weak {
					etag = "W/" + etag
				}
				rrw.Header().Set("ETag", etag)
			}

			// Check If-None-Match header
			if rrw.statusCode == http.StatusOK {
				ifNoneMatch := r.Header.Get("If-None-Match")
				if ifNoneMatch != "" {
					currentETag := rrw.Header().Get("ETag")
					if currentETag != "" {
						// Remove W/ prefix for comparison
						cleanETag := strings.TrimPrefix(currentETag, "W/")
						cleanIfNoneMatch := strings.TrimPrefix(ifNoneMatch, "W/")
						if cleanETag == cleanIfNoneMatch || strings.Contains(cleanIfNoneMatch, cleanETag) {
							rrw.statusCode = http.StatusNotModified
							rrw.body.Reset()
						}
					}
				}
			}

			// Write status and body
			rrw.ResponseWriter.WriteHeader(rrw.statusCode)
			if rrw.body.Len() > 0 {
				rrw.ResponseWriter.Write(rrw.body.Bytes())
			}
		})
	}
}

// etagResponseWriter captures response for ETag generation
type etagResponseWriter struct {
	http.ResponseWriter
	statusCode int
	body       bytes.Buffer
	weak       bool
}

func (w *etagResponseWriter) WriteHeader(code int) {
	w.statusCode = code
}

func (w *etagResponseWriter) Write(b []byte) (int, error) {
	if w.statusCode == 0 {
		w.statusCode = http.StatusOK
	}
	return w.body.Write(b)
}

// Profiler enables profiling endpoints (dev mode only)
func Profiler(pattern string, enabled bool) Middleware {
	if !enabled {
		return func(next http.Handler) http.Handler {
			return next
		}
	}
	prefix := strings.TrimRight(pattern, "/")
	profiler := http.StripPrefix(prefix, chimw.Profiler())
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == prefix || strings.HasPrefix(r.URL.Path, prefix+"/") {
				profiler.ServeHTTP(w, r)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
