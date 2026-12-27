---
title: Admin list filters and saved views
sidebar_label: List filters and saved views
description: Configure declarative Go admin list filters, ORM lookup operators, custom filter handlers, and database-backed per-user saved views.
keywords: [go admin filters, admin saved views go, gosaz admin filters]
---

# Admin list filters and saved views

List filtering in Gosaz admin combines declarative `Config.ListFilter` fields (which drive the UI filter controls), query-string lookup operators (`field__lookup=value`), optional custom `Config.Filters` handlers, and per-user saved views.

## Declarative list filters

Set `ListFilter` to a `[]admin.Field[T]` slice using generated field references or `admin.Name[T]`:

```go
_, err := admin.RegisterWithSite(site, &admin.Config[orders.Order]{
	ListFilter: []admin.Field[orders.Order]{
		orders.OrderFields.Status,
		orders.OrderFields.IsPaid,
		orders.OrderFields.CreatedAt,
	},
})
```

`buildFiltersMetadata` inspects each schema field in `ListFilter` and emits a `FilterMetadata` entry for the frontend:

| Schema field type | Inferred filter type | UI control |
| :--- | :--- | :--- |
| `String`, `Text`, `Email`, `Custom` | `text` | Text input |
| `Int32`, `Int64`, `Float64` | `number` | Min and Max inputs |
| `Bool` | `boolean` | All / Yes / No selector |
| `Date`, `DateTime`, `Time` | `date_range` | From and To date inputs (no date-range presets) |
| `ForeignKey`, `ManyToMany` | `relation` | Plain text input (no debounced related-object lookup) |
| Other types with `Choices` | `choice` | Select menu (no per-choice row counts) |

## Query lookup operators

Any query parameter on `GET /api/<model>/` other than `page`, `page_size`, `search`, `ordering`, and `format` is passed to `applyLookupFilters`. Append `__<lookup>` to a field name to select an operator; omitting the suffix defaults to `exact`:

| Suffix | Behavior |
| :--- | :--- |
| `exact` (default) | Equality (`=`) |
| `ne` | Inequality (`!=`) |
| `gt`, `gte`, `lt`, `lte` | Numeric or temporal comparisons |
| `contains`, `icontains` | Case-sensitive / case-insensitive substring match |
| `startswith`, `istartswith` | Case-sensitive / case-insensitive prefix match |
| `endswith`, `iendswith` | Case-sensitive / case-insensitive suffix match |
| `in` | Comma-separated list of values |
| `isnull` | `true` or `1` matches `IS NULL`; any other value matches `IS NOT NULL` |

### Bare date normalization

When a filter targets a `DateTime` or `Time` schema field and the query value is a bare `YYYY-MM-DD` date string:

- `created_at__lte=2026-05-01` is rewritten to `created_at < 2026-05-02` so the entire end date is included.
- `created_at__gt=2026-05-01` is rewritten to `created_at >= 2026-05-02` so timestamps later on that day are excluded.

## Custom filter handlers

Add `admin.Filter[T]` entries to `Config.Filters` when a query parameter needs custom ORM logic instead of a single field lookup:

```go
Filters: []admin.Filter[catalog.Product]{
	{
		Name: "in_stock",
		Handler: func(ctx context.Context, qs orm.QuerySet[catalog.Product], value interface{}) orm.QuerySet[catalog.Product] {
			if value == "true" {
				return qs.Filter(orm.F("stock").Gt(0))
			}
			return qs
		},
	},
},
```

When `GET /api/products/?in_stock=true` runs, `applyLookupFilters` matches `filter.Name` and calls `filter.Handler` instead of parsing a field lookup.

:::note
`buildFiltersMetadata` reads only `Config.ListFilter`, not `Config.Filters`. Custom `Config.Filters` handlers work on list and export API queries, but they are not emitted in `metadata.filters` and do not appear automatically in the UI filter sidebar. For the same reason, `Filter.Label`, `Filter.Type`, `Filter.Choices`, and `Filter.UIComponent` are currently unused by `admin/core`.
:::

## Saved views

Users can save combinations of `search`, `filters`, `ordering`, and `display` columns per model from the list page.

When the admin site is mounted at `/admin`, the REST router exposes:

- `GET /admin/api/saved-views/{model}/` returns `{"views": [...]}` for the authenticated user, ordered oldest first.
- `POST /admin/api/saved-views/{model}/` creates a view (`201 Created`) or updates an existing view for the same user and model when `name` matches case-insensitively (`200 OK`).
- `DELETE /admin/api/saved-views/{model}/{id}` deletes a view (`204 No Content`).

Saved views require `HasViewPermission` on the model and a configured `SavedViewStore`. Once the site has a database (the ORM default, or one passed to `site.SetDB`) and `saz migrate up` has run, database stores back saved views with the `gosaz_admin_saved_views` table via `stores/adminstore`. Without a configured store, these endpoints return HTTP `503` (`saved_views_unavailable`).

## Next

- [Admin model configuration](./models.md) for `ListDisplay`, `SearchFields`, and `SortableBy`
- [Admin bulk actions, exports, and audit history](./actions.md) for exporting filtered results
- [Admin UI, dashboard, and plugins](./ui.md) for list-page controls and keyboard navigation
