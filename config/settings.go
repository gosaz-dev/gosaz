package config

import (
	"strings"
	"time"
)

// Settings represents framework settings structure
type Settings struct {
	Admin    AdminSettings
	App      AppSettings
	Auth     AuthSettings
	Security SecuritySettings
	Server   ServerSettings
	Database DatabaseSettings
	Logging  LoggingSettings
	Errors   ErrorSettings
}

// AppSettings contains application-level settings
type AppSettings struct {
	Name    string
	Env     string
	Version string
	Debug   bool
}

// AuthSettings contains authentication settings
type AuthSettings struct {
	UserModel string
}

// ServerSettings contains HTTP server settings
type ServerSettings struct {
	Host            string
	Port            string
	ReadTimeout     int    // seconds
	WriteTimeout    int    // seconds
	StaticFilesPath string // path to static files directory
	StaticFilesURL  string // url prefix for static files
	UploadsPath     string // path to uploads directory
	UploadsURL      string // url prefix for uploads
	HealthCheckPath string // path for health check endpoint
	MetricsEnabled  bool   // enable metrics endpoint
	MetricsPath     string // path for metrics endpoint
	GracefulTimeout int    // graceful shutdown timeout in seconds
	MaxRequestSize  int64  // maximum request body size in bytes
	EnableProfiling bool   // enable profiling (dev mode only)
	InfoEndpoint    bool   // expose /info (name, version, env, debug, uptime); off by default
	// TrustedProxies lists proxy IPs or CIDRs whose X-Forwarded-For /
	// X-Real-IP headers are honored when resolving the client IP. Empty
	// trusts no proxy.
	TrustedProxies []string
}

// DatabaseSettings contains database connection settings
type DatabaseSettings struct {
	Driver          string
	Host            string
	User            string
	Password        string
	Name            string
	SSLMode         string
	Port            int
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
}

// SecuritySettings contains security-related settings
type SecuritySettings struct {
	SecretKey       string
	SecretKeyID     string
	SessionSecret   string
	CSRFExemptPaths []string
	// CSRFTrustedOrigins lists exact browser origins allowed to send cross-origin writes.
	CSRFTrustedOrigins []string
	// PreviousSecretKeys are verify-only JWT keys with an RFC3339 verify_until.
	PreviousSecretKeys []PreviousSecretKeySettings
	// TokenMaxLifetime bounds issued JWT lifetimes and the rotation overlap.
	TokenMaxLifetime time.Duration
}

// PreviousSecretKeySettings describes a JWT key that may verify tokens until
// VerifyUntil. Key material must not be logged.
type PreviousSecretKeySettings struct {
	ID          string    `mapstructure:"id"`
	Key         string    `mapstructure:"key"`
	VerifyUntil time.Time `mapstructure:"verify_until"`
}

// AdminSettings contains admin interface settings
type AdminSettings struct {
	Path        string
	Title       string
	HeaderTitle string
	SiteName    string
	UIDevURL    string
	Enabled     bool
}

// DefaultErrorSettings returns the default error handling settings used by LoadSettings.
func DefaultErrorSettings() ErrorSettings {
	return ErrorSettings{
		ProblemDetails: ProblemDetailsSettings{
			TypeBaseURL:            "https://api.example.com/problems",
			IncludeStackTrace:      false,
			IncludeInternalDetails: false,
		},
		RequestID: RequestIDSettings{
			HeaderName:        "X-Request-ID",
			GenerateIfMissing: true,
			IncludeInResponse: true,
		},
		Sanitization: SanitizationSettings{
			HideDatabaseErrors: true,
			HideStackTraces:    true,
			RedactPII:          true,
		},
		Idempotency: IdempotencySettings{
			Enabled:         true,
			HeaderName:      "Idempotency-Key",
			CacheTTL:        3600,
			StoreType:       "memory",
			MaxNestingDepth: 10,
		},
		HTTP: HTTPSettings{
			IncludeRetryAfter:      true,
			IncludeLinkHeader:      true,
			ProblemJSONContentType: true,
		},
	}
}

// LoadSettings loads settings from config
func LoadSettings(cfg *Config) *Settings {
	errorDefaults := DefaultErrorSettings()
	return &Settings{
		App: AppSettings{
			Name:    cfg.GetString("app.name", "gosaz"),
			Env:     cfg.GetString("app.env", "development"),
			Debug:   cfg.GetBool("app.debug", false),
			Version: cfg.GetString("app.version", "0.1.0"),
		},
		Auth: AuthSettings{
			UserModel: cfg.GetString("auth.user_model", ""),
		},
		Server: ServerSettings{
			Host:            cfg.GetString("server.host", "localhost"),
			Port:            cfg.GetString("server.port", "8000"),
			ReadTimeout:     cfg.GetInt("server.read_timeout", 30),
			WriteTimeout:    cfg.GetInt("server.write_timeout", 30),
			StaticFilesPath: cfg.GetString("server.static_files_path", ""),
			StaticFilesURL:  cfg.GetString("server.static_files_url", "/static"),
			UploadsPath:     cfg.GetString("server.uploads_path", ""),
			UploadsURL:      cfg.GetString("server.uploads_url", "/media"),
			HealthCheckPath: cfg.GetString("server.health_check_path", "/health"),
			MetricsEnabled:  cfg.GetBool("server.metrics_enabled", false),
			MetricsPath:     cfg.GetString("server.metrics_path", "/metrics"),
			GracefulTimeout: cfg.GetInt("server.graceful_timeout", 30),
			MaxRequestSize:  cfg.GetInt64("server.max_request_size", 10*1024*1024), // 10MB default
			EnableProfiling: cfg.GetBool("server.enable_profiling", false),
			InfoEndpoint:    cfg.GetBool("server.info_endpoint", false),
			TrustedProxies:  splitList(cfg.GetStringSlice("server.trusted_proxies", nil)),
		},
		Database: DatabaseSettings{
			Driver:          cfg.GetString("database.driver", "postgres"),
			Host:            cfg.GetString("database.host", "localhost"),
			Port:            cfg.GetInt("database.port", 5432),
			User:            cfg.GetString("database.user", "postgres"),
			Password:        cfg.GetString("database.password", ""),
			Name:            cfg.GetString("database.name", "gosaz"),
			SSLMode:         cfg.GetString("database.sslmode", "disable"),
			MaxOpenConns:    cfg.GetInt("database.max_open_conns", 25),
			MaxIdleConns:    cfg.GetInt("database.max_idle_conns", DefaultMaxIdleConns),
			ConnMaxLifetime: cfg.GetDuration("database.conn_max_lifetime", 5*time.Minute),
			ConnMaxIdleTime: cfg.GetDuration("database.conn_max_idle_time", 2*time.Minute),
		},
		Security: SecuritySettings{
			SecretKey:          cfg.GetString("security.secret_key", ""),
			SecretKeyID:        cfg.GetString("security.secret_key_id", ""),
			SessionSecret:      cfg.GetString("security.session_secret", ""),
			CSRFExemptPaths:    cfg.GetStringSlice("security.csrf_exempt_paths", nil),
			CSRFTrustedOrigins: splitList(cfg.GetStringSlice("security.csrf_trusted_origins", nil)),
			PreviousSecretKeys: previousSecretKeys(cfg),
			TokenMaxLifetime:   cfg.GetDuration("security.token_max_lifetime", 24*time.Hour),
		},
		Admin: AdminSettings{
			Enabled:     cfg.GetBool("admin.enabled", true),
			Path:        normalizePathPrefix(cfg.GetString("admin.path", "/admin")),
			Title:       cfg.GetString("admin.title", "gosaz Admin"),
			HeaderTitle: cfg.GetString("admin.header_title", "gosaz"),
			SiteName:    cfg.GetString("admin.site_name", "gosaz"),
			UIDevURL:    cfg.GetString("admin.ui_dev_url", ""),
		},
		Logging: LoggingSettings{
			Level:   cfg.GetString("logging.level", "info"),
			Format:  defaultLoggingFormat(cfg),
			Outputs: loggingOutputs(cfg),
			Access: AccessLoggingSettings{
				Quiet:     cfg.GetBool("logging.access.quiet", false),
				SkipPaths: splitList(cfg.GetStringSlice("logging.access.skip_paths", DefaultAccessSkipPaths)),
				Fields:    splitList(cfg.GetStringSlice("logging.access.fields", nil)),
			},
		},
		Errors: ErrorSettings{
			ProblemDetails: ProblemDetailsSettings{
				TypeBaseURL:            cfg.GetString("errors.problem_details.type_base_url", errorDefaults.ProblemDetails.TypeBaseURL),
				IncludeStackTrace:      cfg.GetBool("errors.problem_details.include_stack_trace", errorDefaults.ProblemDetails.IncludeStackTrace),
				IncludeInternalDetails: cfg.GetBool("errors.problem_details.include_internal_details", errorDefaults.ProblemDetails.IncludeInternalDetails),
			},
			RequestID: RequestIDSettings{
				HeaderName:        cfg.GetString("errors.request_id.header_name", errorDefaults.RequestID.HeaderName),
				GenerateIfMissing: cfg.GetBool("errors.request_id.generate_if_missing", errorDefaults.RequestID.GenerateIfMissing),
				IncludeInResponse: cfg.GetBool("errors.request_id.include_in_response", errorDefaults.RequestID.IncludeInResponse),
			},
			Sanitization: SanitizationSettings{
				HideDatabaseErrors: cfg.GetBool("errors.sanitization.hide_database_errors", errorDefaults.Sanitization.HideDatabaseErrors),
				HideStackTraces:    cfg.GetBool("errors.sanitization.hide_stack_traces", errorDefaults.Sanitization.HideStackTraces),
				RedactPII:          cfg.GetBool("errors.sanitization.redact_pii", errorDefaults.Sanitization.RedactPII),
			},
			Idempotency: IdempotencySettings{
				Enabled:         cfg.GetBool("errors.idempotency.enabled", errorDefaults.Idempotency.Enabled),
				HeaderName:      cfg.GetString("errors.idempotency.header_name", errorDefaults.Idempotency.HeaderName),
				CacheTTL:        cfg.GetInt("errors.idempotency.cache_ttl", errorDefaults.Idempotency.CacheTTL),
				StoreType:       cfg.GetString("errors.idempotency.store_type", errorDefaults.Idempotency.StoreType),
				MaxNestingDepth: cfg.GetInt("errors.idempotency.max_nesting_depth", errorDefaults.Idempotency.MaxNestingDepth),
			},
			HTTP: HTTPSettings{
				IncludeRetryAfter:      cfg.GetBool("errors.http.include_retry_after", errorDefaults.HTTP.IncludeRetryAfter),
				IncludeLinkHeader:      cfg.GetBool("errors.http.include_link_header", errorDefaults.HTTP.IncludeLinkHeader),
				ProblemJSONContentType: cfg.GetBool("errors.http.problem_json_content_type", errorDefaults.HTTP.ProblemJSONContentType),
			},
		},
	}
}

func previousSecretKeys(cfg *Config) []PreviousSecretKeySettings {
	var raw []struct {
		ID          string `mapstructure:"id"`
		Key         string `mapstructure:"key"`
		VerifyUntil string `mapstructure:"verify_until"`
	}
	if err := cfg.UnmarshalKey("security.previous_secret_keys", &raw); err != nil {
		return nil
	}
	keys := make([]PreviousSecretKeySettings, 0, len(raw))
	for _, item := range raw {
		deadline, _ := time.Parse(time.RFC3339, item.VerifyUntil)
		keys = append(keys, PreviousSecretKeySettings{ID: item.ID, Key: item.Key, VerifyUntil: deadline})
	}
	return keys
}

// splitList flattens comma-separated entries so a list can come from an
// environment variable ("10.0.0.0/8,127.0.0.1") as well as a YAML sequence.
func splitList(values []string) []string {
	var out []string
	for _, v := range values {
		for _, part := range strings.Split(v, ",") {
			if part = strings.TrimSpace(part); part != "" {
				out = append(out, part)
			}
		}
	}
	return out
}

func normalizePathPrefix(input string) string {
	pathValue := strings.TrimSpace(input)
	if pathValue == "" || pathValue == "/" {
		return ""
	}
	if !strings.HasPrefix(pathValue, "/") {
		pathValue = "/" + pathValue
	}
	pathValue = strings.TrimRight(pathValue, "/")
	if pathValue == "/" {
		return ""
	}
	return pathValue
}
