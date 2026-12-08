---
title: OpenAPI
description: What api/docs generates today, how to pass routes with api.DocsRoutes, and current schema and error-format limits.
---

# OpenAPI

The `github.com/gosaz-dev/gosaz/api/docs` package builds and serves an OpenAPI `3.0.0` JSON document.

By default, `docs.NewOpenAPIGenerator(title, version)` emits only the `info` block: `paths` and `components` are empty, and no routes or schemas are discovered automatically. To include paths and schemas, you must pass routes explicitly with `WithRoutes(...)`, and you must populate each route's `Fields` and `Security` slices yourself.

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

To emit `paths` and `components`, convert the router's descriptors with `api.DocsRoutes(apiRouter.Routes())`, attach `docs.Field` definitions (and optional `Security` scheme names) to each route, and mount `generator.Handler()`:

```go
import (
	"github.com/gosaz-dev/gosaz/api"
	"github.com/gosaz-dev/gosaz/api/docs"
)

routes := api.DocsRoutes(apiRouter.Routes())
for i := range routes {
	if routes[i].Resource == "products" {
		routes[i].Fields = []docs.Field{
			{Name: "id", Type: "integer"},
			{Name: "name", Type: "string", Required: true},
			{Name: "price", Type: "number", Required: true},
		}
	}
}

generator := docs.NewOpenAPIGenerator("Shop API", "1.0.0").WithRoutes(routes)
generator.Description = "Catalog and orders"
router.Get("/api/openapi.json", generator.Handler())
```

`api.DocsRoutes` copies only `Method`, `Path`, `Resource`, `Action`, and `Detail` from each `api.RouteDescriptor`. It leaves `Fields` and `Security` empty, so without the loop above every resource schema has empty `properties` and no security requirements.

## What `WithRoutes` generates

When `WithRoutes` receives a non-empty slice, `Generate()` populates:

- `paths`: operations grouped by path (stripping chi regex constraints from `{param:pattern}` segments), path parameters for each `{param}`, JSON request bodies referencing `#/components/schemas/<resource>Input` for `POST`, `PUT`, and `PATCH`, success responses (`201` for `POST` create, `204` for `DELETE`, `200` otherwise), and error responses (`400`, `401`, `403`, `404`, `500`) referencing `#/components/schemas/Problem`.
- `components.schemas`:
  - `<resource>`: response properties, omitting fields with `WriteOnly: true` or `Hidden: true`.
  - `<resource>Input`: input properties, including `WriteOnly: true`, omitting `Hidden: true`, and listing `Required: true` fields in `required`.
  - `<resource>List`: paginated envelope with `count`, `next`, `previous`, and `results` referencing `<resource>`.
  - `Problem`: object with `type`, `title`, `status`, `detail`, `instance`, and `request_id`.
- `components.securitySchemes`: generated for scheme names in `Route.Security` (names containing `bearer` become HTTP bearer, `basic` becomes HTTP basic, `api` or `key` becomes an `Authorization` header `apiKey`, and anything else becomes an HTTP scheme with that name).

Call `generator.Generate()` to get the `*docs.OpenAPISpec` struct if you need to edit the document before marshaling it.

## Current limitations

- `OpenAPIGenerator.BaseURL` is not used by `Generate()`; `servers` is never populated automatically.
- Error responses in the generated spec use media type `application/json` rather than `application/problem+json`, and the generated `Problem` schema omits `code`, `meta`, and `errors` fields that `api/errors` emits at runtime.
- `api/docs` serves raw JSON only; there is no built-in Swagger UI or Redoc handler.

## `OPTIONS` metadata

`api.Router` mounts `OPTIONS /<prefix>/<resource>/` using `docs.OptionsHandler(w, r, vs, nil)`. With a `nil` metadata provider it falls back to `docs.NewSimpleMetadata()`, which responds with `{"name":"API","description":"REST API"}`. Implement `docs.Metadata` (`DetermineMetadata(r *http.Request, view interface{}) map[string]interface{}`) and pass it to `docs.OptionsHandler` on a custom route if you want different metadata.

## Next

- [REST API overview](./overview.md): register viewsets and inspect `apiRouter.Routes()`
- [Errors](./errors.md): runtime RFC 7807 `Problem` format
- [Testing APIs](./testing.md): test endpoints and generated OpenAPI routes
