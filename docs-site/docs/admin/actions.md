---
title: Admin bulk actions, exports, and audit history
sidebar_label: Bulk actions, exports, and audit
description: Configure Go admin bulk actions, CSV and JSON exports, transactional change history, and the merged audit activity endpoint.
keywords: [go admin actions, go csv json export, admin audit history go, gosaz admin actions]
---

# Admin bulk actions, exports, and audit history

Register bulk actions on `admin.Config[T].Actions` to run Go logic against selected rows from the list or record page. The admin also exposes bulk CRUD endpoints, CSV/JSON exports, and transactional change history.

## Define a bulk action

Build an `admin.Action[T]` struct directly or with `admin.NewAction[T]` and its chainable builders:

```go
action := admin.NewAction[orders.Order](
	"mark_delivered",
	"Mark as delivered",
	func(ctx context.Context, selected []*orders.Order) error {
		for _, order := range selected {
			if err := orders.OrderObjects.UpdateFields(ctx, order.ID, orm.UpdateMap{
				"status": "delivered",
			}); err != nil {
				return err
			}
		}
		return nil
	},
).
	WithDescription("Mark selected orders as delivered").
	WithIcon("truck").
	WithConfirmation("Mark selected orders as delivered?").
	WithPermissions("change_orders").
	WithDangerous(false)
```

| Field | Type | Builder | Purpose |
| :--- | :--- | :--- | :--- |
| `Name` | `string` | constructor | Unique identifier used in `POST /api/<model>/action/<name>`. |
| `Label` | `string` | constructor | Button label in the UI. |
| `Handler` | `func(context.Context, []*T) error` | constructor | Runs once with all permitted selected instances. |
| `Description` | `string` | `WithDescription` | Optional help text in action metadata. |
| `Permissions` | `[]string` | `WithPermissions` | Permission names checked on each selected object via `PermissionChecker` (or superuser fallback). |
| `Confirmation` | `string` | `WithConfirmation` | Confirmation dialog copy shown before execution. |
| `Dangerous` | `bool` | `WithDangerous` | Marks the confirmation dialog as destructive. |
| `Icon` | `string` | `WithIcon` | Optional Lucide icon name. |
| `UIComponent` | `string` | `WithUIComponent` | Optional UI component identifier in metadata. |

### Execution contract and limits

`POST /api/<model>/action/<action>` expects a JSON `core.BulkActionRequest`:

```json
{
  "ids": [1, 2, 3],
  "params": {}
}
```

- `ids` must contain between 1 and `core.MaxBulkActionIDs` (`1000`) entries. Empty requests return HTTP `400` (`invalid_body`); requests above 1000 IDs return HTTP `400` (`too_many_ids`).
- The caller must pass model-level `HasChangePermission(ctx, user, nil)` before the request body is processed.
- Each ID is loaded individually and checked against `HasChangePermission(ctx, user, instance)` and every entry in `action.Permissions`. Invalid, missing, or denied IDs are recorded in `errors` (`invalid_id`, `not_found`, `permission_denied`) and skipped.
- The response is a `core.BulkActionResponse` (`success`, `affected`, `message`, `succeeded`, `errors`) with HTTP `200` when every ID succeeded, HTTP `207` (Multi-Status) when some succeeded and some were skipped, or HTTP `400` when no permitted objects remained.
- The default `Admin[T].ExecuteAction` ignores `params`. If you need parameterized actions, wrap or replace `core.AdminInterface`, or expose a typed business operation with `core.OperationAction[In, Out]` (see [Operations](../operations.md)).

### Built-in bulk CRUD endpoints

Every registered model also mounts:

- `POST /api/<model>/bulk-create`
- `POST /api/<model>/bulk-update`
- `DELETE /api/<model>/bulk-delete`

On the list page, row selections persist across pagination. "Select all" selects rows on the current page only. Successful actions clear the selection; failed actions keep the selection so you can retry.

## Export records as CSV or JSON

`GET /api/<model>/export?format=csv` or `?format=json` (default `json`) exports rows matching the current `search`, filters, and `ordering` query parameters. Exports do not filter to selected rows, and client-side column visibility toggles do not alter the exported columns.

- Columns come from `ListDisplay` (or all metadata fields if `ListDisplay` is empty), minus server-hidden fields.
- Rows denied by `HasViewPermission` are omitted.
- CSV exports escape formula-like cells through `internal/csvsafe.Cell`.
- The server buffers all matching pages in memory before writing the response and enforces `core.MaxExportRows` (`10000`). Queries matching more than 10,000 rows fail with HTTP `400` (`export_too_large`).

## Audit history and failure policy

Admin create, update, and delete mutations write a `core.LogEntry` (`add`, `change`, or `delete`) when `Config.HistoryManager` is configured (or attached automatically by `site.SetDB` / `site.UseDatabaseStores`).

With an ORM database configured, each mutation and its history write run in the same database transaction:

- `audit.FailClosed` (the zero-value default for `Config.AuditPolicy`) rolls back the model change if the history write fails and returns the error.
- `audit.FailOpen` wraps the history write in a savepoint (`gosaz_admin_history`) when the manager implements `core.TransactionalHistoryManager` (the built-in database history store does). If the history write fails, rolling back to the savepoint lets the model change commit while `Config.AuditLogger` logs the failure (with request ID if present) and `Config.AuditFailures` increments its counter. A savepoint error itself is returned to the caller.
- Custom history managers that implement only `core.HistoryManager` (not `TransactionalHistoryManager`) run inside the mutation flow, but their separate writes cannot roll back if the outer transaction fails.

### Change diff format

Update entries store only changed, non-hidden fields in `change_stats` as a JSON map of old and new values:

```json
{
  "price": { "old": 1999, "new": 2499 },
  "status": { "old": "draft", "new": "published" }
}
```

Schema fields marked non-serializable are stripped on both write and read. Older flat-map entries (`{"field": value}`) remain readable and also have hidden fields stripped on read.

### History and global activity endpoints

- `GET /api/<model>/{id}/history` returns `{"entries": [...]}` for a single record after checking view permission on that object.
- `GET /api/activity` returns recent entries across all models the caller has module and view permission to read.

| Query parameter | Default | Rules |
| :--- | :--- | :--- |
| `limit` | `50` | Integer from `1` to `200`; invalid values return HTTP `400` (`invalid_limit`). |
| `offset` | `0` | Integer `>= 0`; invalid values return HTTP `400` (`invalid_offset`). |
| `model` | *(none)* | Filters to a single registered model name. |

The response contains `results`, `count`, `limit`, and `offset`. The built-in database history store (`stores/adminstore`) queries at most the 1000 newest rows from `gosaz_admin_log`, so `count` and `offset`/`limit` pagination cover that 1000-entry window only.

## Next

- [Admin model configuration](./models.md)
- [Admin list filters and saved views](./filters.md)
- [Operations](../operations.md) for typed, audited business operations
