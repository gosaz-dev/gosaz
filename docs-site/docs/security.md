---
title: Go web security, CSRF, CORS, and auth controls
sidebar_label: Security
description: HTTP security middleware, CSRF tokens, security headers, CORS, production secret checks, bcrypt password hashing, and admin access control in Go.
keywords: [go web security, go csrf protection, go cors security headers, go password hashing, gosaz security]
---

# Security

`server.NewServer` enables CSRF protection, request size limits (10 MiB default), trusted-proxy IP handling, error sanitization, and database-backed sessions (when `security.session_secret` is set). Security headers, CORS, and HTTP rate limiting are off by default and must be mounted on your router.

## Defaults at a glance

| Feature | Default in `server.NewServer` | How to enable or configure |
|---|---|---|
| CSRF protection | On | `security.csrf_trusted_origins`, `security.csrf_exempt_paths`, or `server.NewCSRF()` |
| Session cookies (`gosaz_session`) | On when `security.session_secret` is set | `security.session_secret` + `server.WithDatabase(db)` |
| Production secret and debug check | On when `app.env=production` | `security.secret_key`, `security.session_secret`, `app.debug=false` |
| Request body size limit | On (`10 * 1024 * 1024` bytes) | `server.max_request_size` |
| Trusted proxy headers (`RealIP`) | Trusts no proxy (`nil`) | `server.trusted_proxies` |
| Security headers (`SecureHeaders`) | Off | `r.Group` / `r.Route` with `r.Use(server.SecureHeaders(opts))` |
| CORS | Off on app routes | `r.Group` / `r.Route` with `r.Use(server.CORS(opts))` |
| HTTP rate limiting | Off | `r.Group` / `r.Route` with `r.Use(server.RateLimitByIP(...))` or `server.RateLimitByUser(...)` |
| `/info` and `/debug` profiling | Off | `server.info_endpoint`, `server.enable_profiling` (dev only) |

## CSRF protection

`server.NewServer` installs `server.NewCSRF()`, which wraps Go's `net/http.CrossOriginProtection`. It returns HTTP 403 for untrusted cross-origin writes, including writes from other subdomains, using the browser's `Sec-Fetch-Site` header. When `Sec-Fetch-Site` is absent, it compares the host and port of `Origin` against the request `Host`. Preserve the public `Host` header in your reverse proxy.

`GET`, `HEAD`, and `OPTIONS` always pass. Non-browser clients such as CLI tools and webhooks also pass when they omit both `Sec-Fetch-Site` and `Origin`; those routes still need authentication or webhook signature verification.

To allow writes from a separate browser origin or exempt a webhook path, configure `security`:

```yaml
security:
  csrf_trusted_origins:
    - "https://store.example.com"
  csrf_exempt_paths:
    - "/webhooks/stripe"
```

Trusted origins must be exact `scheme://host[:port]` values without a trailing slash and apply across the server. Path exemptions match the path and its descendants. `identity/middleware.AuthenticationMiddleware` accepts `session_key` cookies on unsafe HTTP methods only when `server.CSRFChecked(r)` is `true`, so cookie-authenticated identity writes require a non-exempt, CSRF-protected route.

On a standalone `*server.Router` outside `server.NewServer`, mount CSRF explicitly:

```go
protector := server.NewCSRF()
if err := protector.AddTrustedOrigin("https://store.example.com"); err != nil {
	return err
}
router.Use(protector.Middleware())
```

Use `protector.SetDenyHandler(handler)` to replace the default 403 response.

## Security headers

`server.NewServer` does not install `server.SecureHeaders`. Mount it on your router when you want response security headers:

```go
opts := server.DefaultSecureHeadersOptions()
opts.CSP = "default-src 'self'"
srv.RegisterRoutes(func(r *server.Router) {
	r.Group(func(r *server.Router) {
		r.Use(server.SecureHeaders(opts))
		r.Get("/items", listItems)
	})
})
```

Passing `nil` uses `server.DefaultSecureHeadersOptions()`, which sets:

- `X-Content-Type-Options: nosniff`
- `X-Frame-Options: DENY`
- `X-XSS-Protection: 1; mode=block`
- `Referrer-Policy: strict-origin-when-cross-origin`
- `Strict-Transport-Security: max-age=31536000` (sent only when `r.TLS != nil`)

`CSP`, `CrossOriginOpenerPolicy`, `CrossOriginEmbedderPolicy`, and `PermissionsPolicy` are empty by default, and `HSTSIncludeSubdomains` and `HSTSPreload` are `false` by default.

`admin.Site.Handler()` sets its own `Content-Security-Policy` header on embedded or static admin UI assets if no `Content-Security-Policy` header is already present on the response.

## CORS

`server.NewServer` does not install CORS middleware and does not read `server.cors` from YAML. Mount `server.CORS` or `server.SimpleCORS` on your router:

```go
srv.RegisterRoutes(func(r *server.Router) {
	r.Route("/api", func(r *server.Router) {
		r.Use(server.CORS(&server.CORSOptions{
			AllowedOrigins:   []string{"https://store.example.com"},
			AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
			AllowCredentials: true,
			MaxAge:           300,
		}))
		r.Get("/items", listItems)
	})
})
```

`server.DefaultCORSOptions()` leaves `AllowedOrigins` empty and denies all cross-origin requests until you list origins explicitly.

:::note
`admin.Site` does not install CORS middleware by default, so the admin API rejects cross-origin requests unless you allow specific origins. Serve the admin UI from its own origin and configure the allow-list with `site.SetCORSAllowedOrigins("https://admin.example.com")` (see [Admin overview](./admin/overview.md#cross-origin-admin)); invalid origins panic at startup.
:::

## Secrets and production checks

See [Configuration](./configuration.md#security) for the `security.*` YAML keys, `GOSAZ_SECURITY_*` environment variables, and defaults, and [API authentication](./api/authentication.md) for JWT signing-key rotation.

When `config.NewConfig()` loads configuration, it reads `.env` without overwriting existing environment variables. If `security.secret_key` or `security.session_secret` is missing or matches `config.IsPlaceholderSecret` (empty, `"secret"`, `"default"`, or starting with `"change-me"`, case-insensitive), Gosaz generates a random 32-byte hex value for that process and logs a warning when `Server.Start()` runs.

When `app.env` is `production`, `server.NewServer`, `Server.Start`, and `Server.StartWithGracefulShutdown` fail closed if any of these checks fail:

1. `security.secret_key` or `security.session_secret` is empty, a placeholder, or still holds an auto-generated value.
2. Either secret is shorter than 32 bytes.
3. `security.secret_key` and `security.session_secret` have the same value.
4. `app.debug` is `true`.

Generate two independent secrets for production:

```bash
openssl rand -hex 32
openssl rand -hex 32
```

## Sessions and trusted proxies

When `security.session_secret` is non-empty, `server.NewServer` mounts `server.SessionManager` backed by the database passed to `server.WithDatabase(db)` (migrated with `saz migrate up` or `stores.Migrate`). Session cookies use `gosaz_session`, a 24-hour lifetime, `HttpOnly: true`, `SameSite: Strict`, `Path: "/"`, and `Secure: true` when `app.env` is `production` (`false` otherwise so local HTTP development works). Responses that set or clear the session cookie receive `Cache-Control: no-store`.

`server.RealIP` is mounted by `server.NewServer`, and `server.RateLimitByIP`, `server.RateLimitByUser`, and admin login lockout use the same client-IP resolver. Forwarding headers (`X-Forwarded-For`, `X-Real-IP`, `X-Forwarded-Proto`) are ignored unless the direct TCP peer matches an IP or CIDR in `server.trusted_proxies`. Leaving `server.trusted_proxies` empty trusts no proxy.

For HTTP rate limiting, use `server.RateLimitByIP(requests, window)` or `server.RateLimitByUser(requests, window)`. For REST API throttling, see [Throttling](./api/throttling.md).

## Password storage and authentication

Gosaz hashes passwords with bcrypt (`golang.org/x/crypto/bcrypt`, default cost 10) in package `identity`. Passwords over 72 bytes (`identity.MaxPasswordBytes`) return `identity.ErrPasswordTooLong` rather than truncating, and `identity.HashPassword` never skips hashing input that looks like a bcrypt hash.

See [Identity](./identity.md) for password helpers, built-in user accounts, and identity middleware, and [API authentication](./api/authentication.md) for Token, JWT (including key rotation), Session, Basic, and API-key authenticators.

## Admin access control and response safety

Admin login (`POST /admin/api/login`) is disabled (`503`) until you configure `adminSite.SetLoginAuthenticator` (for example with `backends.NewStaffLoginAuthenticator`) or set both `GOSAZ_ADMIN_USERNAME` and `GOSAZ_ADMIN_PASSWORD`. When both are configured, the custom authenticator runs first and environment credentials are checked only if it returns an invalid-login error. When `GOSAZ_APP_ENV` is `production`, environment-credential login is additionally refused (`503`, code `admin_password_weak`) if `GOSAZ_ADMIN_PASSWORD` is shorter than the identity password policy minimum (12 characters by default, `identity/config.DefaultPasswordPolicy().MinLength`); outside production the same short password is accepted with a one-time warning log. A configured `SetLoginAuthenticator` is unaffected by this check.

Admin login applies database-backed lockout per client IP and per username (5 failed attempts within 15 minutes via `stores.LoginAttempts`) and returns `503` if the store is unavailable. Admin bearer tokens are stored as SHA-256 hashes in the database (`stores.AdminTokens`), expire after 24 hours, and require an active, unlocked `IsStaff` or `IsSuperuser` user on every request.

Model permissions in `admin/core` deny non-superusers by default unless `HasAddPermission`, `HasChangePermission`, `HasDeletePermission`, `HasViewPermission`, or `PermissionChecker` grants access. Admin global search and autocomplete filter results through `HasViewPermission`.

Across the REST API and exports:

- `api.BaseViewSet` omits `schema.WriteOnly()` and `schema.Serialize(false)` fields on all CRUD responses, including nested relations. Custom handlers can apply the same rules with `api.SerializeModel` or `api.SerializeMany`.
- `api.BaseViewSet.List` evaluates object permissions per row and removes denied rows before pagination, so `count` and page links reflect only visible rows.
- CSV exports (`api/renderers/csv.go` and admin exports) prefix text cells starting with `=`, `+`, `-`, `@`, `\t`, or `\r` with a single quote while preserving Go numeric values.

## Reporting a vulnerability

Do not report security vulnerabilities in public GitHub issues. Follow the disclosure process in [SECURITY.md](https://github.com/gosaz-dev/gosaz/blob/master/SECURITY.md): report privately through GitHub Security Advisories. If you cannot use them, email [hamidrezaabedi80@gmail.com](mailto:hamidrezaabedi80@gmail.com) or message the maintainer on [Telegram](https://t.me/hamidr_abd).

## See also

- [Identity](./identity.md): built-in users, sessions, password hashing, and permissions
- [API authentication](./api/authentication.md): REST authenticators and JWT key rotation
- [Permissions](./api/permissions.md): REST viewset and object permissions
- [Admin overview](./admin/overview.md): admin site setup and permissions
