package config

import (
	"fmt"
	"strings"
)

// SettingDoc documents one configuration key. SettingsReference is the single
// source of truth for the generated advanced config.yaml and must list every
// dotted key read by the framework.
type SettingDoc struct {
	Key       string   // dotted key, e.g. "server.read_timeout"
	Default   string   // YAML literal written to the file, e.g. "30", "json", "\"\"", "[]"
	Comment   []string // what it does; allowed values; unit (seconds, bytes, etc.); dev vs prod notes
	Env       string   // overriding env var, e.g. "GOSAZ_SERVER_READ_TIMEOUT"
	Secret    bool     // never written as a value: emitted only as a commented reference to Env
	Commented bool     // emit as a commented-out example (lists/maps or deprecated keys)
}

// sectionHeaders maps top-level config sections to human-readable headers emitted
// by RenderReferenceYAML.
var sectionHeaders = map[string]string{
	"app":      "Application settings",
	"server":   "HTTP server settings",
	"database": "Database connection and pool settings",
	"security": "Security, CSRF, and JWT key rotation settings",
	"admin":    "Admin panel settings (bootstrap env credentials: GOSAZ_ADMIN_USERNAME, GOSAZ_ADMIN_PASSWORD)",
	"auth":     "Authentication model settings",
	"identity": "Built-in identity migration settings",
	"apps":     "Application discovery settings (CLI)",
	"migrate":  "Migration runner settings (CLI)",
	"logging":  "Logging settings",
	"errors":   "Error handling, request ID, sanitization, idempotency, and HTTP error headers",
}

// SettingsReference lists every dotted configuration key read by Gosaz, in the
// section order rendered by RenderReferenceYAML.
var SettingsReference = []SettingDoc{
	// App
	{
		Key:     "app.name",
		Default: "gosaz",
		Comment: []string{
			"Application name shown in startup logs and /info.",
		},
		Env: "GOSAZ_APP_NAME",
	},
	{
		Key:     "app.env",
		Default: "development",
		Comment: []string{
			"Runtime environment. One of: development | staging | production.",
			"In production, server startup enforces non-placeholder secrets, Secure cookies, and app.debug=false.",
		},
		Env: "GOSAZ_APP_ENV",
	},
	{
		Key:     "app.version",
		Default: "0.1.0",
		Comment: []string{
			"Application version string reported in startup logs and /info.",
		},
		Env: "GOSAZ_APP_VERSION",
	},
	{
		Key:     "app.debug",
		Default: "false",
		Comment: []string{
			"Enable development debug features (such as /debug profiling and admin.ui_dev_url).",
			"Production: must be false (rejected at startup when app.env=production).",
			"Development: local .env sets GOSAZ_APP_DEBUG=true.",
		},
		Env: "GOSAZ_APP_DEBUG",
	},

	// Server
	{
		Key:     "server.host",
		Default: "localhost",
		Comment: []string{
			"Bind address for the HTTP server (use 0.0.0.0 inside containers).",
		},
		Env: "GOSAZ_SERVER_HOST",
	},
	{
		Key:     "server.port",
		Default: `"8000"`,
		Comment: []string{
			"TCP port the HTTP server listens on.",
		},
		Env: "GOSAZ_SERVER_PORT",
	},
	{
		Key:     "server.read_timeout",
		Default: "30",
		Comment: []string{
			"Maximum duration in seconds for reading the entire request, including the body.",
		},
		Env: "GOSAZ_SERVER_READ_TIMEOUT",
	},
	{
		Key:     "server.write_timeout",
		Default: "30",
		Comment: []string{
			"Maximum duration in seconds before timing out writes of the response.",
		},
		Env: "GOSAZ_SERVER_WRITE_TIMEOUT",
	},
	{
		Key:     "server.graceful_timeout",
		Default: "30",
		Comment: []string{
			"Graceful shutdown drain timeout in seconds.",
		},
		Env: "GOSAZ_SERVER_GRACEFUL_TIMEOUT",
	},
	{
		Key:     "server.max_request_size",
		Default: "10485760",
		Comment: []string{
			"Maximum request body size in bytes (default: 10485760 = 10 MiB; 0 disables limit).",
		},
		Env: "GOSAZ_SERVER_MAX_REQUEST_SIZE",
	},
	{
		Key:     "server.static_files_path",
		Default: `""`,
		Comment: []string{
			"Filesystem directory served as static assets (empty disables static file serving).",
		},
		Env: "GOSAZ_SERVER_STATIC_FILES_PATH",
	},
	{
		Key:     "server.static_files_url",
		Default: "/static",
		Comment: []string{
			"URL path prefix for static files (must start with '/' and cannot be '/').",
		},
		Env: "GOSAZ_SERVER_STATIC_FILES_URL",
	},
	{
		Key:     "server.uploads_path",
		Default: `""`,
		Comment: []string{
			"Filesystem directory for uploaded media files (populated on ServerSettings).",
		},
		Env: "GOSAZ_SERVER_UPLOADS_PATH",
	},
	{
		Key:     "server.uploads_url",
		Default: "/media",
		Comment: []string{
			"URL path prefix for uploaded media files (populated on ServerSettings).",
		},
		Env: "GOSAZ_SERVER_UPLOADS_URL",
	},
	{
		Key:     "server.health_check_path",
		Default: "/health",
		Comment: []string{
			"Base path for health endpoints (/health, /health/ready, /health/live); empty disables.",
		},
		Env: "GOSAZ_SERVER_HEALTH_CHECK_PATH",
	},
	{
		Key:     "server.metrics_enabled",
		Default: "false",
		Comment: []string{
			"Mount the metrics handler endpoint.",
		},
		Env: "GOSAZ_SERVER_METRICS_ENABLED",
	},
	{
		Key:     "server.metrics_path",
		Default: "/metrics",
		Comment: []string{
			"Route path for the metrics endpoint when server.metrics_enabled is true.",
		},
		Env: "GOSAZ_SERVER_METRICS_PATH",
	},
	{
		Key:     "server.enable_profiling",
		Default: "false",
		Comment: []string{
			"Mount pprof handlers under /debug (only active when app.debug is also true).",
		},
		Env: "GOSAZ_SERVER_ENABLE_PROFILING",
	},
	{
		Key:     "server.info_endpoint",
		Default: "false",
		Comment: []string{
			"Expose /info (app name, version, env, debug, uptime). Keep false in production unless needed.",
		},
		Env: "GOSAZ_SERVER_INFO_ENDPOINT",
	},
	{
		Key:     "server.trusted_proxies",
		Default: "[]",
		Comment: []string{
			"Proxy IPs or CIDRs trusted for X-Forwarded-For / X-Real-IP (YAML list or comma-separated env var).",
			"Empty trusts no proxy.",
		},
		Env: "GOSAZ_SERVER_TRUSTED_PROXIES",
	},
	{
		Key:       "server.stores",
		Commented: true,
		Comment: []string{
			"Deprecated and ignored: framework stores (sessions, throttling, lockouts, admin) always use the database.",
			"# stores: database",
		},
		Env: "GOSAZ_SERVER_STORES",
	},

	// Database
	{
		Key:     "database.driver",
		Default: "postgres",
		Comment: []string{
			"Database driver. One of: postgres | postgresql | sqlite | sqlite3.",
		},
		Env: "GOSAZ_DATABASE_DRIVER",
	},
	{
		Key:     "database.host",
		Default: "localhost",
		Comment: []string{
			"PostgreSQL server hostname (ignored for sqlite).",
		},
		Env: "GOSAZ_DATABASE_HOST",
	},
	{
		Key:     "database.port",
		Default: "5432",
		Comment: []string{
			"PostgreSQL server TCP port (ignored for sqlite).",
		},
		Env: "GOSAZ_DATABASE_PORT",
	},
	{
		Key:     "database.user",
		Default: "postgres",
		Comment: []string{
			"PostgreSQL username (ignored for sqlite).",
		},
		Env: "GOSAZ_DATABASE_USER",
	},
	{
		Key:    "database.password",
		Secret: true,
		Comment: []string{
			"PostgreSQL password (ignored for sqlite). Never commit real passwords to config.yaml.",
		},
		Env: "GOSAZ_DATABASE_PASSWORD",
	},
	{
		Key:     "database.name",
		Default: "gosaz",
		Comment: []string{
			"Database name for PostgreSQL, or file path (e.g. ./gosaz.db) for SQLite.",
		},
		Env: "GOSAZ_DATABASE_NAME",
	},
	{
		Key:     "database.sslmode",
		Default: "disable",
		Comment: []string{
			"PostgreSQL TLS mode. One of: disable | allow | prefer | require | verify-ca | verify-full.",
			"Production: use require, verify-ca, or verify-full.",
		},
		Env: "GOSAZ_DATABASE_SSLMODE",
	},
	{
		Key:     "database.max_open_conns",
		Default: "25",
		Comment: []string{
			"Maximum number of open connections in the database pool.",
		},
		Env: "GOSAZ_DATABASE_MAX_OPEN_CONNS",
	},
	{
		Key:     "database.max_idle_conns",
		Default: "10",
		Comment: []string{
			"Maximum number of idle connections retained in the database pool.",
		},
		Env: "GOSAZ_DATABASE_MAX_IDLE_CONNS",
	},
	{
		Key:     "database.conn_max_lifetime",
		Default: "5m",
		Comment: []string{
			"Maximum lifetime of a pooled database connection (Go duration, e.g. 5m, 1h).",
		},
		Env: "GOSAZ_DATABASE_CONN_MAX_LIFETIME",
	},
	{
		Key:     "database.conn_max_idle_time",
		Default: "2m",
		Comment: []string{
			"Maximum time a pooled database connection may sit idle before closing (Go duration, e.g. 2m).",
		},
		Env: "GOSAZ_DATABASE_CONN_MAX_IDLE_TIME",
	},

	// Security
	{
		Key:    "security.secret_key",
		Secret: true,
		Comment: []string{
			"Primary signing key (>= 32 bytes, non-placeholder required in production).",
			"Generated into uncommitted .env by saz new for local development.",
		},
		Env: "GOSAZ_SECURITY_SECRET_KEY",
	},
	{
		Key:     "security.secret_key_id",
		Default: `""`,
		Comment: []string{
			"Optional public key identifier (JWT 'kid' header) emitted during key rotation.",
		},
		Env: "GOSAZ_SECURITY_SECRET_KEY_ID",
	},
	{
		Key:    "security.session_secret",
		Secret: true,
		Comment: []string{
			"Session signing key (>= 32 bytes, distinct from secret_key in production).",
			"Generated into uncommitted .env by saz new for local development.",
		},
		Env: "GOSAZ_SECURITY_SESSION_SECRET",
	},
	{
		Key:       "security.previous_secret_keys",
		Secret:    true,
		Commented: true,
		Comment: []string{
			"Verify-only previous JWT signing keys accepted during rotation until verify_until (RFC 3339).",
			"Never commit real key material; inject via secret manager or environment.",
			"# previous_secret_keys:",
			"#   - id: key-2026-01",
			"#     key: <previous-secret-from-secrets-manager>",
			"#     verify_until: 2026-02-01T00:00:00Z",
		},
		Env: "GOSAZ_SECURITY_PREVIOUS_SECRET_KEYS",
	},
	{
		Key:     "security.token_max_lifetime",
		Default: "24h",
		Comment: []string{
			"Upper bound on issued JWT lifetimes and key-rotation overlap (Go duration, e.g. 24h).",
		},
		Env: "GOSAZ_SECURITY_TOKEN_MAX_LIFETIME",
	},
	{
		Key:     "security.csrf_exempt_paths",
		Default: "[]",
		Comment: []string{
			"URL path prefixes exempted from CSRF checks (e.g. webhook receivers).",
		},
		Env: "GOSAZ_SECURITY_CSRF_EXEMPT_PATHS",
	},
	{
		Key:     "security.csrf_trusted_origins",
		Default: "[]",
		Comment: []string{
			"Exact browser origins allowed to send cross-origin state-changing requests (YAML list or comma-separated env var).",
		},
		Env: "GOSAZ_SECURITY_CSRF_TRUSTED_ORIGINS",
	},

	// Admin
	{
		Key:     "admin.enabled",
		Default: "true",
		Comment: []string{
			"Enable mounting the built-in admin panel.",
		},
		Env: "GOSAZ_ADMIN_ENABLED",
	},
	{
		Key:     "admin.path",
		Default: "/admin",
		Comment: []string{
			"URL prefix where the admin panel is mounted (normalized with leading '/' and no trailing '/').",
		},
		Env: "GOSAZ_ADMIN_PATH",
	},
	{
		Key:     "admin.title",
		Default: "gosaz Admin",
		Comment: []string{
			"Browser page title for the admin UI.",
		},
		Env: "GOSAZ_ADMIN_TITLE",
	},
	{
		Key:     "admin.header_title",
		Default: "gosaz",
		Comment: []string{
			"Header banner title shown in the admin UI.",
		},
		Env: "GOSAZ_ADMIN_HEADER_TITLE",
	},
	{
		Key:     "admin.site_name",
		Default: "gosaz",
		Comment: []string{
			"Site display name used across the admin UI.",
		},
		Env: "GOSAZ_ADMIN_SITE_NAME",
	},
	{
		Key:     "admin.ui_dev_url",
		Default: `""`,
		Comment: []string{
			"Development-only reverse proxy target for a local admin UI Vite dev server (e.g. http://127.0.0.1:5173).",
			"Requires app.debug=true; fails startup in production.",
		},
		Env: "GOSAZ_ADMIN_UI_DEV_URL",
	},

	// Auth
	{
		Key:     "auth.user_model",
		Default: `""`,
		Comment: []string{
			"Custom user model identifier (e.g. auth.User) when extending identity.User via identity.UseUserModel[T]().",
			"Empty uses the built-in identity.User model.",
		},
		Env: "GOSAZ_AUTH_USER_MODEL",
	},

	// Identity
	{
		Key:     "identity.enabled",
		Default: "false",
		Comment: []string{
			"Include built-in identity migrations when running saz migrate up / saz migrate to.",
		},
		Env: "GOSAZ_IDENTITY_ENABLED",
	},

	// Apps
	{
		Key:     "apps.dir",
		Default: "./app",
		Comment: []string{
			"Root directory containing Gosaz apps scanned by CLI commands such as saz makemigrations.",
		},
		Env: "GOSAZ_APPS_DIR",
	},

	// Migrate
	{
		Key:     "migrate.app_cmd",
		Default: "./cmd/server",
		Comment: []string{
			"Go package path invoked when delegating app-owned migrations from the saz CLI.",
		},
		Env: "GOSAZ_MIGRATE_APP_CMD",
	},

	// Logging
	{
		Key:     "logging.level",
		Default: "info",
		Comment: []string{
			"Minimum log level written. One of: trace | debug | info | warn | error | fatal.",
			"Production: info. Development: local .env sets GOSAZ_LOGGING_LEVEL=debug.",
		},
		Env: "GOSAZ_LOGGING_LEVEL",
	},
	{
		Key:     "logging.format",
		Default: "json",
		Comment: []string{
			"Log output encoding. One of: json | console | text.",
			"Defaults to console when app.debug is true and json in production unless explicitly set.",
		},
		Env: "GOSAZ_LOGGING_FORMAT",
	},
	{
		Key:       "logging.outputs",
		Commented: true,
		Comment: []string{
			"Optional list of log outputs; omitted means console output. Supported types: console | file.",
			"File outputs automatically rotate at 100 MB, 30 days, 10 backups, gzip-compressed.",
			"# outputs:",
			"#   - type: console",
			"#     enabled: true",
			"#   - type: file",
			"#     enabled: true",
			"#     level: warn",
			"#     format: json",
			"#     path: logs/app.log",
		},
		Env: "GOSAZ_LOGGING_OUTPUTS",
	},
	{
		Key:     "logging.access.quiet",
		Default: "false",
		Comment: []string{
			"When true, log 2xx and 3xx HTTP access entries at debug instead of info.",
			"4xx stays warn and 5xx stays error.",
		},
		Env: "GOSAZ_LOGGING_ACCESS_QUIET",
	},
	{
		Key:     "logging.access.skip_paths",
		Default: `["/static/", "/admin/assets/"]`,
		Comment: []string{
			"URL path prefixes omitted from non-error (< 400) HTTP access logs.",
			"4xx and 5xx responses are always logged. Set to [] to log all paths.",
		},
		Env: "GOSAZ_LOGGING_ACCESS_SKIP_PATHS",
	},
	{
		Key:     "logging.access.fields",
		Default: "[]",
		Comment: []string{
			"Opt-in extra fields for compact console access logs: bytes, ip, user_agent.",
			"Production json and text access logs always include all fields.",
		},
		Env: "GOSAZ_LOGGING_ACCESS_FIELDS",
	},

	// Errors
	{
		Key:     "errors.problem_details.type_base_url",
		Default: `"https://api.example.com/problems"`,
		Comment: []string{
			"Base URI used to build RFC 7807 Problem Details 'type' fields.",
		},
		Env: "GOSAZ_ERRORS_PROBLEM_DETAILS_TYPE_BASE_URL",
	},
	{
		Key:     "errors.problem_details.include_stack_trace",
		Default: "false",
		Comment: []string{
			"Include stack traces in Problem Details responses. Keep false in production.",
		},
		Env: "GOSAZ_ERRORS_PROBLEM_DETAILS_INCLUDE_STACK_TRACE",
	},
	{
		Key:     "errors.problem_details.include_internal_details",
		Default: "false",
		Comment: []string{
			"Include internal error details in Problem Details responses. Keep false in production.",
		},
		Env: "GOSAZ_ERRORS_PROBLEM_DETAILS_INCLUDE_INTERNAL_DETAILS",
	},
	{
		Key:     "errors.request_id.header_name",
		Default: "X-Request-ID",
		Comment: []string{
			"HTTP header name used to read and propagate request IDs.",
		},
		Env: "GOSAZ_ERRORS_REQUEST_ID_HEADER_NAME",
	},
	{
		Key:     "errors.request_id.generate_if_missing",
		Default: "true",
		Comment: []string{
			"Generate a new request ID when the incoming request omits the header.",
		},
		Env: "GOSAZ_ERRORS_REQUEST_ID_GENERATE_IF_MISSING",
	},
	{
		Key:     "errors.request_id.include_in_response",
		Default: "true",
		Comment: []string{
			"Echo the request ID header on outgoing HTTP responses.",
		},
		Env: "GOSAZ_ERRORS_REQUEST_ID_INCLUDE_IN_RESPONSE",
	},
	{
		Key:     "errors.sanitization.hide_database_errors",
		Default: "true",
		Comment: []string{
			"Strip raw database error messages from API responses.",
		},
		Env: "GOSAZ_ERRORS_SANITIZATION_HIDE_DATABASE_ERRORS",
	},
	{
		Key:     "errors.sanitization.hide_stack_traces",
		Default: "true",
		Comment: []string{
			"Strip stack traces from sanitized error responses.",
		},
		Env: "GOSAZ_ERRORS_SANITIZATION_HIDE_STACK_TRACES",
	},
	{
		Key:     "errors.sanitization.redact_pii",
		Default: "true",
		Comment: []string{
			"Redact common PII patterns from sanitized error messages.",
		},
		Env: "GOSAZ_ERRORS_SANITIZATION_REDACT_PII",
	},
	{
		Key:     "errors.idempotency.enabled",
		Default: "true",
		Comment: []string{
			"Enable idempotency-key middleware for state-changing API requests.",
		},
		Env: "GOSAZ_ERRORS_IDEMPOTENCY_ENABLED",
	},
	{
		Key:     "errors.idempotency.header_name",
		Default: "Idempotency-Key",
		Comment: []string{
			"HTTP header carrying the client-supplied idempotency key.",
		},
		Env: "GOSAZ_ERRORS_IDEMPOTENCY_HEADER_NAME",
	},
	{
		Key:     "errors.idempotency.cache_ttl",
		Default: "3600",
		Comment: []string{
			"How long idempotency records are kept, in seconds (default: 3600 = 1 hour).",
		},
		Env: "GOSAZ_ERRORS_IDEMPOTENCY_CACHE_TTL",
	},
	{
		Key:     "errors.idempotency.store_type",
		Default: "memory",
		Comment: []string{
			"Backend store for idempotency keys. One of: memory | database.",
			"Production (multi-instance): use database.",
		},
		Env: "GOSAZ_ERRORS_IDEMPOTENCY_STORE_TYPE",
	},
	{
		Key:     "errors.idempotency.max_nesting_depth",
		Default: "10",
		Comment: []string{
			"Maximum JSON nesting depth accepted by idempotency request hashing.",
		},
		Env: "GOSAZ_ERRORS_IDEMPOTENCY_MAX_NESTING_DEPTH",
	},
	{
		Key:     "errors.http.include_retry_after",
		Default: "true",
		Comment: []string{
			"Include Retry-After headers on 429/503 error responses when applicable.",
		},
		Env: "GOSAZ_ERRORS_HTTP_INCLUDE_RETRY_AFTER",
	},
	{
		Key:     "errors.http.include_link_header",
		Default: "true",
		Comment: []string{
			"Include RFC 8288 Link headers on error responses when documentation links exist.",
		},
		Env: "GOSAZ_ERRORS_HTTP_INCLUDE_LINK_HEADER",
	},
	{
		Key:     "errors.http.problem_json_content_type",
		Default: "true",
		Comment: []string{
			"Use application/problem+json as the Content-Type for error responses.",
		},
		Env: "GOSAZ_ERRORS_HTTP_PROBLEM_JSON_CONTENT_TYPE",
	},
}

type refNode struct {
	name     string
	doc      *SettingDoc
	children []*refNode
	byName   map[string]*refNode
}

func (n *refNode) child(name string) *refNode {
	if n.byName == nil {
		n.byName = make(map[string]*refNode)
	}
	if existing, ok := n.byName[name]; ok {
		return existing
	}
	c := &refNode{name: name}
	n.children = append(n.children, c)
	n.byName[name] = c
	return c
}

// RenderReferenceYAML renders SettingsReference as a complete, commented YAML
// configuration file. Keys in overrides replace the Default YAML literal for
// non-secret, non-commented entries. Secret entries are never written as values.
func RenderReferenceYAML(overrides map[string]string) string {
	root := &refNode{}
	for i := range SettingsReference {
		doc := &SettingsReference[i]
		parts := strings.Split(doc.Key, ".")
		cur := root
		for _, part := range parts {
			cur = cur.child(part)
		}
		cur.doc = doc
	}

	var b strings.Builder
	b.WriteString("# Gosaz configuration reference (generated from config/settings_reference.go).\n")
	b.WriteString("# Every key can be overridden via its GOSAZ_* environment variable.\n")
	b.WriteString("# Local development overrides and generated secrets live in the uncommitted .env file.\n")

	for _, section := range root.children {
		b.WriteString("\n")
		if header, ok := sectionHeaders[section.name]; ok {
			fmt.Fprintf(&b, "# %s\n", header)
		} else {
			fmt.Fprintf(&b, "# %s settings\n", section.name)
		}
		renderNode(&b, section, 0, overrides)
	}
	return b.String()
}

func renderNode(b *strings.Builder, node *refNode, depth int, overrides map[string]string) {
	indent := strings.Repeat("  ", depth)
	if node.doc != nil && len(node.children) == 0 {
		doc := node.doc
		for _, line := range doc.Comment {
			if strings.HasPrefix(line, "#") {
				fmt.Fprintf(b, "%s%s\n", indent, line)
			} else {
				fmt.Fprintf(b, "%s# %s\n", indent, line)
			}
		}
		if doc.Env != "" {
			fmt.Fprintf(b, "%s# Env: %s\n", indent, doc.Env)
		}
		switch {
		case doc.Secret && doc.Commented:
			// Multi-line commented secret example already emitted in Comment.
		case doc.Secret:
			fmt.Fprintf(b, "%s# %s: set %s in .env\n", indent, node.name, doc.Env)
		case doc.Commented:
			if doc.Default != "" {
				fmt.Fprintf(b, "%s# %s: %s\n", indent, node.name, doc.Default)
			}
		default:
			val := doc.Default
			if override, ok := overrides[doc.Key]; ok {
				val = override
			}
			fmt.Fprintf(b, "%s%s: %s\n", indent, node.name, val)
		}
		return
	}

	if hasActiveLeaf(node) {
		fmt.Fprintf(b, "%s%s:\n", indent, node.name)
		for _, child := range node.children {
			renderNode(b, child, depth+1, overrides)
		}
	} else {
		fmt.Fprintf(b, "%s%s: {}\n", indent, node.name)
		for _, child := range node.children {
			renderNode(b, child, depth+1, overrides)
		}
	}
}

func hasActiveLeaf(node *refNode) bool {
	if node.doc != nil && len(node.children) == 0 {
		return !node.doc.Secret && !node.doc.Commented
	}
	for _, child := range node.children {
		if hasActiveLeaf(child) {
			return true
		}
	}
	return false
}
