---
name: gosaz-admin
description: Guides Gosaz v0.5.x admin site registration, admin.Config[T], bulk actions, list filters, saved views, login and lockout, embedded React UI builds, and admin UI extensions. Use when mounting or customizing the Gosaz admin panel. Do NOT use for schema models, ORM, or migrations (use gosaz-data), public REST ViewSets (use gosaz-api), server middleware, config, or identity setup (use gosaz-server), or general project routing (use gosaz).
license: MIT
compatibility: Go 1.26.11+, github.com/gosaz-dev/gosaz v0.5.x
metadata:
  author: gosaz-dev
  version: "0.5.0"
---

# Admin panel in Gosaz

Covers `admin`, `admin/core`, `admin/components`, `admin/api/rest`, `admin/ui`, and `admin.Extension`.

## Before you write code

- Run `saz migrate up` before starting the app so framework store tables exist for admin tokens, login lockouts, saved views, and change history; otherwise admin routes return HTTP `503`.
- Make sure the ORM default database is set (`server.WithDatabase(database)` or `orm.SetDefaultDB(database)`); the site adopts it. Use `site.SetDB(database)` only to give the site a different database. Call `site.UseDatabaseStores(ctx)` at startup to fail fast with `stores.ErrNotMigrated`.
- Confirm every registered model implements `schema.Schema` with an auto-increment `int64` primary key named `id`.
- Configure either `site.SetLoginAuthenticator(auth)` or both `GOSAZ_ADMIN_USERNAME` and `GOSAZ_ADMIN_PASSWORD`; neither env var has a default, and omitting both makes `POST /api/login` return `503` (`admin_login_disabled`).

## Site setup, login, and permissions

```go
site := admin.NewSite("commerce")
site.Title = "Commerce Admin"

ui := admin.DefaultUIConfig()
ui.Prefix = "/admin"
site.WithUIConfig(ui)

_, err := admin.RegisterWithSite(site, &admin.Config[catalog.Product]{
	ListDisplay:  []admin.FieldOf[catalog.Product]{catalog.ProductFields.Name, catalog.ProductFields.Price},
	SearchFields: []admin.FieldOf[catalog.Product]{catalog.ProductFields.Name},
})
r.Mount("/admin", site.Handler())
```

- Site instance: use `admin.Register` for `admin.DefaultSite`, or `admin.RegisterWithSite` for a custom `*admin.Site`. `Site.Header`, `IndexTitle`, and `SiteURL` are not read by `Site.Handler()`.
- Authentication: admin API routes use `Authorization: Bearer <token>` (24-hour token lifetime, no cookies). To back login with `identity` users, pass `backends.NewStaffLoginAuthenticator(backend)` to `site.SetLoginAuthenticator`. Resolved users must have `IsStaff` or `IsSuperuser`, otherwise requests fail with `403`.
- Lockout and proxies: 5 failed logins in 15 minutes lock the client IP and lowercase username (`429` with `Retry-After`). Configure `server.trusted_proxies` behind a reverse proxy so clients do not share one IP lockout bucket.
- Permissions: every registered model defaults to deny for non-superusers. Configure `Config.PermissionChecker` (`core.PermissionChecker`) or `HasViewPermission`, `HasAddPermission`, `HasChangePermission`, `HasDeletePermission`, and `HasModulePermission`.
- CORS and uploads: the admin REST router echoes any request `Origin` with `AllowCredentials: true`, so restrict origins at your reverse proxy in production. Admin file uploads are not implemented and return HTTP `415` (`unsupported_capability`).

## Model config, actions, and filters

- `Config.SaveModel`: called on create (`CreateObject`, `isNew == true`) and update (`UpdateObject`, `isNew == false`, with the stored row plus submitted fields); when nil, updates write only the submitted fields.
- Dynamic field hooks: `Config.GetFields` and `Config.GetReadOnlyFields` enforce write rules per request but do not change cached `GetMetadata` form definitions.
- Unused or capped config fields: `Config.PageType` is unused by the React UI, `admin.HistoryManager.TrackFields` is unused, and `Config.ListMaxShowAll` controls export batch size only (list API requests cap `page_size` at `100`).
- Filters vs `ListFilter`: `Config.ListFilter` drives UI filter sidebar controls (`metadata.filters`), while `Config.Filters` registers custom server-side handlers that work on list and export queries without appearing in the UI sidebar. Bare `YYYY-MM-DD` dates on `DateTime`/`Time` fields are normalized to whole-day boundaries for `lte` and `gt`.
- Bulk actions and exports: define actions with `admin.NewAction[T]` (limit `core.MaxBulkActionIDs` = `1000` IDs; default `ExecuteAction` ignores `params`). For parameterized or multi-table actions, use `core.OperationAction[In, Out]`. CSV/JSON exports are capped at `core.MaxExportRows` (`10000`) and fail with `400` (`export_too_large`) above that.
- Audit history policy: `Config.AuditPolicy` defaults to `audit.FailClosed` (rolls back the mutation if history write fails). Set `audit.FailOpen` to wrap history writes in a savepoint (`gosaz_admin_history`) and log failures.

## UI build, dashboard, plugins, and extensions

- Embedded UI: `admin/ui/dist` is embedded into Go binaries by default (`admin.UISourceEmbedded`), so downstream apps do not need Node.js. Pass `-tags noadminui` (`go build -tags noadminui ./cmd/server`) to omit the bundle.
- Static and dev-proxy UI: use `admin.UISourceStatic` (with `StaticDir`) to serve prebuilt assets from disk, or `admin.UISourceExternal` (with a localhost `ExternalURL`, enabled via `admin.ui_dev_url` when `app.debug: true`) to proxy to a local dev server in development; set `UIConfig.Prefix` to match your mount path.
- Server-driven dashboard and plugins: call `core.SetDashboard` with `admin/components` (`Page`, `Card`, `Grid`, `Text`, `Button`, `Stats`, `Chart`, `Container`). `components.TypeTable` and `components.TypeForm` have no frontend renderer. Register server-driven plugin pages with `site.RegisterPlugin(ctx, plugin)` (`core.Plugin`).
- UI extensions: embed compiled ES modules in `fs.FS` with a root `index.js`, and call `site.RegisterExtension(admin.Extension{Name: "analytics", Assets: distFS, Version: admin.ExtensionAPIVersion})`. `Name` must match `^[a-z0-9-]+$` and `Version` must be `1`; invalid extensions panic in `Site.Handler()`. Client modules receive `window.GosazAdmin` (`registerWidget`, `registerPage`, `registerField`, `registerActionForm`).

## Docs

- [Admin overview](https://gosaz-dev.github.io/gosaz/docs/admin/overview)
- [Admin model configuration](https://gosaz-dev.github.io/gosaz/docs/admin/models)
- [Admin bulk actions, exports, and audit history](https://gosaz-dev.github.io/gosaz/docs/admin/actions)
- [Admin list filters and saved views](https://gosaz-dev.github.io/gosaz/docs/admin/filters)
- [Admin UI, dashboard, and plugins](https://gosaz-dev.github.io/gosaz/docs/admin/ui)
- [Admin UI extensions](https://gosaz-dev.github.io/gosaz/docs/admin/extensions)
- [Business operations](https://gosaz-dev.github.io/gosaz/docs/operations)
