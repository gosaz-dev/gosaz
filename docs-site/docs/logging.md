---
title: Structured Go logging and HTTP access logs
sidebar_label: Logging
description: Configure structured Go logging, dev console formatting, secret redaction, log levels, and HTTP access logs with Gosaz package log.
keywords: [go structured logging, go http access log, go log redaction, gosaz logging]
---

# Logging

Package `log` wraps `go.uber.org/zap` with configuration loading, automatic secret redaction, size-based file rotation, and HTTP request logging middleware. For YAML keys and `GOSAZ_*` environment variables, see [Configuration](./configuration.md#logging).

## Setup

Build the application logger from `config.LoadSettings(cfg)` using `log.NewLoggerFromSettings`:

```go
cfg := config.NewConfig()
settings := config.LoadSettings(cfg)

logger, err := log.NewLoggerFromSettings(settings.Logging)
if err != nil {
	stdlog.Fatal(err)
}
defer logger.Close()
```

`log.NewLoggerFromSettings` calls `log.ConfigFromSettings(settings.Logging)` and validates the level, format, and outputs; an invalid value returns an error rather than falling back silently. Call `defer logger.Close()` so buffered entries flush and file outputs close cleanly (it ignores `syscall.EINVAL` from non-seekable streams such as stderr).

When you want to configure a logger in Go code instead of YAML, use one of these constructors:

- `log.NewBuilder()`: fluent builder supporting `Development()`, `Production()`, `Level(l)`, `Format(f)`, `AddConsoleOutput(l)`, `AddFileOutput(path, l, maxSize, maxAge, maxBackups, compress)`, `Colored(bool)`, `Caller(bool)`, `Stacktrace(bool)`, `OneLine(bool)`, `Sampling(initial, thereafter)`, `Hooks(hooks...)`, `Build()`, and `MustBuild()`.
- `log.NewLogger(development)`: builds a logger from `log.DefaultLoggingConfig(development)`.
- `log.QuickLogger()`: development console logger at `debug` level.
- `log.ProductionLogger(logPath)`: production logger with console output at `info`, optional rotating file output when `logPath != ""`, and `100`/`100` per-second sampling.
- `log.NewNopLogger()`: no-op logger for tests.
- `log.NewLoggerWithCore(core)`: wraps an arbitrary `zapcore.Core` with `log.NewRedactionCore` and caller reporting.

YAML configuration does not expose sampling keys; use `log.NewBuilder().Sampling(initial, thereafter)` when you need custom sampling thresholds.

```go
logger, err := log.NewBuilder().
	Production().
	Level(log.LevelInfo).
	AddConsoleOutput(log.LevelInfo).
	AddFileOutput("logs/app.log", log.LevelWarn, 100, 30, 10, false).
	Sampling(100, 100).
	Build()
```

## Levels, formats, and outputs

Supported levels (`log.Level`): `trace`, `debug`, `info`, `warn`, `error`, and `fatal`. `Logger.Trace(msg, fields...)` logs at `zapcore.DebugLevel - 1`. `Fatal` is a method on `*log.Logger`; package `log` has no package-level `Fatal` function.

Supported formats (`log.Format`): `json`, `text`, and `console`. When `logging.format` is not explicitly configured, `config.LoadSettings` defaults to `console` when `app.debug` is `true` and `json` when `app.debug` is `false`; setting `logging.format` (or `GOSAZ_LOGGING_FORMAT`) overrides this default. Setting the top-level `Format` to `console` selects the colored, one-line development encoder and disables production sampling. Setting `json` or `text` selects production mode, where sampling (`Initial: 100`, `Thereafter: 100` per second) applies across all outputs.

Supported outputs (`log.OutputType`):

- `console`: writes to `os.Stderr`. Used as the sole output when `logging.outputs` is empty.
- `file`: writes to a path with in-process size-based rotation (`MaxSize` in MB and `MaxBackups`). `MaxAge` and `Compress` exist on `RotationConfig`, but the file exporter does not currently enforce age retention or compress rotated backups.
- `remote`: not implemented. Configuring a `remote` output causes logger construction to fail with a `NotImplemented` error.

## Structured fields and automatic redaction

`*log.Logger` embeds `*zap.Logger`, so you can pass any `zap` field (`zap.String`, `zap.Int`, `zap.Duration`, `zap.Error`) or use package helpers `log.String`, `log.Int`, and `log.Error`. Create a child logger with bound fields using `logger.With(fields...)`:

```go
orderLog := logger.With(log.String("component", "checkout"))
orderLog.Info("order placed", log.Int("order_id", 42), zap.Float64("total", 99.50))
```

Every logger constructed with `NewLoggerFromConfig`, `NewLoggerFromSettings`, `NewBuilder`, or `NewLoggerWithCore` wraps its core in `log.NewRedactionCore`:

- Fields named `password`, `passwd`, `secret`, `token`, `access_token`, `refresh_token`, `api_key`, `apikey`, or `authorization` (case-insensitive, including dotted suffixes such as `db.password`) are replaced with `"[REDACTED]"`.
- String values, error messages, byte slices, and `fmt.Stringer` values have URL/DSN credentials (`postgres://user:pass@host/db`), sensitive query parameters (`?token=...`), and `password=...` patterns redacted before writing.

## HTTP request logging

`server.NewServer` mounts `log.Middleware(logger)` automatically when `logger != nil`. On standalone routers, mount it after request ID middleware:

```go
router.Use(server.RequestIDMiddleware())
router.Use(log.Middleware(logger))
```

Each request logs one `"HTTP request"` entry without attaching the logging middleware's own caller or stack trace, and binds a request-scoped logger (already carrying `request_id`) to `r.Context()` for `log.FromContext(ctx)`:

- In development (`console` format), access logs render in a compact, color-coded layout (`time level method path?query status duration req=...`) with indented `error:`, `at <origin>`, and `stack:` blocks on 5xx failures. Opt in to extra fields (`bytes`, `ip`, `user_agent`) via `logging.access.fields`.
- In production (`json` / `text` format), the entry includes `method`, `path`, `query`, `status`, `bytes`, `duration`, `ip` (`r.RemoteAddr`, rewritten by `server.RealIP` when behind a trusted proxy), `user_agent`, and `request_id` (when present).
- Non-error (`< 400`) requests under `logging.access.skip_paths` (default `["/static/", "/admin/assets/"]`) are omitted from access logs; 4xx and 5xx responses are always logged. Set `logging.access.quiet: true` to log 2xx/3xx responses at `debug` instead of `info`.
- When a 5xx handler records an error (`api/errors.RecordRequestError`, used automatically by `api/errors.WriteError`, `server.SendErrorWithRequest`, and the admin REST handlers), the single access log entry includes `error`, `origin` (captured at the error site), and in `console` mode `error_stack`.
- Panics recovered by `server.Recoverer` or `server.RecovererWithLogger` are logged through zap (with the panic value, indented stack trace in console mode, and `request_id`) and answered with a JSON `500` error body containing `request_id`.

Status codes select the log level: `Error` for `>= 500`, `Warn` for `400`–`499`, and `Info` (or `Debug` when `logging.access.quiet` is `true`) for `< 400`.

The middleware strips `\r` and `\n` from logged string fields to prevent log injection and replaces sensitive query parameters (`api_key`, `apikey`, `key`, `token`, `access_token`, `refresh_token`, `password`, `passwd`, `secret`, `signature`, `session`, `session_key`, `authorization`) with `REDACTED` (or `[unparseable]` if the query string cannot be parsed). Its response writer forwards `http.Flusher`, `http.Hijacker`, `http.Pusher`, and `Unwrap()`.

## See also

- [Configuration](./configuration.md#logging): `logging.level`, `logging.format`, and `logging.outputs` reference
- [Middleware](./server/middleware.md): where `log.Middleware` sits in `server.NewServer`
- [Server overview](./server/overview.md): startup warnings and logger sync on shutdown
