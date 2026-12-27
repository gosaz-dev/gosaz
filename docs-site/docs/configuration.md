---
title: Go app configuration with YAML and env vars
sidebar_label: Configuration
description: Load Go application config from YAML files, .env files, and GOSAZ_* environment variables, with every setting in package config.
keywords: [go yaml configuration, go env config, gosaz configuration]
---

# Configuration

Package `config` loads YAML files, `.env` files, and `GOSAZ_*` environment variables through `config.NewConfig()` and decodes typed sections with `config.LoadSettings(cfg)`.

## Loading and precedence

`config.NewConfig()` searches three directories in order: `.`, `./config`, and `../config`.

1. It reads `.env` from each search directory where the file exists, setting environment variables only if they are not already set in the process environment. Lines may start with `export `, quote values with `'` or `"`, or use `#` comments; lines without `=` are ignored.
2. It configures Viper with `GOSAZ_` environment variable lookup: every `.` becomes `_` and the key is uppercased (for example, `server.read_timeout` maps to `GOSAZ_SERVER_READ_TIMEOUT`). Application code can also read variables directly with `config.LookupEnv(suffix)` and `config.Getenv(suffix)`.
3. It sets built-in defaults and reads `config.yaml` from the first search directory containing one (a missing file is ignored).
4. If `security.secret_key` or `security.session_secret` is unset or matches `config.IsPlaceholderSecret` (empty, `"secret"`, `"default"`, or starting with `"change-me"`, case-insensitive), `NewConfig()` generates a random 32-byte hex value for the current process.

Effective precedence, from highest to lowest:

1. Process environment variables (`GOSAZ_*`)
2. `.env` files in `.`, `./config`, `../config` (loaded into unset environment variables, so `.env` overrides `config.yaml`)
3. `config.yaml` in `.`, `./config`, or `../config`
4. Defaults registered in `config.NewConfig()`, followed by fallbacks in `config.LoadSettings(cfg)`

Projects created by `saz new` write `level: info` and `format: json` into `config/config.yaml`, and set `GOSAZ_LOGGING_LEVEL=debug` and `GOSAZ_LOGGING_FORMAT=console` in `.env` for local development. `saz new --template advanced` writes every configuration key with inline comments and environment variable names from `config/settings_reference.go`.

`config.LoadSettings(cfg)` does not return an error. If `logging.outputs` is malformed or the deprecated `server.stores` key is set, `cfg.SettingsWarnings()` records a warning, and `Server.Start()` logs both `cfg.SecretWarnings()` and `cfg.SettingsWarnings()` at startup.

## App

`settings.App` (`config.AppSettings`):

| YAML key | Environment variable | Type | Default | Read by |
|---|---|---|---|---|
| `app.name` | `GOSAZ_APP_NAME` | `string` | `"gosaz"` | `Server.Start` log, `ServerInfoHandler` (`/info`) |
| `app.env` | `GOSAZ_APP_ENV` | `string` | `"development"` | `server.NewServer` (prod checks, `Secure` cookies), `/info` |
| `app.version` | `GOSAZ_APP_VERSION` | `string` | `"0.1.0"` | `Server.Start` log, `/info` |
| `app.debug` | `GOSAZ_APP_DEBUG` | `bool` | `false` | `server.NewServer` (`/debug` with profiling), `/info` |

When `app.env` is `"production"`, `server.NewServer` enforces production checks, sets `Secure` session cookies, and rejects `app.debug=true`. `app.debug` enables `/debug` when `server.enable_profiling` is also `true`.

## Server

`settings.Server` (`config.ServerSettings`):

| YAML key | Environment variable | Type | Default | Read by |
|---|---|---|---|---|
| `server.host` | `GOSAZ_SERVER_HOST` | `string` | `"localhost"` | `server.NewServer` (`http.Server.Addr`) |
| `server.port` | `GOSAZ_SERVER_PORT` | `string` | `"8000"` | `server.NewServer` (`http.Server.Addr`) |
| `server.read_timeout` | `GOSAZ_SERVER_READ_TIMEOUT` | `int` (seconds) | `30` | `server.NewServer` (`http.Server.ReadTimeout`) |
| `server.write_timeout` | `GOSAZ_SERVER_WRITE_TIMEOUT` | `int` (seconds) | `30` | `server.NewServer` (`http.Server.WriteTimeout`) |
| `server.graceful_timeout` | `GOSAZ_SERVER_GRACEFUL_TIMEOUT` | `int` (seconds) | `30` | `Server.Shutdown` drain deadline |
| `server.max_request_size` | `GOSAZ_SERVER_MAX_REQUEST_SIZE` | `int64` (bytes) | `10485760` (10 MiB) | `server.NewServer` (`RequestSizeLimit` when `> 0`) |
| `server.static_files_path` | `GOSAZ_SERVER_STATIC_FILES_PATH` | `string` | `""` | `server.NewServer` (mounts `StaticFiles` at the `server.static_files_url` prefix when non-empty) |
| `server.static_files_url` | `GOSAZ_SERVER_STATIC_FILES_URL` | `string` | `"/static"` | `server.NewServer` (mount prefix for `server.static_files_path`; empty means `"/static"`, must be a literal path prefix starting with `/` and cannot be `/`) |
| `server.uploads_path` | `GOSAZ_SERVER_UPLOADS_PATH` | `string` | `""` | Populated on `ServerSettings`; not read by `server.NewServer` |
| `server.uploads_url` | `GOSAZ_SERVER_UPLOADS_URL` | `string` | `"/media"` | Populated on `ServerSettings`; not read by `server.NewServer` |
| `server.health_check_path` | `GOSAZ_SERVER_HEALTH_CHECK_PATH` | `string` | `"/health"` | `server.NewServer` (base path for health routes; `""` disables) |
| `server.metrics_enabled` | `GOSAZ_SERVER_METRICS_ENABLED` | `bool` | `false` | `server.NewServer` (mounts `MetricsHandler`) |
| `server.metrics_path` | `GOSAZ_SERVER_METRICS_PATH` | `string` | `"/metrics"` | `server.NewServer` (route path for `MetricsHandler`) |
| `server.enable_profiling` | `GOSAZ_SERVER_ENABLE_PROFILING` | `bool` | `false` | `server.NewServer` (mounts `/debug` pprof when `app.debug` is also `true`) |
| `server.info_endpoint` | `GOSAZ_SERVER_INFO_ENDPOINT` | `bool` | `false` | `server.NewServer` (mounts `/info`) |
| `server.trusted_proxies` | `GOSAZ_SERVER_TRUSTED_PROXIES` | `[]string` (YAML list or comma-separated) | `nil` | `server.NewServer` -> `netutil.SetTrustedProxies` |

`server.health_check_path` sets the base path for `/health`, `/health/ready`, and `/health/live`. The deprecated `server.stores` key is ignored; sessions, API throttling counters, admin tokens, login lockouts, saved views, and admin history always use the database passed to `server.WithDatabase`.

## Database

`settings.Database` (`config.DatabaseSettings`). `db.NewDBFromConfig(cfg)` reads `database.*` directly from `*config.Config` and `cfg.GetPoolConfig()` rather than from `settings.Database`.

| YAML key | Environment variable | Type | Default | Read by |
|---|---|---|---|---|
| `database.driver` | `GOSAZ_DATABASE_DRIVER` | `string` | `"postgres"` | `db.NewDBFromConfig` (`postgres`/`postgresql`, `sqlite`/`sqlite3`) |
| `database.host` | `GOSAZ_DATABASE_HOST` | `string` | `"localhost"` | `db.NewDBFromConfig` (PostgreSQL host) |
| `database.port` | `GOSAZ_DATABASE_PORT` | `int` | `5432` | `db.NewDBFromConfig` (PostgreSQL port) |
| `database.user` | `GOSAZ_DATABASE_USER` | `string` | `"postgres"` | `db.NewDBFromConfig` (PostgreSQL user) |
| `database.password` | `GOSAZ_DATABASE_PASSWORD` | `string` | `""` | `db.NewDBFromConfig` (PostgreSQL password) |
| `database.name` | `GOSAZ_DATABASE_NAME` | `string` | `"gosaz"` | `db.NewDBFromConfig` (database name for Postgres; file path for SQLite) |
| `database.sslmode` | `GOSAZ_DATABASE_SSLMODE` | `string` | `"disable"` | `db.NewDBFromConfig` (PostgreSQL `sslmode`) |
| `database.max_open_conns` | `GOSAZ_DATABASE_MAX_OPEN_CONNS` | `int` | `25` | `cfg.GetPoolConfig` -> `db.NewDBFromConfig` |
| `database.max_idle_conns` | `GOSAZ_DATABASE_MAX_IDLE_CONNS` | `int` | `10` | `cfg.GetPoolConfig` -> `db.NewDBFromConfig` |
| `database.conn_max_lifetime` | `GOSAZ_DATABASE_CONN_MAX_LIFETIME` | `time.Duration` | `"5m"` | `cfg.GetPoolConfig` -> `db.NewDBFromConfig` |
| `database.conn_max_idle_time` | `GOSAZ_DATABASE_CONN_MAX_IDLE_TIME` | `time.Duration` | `"2m"` | `cfg.GetPoolConfig` -> `db.NewDBFromConfig` |

## Security

`settings.Security` (`config.SecuritySettings`):

| YAML key | Environment variable | Type | Default | Read by |
|---|---|---|---|---|
| `security.secret_key` | `GOSAZ_SECURITY_SECRET_KEY` | `string` | `""` (ephemeral random via `NewConfig`; rejected in production) | `server.NewServer` production validation, JWT signing |
| `security.secret_key_id` | `GOSAZ_SECURITY_SECRET_KEY_ID` | `string` | `""` | JWT `kid` header during key rotation |
| `security.session_secret` | `GOSAZ_SECURITY_SESSION_SECRET` | `string` | `""` (ephemeral random via `NewConfig`; rejected in production) | `server.NewServer` (mounts `SessionManager` when non-empty; checked in production) |
| `security.csrf_trusted_origins` | `GOSAZ_SECURITY_CSRF_TRUSTED_ORIGINS` | `[]string` (YAML list or comma-separated) | `[]` (`nil` in `LoadSettings` when empty) | `server.NewServer` (`CSRF.AddTrustedOrigin`) |
| `security.csrf_exempt_paths` | `GOSAZ_SECURITY_CSRF_EXEMPT_PATHS` | `[]string` (YAML list or Viper `GetStringSlice` env parsing) | `[]` | `server.NewServer` (CSRF path prefix exemptions) |
| `security.previous_secret_keys` | YAML list (`id`, `key`, `verify_until` RFC 3339) | `[]PreviousSecretKeySettings` | `nil` | JWT verification during key rotation |
| `security.token_max_lifetime` | `GOSAZ_SECURITY_TOKEN_MAX_LIFETIME` | `time.Duration` | `"24h"` | Bounds issued JWT lifetimes and rotation overlap |

For JWT rotation setup, see [API authentication](./api/authentication.md).

## Admin

`settings.Admin` (`config.AdminSettings`):

| YAML key | Environment variable | Type | Default | Read by |
|---|---|---|---|---|
| `admin.enabled` | `GOSAZ_ADMIN_ENABLED` | `bool` | `true` | Generated projects to decide whether to mount the admin site |
| `admin.path` | `GOSAZ_ADMIN_PATH` | `string` | `"/admin"` | Admin route mount prefix (normalized; see below) |
| `admin.title` | `GOSAZ_ADMIN_TITLE` | `string` | `"gosaz Admin"` | Admin UI page title |
| `admin.header_title` | `GOSAZ_ADMIN_HEADER_TITLE` | `string` | `"gosaz"` | Admin header title |
| `admin.site_name` | `GOSAZ_ADMIN_SITE_NAME` | `string` | `"gosaz"` | Admin site name |
| `admin.ui_dev_url` | `GOSAZ_ADMIN_UI_DEV_URL` | `string` | `""` | Local admin UI dev server URL proxied when `app.debug` is on |

`admin.path` is normalized with a leading `/` and no trailing `/` (`"/"` normalizes to `""`). Admin login also reads `GOSAZ_ADMIN_USERNAME` and `GOSAZ_ADMIN_PASSWORD` directly from the process environment in `admin/api/rest` when no custom `SetLoginAuthenticator` succeeds (neither key is part of `config.AdminSettings`).

## Auth

`settings.Auth` (`config.AuthSettings`):

| YAML key | Environment variable | Type | Default | Read by |
|---|---|---|---|---|
| `auth.user_model` | `GOSAZ_AUTH_USER_MODEL` | `string` | `""` (built-in `identity.User`) | `identity.CheckUserModel` (verified against `identity.UseUserModel`) |

## Identity

`identity.enabled` (`GOSAZ_IDENTITY_ENABLED`, `bool`, default `false`) is not decoded into `config.Settings`; `saz migrate up` and `saz migrate to` read it directly from Viper to decide whether to include built-in identity migrations.

## Logging

`settings.Logging` (`config.LoggingSettings`):

| YAML key | Environment variable | Type | Default | Read by |
|---|---|---|---|---|
| `logging.level` | `GOSAZ_LOGGING_LEVEL` | `string` | `"info"` | `log.NewLoggerFromSettings` (`trace`, `debug`, `info`, `warn`, `error`, `fatal`) |
| `logging.format` | `GOSAZ_LOGGING_FORMAT` | `string` | `"json"` | `log.NewLoggerFromSettings` (`json`, `text`, `console`) |
| `logging.outputs` | YAML list (`type`, `enabled`, `level`, `format`, `path`) | `[]LoggingOutputConfig` | `nil` (console output) | `log.NewLoggerFromSettings` (`console` or `file`; `remote` returns `NotImplemented`) |
| `logging.access.quiet` | `GOSAZ_LOGGING_ACCESS_QUIET` | `bool` | `false` | `log.Middleware` (log 2xx/3xx requests at `debug` instead of `info`) |
| `logging.access.skip_paths` | `GOSAZ_LOGGING_ACCESS_SKIP_PATHS` | `[]string` | `["/static/", "/admin/assets/"]` | `log.Middleware` (omit `< 400` responses matching prefixes; 4xx/5xx always log) |
| `logging.access.fields` | `GOSAZ_LOGGING_ACCESS_FIELDS` | `[]string` | `[]` | `log.Middleware` (opt-in `bytes`, `ip`, `user_agent` for `console` mode) |

```yaml
logging:
  level: info
  format: json
  outputs:
    - type: console
      enabled: true
    - type: file
      enabled: true
      level: warn
      format: json
      path: logs/app.log
```

See [Logging](./logging.md) for programmatic setup, file rotation limits, redaction, and request logging.

## Errors

`settings.Errors` (`config.ErrorSettings`, defaults from `config.DefaultErrorSettings()`):

| YAML key | Environment variable | Type | Default | Read by |
|---|---|---|---|---|
| `errors.problem_details.type_base_url` | `GOSAZ_ERRORS_PROBLEM_DETAILS_TYPE_BASE_URL` | `string` | `"https://api.example.com/problems"` | `server.ErrorHandlerOptionsFromSettings` |
| `errors.problem_details.include_stack_trace` | `GOSAZ_ERRORS_PROBLEM_DETAILS_INCLUDE_STACK_TRACE` | `bool` | `false` | `server.ErrorHandlerOptionsFromSettings` |
| `errors.problem_details.include_internal_details` | `GOSAZ_ERRORS_PROBLEM_DETAILS_INCLUDE_INTERNAL_DETAILS` | `bool` | `false` | `server.ErrorHandlerOptionsFromSettings` |
| `errors.request_id.header_name` | `GOSAZ_ERRORS_REQUEST_ID_HEADER_NAME` | `string` | `"X-Request-ID"` | `server.RequestIDMiddlewareFromSettings` |
| `errors.request_id.generate_if_missing` | `GOSAZ_ERRORS_REQUEST_ID_GENERATE_IF_MISSING` | `bool` | `true` | `server.RequestIDMiddlewareFromSettings` |
| `errors.request_id.include_in_response` | `GOSAZ_ERRORS_REQUEST_ID_INCLUDE_IN_RESPONSE` | `bool` | `true` | `server.RequestIDMiddlewareFromSettings` |
| `errors.sanitization.hide_database_errors` | `GOSAZ_ERRORS_SANITIZATION_HIDE_DATABASE_ERRORS` | `bool` | `true` | `server.ErrorHandlerOptionsFromSettings` -> `errors.NewSanitizer` |
| `errors.sanitization.hide_stack_traces` | `GOSAZ_ERRORS_SANITIZATION_HIDE_STACK_TRACES` | `bool` | `true` | `server.ErrorHandlerOptionsFromSettings` -> `errors.NewSanitizer` |
| `errors.sanitization.redact_pii` | `GOSAZ_ERRORS_SANITIZATION_REDACT_PII` | `bool` | `true` | `server.ErrorHandlerOptionsFromSettings` -> `errors.NewSanitizer` |
| `errors.idempotency.enabled` | `GOSAZ_ERRORS_IDEMPOTENCY_ENABLED` | `bool` | `true` | `server.IdempotencyMiddlewareFromSettings` |
| `errors.idempotency.header_name` | `GOSAZ_ERRORS_IDEMPOTENCY_HEADER_NAME` | `string` | `"Idempotency-Key"` | `server.IdempotencyMiddlewareFromSettings` |
| `errors.idempotency.cache_ttl` | `GOSAZ_ERRORS_IDEMPOTENCY_CACHE_TTL` | `int` (seconds) | `3600` | `server.IdempotencyMiddlewareFromSettings` |
| `errors.idempotency.store_type` | `GOSAZ_ERRORS_IDEMPOTENCY_STORE_TYPE` | `string` | `"memory"` | `server.IdempotencyMiddlewareFromSettings` (`"memory"` or `"database"`) |
| `errors.idempotency.max_nesting_depth` | `GOSAZ_ERRORS_IDEMPOTENCY_MAX_NESTING_DEPTH` | `int` | `10` | `server.IdempotencyMiddlewareFromSettings` |
| `errors.http.include_retry_after` | `GOSAZ_ERRORS_HTTP_INCLUDE_RETRY_AFTER` | `bool` | `true` | `server.ErrorHandlerOptionsFromSettings` |
| `errors.http.include_link_header` | `GOSAZ_ERRORS_HTTP_INCLUDE_LINK_HEADER` | `bool` | `true` | `server.ErrorHandlerOptionsFromSettings` |
| `errors.http.problem_json_content_type` | `GOSAZ_ERRORS_HTTP_PROBLEM_JSON_CONTENT_TYPE` | `bool` | `true` | `server.ErrorHandlerOptionsFromSettings` |

`errors.sanitization.hide_stack_traces` is passed to `errors.NewSanitizer`, though recognized stack traces are always stripped. `ErrorSettings.Observability` and `SanitizationSettings.PIIPatterns` exist as Go struct fields in `config/logging_settings.go`, but `LoadSettings` does not read them from YAML or environment variables, and `Observability` is not wired into `ErrorHandler`.

## Production checks

When `app.env` is `production`, `server.NewServer`, `Server.Start`, and `Server.StartWithGracefulShutdown` fail closed unless `security.secret_key` and `security.session_secret` are explicitly configured, non-placeholder, distinct, and at least 32 bytes long, and `app.debug` is `false`. See [Security](./security.md#secrets-and-production-checks) for details and secret generation commands.

## See also

- [Security](./security.md): CSRF, sessions, headers, CORS, and production secret checks
- [Logging](./logging.md): logger constructors, rotation behavior, and request logging
- [Server overview](./server/overview.md): how `server.NewServer` consumes `Settings`
- [Deployment](./deployment.md): production checklist and environment setup
