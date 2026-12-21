---
name: gosaz-api
description: Guides Gosaz v0.7.x REST API development with BaseViewSet, ViewSetConfig, serializers, api.Router, authentication, permissions, throttling, pagination, versioning, RFC 7807 errors, OpenAPI, and apitest. Use when building or testing HTTP API endpoints in Gosaz. Do NOT use for schema models, ORM queries, or migrations (use gosaz-data), admin UI or admin REST routes (use gosaz-admin), server middleware, config, or identity setup (use gosaz-server), or general project routing (use gosaz).
license: MIT
compatibility: Go 1.26.11+, github.com/gosaz-dev/gosaz v0.7.x
metadata:
  author: gosaz-dev
  version: "0.7.0"
---

# REST API in Gosaz

Covers `api`, `api/authentication`, `api/permissions`, `api/throttling`, `api/versioning`, `api/errors`, `api/docs`, `api/testing`, and `validate`.

## Before you write code

- Confirm every API-enabled model exposed via `saz generate` has one auto-increment `int64` primary key named `id` and embeds `<Model>Generated` (or declares `ID`/`Id int64` or `orm.ModelWithID`), or opt out with `schema.Meta{API: false}`.
- Remember `saz generate` writes `api.go` once and preserves it on later runs while keeping `app/routes_gen.go` (`RegisterAll`) synced; maintain `api.go` by hand after scaffolding.
- Configure authentication and permissions explicitly: `api.DefaultSettings().DefaultPermissions` is empty (allows all requests) and generated viewsets do not set auth or permissions.
- Respect route trailing slashes: collection routes require a trailing slash (`/api/v1/products/`), while detail routes omit it (`/api/v1/products/{id}`).

## ViewSets, routing, and serializers

```go
vs := api.NewBaseViewSet(NewProductSerializer, ProductObjects, &Product{})
vs.ExcludeResponseFields = api.NonSerializableFields(&Product{})
vs.ReadOnlyRequestFields = api.NonEditableFields(&Product{})
vs.Filterable = api.FilterableFields(&Product{})
vs.RejectUnknownRequestFields = true

apiRouter := api.NewRouter("/api/v1")
apiRouter.Register("products", vs)
apiRouter.RegisterRoutes(router)
```

- Startup checks: `apiRouter.Register` and `RegisterRoutes` call `vs.CheckConfiguration()` and panic if the serializer factory, model pointer, or required `Queryset` methods (`Count`, `All`, `Get`, `Create`, `Update`, `Delete`) are missing or mismatched. Set `vs.ReadOnly = true` when only `Count`, `All`, and `Get` exist (writes return `405` with `Allow: GET`).
- `ViewSetConfig[T]`: use generic `api.NewConfigurableViewSet(&api.ViewSetConfig[T]{...})` with typed `api.Field[T]` references for `ListFields`, `DetailFields`, `Filterable`, `Searchable`, `Ordering`, `LookupField`, `ExcludeResponseFields`, `ReadOnlyRequestFields`, and `OperationOnlyFields`. `CheckConfiguration()` validates all field names against the model schema at registration time. Override `New() api.Serializer` on custom serializer structs so each request gets a fresh clone.
- Serializer visibility: `Fields()` filters responses only and does not block request writes. Use `ReadOnlyFields()` (or `vs.ReadOnlyRequestFields`) to ignore request keys, `WriteOnlyFields()` (or `schema.WriteOnly()`) to accept input without returning it, and `schema.OperationOnly()` / `vs.OperationOnlyFields` to reject `PUT`/`PATCH` mutations with `403` (`operation_only_field`).
- `PUT` vs `PATCH` and unknown keys: `PUT` resets omitted optional fields to defaults/zero values and rejects missing required fields; `PATCH` updates only supplied keys. Hand-written `BaseViewSet` ignores unknown keys unless `vs.RejectUnknownRequestFields = true`.
- Request-level scoping and hooks: set `vs.GetQueryset` to scope queries per request, and `vs.PerformCreate` / `vs.PerformUpdate` / `vs.PerformDestroy` to customize persistence or back a ViewSet with a non-ORM store.
- Stock list filtering: `BaseViewSet.List` caps filter conditions at `api.MaxFilterConditions` (`20`, returning `400` `filter_too_complex`) and supports 14 lookups. Use `filter.FilterSet[T]` directly in custom handlers if you need AST-based filtering.

## Authentication, permissions, and throttling

- Inheritance rule: on `BaseViewSet`, a `nil` slice for `Authentication`, `Permissions`, or `Throttles` inherits global defaults (`api.SetDefault*`). A non-nil empty slice (`[]permissions.Permission{}`) disables that layer on the viewset.
- Built-in authenticators: `NewTokenAuthentication`, `NewJWTAuthentication` (HS256; use `NewJWTAuthenticationWithKeys` for key rotation), `NewSessionAuthentication` (enforces CSRF via `net/http.CrossOriginProtection`), `NewBasicAuthentication`, and `NewAPIKeyAuthentication` (`X-API-Key` header; set `AllowQueryParam = true` to opt into `api_key` query param). Supplied invalid credentials fail closed with `401`.
- `401` vs `403` on denied requests: unauthenticated denials return `401` only when the first configured authenticator returns a non-empty `AuthenticateHeader(r)` (`Token`, `Bearer`, `Basic`). `SessionAuthentication` and `APIKeyAuthentication` return `""`, so unauthenticated denials return `403`.
- Permissions: pass constructors (`permissions.NewIsAuthenticated()`, `permissions.NewIsOwner("owner_id")`, `permissions.NewIsOwnerOrReadOnly("owner_id")`) and combine them with `permissions.And(...)`, `permissions.Or(...)`, or `permissions.Not(...)`.
- `ObjectRuleReporter` pitfall: any custom `permissions.Permission` that does not implement `HasObjectRules(*http.Request) bool` forces `BaseViewSet.List` to load the entire filtered table into memory before slicing the page. Implement `HasObjectRules` returning `false` for request-only permissions.
- Throttling: `throttling.NewAnonRateThrottle("60/min")` and `throttling.NewUserRateThrottle("1000/hour")` panic on invalid rate strings (including non-positive limits) so bad literals fail at startup; call `throttling.ValidateRate(rate)` first for rates from configuration. With `server.NewServer(..., server.WithDatabase(db))`, default throttles share counters in `gosaz_rate_limits`; configure `server.trusted_proxies` behind a proxy.

## Pagination, versioning, errors, OpenAPI, and testing

- Pagination: page-number pagination (`page`, `page_size`) is the only built-in mode and cannot be disabled per viewset. Defaults are `Settings.PageSize = 20` and `Settings.MaxPageSize = 100` (`vs.PerPage` is still clamped by `MaxPageSize`).
- Versioning: `URLPathVersioning`, `QueryParameterVersioning`, and `HeaderVersioning` resolve `api.RequestVersion(r)`. Built-in schemes do not reject unknown versions unless you return an error from a custom `DetermineVersion`.
- Two `400` validation formats: schema constraints, `Clean()`, and `Validate()` return RFC 7807 `application/problem+json` (`code: "VALIDATION_ERROR"`), whereas `serializer.Validate()` writes plain JSON `{"errors": {...}}`.
- Idempotency stores: use `api/errors.DatabaseStore` (backed by `idempotency_keys`) in production and `InMemoryStore` in tests.
- `validate` package name: importing `github.com/gosaz-dev/gosaz/validate` binds package name `validation`, not `validate`.
- OpenAPI: `docs.NewOpenAPIGenerator(title, version)` emits empty `paths` and `components` until you pass `WithRoutes(api.DocsRoutes(apiRouter.Routes()))` and populate each route's `Fields` and `Security` slices manually. `OpenAPIGenerator.BaseURL` is unused, and no Swagger UI handler is built in.
- API testing: import `apitest "github.com/gosaz-dev/gosaz/api/testing"` and use `apitest.NewApp`, `app.Client()`, `AsPrincipal`, and `apitest.WithRollback` for in-process HTTP tests. Send real `Authorization` headers when testing authenticator and `WWW-Authenticate` paths.

## Docs

- [REST API overview](https://gosaz-dev.github.io/gosaz/docs/api/overview)
- [Serializers and field contract](https://gosaz-dev.github.io/gosaz/docs/api/serializers)
- [ViewSets](https://gosaz-dev.github.io/gosaz/docs/api/viewsets)
- [Authentication](https://gosaz-dev.github.io/gosaz/docs/api/authentication)
- [Permissions](https://gosaz-dev.github.io/gosaz/docs/api/permissions)
- [Throttling](https://gosaz-dev.github.io/gosaz/docs/api/throttling)
- [Pagination](https://gosaz-dev.github.io/gosaz/docs/api/pagination)
- [Versioning](https://gosaz-dev.github.io/gosaz/docs/api/versioning)
- [Renderers and parsers](https://gosaz-dev.github.io/gosaz/docs/api/renderers-parsers)
- [Errors and validation](https://gosaz-dev.github.io/gosaz/docs/api/errors)
- [OpenAPI](https://gosaz-dev.github.io/gosaz/docs/api/openapi)
- [Testing APIs](https://gosaz-dev.github.io/gosaz/docs/api/testing)
