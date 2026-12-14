package server

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/alexedwards/scs/v2"
	"github.com/gosaz-dev/gosaz/api/core"
)

// CSRF protects against cross-origin browser writes. Its zero value is ready to use.
type CSRF struct {
	protection http.CrossOriginProtection
}

// NewCSRF creates a protector with no trusted origins.
func NewCSRF() *CSRF {
	return &CSRF{}
}

// AddTrustedOrigin permits cross-origin requests from an exact origin
// of the form scheme://host[:port].
func (c *CSRF) AddTrustedOrigin(origin string) error {
	return c.protection.AddTrustedOrigin(origin)
}

// SetDenyHandler sets the response handler for rejected requests.
// A nil handler restores the default 403 response.
func (c *CSRF) SetDenyHandler(handler http.Handler) {
	c.protection.SetDenyHandler(handler)
}

// Middleware returns middleware that checks requests and marks those it allows.
func (c *CSRF) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return c.protection.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := core.WithCSRFChecked(context.WithValue(r.Context(), csrfCheckedKey{}, true))
			next.ServeHTTP(w, r.WithContext(ctx))
		}))
	}
}

type csrfCheckedKey struct{}

// CSRFChecked reports whether Gosaz's CSRF middleware allowed the request.
func CSRFChecked(r *http.Request) bool {
	checked, _ := r.Context().Value(csrfCheckedKey{}).(bool)
	return checked
}

// SessionManager wraps scs.SessionManager with framework-specific methods
type SessionManager struct {
	*scs.SessionManager
}

// NewSessionManager creates a new session manager
func NewSessionManager(secretKey []byte, store ...scs.Store) *SessionManager {
	sessionManager := scs.New()
	sessionManager.Lifetime = 24 * time.Hour
	sessionManager.Cookie.Name = "gosaz_session"
	sessionManager.Cookie.HttpOnly = true
	sessionManager.Cookie.Secure = false // Set to true in production
	sessionManager.Cookie.SameSite = http.SameSiteStrictMode
	sessionManager.Cookie.Path = "/"
	if len(store) > 0 && store[0] != nil {
		sessionManager.Store = store[0]
	}

	return &SessionManager{
		SessionManager: sessionManager,
	}
}

// Middleware returns the session middleware
func (sm *SessionManager) Middleware() func(http.Handler) http.Handler {
	return sm.LoadAndSave
}

// LoadAndSave provides session loading and saving middleware, ensuring that
// any response setting or clearing the session cookie carries Cache-Control: no-store.
func (sm *SessionManager) LoadAndSave(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &sessionResponseWriter{
			ResponseWriter: w,
			cookieName:     sm.Cookie.Name,
		}
		sm.SessionManager.LoadAndSave(next).ServeHTTP(sw, r)
	})
}

type sessionResponseWriter struct {
	http.ResponseWriter
	cookieName  string
	wroteHeader bool
}

func (w *sessionResponseWriter) WriteHeader(code int) {
	if !w.wroteHeader {
		w.wroteHeader = true
		if w.shouldApplyNoStore() {
			w.Header().Set("Cache-Control", "no-store")
		}
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *sessionResponseWriter) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

func (w *sessionResponseWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *sessionResponseWriter) shouldApplyNoStore() bool {
	cookies := w.Header().Values("Set-Cookie")
	if len(cookies) == 0 {
		if sc := w.Header().Get("Set-Cookie"); sc != "" {
			cookies = []string{sc}
		}
	}
	if len(cookies) == 0 {
		return false
	}
	if w.cookieName == "" {
		return true
	}
	for _, c := range cookies {
		if strings.Contains(c, w.cookieName) {
			return true
		}
	}
	return false
}

// Get retrieves a value from the session
func (sm *SessionManager) Get(r *http.Request, key string) interface{} {
	return sm.SessionManager.Get(r.Context(), key)
}

// Put stores a value in the session
func (sm *SessionManager) Put(r *http.Request, key string, val interface{}) {
	sm.SessionManager.Put(r.Context(), key, val)
}

// Remove removes a value from the session
func (sm *SessionManager) Remove(r *http.Request, key string) {
	sm.SessionManager.Remove(r.Context(), key)
}

// Exists checks if a key exists in the session
func (sm *SessionManager) Exists(r *http.Request, key string) bool {
	return sm.SessionManager.Exists(r.Context(), key)
}

// Destroy destroys the session
func (sm *SessionManager) Destroy(r *http.Request) error {
	return sm.SessionManager.Destroy(r.Context())
}

// RenewToken renews the session token
func (sm *SessionManager) RenewToken(r *http.Request) error {
	return sm.SessionManager.RenewToken(r.Context())
}

// SQLInjection provides SQL injection prevention utilities
type SQLInjection struct{}

// NewSQLInjection creates a new SQL injection protector
func NewSQLInjection() *SQLInjection {
	return &SQLInjection{}
}

// SanitizeIdentifier sanitizes SQL identifiers (table/column names)
func (s *SQLInjection) SanitizeIdentifier(identifier string) string {
	// Only allow alphanumeric and underscore
	reg := regexp.MustCompile(`[^a-zA-Z0-9_]`)
	return reg.ReplaceAllString(identifier, "")
}

// QueryLogger interface for security audit logging
type QueryLogger interface {
	LogQuery(query string, args []interface{}, timestamp time.Time, source string)
}

// DefaultQueryLogger logs queries to the application log
type DefaultQueryLogger struct {
	enabled bool
}

// NewDefaultQueryLogger creates a new default query logger
func NewDefaultQueryLogger(enabled bool) *DefaultQueryLogger {
	return &DefaultQueryLogger{enabled: enabled}
}

// LogQuery logs a query for security auditing
func (l *DefaultQueryLogger) LogQuery(query string, args []interface{}, timestamp time.Time, source string) {
	if !l.enabled {
		return
	}
	// Log with structured format for security monitoring
	// In production, this should go to a secure audit log system
	fmt.Printf("[AUDIT] %s | Source: %s | Query: %s | Args: %v\n",
		timestamp.Format(time.RFC3339),
		source,
		query,
		args,
	)
}

// LogQuery logs a query for security auditing
func (s *SQLInjection) LogQuery(query string, args []interface{}) {
	// Use default logger for now
	logger := NewDefaultQueryLogger(true)
	logger.LogQuery(query, args, time.Now(), "sql_injection_check")
}

// XSS provides XSS protection utilities
type XSS struct{}

// NewXSS creates a new XSS protector
func NewXSS() *XSS {
	return &XSS{}
}

// EscapeHTML escapes HTML special characters
func (x *XSS) EscapeHTML(s string) string {
	return html.EscapeString(s)
}

// SanitizeHTMLStrict escapes all HTML so the content renders as text.
func (x *XSS) SanitizeHTMLStrict(htmlContent string) string {
	return x.EscapeHTML(htmlContent)
}

// SanitizeInput removes null bytes and escapes HTML in user input.
func (x *XSS) SanitizeInput(input string) string {
	// Remove null bytes
	input = strings.ReplaceAll(input, "\x00", "")

	// Escape HTML
	input = x.EscapeHTML(input)

	return input
}

// SafeString represents a string that is safe to output without escaping
type SafeString string

// String returns the string value
func (s SafeString) String() string {
	return string(s)
}

// MarkSafe marks a string as safe (trusted content)
func MarkSafe(s string) SafeString {
	return SafeString(s)
}

// ContentSecurityPolicy generates CSP headers
func (x *XSS) ContentSecurityPolicy() map[string]string {
	return map[string]string{
		"Content-Security-Policy": "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'",
		"X-Content-Type-Options":  "nosniff",
		"X-Frame-Options":         "DENY",
		"X-XSS-Protection":        "1; mode=block",
	}
}
