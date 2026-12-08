---
title: Middleware
description: Middleware mounted by server.NewServer in execution order and opt-in middleware available in package server.
---

# Middleware

`server.NewServer` installs a fixed base middleware stack before registering any routes. Security headers, CORS, compression, request timeouts, idempotency, and HTTP rate limiting are opt-in.

## Default stack in `server.NewServer`

`NewServer` mounts middleware in this order:

| Order | Middleware | Mounted when | Behavior |
|---|---|---|---|
| 1 | `RequestIDMiddlewareFromSettings` | Always | Reads or generates request ID header (`X-Request-ID`). |
| 2 | `RealIP` | Always | Rewrites IP/scheme from headers for trusted proxies. |
| 3 | `ErrorHandler` | Always | Recovers panics and writes RFC 7807 Problem Details. |
| 4 | `log.Middleware(logger)` | `logger != nil` | Logs request metadata with redacted query string. |
| 5 | `RequestSizeLimit` | `server.max_request_size > 0` | Enforces max body size (default 10 MiB; HTTP 413). |
| 6 | `SessionManager.Middleware()` | `security.session_secret != ""` | Loads and saves DB-backed `gosaz_session` cookies. |
| 7 | CSRF (`NewCSRF().Middleware()`) | Always | Wraps `http.CrossOriginProtection` with exempt paths. |
| 8 | `Profiler("/debug", true)` | `enable_profiling` & `app.debug` | Serves `net/http/pprof` routes under `/debug`. |

Stack details:

- `RequestIDMiddlewareFromSettings`: uses `errors.request_id.*` settings (default header `X-Request-ID`).
- `RealIP`: rewrites `r.RemoteAddr` and `r.URL.Scheme` from forwarding headers only when the direct TCP peer matches `server.trusted_proxies`. See [Security](../security.md#sessions-and-trusted-proxies).
- `ErrorHandler`: uses `errors.*` settings and is installed even when `logger` is `nil`. See [API errors](../api/errors.md).
- `log.Middleware(logger)`: logs method, path, redacted query string, status, bytes, duration, IP, user agent, and request ID. See [Logging](../logging.md).
- `RequestSizeLimit`: rejects requests whose `Content-Length` exceeds the limit (default 10 MiB) with HTTP 413 and wraps `r.Body` with `http.MaxBytesReader`.
- `SessionManager.Middleware()`: sets `Cache-Control: no-store` when writing the cookie. See [Security](../security.md#sessions-and-trusted-proxies).
- CSRF (`NewCSRF().Middleware()`): configures `http.CrossOriginProtection` with `security.csrf_trusted_origins` and skips prefixes in `security.csrf_exempt_paths`. See [Security](../security.md#csrf-protection).
- `Profiler("/debug", true)`: mounted when `server.enable_profiling` and `app.debug` are both `true`.

`server.DefaultMiddlewares()` returns `[RequestID, RealIP, Recoverer, Logger, Timeout(60s)]` for standalone `server.NewRouter()` setups. `server.NewServer` does not call `DefaultMiddlewares()` because `ErrorHandler` handles panics and `log.Middleware` handles structured request logging.

## Opt-in middleware

Because `server.NewServer` mounts operational endpoints before `RegisterRoutes` runs, `chi` requires you to attach extra middleware inside a `Group` or `Route` block (or with `r.With`):

```go
srv.RegisterRoutes(func(r *server.Router) {
	r.Route("/api/v1", func(r *server.Router) {
		r.Use(server.SecureHeaders(nil))
		r.Use(server.CORS(&server.CORSOptions{
			AllowedOrigins:   []string{"https://store.example.com"},
			AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
			AllowCredentials: true,
			MaxAge:           300,
		}))
		r.Use(server.RateLimitByIP(120, time.Minute))
		r.Use(server.DefaultCompress)
		r.Use(server.Timeout(30 * time.Second))

		r.Get("/products", handleListProducts)
	})
})
```

Available opt-in middleware in package `server`:

| Function | Purpose |
|---|---|
| `SecureHeaders(opts)` | Adds response security headers (and HSTS over TLS). |
| `CORS(opts)`, `SimpleCORS(...)` | Adds CORS headers via `go-chi/cors`. |
| `RateLimitByIP`, `RateLimitGeneral` | In-process token-bucket limiter per client IP (HTTP 429). |
| `RateLimitByUser(requests, window)` | In-process token-bucket limiter per authenticated user. |
| `IdempotencyMiddlewareFromSettings` | Caches and replays responses for mutating requests. |
| `Compress(level)`, `DefaultCompress` | Gzip response compression via `chi` (`level` 1–9, default 5). |
| `Timeout(duration)` | Cancels the request context after `duration` via `chi`. |
| `Recoverer`, `Logger` | Plain `chi` panic recoverer and text request logger. |
| `CacheControl(maxAge)` | Sets `Cache-Control: max-age=<maxAge>`. |
| `NoCache` | Sets no-cache headers (`Cache-Control`, `Pragma`, `Expires`). |
| `ETag(opts)` | Computes SHA-256 `ETag` and handles `If-None-Match` (`304`). |
| `StripSlashes`, `RedirectSlashes`, `CleanPath` | URL path normalization wrappers around `chi` middleware. |
| `GetHead` | Falls back `HEAD` requests to `GET` when no `HEAD` route exists. |
| `ContentCharset(charset)` | Appends `; charset=<charset>` to `Content-Type` if missing. |
| `Heartbeat(pattern)` | Short-circuits exact matches to `pattern` with `200` and `.`. |

Middleware details:

- `SecureHeaders(opts)`: adds `X-Content-Type-Options`, `X-Frame-Options`, `X-XSS-Protection`, `Referrer-Policy`, optional CSP/COOP/COEP/Permissions-Policy, and HSTS when `r.TLS != nil`. See [Security](../security.md#security-headers).
- `CORS(opts)` and `SimpleCORS(origins, methods, headers)`: `DefaultCORSOptions()` denies all origins until you list `AllowedOrigins`. See [Security](../security.md#cors).
- `RateLimitByIP(requests, window)` and `RateLimitGeneral(requests, window)`: identify clients via `netutil.ClientIP` with `server.trusted_proxies` and return HTTP 429 when exceeded.
- `RateLimitByUser(requests, window)`: reads the authenticated user from `server.GetUser(r)`; requests without a user pass through.
- `IdempotencyMiddlewareFromSettings(settings.Errors.Idempotency, db)`: caches and replays responses for `POST`, `PUT`, `PATCH`, and `DELETE` requests carrying the idempotency header. Mount after authentication and authorization. See [Operations](../operations.md#idempotency).
- `Compress(level)`: `level` must be `1`–`9` (other values default to `5`).
- `Recoverer` and `Logger`: intended for standalone routers without `ErrorHandler` or `log.Middleware`.
- `NoCache`: sets `Cache-Control: no-store, no-cache, must-revalidate, private`, `Pragma: no-cache`, and `Expires: 0`.
- `ETag(opts)`: buffers the response body, hashes it with SHA-256 to set `ETag` (weak when `opts.Weak` is `true`), and returns `304 Not Modified` on a matching `If-None-Match`.

`RateLimitByIP` and `RateLimitByUser` keep their token buckets in process memory (`server.NewKeyedLimiter`), so limits are per instance. For database-backed throttling shared across instances on REST viewsets, use [API throttling](../api/throttling.md).

## Stubs to avoid

Three functions in `server/middleware.go` are pass-through stubs and should not be used:

- `server.RateLimit(requestsPerMinute)`: does not enforce any limit. Use `RateLimitByIP`, `RateLimitByUser`, or `api/throttling`.
- `server.Metrics(opts)`: measures duration and discards it.
- `server.ConditionalGet`: reads `If-Modified-Since` and passes the request through unchanged. Use `ETag` or handle conditional headers in your handler.

## See also

- [Server overview](./overview.md): creating a server and registering routes
- [Security](../security.md): CSRF, headers, CORS, sessions, and trusted proxies
- [Logging](../logging.md): structured request logging and redaction
- [API errors](../api/errors.md): RFC 7807 error formatting and sanitization
