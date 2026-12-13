package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	stdlog "log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	"unicode"

	apierrors "github.com/gosaz-dev/gosaz/api/errors"
	"github.com/gosaz-dev/gosaz/config"
	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/log"
	"github.com/gosaz-dev/gosaz/netutil"
	"github.com/gosaz-dev/gosaz/orm"
	"go.uber.org/multierr"
	"go.uber.org/zap"
)

// Server wraps http.Server with framework-specific functionality
type Server struct {
	*http.Server
	router   *Router
	logger   *log.Logger
	config   *config.Config
	settings *config.Settings
	sessions *SessionManager
	database *db.DB
	health   *HealthRegistry
}

// NewServer creates a framework server backed by the application database.
// WithDatabase sets the ORM default on success. Without it, NewServer uses
// the existing ORM default for sessions and API throttling counters.
func NewServer(cfg *config.Config, settings *config.Settings, logger *log.Logger, opts ...Option) (*Server, error) {
	if cfg == nil {
		return nil, fmt.Errorf("server config is nil")
	}
	if settings == nil {
		return nil, fmt.Errorf("server settings are nil")
	}
	// Fail before initializing shared stores or other startup dependencies so
	// invalid production security configuration is the actionable error.
	if err := (&Server{config: cfg, settings: settings}).validateProductionSecrets(); err != nil {
		return nil, err
	}

	// Resolve the static file mount prefix before initializing shared stores so
	// an invalid server.static_files_url fails without side effects.
	staticPrefix := "/static"
	if settings.Server.StaticFilesPath != "" {
		prefix, err := normalizeStaticFilesURL(settings.Server.StaticFilesURL)
		if err != nil {
			return nil, err
		}
		staticPrefix = prefix
	}

	csrfProtect := NewCSRF()
	for _, origin := range settings.Security.CSRFTrustedOrigins {
		if err := csrfProtect.AddTrustedOrigin(origin); err != nil {
			return nil, fmt.Errorf("invalid security.csrf_trusted_origins: %w", err)
		}
	}

	// Client IP resolution (rate limiting, admin login lockout) honors
	// forwarding headers only from these peers. The list is process-wide and
	// the setting is its source of truth: an empty setting trusts no proxy,
	// even if an earlier server in this process configured some.
	if err := netutil.SetTrustedProxies(settings.Server.TrustedProxies); err != nil {
		return nil, fmt.Errorf("invalid server.trusted_proxies: %w", err)
	}

	var options serverOptions
	for _, opt := range opts {
		opt(&options)
	}
	explicitDatabase := options.database
	if options.database == nil {
		options.database = orm.DefaultDB()
	}
	shared, err := sharedStores(options)
	if err != nil {
		return nil, err
	}
	useSharedThrottling(shared)

	// Create router
	router := NewRouter()

	// Add request ID middleware (should be first)
	router.Use(RequestIDMiddlewareFromSettings(settings.Errors.RequestID))

	// Expose app.debug on the request context so handlers can gate verbose
	// error details and stacks without leaking internal errors in production.
	debugMode := settings.App.Debug
	router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(apierrors.WithDebugMode(r.Context(), debugMode)))
		})
	})

	// RealIP rewrites RemoteAddr and scheme when request comes from a trusted proxy
	router.Use(RealIP)

	// Add error handler middleware (should be early in the stack)
	router.Use(ErrorHandler(ErrorHandlerOptionsFromSettings(settings.Errors, logger)))

	// Add logging middleware if available
	if logger != nil {
		router.Use(log.Middleware(logger))
	}

	// Add request size limit if configured
	if settings.Server.MaxRequestSize > 0 {
		router.Use(RequestSizeLimit(settings.Server.MaxRequestSize))
	}

	// Secure cookies only in production so plain-HTTP local
	// development keeps working.
	secureCookies := isProductionEnv(settings)

	// Add session middleware if configured
	var sessionManager *SessionManager
	if settings.Security.SessionSecret != "" {
		sessionManager = NewSessionManager([]byte(settings.Security.SessionSecret), shared.Sessions())
		sessionManager.Cookie.Secure = secureCookies
		sessionManager.Store = shared.Sessions()
		router.Use(sessionManager.Middleware())
	}

	router.Use(func(next http.Handler) http.Handler {
		protected := csrfProtect.Middleware()(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if isCSRFExemptPath(r.URL.Path, settings.Security.CSRFExemptPaths) {
				next.ServeHTTP(w, r)
				return
			}
			protected.ServeHTTP(w, r)
		})
	})

	// chi requires middleware to be registered before the first route.
	if settings.Server.EnableProfiling && settings.App.Debug {
		router.Use(Profiler("/debug", true))
	}

	health := NewHealthRegistry()

	// Register health check endpoints
	if settings.Server.HealthCheckPath != "" {
		router.Get(settings.Server.HealthCheckPath, healthHandler(health))
		router.Get(settings.Server.HealthCheckPath+"/ready", readinessHandler(options.database, health))
		router.Get(settings.Server.HealthCheckPath+"/live", LivenessHandler())
	}

	// Register metrics endpoint if enabled
	if settings.Server.MetricsEnabled && settings.Server.MetricsPath != "" {
		router.Get(settings.Server.MetricsPath, MetricsHandler())
	}

	// The info endpoint discloses version, environment and the debug flag,
	// so it is opt-in (server.info_endpoint).
	if settings.Server.InfoEndpoint {
		router.Get("/info", ServerInfoHandler(settings))
	}

	// Serve static files if configured
	if settings.Server.StaticFilesPath != "" {
		router.Mount(staticPrefix, StaticFiles(staticPrefix, settings.Server.StaticFilesPath))
	}

	// Create server
	addr := settings.Server.Host + ":" + settings.Server.Port
	server := &Server{
		Server: &http.Server{
			Addr:         addr,
			Handler:      router,
			ReadTimeout:  time.Duration(settings.Server.ReadTimeout) * time.Second,
			WriteTimeout: time.Duration(settings.Server.WriteTimeout) * time.Second,
		},
		router:   router,
		logger:   logger,
		config:   cfg,
		settings: settings,
		sessions: sessionManager,
		database: options.database,
		health:   health,
	}

	if explicitDatabase != nil {
		orm.SetDefaultDB(explicitDatabase)
	}
	return server, nil
}

// SessionManager returns the session manager behind the gosaz_session
// cookie, or nil when security.session_secret is empty. Handlers read and
// write session values through it.
func (s *Server) SessionManager() *SessionManager {
	return s.sessions
}

// Health returns the server's per-app health registry.
func (s *Server) Health() *HealthRegistry {
	if s == nil {
		return nil
	}
	return s.health
}

// RegisterRoutes registers routes on the server's router
func (s *Server) RegisterRoutes(fn func(*Router)) {
	fn(s.router)
}

// Start starts the server
func (s *Server) Start() error {
	if err := s.validateProductionSecrets(); err != nil {
		return err
	}
	s.warnEphemeralSecrets()
	s.warnIgnoredSettings()
	if s.logger != nil {
		s.logger.Info("Starting server",
			zap.String("address", s.Addr),
			zap.String("environment", s.settings.App.Env),
			zap.String("version", s.settings.App.Version),
			zap.Bool("debug", s.settings.App.Debug),
			zap.String("health_check", s.settings.Server.HealthCheckPath),
			zap.Bool("metrics_enabled", s.settings.Server.MetricsEnabled),
		)
	}

	if err := s.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("server error: %w", err)
	}

	return nil
}

// StartWithGracefulShutdown starts the server and blocks until it fails or
// the process receives SIGINT or SIGTERM. On a signal the server stops
// accepting connections and waits up to server.graceful_timeout seconds for
// in-flight requests to finish before returning. Default signal handling is
// restored as soon as the first signal arrives, so a second SIGINT or SIGTERM
// during the drain terminates the process immediately.
func (s *Server) StartWithGracefulShutdown() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return s.serveUntil(ctx, stop)
}

// serveUntil runs the server until it fails or ctx is done, then shuts it
// down gracefully. onDone, when non-nil, runs once ctx is done and before the
// drain starts; StartWithGracefulShutdown uses it to stop catching signals.
func (s *Server) serveUntil(ctx context.Context, onDone func()) error {
	if err := s.validateProductionSecrets(); err != nil {
		return err
	}
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- s.Start()
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
	}
	if onDone != nil {
		onDone()
	}

	if err := s.Shutdown(context.Background()); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	return <-serverErr
}

// warnEphemeralSecrets reports each security setting that holds a generated
// ephemeral value. It runs when the server starts rather than when the config
// loads, so CLI commands such as saz generate do not print it.
func (s *Server) warnEphemeralSecrets() {
	if s == nil || s.config == nil {
		return
	}
	for _, warning := range s.config.SecretWarnings() {
		s.warn(warning)
	}
}

// warnIgnoredSettings reports each setting that config.LoadSettings could
// not read and replaced with its default, such as a malformed
// logging.outputs list. LoadSettings cannot return an error, so the server
// makes the problem visible when it starts.
func (s *Server) warnIgnoredSettings() {
	if s == nil || s.config == nil {
		return
	}
	for _, warning := range s.config.SettingsWarnings() {
		s.warn(warning)
	}
}

func (s *Server) warn(message string) {
	if s.logger != nil {
		s.logger.Warn(message)
	} else {
		stdlog.Printf("gosaz/server: WARNING: %s", message)
	}
}

// isProductionEnv reports whether app.env names production. Secure cookies
// and production secret validation must agree on this, so both use it.
func isProductionEnv(settings *config.Settings) bool {
	return settings != nil && strings.EqualFold(strings.TrimSpace(settings.App.Env), "production")
}

func (s *Server) validateProductionSecrets() error {
	if s == nil || s.config == nil || s.settings == nil || !isProductionEnv(s.settings) {
		return nil
	}
	// Validate the effective Settings.Security values the server actually
	// uses: empty or placeholder secrets must fail in production.
	keys := []string{"security.secret_key", "security.session_secret"}
	effective := map[string]string{
		"security.secret_key":     s.settings.Security.SecretKey,
		"security.session_secret": s.settings.Security.SessionSecret,
	}
	var missing []string
	flagged := map[string]bool{}
	for _, key := range keys {
		if config.IsPlaceholderSecret(effective[key]) {
			missing = append(missing, key)
			flagged[key] = true
		}
	}
	// Generated-secret provenance remains an additional signal: an
	// effective value identical to the config's ephemeral generated value
	// was never explicitly configured, even though it is not a
	// placeholder.
	generated := map[string]bool{}
	for _, key := range s.config.GeneratedSecrets() {
		generated[key] = true
	}
	for _, key := range keys {
		if flagged[key] || !generated[key] {
			continue
		}
		if effective[key] != "" && effective[key] == s.config.GetString(key, "") {
			missing = append(missing, key)
		}
	}
	var problems []string
	if len(missing) > 0 {
		problems = append(problems, "production requires explicit "+strings.Join(missing, ", "))
	}
	for _, key := range keys {
		if !flagged[key] && len(effective[key]) < 32 {
			problems = append(problems, key+" must be at least 32 bytes")
		}
	}
	for i, key := range keys {
		if flagged[key] {
			continue
		}
		for _, other := range keys[i+1:] {
			if !flagged[other] && effective[key] == effective[other] {
				problems = append(problems, key+" and "+other+" must be distinct")
			}
		}
	}
	// Debug mode enables the profiling routes (with server.enable_profiling),
	// so it is rejected in production like a missing secret.
	if s.settings.App.Debug {
		problems = append(problems, "production requires app.debug=false")
	}
	if len(problems) == 0 {
		return nil
	}
	return errors.New(strings.Join(problems, "; "))
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown(ctx context.Context) error {
	if s.logger != nil {
		s.logger.Info("Shutting down server")
	}

	timeout := 30 * time.Second
	if s.settings != nil && s.settings.Server.GracefulTimeout > 0 {
		timeout = time.Duration(s.settings.Server.GracefulTimeout) * time.Second
	}

	shutdownCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	err := s.Server.Shutdown(shutdownCtx)
	if s.logger != nil {
		if syncErr := ignoreSyncError(s.logger.Sync()); syncErr != nil && err == nil {
			err = syncErr
		}
	}
	if s.database != nil && err == nil {
		if dbErr := s.database.Close(); dbErr != nil && err == nil {
			err = dbErr
		}
		s.database = nil
	}
	return err
}

func ignoreSyncError(err error) error {
	if err == nil {
		return nil
	}
	var rest []error
	for _, part := range multierr.Errors(err) {
		if errors.Is(part, syscall.EINVAL) {
			continue
		}
		rest = append(rest, part)
	}
	return multierr.Combine(rest...)
}

// ServerInfoHandler returns a handler for server info endpoint
func ServerInfoHandler(settings *config.Settings) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		info := map[string]interface{}{
			"name":        settings.App.Name,
			"version":     settings.App.Version,
			"environment": settings.App.Env,
			"debug":       settings.App.Debug,
			"uptime":      GetUptime().String(),
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(info)
	}
}

// MetricsHandler returns a handler for metrics endpoint
func MetricsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Simple metrics response
		// In production, integrate with a proper metrics library like prometheus
		metrics := map[string]interface{}{
			"uptime": GetUptime().String(),
			// Add more metrics as needed
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(metrics)
	}
}

func isCSRFExemptPath(path string, prefixes []string) bool {
	if len(prefixes) == 0 {
		return false
	}
	for _, prefix := range prefixes {
		prefix = strings.TrimSpace(prefix)
		if prefix == "" {
			continue
		}
		if prefix == "/" {
			return true
		}
		if !strings.HasPrefix(prefix, "/") {
			prefix = "/" + prefix
		}
		prefix = strings.TrimSuffix(prefix, "/")
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}
	return false
}

// normalizeStaticFilesURL returns the mount prefix for server.static_files_url.
// An empty value defaults to /static. The prefix must start with "/", must be a
// literal path prefix (no route metacharacters or whitespace), and must not be
// the server root, which would shadow every application route.
func normalizeStaticFilesURL(raw string) (string, error) {
	prefix := strings.TrimSpace(raw)
	if prefix == "" {
		return "/static", nil
	}
	if !strings.HasPrefix(prefix, "/") {
		return "", fmt.Errorf("server.static_files_url %q must start with \"/\"", prefix)
	}
	if char, ok := firstRouteMetachar(prefix); ok {
		return "", fmt.Errorf("server.static_files_url %q must be a literal path prefix; it contains %q", prefix, char)
	}
	if strings.Trim(prefix, "/") == "" {
		return "", fmt.Errorf("server.static_files_url %q is invalid: mounting static files at the server root shadows application routes", prefix)
	}
	return strings.TrimRight(prefix, "/"), nil
}

// firstRouteMetachar reports the first character in prefix that chi interprets
// as route syntax or that cannot appear literally in a URL path, and whether one
// was found.
func firstRouteMetachar(prefix string) (rune, bool) {
	for _, char := range prefix {
		switch char {
		case '*', '{', '}', '?', '#':
			return char, true
		}
		if unicode.IsSpace(char) {
			return char, true
		}
	}
	return 0, false
}
