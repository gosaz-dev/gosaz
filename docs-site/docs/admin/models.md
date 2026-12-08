---
title: Admin model configuration
description: Reference for every admin.Config[T] field, its default value, and how it affects list views, forms, permissions, and persistence.
---

# Admin model configuration

Pass `*admin.Config[T]` to `admin.Register` (for `admin.DefaultSite`) or `admin.RegisterWithSite` (for a custom `*admin.Site`). Model type `T` must implement `schema.Schema` and use an `int64` auto-increment primary key named `id`.

```go
_, err := admin.RegisterWithSite(site, &admin.Config[catalog.Product]{
	VerboseName:       "Product",
	VerboseNamePlural: "Products",
	Icon:              "Package",
	ListDisplay: []admin.Field{
		catalog.ProductFieldsInstance.Name,
		catalog.ProductFieldsInstance.Price,
		catalog.ProductFieldsInstance.IsActive,
	},
	SearchFields: []admin.Field{
		catalog.ProductFieldsInstance.Name,
		catalog.ProductFieldsInstance.Sku,
	},
	ListFilter: []admin.Field{
		catalog.ProductFieldsInstance.IsActive,
	},
	Ordering:       []admin.Field{admin.Computed("-created_at")},
	ListPerPage:    25,
	ReadOnlyFields: []string{"created_at", "updated_at"},
})
```

Fields typed as `admin.Field` accept generated field references (`catalog.ProductFieldsInstance.Name`) or `admin.Computed("field_name")`. Prefix an ordering path with `-` for descending order.

## Basic display and layout

| Field | Type | Default | Effect |
| :--- | :--- | :--- | :--- |
| `VerboseName` | `string` | `schema.Meta().VerboseName`, else table/type name | Singular label in headings, buttons, and metadata. |
| `VerboseNamePlural` | `string` | `schema.Meta().VerboseNamePlural`, else `name + "s"` | Plural label in sidebar, KPI tiles, and list headers. |
| `Description` | `string` | `""` | Sent in `GET /api/meta/{model}` as `description`. |
| `Icon` | `string` | `"file"` | Lucide icon name sent in metadata for sidebar navigation. |
| `Group` | `string` | Go package name of `T` (`""` for `package main`) | Sidebar group heading for the model. |
| `PageType` | `string` | `"list"` | Serialized as `metadata.page_type` (`"list"`, `"form"`, `"list-form"`, `"detail"`). Currently unused by the React UI. |
| `UIOverrides` | `map[string]string` | `nil` | **Experimental** (see [Support contract](../status.md)). Maps UI slot keys to React component names registered in the frontend. Supported slots: `list.title`, `list.actions`, `list.row`, `form.header`, `form.body`, `form.footer`, and `field.<name>`. |

## History and audit policy

| Field | Type | Default | Effect |
| :--- | :--- | :--- | :--- |
| `HistoryManager` | `core.HistoryManager` | Site database history store once the site has a database (the ORM default or `SetDB`) | Records add, change, and delete entries. Leaving it nil lets `Site.UseDatabaseStores` attach the shared database history store. If you use the legacy `admin.HistoryManager` wrapper, its `TrackFields` slice is stored on the struct but is not read by `admin`. |
| `AuditPolicy` | `audit.Policy` | `audit.FailClosed` (zero value) | Controls history write failure handling on create, update, and delete. `FailClosed` rolls back the mutation; `FailOpen` writes history inside a database savepoint and lets the mutation commit if the history write fails. |
| `AuditLogger` | `*slog.Logger` | `nil` | Logger passed to `audit.HandleError` for fail-open diagnostics. |
| `AuditFailures` | `*audit.Counter` | `nil` | Counter incremented when `audit.HandleError` handles a fail-open write failure. |

## List view options

| Field | Type | Default | Effect |
| :--- | :--- | :--- | :--- |
| `ListDisplay` | `[]admin.Field` | Up to 5 inferred non-text, non-file, non-`*_at`/`*_by` fields, or `["id"]` | Columns shown in the list table and included in CSV/JSON exports. |
| `ListDisplayLinks` | `[]admin.Field` | `nil` (first visible column links to the record) | Columns rendered as links to the record page. Set an empty non-nil slice (`[]admin.Field{}`) to disable links. |
| `ListFilter` | `[]admin.Field` | `nil` | Schema fields emitted in `metadata.filters` for the UI filter controls. See [Admin list filters and saved views](./filters.md). |
| `SearchFields` | `[]admin.Field` | All inferred `string`, `text`, and `email` schema fields | Fields matched with case-insensitive `IContains` (OR-ed together) for `?search=` and autocomplete queries. |
| `Ordering` | `[]admin.Field` | `nil` | Default `ORDER BY` paths when the request does not specify valid `?ordering=`. Prefix `-` for descending. |
| `SortableBy` | `[]admin.Field` | `nil` (all schema fields plus `id` and `pk`) | Allowlist for user-requested `?ordering=` parameters. Unknown fields are dropped. Set an empty non-nil slice (`[]admin.Field{}`) to disable user-requested sorting. |
| `ListPerPage` | `int` | `25` | Page size used when `?page_size=` is omitted. |
| `ListMaxShowAll` | `int` | `100` | Serialized as `pagination.max_page_size` and used as the batch page size during exports. List API requests (`parseListParams`) cap `page_size` at `100` even if `ListMaxShowAll` is higher. |
| `ListSelectRelated` | `[]string` | `nil` | ORM relation names passed to `QuerySet.SelectRelated` on list queries. Nested association structs are stripped from REST list JSON; scalar foreign keys and permission-checked display labels remain. |
| `ListPrefetchRelated` | `[]string` | `nil` | ORM relation names passed to `QuerySet.PrefetchRelated` on list queries. Nested association structs are stripped from REST list JSON. |

## Form and write options

| Field | Type | Default | Effect |
| :--- | :--- | :--- | :--- |
| `Fields` | `[]string` | `nil` (all schema fields) | Static allowlist of fields shown on forms and accepted on writes. |
| `Exclude` | `[]string` | `nil` | Fields removed from forms and rejected on writes. Wins over `Fields`. |
| `ReadOnlyFields` | `[]string` | `nil` | Marked `read_only: true` and `required: false` in metadata; silently dropped on writes. Auto-managed fields (`AutoNow`, `AutoNowAdd`, `Generated`, auto-increment primary keys) and non-editable schema fields are always read-only. |
| `OperationOnlyFields` | `[]string` | `nil` | Merged with schema operation-only fields. Generic create, update, and replace requests that include these fields are rejected by `apicore.EnforceOperationOnlyFields`. |
| `RawIDFields` | `[]string` | `nil` | Switches foreign-key and one-to-one relation widgets to `raw_id`. Accepts either the relation name or the `<name>_id` column name. Takes precedence over `AutocompleteFields` when both name the same relation. |
| `AutocompleteFields` | `[]string` | `nil` | Switches foreign-key, one-to-one, or many-to-many relation widgets to `autocomplete`. Matching uses `SearchFields` and `HasViewPermission` on the related model's admin. |
| `Fieldsets` | `[]admin.Fieldset[T]` | `nil` | Groups form fields into named sections via `admin.NewFieldset[T](name, fields...)` with `.WithCollapsed(bool)` and `.WithDescription(string)`. Hidden, excluded, operation-only, and unknown fields are stripped; empty fieldsets are omitted. |
| `InlineRelations` | `map[string]admin.InlineRelationConfig` | `nil` | Configures inline relation sections on record forms using `admin.InlineTypeOneToMany`, `admin.InlineTypeOneToOne`, or `admin.InlineTypeManyToMany`. |
| `GetFields` | `func(ctx context.Context, instance *T, isNew bool) []string` | `nil` | Per-request writable field allowlist enforced during `CreateObject` and `UpdateObject`. Does not change cached `GetMetadata` form fields. |
| `GetReadOnlyFields` | `func(ctx context.Context, instance *T, isNew bool) []string` | `nil` | Per-request read-only field list dropped during writes (replaces static `ReadOnlyFields` during write filtering). Does not change cached `GetMetadata`. |

Admin multipart file uploads are **Not implemented** (see [Support contract](../status.md)): `POST`/`PUT`/`PATCH` requests with `multipart/form-data` return HTTP `415` (`unsupported_capability`), and file fields render read-only in the admin UI.

## Actions and custom filters

| Field | Type | Default | Effect |
| :--- | :--- | :--- | :--- |
| `Actions` | `[]admin.Action[T]` | `nil` | Bulk actions exposed on `POST /api/<model>/action/<name>`. See [Admin bulk actions, exports, and audit history](./actions.md). |
| `Filters` | `[]admin.Filter[T]` | `nil` | Custom server-side query handlers matched by query parameter name in `ListObjects`. Not emitted into `metadata.filters` for the UI sidebar. See [Admin list filters and saved views](./filters.md). |

## Permissions

| Field | Type | Default | Effect |
| :--- | :--- | :--- | :--- |
| `PermissionChecker` | `core.PermissionChecker` | `nil` | Used whenever a `Has*Permission` callback is nil. Checks `view_<model>`, `add_<model>`, `change_<model>`, and `delete_<model>` via `HasPermission` and `HasObjectPermission`. |
| `HasAddPermission` | `func(ctx context.Context, admin *Admin[T], user interface{}) bool` | `nil` | Overrides add permission checks. Without a callback or `PermissionChecker`, only superusers are permitted. |
| `HasChangePermission` | `func(ctx context.Context, admin *Admin[T], user interface{}, obj *T) bool` | `nil` | Overrides model-level (`obj == nil`) and object-level (`obj != nil`) change checks. |
| `HasDeletePermission` | `func(ctx context.Context, admin *Admin[T], user interface{}, obj *T) bool` | `nil` | Overrides model-level and object-level delete checks. |
| `HasViewPermission` | `func(ctx context.Context, admin *Admin[T], user interface{}, obj *T) bool` | `nil` | Overrides model-level and object-level view checks, including list row filtering, search suggestions, and exports. |
| `HasModulePermission` | `func(ctx context.Context, admin *Admin[T], user interface{}) bool` | `nil` | Controls whether the model appears in `GET /api/meta` and `GET /api/activity`. Defaults to `PermissionChecker` view check, superuser check, or any of view/add/change/delete permission. |

## Persistence and queryset hooks

| Field | Type | Default | Effect |
| :--- | :--- | :--- | :--- |
| `GetQueryset` | `func(ctx context.Context, admin *Admin[T], qs orm.QuerySet[T]) (orm.QuerySet[T], error)` | `nil` | Wraps the base queryset for `ListObjects`, `Autocomplete`, and `ObjectLabels`. |
| `SaveModel` | `func(ctx context.Context, admin *Admin[T], instance *T, isNew bool) error` | `nil` | Called by `CreateObject` (with `isNew == true`) and direct `SaveModel` calls. Not called by `UpdateObject`, which writes changed fields directly through `manager.UpdateFields`. |
| `DeleteModel` | `func(ctx context.Context, admin *Admin[T], instance *T) error` | `nil` | Called by `DeleteObject` instead of `manager.Delete`. |

## Next

- [Admin bulk actions, exports, and audit history](./actions.md)
- [Admin list filters and saved views](./filters.md)
- [Admin UI, dashboard, and plugins](./ui.md)
