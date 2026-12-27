---
title: Go HTTP query filtering with FilterSet
sidebar_label: Filtering
description: Parse HTTP query parameters into typed Go ORM filters with FilterSet, field allowlists, security limits, and persisted saved filters.
keywords: [go query filtering, django filter go, go rest api filter, gosaz filterset]
---

# Filtering

The `filter` package parses HTTP query parameters into a validated `FilterNode` AST and applies it to an `orm.QuerySet[T]`. It also supports programmatic Boolean filter trees and saved filters.

## Using `FilterSet[T]`

Create a filterset with `filter.NewFilterSet[T]()`, attach a base queryset with `WithQueryset`, configure field and lookup allowlists with `WithSecurity`, and call `ApplyQueryParams(ctx, r)`:

```go
fs, err := filter.NewFilterSet[catalog.Product]()
if err != nil {
	return err
}

sec := filter.DefaultSecurityConfig()
sec.AllowedFields["product"] = []string{"name", "price", "in_stock", "created_at"}
sec.AllowedLookups["name"] = []string{"exact", "icontains"}
sec.AllowedLookups["price"] = []string{"gte", "lte", "range"}

fs.WithQueryset(catalog.ProductObjects.QuerySet()).WithSecurity(sec)

filteredQS, err := fs.ApplyQueryParams(r.Context(), r)
if err != nil {
	return err
}
products, err := filteredQS.Limit(20).All(r.Context())
```

You can also construct and apply ASTs directly with `ApplyAST(ctx, node)` (or `AndGroup`, `OrGroup`, `Where`, and JSON AST round-tripping).

:::warning
`ApplyAST` validates AST structure and complexity limits, but it does not run the HTTP parser's `AllowedFields` or `AllowedLookups` allowlists. Validate untrusted ASTs before passing them to `ApplyAST`.
:::

The `filter/filters` subpackage provides object-level filter constructors (`NewCharFilter`, `NewNumberFilter`, `NewBooleanFilter`, `NewChoiceFilter`, `NewMultipleChoiceFilter`, `NewDateFilter`, `NewDateTimeFilter`, `NewRangeFilter`, `NewModelChoiceFilter`, `NewLookupFilter`). You can register them with `fs.AddFilter(name, obj)`, read them with `GetFilter`, and expose UI metadata via `GetMetadata`. Registering filter objects with `AddFilter` does not affect `ApplyQueryParams`, which parses the request through `SecurityConfig`.

## Query-parameter syntax

Parameters follow `<field>=<value>` (implicit `exact` lookup) or `<field>__<lookup>=<value>` (separated by `__`). Relation traversal uses the same separator, such as `category__name__icontains=audio`. Multiple parameters are combined with `AND`. If a client repeats the same parameter key, only the first value is parsed.

The parser skips six reserved parameters: `page`, `page_size`, `ordering`, `order_by`, `search`, and `format`.

Supported lookups and value parsing rules:

| Lookups | Value parsing |
| --- | --- |
| `exact`, `iexact`, `contains`, `icontains` | Raw string; empty value becomes `nil` |
| `startswith`, `istartswith`, `endswith`, `iendswith` | Raw string; empty value becomes `nil` |
| `gt`, `gte`, `lt`, `lte` | Parsed with `strconv.ParseFloat(..., 64)`; empty value becomes `nil` |
| `in` | Comma-separated, trimmed non-empty strings (`[]string`); empty becomes `[]` |
| `range` | Exactly two comma-separated values (`min,max`); returns an error otherwise |
| `isnull`, `isnotnull` | Truthy strings (`true`, `1`, `yes`, `on`); `isnotnull` negates |
| `year`, `month`, `day` | Parsed as integer with `strconv.Atoi` |

For `isnull` and `isnotnull`, case-insensitive `true`, `1`, `yes`, or `on` parses as true; any other non-empty string parses as false (`isnotnull` negates the result).

## Security limits and defaults

`filter.DefaultSecurityConfig()` denies all fields by default (`AllowAllFields: false`). `filter.AllowAllSecurity()` enables all fields for local development only.

| Setting | `DefaultSecurityConfig` | `AllowAllSecurity` | Where enforced |
| --- | --- | --- | --- |
| `AllowAllFields` | `false` | `true` | `Parser` (`ParseQueryParams` / `ApplyQueryParams`) |
| `MaxJoinDepth` | `3` | `10` | `SecurityConfig.ValidateComplexity` (called by `ApplyAST`) |
| `MaxConditions` | `50` | `100` | `SecurityConfig.ValidateComplexity` (called by `ApplyAST`) |
| `MaxORBranches` | `20` | `50` | `SecurityConfig.ValidateComplexity` (called by `ApplyAST`) |
| `TimeoutDuration` | `30s` | `60s` | Config field only; not enforced by `ApplyQueryParams` or `ApplyAST` |
| `CostThreshold` | `100` | `500` | Checked only if you call `ValidateCost` explicitly |

`CostThreshold` is not enforced on the `FilterSet` request path. Setting `MaxJoinDepth`, `MaxConditions`, or `MaxORBranches` to a negative number disables that check.

Two subtle allowlist behaviors in `Parser`:

- `AllowedFields` is checked across all map entries (a field allowed under any key in `AllowedFields`, or `"*"`, passes).
- Once a field is allowed, every valid lookup is permitted unless `AllowedLookups[fieldPath]` has an entry restricting it.

## Saved filters

Persist a `FilterSet`'s AST as a `*filter.SavedFilter` using a `filter.FilterStorage` implementation:

- `filter.NewDatabaseFilterStorage(database)` (alias `NewDBFilterStorage`) stores filters in the database.
- `filter.NewInMemoryFilterStorage()` stores filters in memory for tests.

You can pass a storage directly to `filter.SaveFilter(fs, name, description, storage)` and `filter.LoadFilter[T](id, storage)`, or set a package default with `filter.SetDefaultFilterStorage(storage)` and pass `nil`.

```go
store := filter.NewDatabaseFilterStorage(database)
saved, err := filter.SaveFilter(fs, "Low stock", "Active items under 10 units", store)
if err != nil {
	return err
}

loadedFS, err := filter.LoadFilter[catalog.Product](saved.ID, store)
if err != nil {
	return err
}
filteredQS, err := loadedFS.WithQueryset(catalog.ProductObjects.QuerySet()).
	ApplyAST(ctx, loadedFS.GetAST())
```

## How REST, admin, and FilterSet filtering differ

Gosaz has three distinct filtering paths. Do not assume settings from one apply to the others:

### Standalone `filter.FilterSet`

- Allowlist and limits: explicit `SecurityConfig.AllowedFields` and `AllowedLookups`; defaults to 50 conditions, 20 OR branches, and join depth 3.
- Supported lookups: 18 lookups (`exact`, `iexact`, `contains`, `icontains`, `startswith`, `istartswith`, `endswith`, `iendswith`, `in`, `range`, `gt`, `gte`, `lt`, `lte`, `isnull`, `isnotnull`, `year`, `month`, `day`).

### Stock REST `api.BaseViewSet`

- Allowlist and limits: `api.FilterableFields(model)` (fields with `Serialize: true`) or custom `FilterFields`; capped at `api.MaxFilterConditions` (`20`), returning HTTP 400 with code `filter_too_complex`.
- Supported lookups: 14 lookups (`exact`, `ne`, `gt`, `gte`, `lt`, `lte`, `contains`, `icontains`, `startswith`, `istartswith`, `endswith`, `iendswith`, `in`, `isnull`). Use `filter.FilterSet[T]` directly in custom handlers when you need AST-based filtering.

### Admin list view

- Allowlist and limits: `AdminConfig.SearchFields` for `search`; `AdminConfig.ListFilter` for UI sidebar metadata; `AdminConfig.Filters` for custom handler overrides.
- Behavior: runs matching custom `Filters` handlers first, then parses `<field>__<lookup>` into `orm.F(field)` expressions. Normalizes bare `YYYY-MM-DD` values on `DateTime`/`Time` fields for `lte` and `gt` to whole-day boundaries.

## Next

- [Querying and writes](./querying.md): ORM lookups and QuerySet expressions
- [REST API overview](./api/overview.md): configuring ViewSet list endpoints
- [Admin overview](./admin/overview.md): configuring `ListFilter`, `SearchFields`, and custom admin filters
