---
title: Go HTTP server and Chi router setup
sidebar_label: Server overview
description: Create a Chi-based Go HTTP server with server.NewServer, register routes, serve static files, bind a database, and handle graceful shutdown.
keywords: [go http server, go chi router, graceful shutdown go, gosaz server]
---

# Server overview

`server.NewServer` wraps Go's `*http.Server` and a `chi/v5` router with Gosaz's default middleware stack, database-backed sessions and throttling stores, health endpoints, and graceful shutdown.

## Creating a server

Construct the server with a loaded `*config.Config`, `*config.Settings`, an optional `*log.Logger`, and `server.WithDatabase(database)`:

```go
package main

import (
	stdlog "log"
	"net/http"

	"github.com/gosaz-dev/gosaz/config"
	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/log"
	"github.com/gosaz-dev/gosaz/server"
)

func main() {
	cfg := config.NewConfig()
	settings := config.LoadSettings(cfg)

	logger, err := log.NewLoggerFromSettings(settings.Logging)
	if err != nil {
		stdlog.Fatal(err)
	}
	defer logger.Close()

	database, err := db.NewDBFromConfig(cfg)
	if err != nil {
		stdlog.Fatal(err)
	}
	defer database.Close()

	srv, err := server.NewServer(cfg, settings, logger, server.WithDatabase(database))
	if err != nil {
		stdlog.Fatal(err)
	}

	srv.RegisterRoutes(func(r *server.Router) {
		r.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("pong"))
		})
	})

	if err := srv.StartWithGracefulShutdown(); err != nil {
		stdlog.Fatal(err)
	}
}
```

During construction, `server.NewServer` performs these checks and setup steps:

- Rejects a `nil` `cfg` or `settings`.
- When `app.env` is `production`, fails closed if `security.secret_key` or `security.session_secret` is missing, a placeholder, auto-generated, shorter than 32 bytes, or identical to the other, or if `app.debug` is `true`. See [Security](../security.md#secrets-and-production-checks).
- Needs a database: pass `server.WithDatabase(database)` (currently the only `server.Option`; it also sets the ORM default database), or set one earlier with `orm.SetDefaultDB(database)`. Without either, `NewServer` returns an error. It calls `stores.CheckMigrated` with a 10-second timeout and returns an error if the framework store tables are missing; run `saz migrate up` before starting the server.
- Sets the process-wide trusted proxy list with `netutil.SetTrustedProxies(settings.Server.TrustedProxies)` and points `api/throttling`'s default store factory at the database store.
- Binds `Addr` to `settings.Server.Host + ":" + settings.Server.Port`, with `ReadTimeout` and `WriteTimeout` from `settings.Server.ReadTimeout` and `settings.Server.WriteTimeout` (in seconds).

Because `Server` embeds `*http.Server`, you can adjust standard fields such as `IdleTimeout` or `MaxHeaderBytes` on the returned `*server.Server` before starting it.

## Registering routes and sessions

`srv.RegisterRoutes(fn)` gives you the server's `*server.Router`, which wraps `chi.Router` with methods for `Get`, `Post`, `Put`, `Patch`, `Delete`, `Head`, `Options`, `Connect`, `Trace`, `Route`, `Group`, `Mount`, `With`, `Use`, `NotFound`, and `MethodNotAllowed`. Read path parameters with `server.URLParam(r, "id")`.

`chi` requires router-level `Use` calls before any route is registered on that router. Because `server.NewServer` registers operational routes (`/health`, `/metrics`, `/info`, `/static`) during construction, mount additional middleware inside a `r.Group` or `r.Route` block, or attach it inline with `r.With`:

```go
srv.RegisterRoutes(func(r *server.Router) {
	r.Group(func(r *server.Router) {
		r.Use(server.SecureHeaders(nil))
		r.Get("/orders/{id}", handleGetOrder)
	})
})
```

If you need a bare router outside `server.NewServer` (for example in unit tests), `server.NewRouter()` returns a `*server.Router` with no middleware attached.

When `security.session_secret` is non-empty, `srv.SessionManager()` returns the `*server.SessionManager` backing the `gosaz_session` cookie (otherwise it returns `nil`). Handlers read and update session state with `Get`, `Put`, `Remove`, `Exists`, `Destroy`, and `RenewToken`. See [Security](../security.md#sessions-and-trusted-proxies) for cookie attributes and caching behavior.

## Serving static files

When `server.static_files_path` is non-empty, `server.NewServer` mounts `server.StaticFiles(prefix, settings.Server.StaticFilesPath)` at `prefix`, where `prefix` is `server.static_files_url` normalized: an empty value means `/static`, surrounding spaces are trimmed, and a trailing `/` is removed. A value that does not start with `/`, or is `/`, is an error. `config.ServerSettings` also defines `UploadsPath` and `UploadsURL`, but `NewServer` does not read them.

To serve files at another URL prefix or from an `embed.FS`, mount `server.StaticFiles` or `server.StaticFS` directly on the router:

```go
srv.RegisterRoutes(func(r *server.Router) {
	r.Mount("/assets", server.StaticFiles(
		"/assets",
		"./public",
		server.WithMaxAge(86400),
		server.WithFallback("index.html"),
	))
})
```

Available `StaticOption` functions:

- `WithIndexFiles(files...)`: filenames tried when a directory is requested (default `index.html`).
- `WithFallback(file)`: fallback file served when the requested path does not exist, for single-page apps.
- `WithIndexTransform(fn)`: rewrites bytes of index and fallback HTML responses before sending them.
- `WithMaxAge(seconds)`: `Cache-Control: public, max-age=<seconds>` header (default `3600`).
- `WithDisableCache(bool)`: sends `no-store, no-cache, must-revalidate, private` instead of ETag/Last-Modified caching.
- `WithPrefix(prefix)`: URL prefix stripped before opening files (overrides the `pattern` argument).
- `WithShowIndexes(bool)`: renders an HTML directory listing header instead of returning 404 when no index file exists (off by default).

## Graceful shutdown

`srv.Start()` re-checks production secrets, logs any ephemeral secret warnings (`cfg.SecretWarnings()`) and ignored setting warnings (`cfg.SettingsWarnings()`), logs the startup fields, and blocks on `ListenAndServe()`.

Prefer `srv.StartWithGracefulShutdown()` in binaries. It starts the server and waits for `SIGINT` or `SIGTERM`. On the first signal it restores default signal handling (so a second signal terminates the process immediately) and calls `srv.Shutdown(context.Background())`:

1. Stops accepting new connections and waits up to `server.graceful_timeout` seconds (default `30`) for in-flight requests to finish.
2. Flushes the logger with `logger.Sync()`, ignoring `syscall.EINVAL` from non-seekable streams such as stderr.
3. Closes the database passed to `WithDatabase` if the HTTP drain returned no error.

## See also

- [Middleware](./middleware.md): default middleware order and opt-in middleware
- [Health checks and operational endpoints](./health.md): `/health`, `/health/ready`, `/health/live`, `/metrics`, `/info`, and `/debug`
- [Security](../security.md): CSRF, sessions, headers, CORS, and production secret checks
- [Configuration](../configuration.md): all `server.*` and `security.*` settings
