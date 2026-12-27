---
title: OpenAPI 3.0 generation for Go REST APIs
sidebar_label: OpenAPI
description: Generate OpenAPI 3.0 specs from Gosaz Go REST routes with api/docs and api.DocsRoutes, including current schema and error-format limits.
keywords: [go openapi 3.0, go swagger generator, go rest api docs, gosaz openapi]
---

# OpenAPI

The `github.com/gosaz-dev/gosaz/api/docs` package builds and serves an OpenAPI `3.0.0` JSON document.

By default, `docs.NewOpenAPIGenerator(title, version)` emits only the `info` block until routes are passed with `WithRoutes(...)`. Call `apiRouter.DocsRoutes()` on an `*api.Router` to automatically introspect registered ViewSets (fields, `ReadOnly`/`WriteOnly`, security schemes, list query parameters, and `ReadOnly: true` route filtering).

## Default output without routes

Calling `Generate()` or `Handler()` without `WithRoutes(...)` returns an info-only document (pinned by `api/docs/openapi_test.go`):

```json
{
  "openapi": "3.0.0",
  "info": {
    "title": "Shop API",
    "version": "1.0.0",
    "description": "Catalog and orders"
  },
  "paths": {},
  "components": {}
}
```

## Serving the document

To emit `paths` and `components`, call `apiRouter.DocsRoutes()` (or build custom `docs.Route` entries with `api.DocsRoutes(apiRouter.Routes())`) and mount `generator.Handler()`:

```go
import (
	"github.com/gosaz-dev/gosaz/api"
	"github.com/gosaz-dev/gosaz/api/docs"
)

routes := apiRouter.DocsRoutes()

generator := docs.NewOpenAPIGenerator("Shop API", "1.0.0").WithRoutes(routes)
generator.Description = "Catalog and orders"
generator.BaseURL = "https://api.example.com"
router.Get("/api/openapi.json", generator.Handler())
```

For `saz generate` apps, use `RegisterAPIRoutesOn(apiRouter)` (per package) or `RegisterAllOn(apiRouter)` (across all apps in `routes_gen.go`) to mount generated ViewSets onto a shared `*api.Router` before calling `apiRouter.DocsRoutes()`.

## What `WithRoutes` generates

When `WithRoutes` receives a non-empty slice, `Generate()` populates:

- `servers`: `[ { "url": generator.BaseURL } ]` when `BaseURL` is non-empty.
- `paths`: operations grouped by path (stripping chi regex constraints from `{param:pattern}` segments), path and query parameters, JSON request bodies referencing `#/components/schemas/<resource>Input` (`POST`/`PUT`) or `#/components/schemas/<resource>PatchInput` (`PATCH`), success responses (`201` for `POST` create, empty `204` for `DELETE`, `#/components/schemas/Metadata` for `OPTIONS`, `200` otherwise), and error responses (`400`, `401`, `403`, `404`, `500`) using `application/problem+json` referencing `#/components/schemas/Problem`. Write operations are omitted for ViewSets with `ReadOnly: true`.
- `components.schemas`:
  - `<resource>`: response properties with `readOnly`/`format` metadata, omitting `WriteOnly` and `Hidden` fields.
  - `<resource>Input`: input properties excluding `Hidden` and `ReadOnly` fields, with `writeOnly` and `required` lists.
  - `<resource>PatchInput`: partial-update input properties with no `required` fields.
  - `<resource>List`: paginated envelope with `count`, `next`, `previous`, and `results` referencing `<resource>`.
  - `Metadata`: metadata object schema for `OPTIONS` endpoints.
  - `Problem`: RFC 7807 object with `type`, `title`, `status`, `detail`, `instance`, `request_id`, `code`, `errors`, and `meta`.
- `components.securitySchemes`: generated for scheme names in `Route.Security` (`bearer` -> HTTP bearer, `basic` -> HTTP basic, `token` -> `Authorization` `apiKey`, `api`/`key` -> `X-API-Key` header `apiKey`, `session`/`cookie` -> `sessionid` cookie `apiKey`).

Call `generator.Generate()` to get the `*docs.OpenAPISpec` struct if you need to edit the document before marshaling it.

## Current limitations

- `api/docs` serves raw JSON only; there is no built-in Swagger UI or Redoc handler.

## `OPTIONS` metadata

`api.Router` mounts `OPTIONS /<prefix>/<resource>/` using `docs.OptionsHandler(w, r, vs, nil)`. With a `nil` metadata provider it falls back to `docs.NewSimpleMetadata()`, which responds with `{"name":"API","description":"REST API"}`. Implement `docs.Metadata` (`DetermineMetadata(r *http.Request, view interface{}) map[string]interface{}`) and pass it to `docs.OptionsHandler` on a custom route if you want different metadata.

## Next

- [REST API overview](./overview.md): register viewsets and inspect `apiRouter.Routes()`
- [Errors](./errors.md): runtime RFC 7807 `Problem` format
- [Testing APIs](./testing.md): test endpoints and generated OpenAPI routes
