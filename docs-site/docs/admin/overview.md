---
title: Embedded Go admin panel overview
sidebar_label: Admin overview
description: Mount the embedded React admin panel in a Go binary, wire PostgreSQL or SQLite stores, and configure login, CORS, and admin permissions.
keywords: [go admin panel, golang admin panel, django admin for go, embedded react admin go, gosaz admin]
---

# Admin overview

Gosaz ships an embedded React 19 admin application and a JSON REST API served together by `admin.Site`. The compiled frontend in `admin/ui/dist` is embedded into your Go binary by default, so downstream projects do not need Node.js to build or run the admin.

## Mount an admin site

Create a site with `admin.NewSite` (or use `admin.DefaultSite`), register models with `admin.RegisterWithSite` or `admin.Register`, and mount `site.Handler()` on a `chi.Router`. The site uses the ORM's default database, set by `server.NewServer(..., server.WithDatabase(database))` or `orm.SetDefaultDB(database)`:

```go
package main

import (
	"github.com/go-chi/chi/v5"
	"github.com/gosaz-dev/gosaz/admin"
	"myapp/app/catalog"
)

func MountAdmin(r chi.Router) error {
	site := admin.NewSite("commerce")
	site.Title = "Commerce Admin"

	ui := admin.DefaultUIConfig()
	ui.Prefix = "/admin"
	site.WithUIConfig(ui)

	_, err := admin.RegisterWithSite(site, &admin.Config[catalog.Product]{
		ListDisplay: []admin.Field[catalog.Product]{
			catalog.ProductFields.Name,
			catalog.ProductFields.Price,
		},
		SearchFields: []admin.Field[catalog.Product]{
			catalog.ProductFields.Name,
		},
	})
	if err != nil {
		return err
	}

	r.Mount("/admin", site.Handler())
	return nil
}
```

`admin.Register` registers a model on `admin.DefaultSite`. Use `admin.RegisterWithSite` when you manage your own `*admin.Site` instance.

Set `site.Title` to change the heading returned by `GET /api/config`. It defaults to `"Admin"`, which `Site.Handler()` normalizes to `"Gosaz Admin"`. The struct also exports `Header`, `IndexTitle`, and `SiteURL`, though `Site.Handler()` and the REST router do not currently read them.

`admin.NewSite` does not read `config.yaml` automatically. `config.LoadSettings(cfg)` decodes the `admin.*` keys into `settings.Admin` (`Enabled`, `Path`, `Title`, `HeaderTitle`, `SiteName`) so your startup code (such as `cmd/server/main.go` from `saz new`) can wire them into `admin.NewSite(settings.Admin.SiteName)`, `site.Title = settings.Admin.Title`, `ui.Prefix = settings.Admin.Path`, and conditionally mount `site.Handler()` when `settings.Admin.Enabled` is `true`. See [Configuration](../configuration.md#admin).

### Database stores

A site without its own database adopts the ORM default the first time `site.UseDatabaseStores(ctx)` or `site.Handler()` is called. It binds every registered model manager to that database and turns on database stores, which persist bearer tokens, login lockout counts, saved views, and change history in the framework store tables so they survive restarts and work across multiple instances. `site.SetDB(database)` does the same for a different database, overriding the default for this site and its models.

If neither the site nor the ORM has a database, `UseDatabaseStores` returns an error telling you to call `SetDB` or `orm.SetDefaultDB`.

Run `saz migrate up` (or `stores.Migrate`) before starting the server. If the framework store tables are missing when `SetDB`, `UseDatabaseStores`, or `Handler()` runs, `Site.Handler()` logs the error and serves HTTP `503` with `{"error": "admin stores unavailable: run saz migrate up"}`. To fail fast during startup instead, call `site.UseDatabaseStores(ctx)` explicitly and check its error (it wraps `stores.ErrNotMigrated`).

Without a database, `rest.Router` leaves its token, lockout, and saved-view stores nil, and any route requiring them returns HTTP `503`.

## Login and authentication

Protected routes under `<prefix>/api/` require an `Authorization: Bearer <token>` header. The admin API does not authenticate requests with cookies.

`POST <prefix>/api/login` accepts a JSON body with `username` and `password` (unknown fields are rejected) and checks credentials in two steps:

1. If you called `site.SetLoginAuthenticator(auth)`, the router calls `auth.AuthenticateAdmin(ctx, username, password)` first.
2. If no authenticator is set, or if the authenticator returns `rest.ErrInvalidLogin` (or an error implementing `InvalidLogin() bool` returning `true`), the router checks `GOSAZ_ADMIN_USERNAME` and `GOSAZ_ADMIN_PASSWORD` using constant-time comparison. Any other error from `AuthenticateAdmin` returns HTTP `500`.

Neither environment variable has a default. If you configure neither a custom authenticator nor both environment variables, `POST /api/login` returns HTTP `503` (`admin_login_disabled`).

In production (`GOSAZ_APP_ENV=production`), the environment-credential fallback is also refused with HTTP `503` (`admin_password_weak`) when `GOSAZ_ADMIN_PASSWORD` is shorter than the identity password policy minimum (12 characters by default); outside production a short password is accepted with a one-time warning. A configured `SetLoginAuthenticator` is unaffected. See [Security](../security.md#admin-access-control-and-response-safety).

```go
type StaffAuthenticator struct {
	// your user lookup and password verifier
}

func (a *StaffAuthenticator) AuthenticateAdmin(ctx context.Context, username, password string) (string, error) {
	// Return the canonical username on success, or rest.ErrInvalidLogin on denial.
	return "", rest.ErrInvalidLogin
}
```

### Token lifetime and user resolution

A successful login issues a random bearer token valid for 24 hours (`24 * time.Hour`). `POST <prefix>/api/logout` revokes the current token immediately.

On each authenticated request, the auth middleware validates the bearer token and resolves its subject username to a `*models.User`:

- By default, `Site.Handler()` wires `repository.NewUserRepository(s.db)` as the user store when a database is attached. Override it with `site.SetUserStore(store)` using any type implementing `rest.AdminUserStore` (`GetByUsername(context.Context, string) (*models.User, error)`).
- If no identity row exists for the username, the router falls back to the configured `GOSAZ_ADMIN_USERNAME` / `GOSAZ_ADMIN_PASSWORD` credential, constructing an active staff superuser. A resolved identity row always takes precedence over environment credentials, so an inactive or non-staff database user cannot be bypassed.
- The resolved user must have `IsStaff` or `IsSuperuser` set, otherwise the middleware returns HTTP `403` (`permission_denied`).

### Return path after sign-in

When an admin page loads without a valid token, or an API call returns HTTP `401`, the UI sends the browser to `<prefix>/login?redirect=<path>`, where `<path>` is the page that was open, relative to the admin prefix. After a successful login the UI navigates back to that path. The UI only follows a `redirect` value that resolves to a path inside the admin: absolute URLs, protocol-relative `//host` targets, backslashes, control characters and dot segments that would escape to another host are replaced with the dashboard (`/`).

### Login lockout

Failed logins are counted per client IP (`ip:<ip>`) and per lowercase username (`user:<username>`). Five failed attempts within a 15-minute window lock that key out and return HTTP `429` (`too_many_attempts`) with a `Retry-After` header. A successful login clears the failure counts for both keys.

Client IP extraction uses `netutil.ClientIP` with `netutil.TrustedProxies()`. `X-Forwarded-For` and `X-Real-IP` are honored only when the TCP peer is listed in `server.trusted_proxies`; otherwise the remote peer address is used. If your app sits behind a reverse proxy without `server.trusted_proxies` configured, every client shares one IP lockout bucket.

## Cross-origin admin

By default the admin REST router installs no CORS middleware: the admin UI is served same-origin (embedded assets, or the Vite dev server proxying `/api`), so browsers already enforce the same-origin policy and cross-origin requests to the admin API are rejected.

To serve the admin UI from a different origin, add an exact-origin allow-list; only those origins are echoed back, with credentials enabled (`*` is not a valid entry because credentials are sent):

```go
site.SetCORSAllowedOrigins("https://admin.example.com")
```

Each origin must be an absolute `http` or `https` URL with a host and no path, query, fragment, or trailing slash; invalid values panic at startup. The same allow-list is available on the standalone router as `rest.Router.SetCORSAllowedOrigins([]string)`.

## Permissions

Every registered model defaults to deny for non-superusers. Configure either `Config.PermissionChecker` (`core.PermissionChecker`) or per-action callbacks (`HasViewPermission`, `HasAddPermission`, `HasChangePermission`, `HasDeletePermission`, `HasModulePermission`).

The REST layer enforces object-level permissions on detail, update, delete, bulk actions, history, autocomplete, global search, and CSV/JSON exports. Objects denied by `HasViewPermission` are omitted from search suggestions and exports.

## Omitting the embedded UI

To exclude the compiled React bundle from your Go binary (for example, in API-only builds or when serving static assets separately), build with the `noadminui` tag:

```bash
go build -tags noadminui ./cmd/server
```

With `-tags noadminui`, `admin/ui` embeds `admin/ui/stub/index.html` instead of `admin/ui/dist`.

## Next

- [Admin model configuration](./models.md) for every `admin.Config[T]` option
- [Admin bulk actions, exports, and audit history](./actions.md) for actions, exports, and activity logs
- [Admin list filters and saved views](./filters.md) for list filtering and saved views
- [Admin UI, dashboard, and plugins](./ui.md) for the React SPA, theming, and server-driven plugins
- [User admin](../identity.md#user-admin) for registering the built-in or custom identity user model in the admin
