---
title: Go REST API pagination and page limits
sidebar_label: Pagination
description: Configure page-number pagination, max page sizes, next and previous response links, and paginated custom handlers in Go REST APIs.
keywords: [go rest api pagination, page number pagination go, gosaz pagination]
---

# Pagination

`BaseViewSet.List` supports both page-number (`page`, `page_size`) and limit/offset (`limit`, `offset`) pagination via `Pagination` (`PaginationAuto`, `PaginationPageNumber`, `PaginationLimitOffset`). Passing an unsupported `?cursor=` parameter returns HTTP `400`.

## Query parameters and defaults

| Parameter | Default | Limits and behavior |
| :--- | :--- | :--- |
| `page` | `1` | 1-indexed. Missing, non-numeric, or `< 1` defaults to `1`. |
| `page_size` | `PerPage`, else `Settings.PageSize` (`20`) | Invalid or `< 1` uses default; clamped to `MaxPageSize` (`100`). |

`page_size` defaults to `BaseViewSet.PerPage`, falling back to `Settings.PageSize` (`20`). Missing, non-numeric, or `< 1` values use the default, and values above `Settings.MaxPageSize` (`100`) are clamped to `MaxPageSize`.

```http
GET /api/v1/products/?page=3&page_size=25
```

Requesting a page past the end returns `200` with an empty `results` array.

## Response format and links

`BaseViewSet.List` returns an `*api.PaginatedResponse`:

```json
{
  "count": 1420,
  "next": "http://localhost:8000/api/v1/products/?page=4&page_size=25",
  "previous": "http://localhost:8000/api/v1/products/?page=2&page_size=25",
  "results": []
}
```

- `count`: total number of matching rows after filtering and object-permission checks.
- `next` and `previous`: absolute URLs built from the request scheme (`https` when `r.TLS != nil`, else `http`), `r.Host`, `r.URL.Path`, and all existing query parameters with `page` and `page_size` updated. `previous` is omitted on page 1; `next` is omitted on the last page.
- `results`: serialized items for the requested page.

When no configured permission has object rules for the request, `List` paginates in SQL with `Count`, `Offset`, and `Limit`. Otherwise, `List` filters rows in memory before slicing so `count`, `next`, and `previous` only reflect authorized rows; see [Object-level permissions and List](./permissions.md#object-level-permissions-and-list).

## Configuring page sizes

Set global defaults through `api.Settings`:

```go
settings := api.DefaultSettings()
settings.PageSize = 50
settings.MaxPageSize = 200
api.SetSettings(settings)
```

To override the default page size for a single viewset, set `PerPage` on `BaseViewSet` or `ViewSetConfig`:

```go
viewset := api.NewBaseViewSet(NewProductSerializer, ProductObjects, &Product{})
viewset.PerPage = 50
```

`PerPage` is still capped by `Settings.MaxPageSize`.

## Paginating custom handlers

Use `api.ParsePaginationParams` and `api.SendPaginatedResponse` to return the same envelope from custom actions or hand-written handlers:

```go
page, pageSize, offset := api.ParsePaginationParams(r, 20)
rows, total := loadRows(offset, pageSize)
_ = api.SendPaginatedResponse(w, r, rows, total, page, pageSize)
```

Two lower-level helpers are also exported:

- `api.BuildPaginatedResponse(r, results, totalCount, page, pageSize) *api.PaginatedResponse`: builds the envelope without writing it.
- `api.NewPagination(page, pageSize, totalCount) *api.Pagination`: computes `TotalPages`, `HasNext`, `HasPrev`, `NextPage`, and `PrevPage`.

`api.GetPaginationParams` is a deprecated alias for `api.ParsePaginationParams`.

## Next

- [ViewSets](./viewsets.md): configure `PerPage`, filtering, and queryset scoping
- [Filtering](../filtering.md): combine query filters with pagination
- [Permissions](./permissions.md): implement `ObjectRuleReporter` to avoid full-table scans on `List`
