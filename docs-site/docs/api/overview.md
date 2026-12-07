---
sidebar_position: 1
title: Go REST API framework overview
sidebar_label: REST API Framework Overview
description: REST API framework with viewsets, serializers, pagination, filtering, and rate throttling.
image: /social-card.png
---

# REST API framework overview

In Gosaz, a viewset serves the CRUD routes for one model, a serializer controls request and response fields, and an API router mounts the routes on the application's server router.

## Main components

`api.BaseViewSet` serves list, create, retrieve, update, partial-update, and destroy routes from a manager such as generated `<Model>Objects`. A factory returns an `api.Serializer`; optional `Fields()`, `Exclude()`, `ReadonlyFields()`, and `WriteOnlyFields()` methods control request and response fields. Model validation through `validate` tags and `Clean()` runs on create and update.

List routes support page-number pagination through `page` and `page_size`, field filters such as `?price__gte=10`, and ordering through `?ordering=-price`. Per-user and anonymous throttles from `api/throttling` return `429` when the configured rate is exceeded.

The `api/docs` package generates an OpenAPI 3.0 document with `paths` and `components.schemas` when configured with `WithRoutes(api.DocsRoutes(apiRouter.Routes()))`. `api.DocsRoutes` copies route metadata, but callers must populate `Route.Fields` and `Route.Security` for field schemas and security schemes. Without routes, the document contains only the `info` block.

## Example

`saz generate` writes the `Product` model's `ProductObjects` manager; `saz add api` writes a registration function like this one.

```go
package catalog

import (
    "github.com/gosaz-dev/gosaz/api"
    "github.com/gosaz-dev/gosaz/api/throttling"
    "github.com/gosaz-dev/gosaz/server"
)

// 1. Define a serializer. Fields limits the keys in every response.
type ProductSerializer struct {
    *api.BaseSerializer
}

func NewProductSerializer() api.Serializer {
    return &ProductSerializer{BaseSerializer: api.NewBaseSerializer(nil)}
}

func (s *ProductSerializer) Fields() []string {
    return []string{"id", "sku", "name", "price", "in_stock"}
}

// 2. Build the viewset and register it on the application's router.
func RegisterProductAPI(router *server.Router) {
    viewset := api.NewBaseViewSet(NewProductSerializer, ProductObjects, &Product{})
    viewset.ExcludeResponseFields = api.NonSerializableFields(&Product{})
    viewset.ReadOnlyRequestFields = api.NonEditableFields(&Product{})
    viewset.RejectUnknownRequestFields = true
    viewset.Throttles = []throttling.Throttle{throttling.NewUserRateThrottle("100/min")}

    apiRouter := api.NewRouter("/api/v1")
    apiRouter.Register("products", viewset)
    apiRouter.RegisterRoutes(router)
}
```

`Register` binds the standard REST routes under the router prefix:

- `GET /api/v1/products/`: list with pagination, filters, and ordering
- `POST /api/v1/products/`: create a record with input validation
- `GET /api/v1/products/{id}`: retrieve one record
- `PUT /api/v1/products/{id}`: replace the writable fields of a record
- `PATCH /api/v1/products/{id}`: update supplied fields
- `DELETE /api/v1/products/{id}`: delete a record

Collection routes require the trailing slash (`/api/v1/products` returns `404`), and detail routes omit it (`/api/v1/products/{id}/` returns `404`).

`Register` and `RegisterRoutes` panic when the viewset's data access cannot serve these routes; see [ViewSet Data Access](/docs/api/data-access/).

## Content negotiation and versioning

`BaseViewSet` and `ViewSetConfig` support configurable request parsers, response renderers, API versioning, and per-viewset page size:

`Parsers` and `Settings.DefaultParsers` select a parser by `Content-Type`. JSON is the default when no parsers are configured or the header is empty. An unsupported media type returns `415` with an `application/problem+json` response.

`Renderers` and `Settings.DefaultRenderers` select a renderer from `?format=<name>` (`json`, `csv`, or `html`) first and then from the `Accept` header, including `q` values and `*/*`. JSON is the default when no renderers are configured. An unmatched `Accept` header returns `406`.

`Versioning` and `Settings.DefaultVersioning` resolve the version before dispatch through strategies such as `NewHeaderVersioning()`, `NewQueryParameterVersioning()`, and `NewURLPathVersioning()`. An invalid version returns `404`, and handlers can read the resolved value through `api.RequestVersion(r)`.

`ViewSetConfig.PerPage` or `BaseViewSet.PerPage` overrides the list page size up to `Settings.MaxPageSize`.

## Related guides

- [Model serializers](/docs/api/serializers/): field selection and validation
- [ViewSets](/docs/api/viewsets/): custom actions and QuerySet scoping
- [Pagination](/docs/api/pagination/): page-number pagination and page-size settings
- [OpenAPI](/docs/api/openapi/): current document contents
