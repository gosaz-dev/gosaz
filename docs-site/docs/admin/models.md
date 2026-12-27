---
title: Go admin model configuration reference
sidebar_label: Admin model configuration
description: Reference for admin.Config[T] fields and defaults controlling Go admin list views, forms, fieldsets, inline rows, permissions, and persistence.
keywords: [go admin config, django modeladmin go, admin fieldset go, gosaz admin models]
---

# Admin model configuration

Pass `*admin.Config[T]` to `admin.Register` (for `admin.DefaultSite`) or `admin.RegisterWithSite` (for a custom `*admin.Site`). Model type `T` must implement `schema.Schema` and use an `int64` auto-increment primary key named `id`.

```go
_, err := admin.RegisterWithSite(site, &admin.Config[catalog.Product]{
	VerboseName:       "Product",
	VerboseNamePlural: "Products",
	Icon:              "Package",
	ListDisplay: []admin.Field[catalog.Product]{
		catalog.ProductFields.Name,
		catalog.ProductFields.Price,
		catalog.ProductFields.IsActive,
	},
	SearchFields: []admin.Field[catalog.Product]{
		catalog.ProductFields.Name,
		catalog.ProductFields.Sku,
	},
	ListFilter: []admin.Field[catalog.Product]{
		catalog.ProductFields.IsActive,
	},
	Ordering:    []admin.Field[catalog.Product]{admin.Desc(catalog.ProductFields.CreatedAt)},
	ListPerPage: 25,
	ReadOnlyFields: []admin.Field[catalog.Product]{
		catalog.ProductFields.CreatedAt,
		catalog.ProductFields.UpdatedAt,
	},
})
```

## Field references

Every field list on `admin.Config[T]` and `admin.Fieldset[T]` takes `[]admin.Field[T]`:

- Generated references (`catalog.ProductFields.Name`) are bound to `T` at compile time, so a field from another model does not compile.
- `admin.Name[T]("category")` references a relation or dynamic field name and is checked against `T`'s schema at `admin.Register`.
- `admin.Computed[T]("DisplayPrice")` references a computed column or method on `T` or `*T` (accepted without schema lookup in `ListDisplay` and `ListDisplayLinks`).
- `admin.Desc(catalog.ProductFields.CreatedAt)` marks a descending entry in `Ordering`.

## Basic display and layout

| Field | Type | Default | Effect |
| :--- | :--- | :--- | :--- |
| `VerboseName` | `string` | `Meta().VerboseName`, else table/type | Singular label in headings, buttons, metadata. |
| `VerboseNamePlural` | `string` | `Meta().VerboseNamePlural`, else `+ "s"` | Plural label in sidebar, KPI tiles, headers. |
| `Description` | `string` | `""` | Sent in `GET /api/meta/{model}` as `description`. |
| `Icon` | `string` | `"file"` | Lucide icon name for sidebar navigation. |
| `Group` | `string` | Go package of `T` (`""` for `main`) | Sidebar group heading for the model. |
| `PageType` | `string` | `"list"` | Serialized as `metadata.page_type` (unused in UI). |
| `UIOverrides` | `map[string]string` | `nil` | Experimental: maps UI slots to React components. |

Notes:

- `VerboseName` falls back from `schema.Meta().VerboseName` to the table or type name; `VerboseNamePlural` falls back from `schema.Meta().VerboseNamePlural` to `name + "s"`.
- `Group` defaults to the Go package name of `T` (`""` for `package main`).
- `PageType` accepts `"list"`, `"form"`, `"list-form"`, and `"detail"`; it is currently unused by the React UI.
- `UIOverrides` is **Experimental** (see [Support contract](../status.md)). It maps UI slot keys to React component names registered in the frontend. Supported slots: `list.title`, `list.actions`, `list.row`, `form.header`, `form.body`, `form.footer`, and `field.<name>`.

## History and audit policy

| Field | Type | Default | Effect |
| :--- | :--- | :--- | :--- |
| `HistoryManager` | `core.HistoryManager` | Site DB history store (when DB set) | Records add, change, and delete entries. |
| `AuditPolicy` | `audit.Policy` | `audit.FailClosed` (zero value) | Controls history write failure handling on mutations. |
| `AuditLogger` | `*slog.Logger` | `nil` | Logger passed to `audit.HandleError` on fail-open. |
| `AuditFailures` | `*audit.Counter` | `nil` | Counter incremented by `audit.HandleError` on fail-open. |

Notes:

- `HistoryManager` defaults to the site database history store once the site has a database (the ORM default or `SetDB`). Leaving it nil lets `Site.UseDatabaseStores` attach the shared database history store. If you use the legacy `admin.HistoryManager` wrapper, its `TrackFields` slice is stored on the struct but is not read by `admin`.
- `AuditPolicy` controls history write failure handling on create, update, and delete. `FailClosed` rolls back the mutation; `FailOpen` writes history inside a database savepoint and lets the mutation commit if the history write fails.

## List view options

| Field | Type | Default | Effect |
| :--- | :--- | :--- | :--- |
| `ListDisplay` | `[]admin.Field[T]` | Up to 5 inferred fields, or `["id"]` | Columns shown in the list table and CSV/JSON exports. |
| `ListDisplayLinks` | `[]admin.Field[T]` | `nil` (first visible column links) | Columns rendered as links to the record page. |
| `ListFilter` | `[]admin.Field[T]` | `nil` | Schema fields emitted in `metadata.filters` for UI filters. |
| `SearchFields` | `[]admin.Field[T]` | All inferred `string`/`text`/`email` | Fields matched with `IContains` for `?search=` and autocomplete. |
| `Ordering` | `[]admin.Field[T]` | `nil` | Default `ORDER BY` paths when `?ordering=` is absent or invalid. |
| `SortableBy` | `[]admin.Field[T]` | `nil` (all schema fields + `id`, `pk`) | Allowlist for user-requested `?ordering=` parameters. |
| `ListPerPage` | `int` | `25` | Page size used when `?page_size=` is omitted. |
| `ListMaxShowAll` | `int` | `100` | `pagination.max_page_size` and export batch page size. |
| `ListSelectRelated` | `[]admin.Field[T]` | `nil` | Relation names passed to `QuerySet.SelectRelated` on lists. |
| `ListPrefetchRelated` | `[]admin.Field[T]` | `nil` | Relation names passed to `QuerySet.PrefetchRelated` on lists. |

Notes:

- `ListDisplay` infers up to 5 non-text, non-file, non-`*_at`/`*_by` fields when unset, falling back to `["id"]`.
- `ListDisplayLinks`: set an empty non-nil slice (`[]admin.Field[T]{}`) to disable links.
- `ListFilter`: see [Admin list filters and saved views](./filters.md).
- `SearchFields`: matched with case-insensitive `IContains` (OR-ed together) for `?search=` and autocomplete queries.
- `Ordering`: use `admin.Desc(ref)` for descending order.
- `SortableBy`: `admin.Register` returns an error for duplicates or any entry that is not `id`, `pk`, or a safe schema field name (leading `-`, relation lookup paths, and non-schema relations are rejected). Set an empty non-nil slice (`[]admin.Field[T]{}`) to disable user-requested sorting.
- `ListMaxShowAll`: list API requests (`parseListParams`) cap `page_size` at `100` even if `ListMaxShowAll` is higher.
- `ListSelectRelated` and `ListPrefetchRelated`: nested association structs are stripped from REST list JSON; with `ListSelectRelated`, scalar foreign keys and permission-checked display labels remain.

## Form and write options

| Field | Type | Default | Effect |
| :--- | :--- | :--- | :--- |
| `Fields` | `[]admin.Field[T]` | `nil` (all fields) | Static allowlist of fields shown on forms and accepted on writes. |
| `Exclude` | `[]admin.Field[T]` | `nil` | Fields removed from forms and rejected on writes. `admin.Register` returns an error if a field appears in both `Fields` and `Exclude`, or if an entry is unknown, empty, or duplicated. |
| `ReadOnlyFields` | `[]admin.Field[T]` | `nil` | Marked read-only in metadata and silently dropped on writes. |
| `OperationOnlyFields` | `[]admin.Field[T]` | `nil` | Merged with schema operation-only fields; rejected on generic writes. |
| `RawIDFields` | `[]admin.Field[T]` | `nil` | Switches FK/O2O relation widgets to `raw_id`. |
| `AutocompleteFields` | `[]admin.Field[T]` | `nil` | Switches FK/O2O/M2M relation widgets to `autocomplete`. |
| `Fieldsets` | `[]admin.Fieldset[T]` | `nil` | Groups form fields into named sections. |
| `InlineRelations` | `map[string]admin.InlineRelationConfig` | `nil` | Configures inline relation sections on record forms. |
| `GetFields` | `func(ctx context.Context, instance *T, isNew bool) []admin.Field[T]` | `nil` | Per-request writable field allowlist for create and update. |
| `GetReadOnlyFields` | `func(ctx context.Context, instance *T, isNew bool) []admin.Field[T]` | `nil` | Per-request read-only field list dropped during writes. |

Notes:

- `ReadOnlyFields`: marked `read_only: true` and `required: false` in metadata. Auto-managed fields (`AutoNow`, `AutoNowAdd`, `Generated`, auto-increment primary keys) and non-editable schema fields are always read-only.
- `OperationOnlyFields`: generic create, update, and replace requests that include these fields are rejected by `apicore.EnforceOperationOnlyFields`.
- `RawIDFields`: accepts either the relation name or the `<name>_id` column name. Takes precedence over `AutocompleteFields` when both name the same relation.
- `AutocompleteFields`: matching uses `SearchFields` and `HasViewPermission` on the related model's admin.
- `Fieldsets`: built via `admin.NewFieldset[T](name, fields...)` with `.WithCollapsed(bool)` and `.WithDescription(string)`. `admin.Register` returns an error if `Fieldsets` is set alongside `Fields`, or if a fieldset references unknown, empty, duplicate, or non-relation lookup-path entries (schema fields, relations, relation lookup paths, and methods on `T`/`*T` are accepted). Hidden, excluded, and operation-only fields are omitted at render time, and empty fieldsets are omitted.
- `InlineRelations`: uses `admin.InlineTypeOneToMany`, `admin.InlineTypeOneToOne`, or `admin.InlineTypeManyToMany`.
- `GetFields` and `GetReadOnlyFields`: enforced during `CreateObject` and `UpdateObject` (`GetReadOnlyFields` replaces static `ReadOnlyFields` during write filtering). Neither changes cached `GetMetadata` form fields.

Admin multipart file uploads are **Not implemented** (see [Support contract](../status.md)): `POST`/`PUT`/`PATCH` requests with `multipart/form-data` return HTTP `415` (`unsupported_capability`), and file fields render read-only in the admin UI.

## Actions and custom filters

- `Actions` (`[]admin.Action[T]`, default `nil`): bulk actions exposed on `POST /api/<model>/action/<name>`. See [Admin bulk actions, exports, and audit history](./actions.md).
- `Filters` (`[]admin.Filter[T]`, default `nil`): custom server-side query handlers matched by query parameter name in `ListObjects`. Not emitted into `metadata.filters` for the UI sidebar. See [Admin list filters and saved views](./filters.md).

## Permissions

| Field | Type | Default | Effect |
| :--- | :--- | :--- | :--- |
| `PermissionChecker` | `core.PermissionChecker` | `nil` | Fallback checker when a `Has*Permission` callback is nil. |
| `HasAddPermission` | `func(ctx context.Context, admin *Admin[T], user interface{}) bool` | `nil` | Overrides add permission checks. |
| `HasChangePermission` | `func(ctx context.Context, admin *Admin[T], user interface{}, obj *T) bool` | `nil` | Overrides model-level and object-level change checks. |
| `HasDeletePermission` | `func(ctx context.Context, admin *Admin[T], user interface{}, obj *T) bool` | `nil` | Overrides model-level and object-level delete checks. |
| `HasViewPermission` | `func(ctx context.Context, admin *Admin[T], user interface{}, obj *T) bool` | `nil` | Overrides view checks (list, search suggestions, exports). |
| `HasModulePermission` | `func(ctx context.Context, admin *Admin[T], user interface{}) bool` | `nil` | Controls visibility in `GET /api/meta` and `GET /api/activity`. |

Notes:

- `PermissionChecker` checks `view_<model>`, `add_<model>`, `change_<model>`, and `delete_<model>` via `HasPermission` and `HasObjectPermission`.
- Without a callback or `PermissionChecker`, `HasAddPermission` permits only superusers.
- `HasChangePermission`, `HasDeletePermission`, and `HasViewPermission` receive `obj == nil` for model-level checks and `obj != nil` for object-level checks. `HasViewPermission` also governs list row filtering, search suggestions, and exports.
- `HasModulePermission` defaults to `PermissionChecker` view check, superuser check, or any of view/add/change/delete permission.

## Persistence and queryset hooks

| Field | Type | Default | Effect |
| :--- | :--- | :--- | :--- |
| `GetQueryset` | `func(ctx context.Context, admin *Admin[T], qs orm.QuerySet[T]) (orm.QuerySet[T], error)` | `nil` | Wraps the base queryset for `ListObjects`, `Autocomplete`, and `ObjectLabels`. |
| `SaveModel` | `func(ctx context.Context, admin *Admin[T], instance *T, isNew bool) error` | `nil` | Called by `CreateObject` (`isNew == true`), `UpdateObject` (`isNew == false`, `instance` holds the stored row with submitted fields applied), and direct `SaveModel`. When `nil`, updates write only submitted fields. |
| `DeleteModel` | `func(ctx context.Context, admin *Admin[T], instance *T) error` | `nil` | Called by `DeleteObject` instead of `manager.Delete`. |

## Next

- [Admin bulk actions, exports, and audit history](./actions.md)
- [Admin list filters and saved views](./filters.md)
- [Admin UI, dashboard, and plugins](./ui.md)
