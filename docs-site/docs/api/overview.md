---
title: Go REST API framework overview
sidebar_label: REST API overview
description: Build DRF-style HTTP CRUD endpoints in Go with BaseViewSet, serializers, filtering, throttling, and api.Router mounted on a Chi server.
keywords: [go rest api framework, drf for go, go crud api, go viewsets, gosaz api]
---

# REST API overview

The `github.com/gosaz-dev/gosaz/api` package provides viewsets for model CRUD, serializers for request validation and response shaping, and an API router that mounts routes on a `*server.Router`.

## Example

`saz generate` emits a `<Model>Objects` manager for each model. `saz generate --api` requires each model to have a single auto-increment `int64` primary key named `id`, and writes an editable `api.go` with `New<Model>Serializer`, `New<Model>ViewSet`, `Register<Model>Routes`, and `RegisterAPIRoutes`.

Because `api.go` is created once and preserved on later runs, you can customize the generated serializer and viewset directly, for example by restricting `Fields()` or adding `Throttles`:

```go
package catalog

import (
	"github.com/gosaz-dev/gosaz/api"
	"github.com/gosaz-dev/gosaz/api/throttling"
	"github.com/gosaz-dev/gosaz/server"
)

type ProductSerializer struct {
	*api.BaseSerializer
}

func NewProductSerializer() api.Serializer {
	return &ProductSerializer{BaseSerializer: api.NewBaseSerializer(nil)}
}

// Optional customization added in api.go:
func (s *ProductSerializer) Fields() []string {
	return []string{"id", "sku", "name", "price", "in_stock"}
}

func RegisterProductAPI(router *server.Router) {
	viewset := api.NewBaseViewSet(NewProductSerializer, ProductObjects, &Product{})
	viewset.ExcludeResponseFields = api.NonSerializableFields(&Product{})
	viewset.ReadOnlyRequestFields = api.NonEditableFields(&Product{})
	viewset.Filterable = api.FilterableFields(&Product{})
	viewset.RejectUnknownRequestFields = true
	// Optional customization added in api.go:
	viewset.Throttles = []throttling.Throttle{throttling.NewUserRateThrottle("100/min")}

	apiRouter := api.NewRouter("/api/v1")
	apiRouter.Register("products", viewset)
	apiRouter.RegisterRoutes(router)
}
```

## Router and mounting

`api.NewRouter(prefix)` groups viewsets, custom resource actions, and ad-hoc routes under a shared URL prefix. Call `apiRouter.RegisterRoutes(router)` to mount them on a `*server.Router`.

`apiRouter.Register("products", viewset)` registers seven routes:

- `GET /api/v1/products/`: paginated list with filtering and ordering
- `POST /api/v1/products/`: create a record
- `GET /api/v1/products/{id}`: retrieve one record by `int64` ID
- `PUT /api/v1/products/{id}`: replace writable fields of a record
- `PATCH /api/v1/products/{id}`: update supplied fields
- `DELETE /api/v1/products/{id}`: delete a record
- `OPTIONS /api/v1/products/`: return JSON metadata through `api/docs.OptionsHandler`

Collection routes require a trailing slash (`/api/v1/products` returns `404`), and detail routes omit it (`/api/v1/products/{id}/` returns `404`).

Both `Register` and `RegisterRoutes` call `CheckConfiguration()` on each viewset and panic if its serializer factory, model pointer, or queryset methods cannot serve the mounted routes. See [ViewSets](./viewsets.md#data-access-and-startup-checks) for what the check verifies.

For endpoints outside a viewset, `api.Router` also exposes `Get(path, handler)`, `Post(path, handler)`, `Handle(method, path, handler)`, and `Action(resource, name, cfg, handler)`. Call `apiRouter.Routes()` to inspect the resulting `[]api.RouteDescriptor` slice, or pass it to `api.DocsRoutes` when building an [OpenAPI](./openapi.md) document.

## Request path from route to response

Every `BaseViewSet` handler runs the same pipeline before touching the database:

1. Version resolution: runs `Versioning` (or `Settings.DefaultVersioning`). An invalid version returns `404`. Handlers read the resolved value with `api.RequestVersion(r)`.
2. Action context: stores the action name (`list`, `create`, `retrieve`, `update`, `partial_update`, `destroy`) in `r.Context()`. Read it with `api.GetActionFromRequest(r)` or `api.ActionFromContext(ctx)`.
3. Authentication: runs `Authentication` (or `Settings.DefaultAuthentication`). Invalid credentials return `401` before permissions run.
4. Permissions: runs `Permissions` (or `Settings.DefaultPermissions`). An unauthenticated failure returns `401` when the first configured authenticator returns a non-empty `WWW-Authenticate` header, and `403` otherwise.
5. Throttling: runs `Throttles` (or `Settings.DefaultThrottles`). Exceeding a rate limit returns `429` with a `Retry-After` header.
6. Read-only check: on write methods, `ReadOnly: true` returns `405` with `Allow: GET`.
7. Content negotiation: `Renderers` pick a response format from `?format=` first and `Accept` second (`406` if none match). On writes, `Parsers` pick a body parser from `Content-Type`, defaulting to JSON (`415` if unsupported), and cap the body at `api.MaxRequestBodySize` (1 MiB, returning `413`).
8. Validation and persistence: writes check operation-only fields (updates only, returning `403`), reject unknown keys when `RejectUnknownRequestFields` is `true`, run the serializer's `Validate()`, populate the model, run model validation (`Clean()`, schema `Clean` hook, `Validate()`, and schema field constraints), call the manager's `Create` or `Update`, refetch the stored row, and serialize the response. Go struct `validate:"..."` tags are not evaluated by `BaseViewSet` or `orm`.
9. Error handling: exceptions pass through `BaseViewSet.ErrorWriter` when set, or `api/errors.WriteError` for RFC 7807 `application/problem+json` responses. One exception is `serializer.Validate()`: it writes `400` with `{"errors": ...}` directly.

## Global defaults

Global API settings live in `*api.Settings` (`api.DefaultSettings()`, `api.GetSettings()`, `api.SetSettings(settings)`). Helper functions update individual defaults atomically: `api.SetDefaultAuthentication`, `api.SetDefaultPermissions`, `api.SetDefaultThrottles`, `api.SetDefaultRenderers`, and `api.SetDefaultParsers`.

Three setup helpers configure common renderer and parser combinations:

- `api.Initialize()` and `api.SetupDefaultAPI()`: JSON and HTML renderers, JSON and form parsers.
- `api.SetupCompleteAPI()`: JSON, HTML, and CSV renderers; JSON, form, and multipart parsers.

On `BaseViewSet`, a `nil` slice for `Authentication`, `Permissions`, or `Throttles` inherits the global default. A non-nil empty slice (for example `[]permissions.Permission{}`) disables that check for the viewset.

For custom HTTP handlers outside a viewset, `api.APIMiddleware()` recovers panics into RFC 7807 error responses, and `api.AuthenticationMiddleware(authClasses)` runs authenticators and attaches the user to the request.

## Next

- [ViewSets](./viewsets.md): configure CRUD endpoints, custom actions, queryset scoping, and startup checks
- [Serializers](./serializers.md): field visibility, read-only and write-only rules, and validation order
- [Pagination](./pagination.md): page-number pagination, page sizes, and custom handlers
- [Authentication](./authentication.md): built-in authenticators and `WWW-Authenticate` challenges
