---
sidebar_position: 3
title: Go admin panel actions and batch operations
sidebar_label: Admin Actions & Batch Operations
description: Define typed bulk actions for Gosaz admin models.
image: /social-card.png
---

# Admin Actions & Batch Operations

Add `admin.Action[T]` values to `admin.Config[T].Actions`. The action handler receives the selected model instances after the admin loads them and checks permissions.

```go
action := admin.Action[models.Order]{
    Name: "mark_delivered",
    Label: "Mark as delivered",
    Icon: "truck",
    Confirmation: "Mark selected orders as delivered?",
    Permissions: []string{"orders.change"},
    Handler: func(ctx context.Context, orders []*models.Order) error {
        for _, order := range orders {
            // Update and persist each order using your application service.
            _ = order
        }
        return nil
    },
}
```

| Field | Type | Purpose |
| :--- | :--- | :--- |
| `Name` | `string` | Unique action name sent to the API |
| `Label` | `string` | Display label |
| `Icon` | `string` | Optional icon name |
| `Confirmation` | `string` | Confirmation message |
| `Handler` | `func(context.Context, []*T) error` | Processes permitted selected instances |
| `Permissions` | `[]string` | Permissions checked before calling the handler |

`admin.NewAction[T](name, label, handler)` is a shorthand. Its `WithPermissions` and `WithConfirmation` methods set the corresponding fields. The API reports records it skipped because they were missing or denied.

On the list page, row selections remain selected when you move between pages. Select all applies to the current page; clear selection removes all selected rows. Delete shows the current selection count in its confirmation dialog. While a bulk action runs, its button is disabled and shows a spinner. A successful action shows a success toast and clears the selection. A failed request shows an error toast and keeps the selected rows for retry.

The CSV and JSON export controls export rows matching the current search, filters, and ordering. They do not export only the selected rows. CSV uses the model's configured list columns, excluding server-hidden fields; client-side column visibility does not change the export. The server fetches all matching pages before writing the CSV response, so the response is not streamed row by row.
# Audit write failures

Admin create, update, and delete return history write errors by default. Set
`Config.AuditPolicy` to `audit.FailOpen` to log failures and let the mutation
continue; `audit.FailClosed` is the default. Fail-open diagnostics include the
request ID when one is available. `Config.AuditLogger` configures the logger,
and `Config.AuditFailures` can point to a shared counter whose `Count()` method
reports handled audit write failures.

With a configured ORM database, each mutation and its history write run in one
transaction. Fail-closed history errors roll back the model change. The built-in
database history store and custom managers implementing
`core.TransactionalHistoryManager` join that transaction. With `audit.FailOpen`,
the history write runs inside a savepoint. If the write fails, rolling back to
the savepoint lets the model change commit. A savepoint error is returned to the
caller. Legacy custom history managers still compile and are called inside the
model transaction, but their separate writes cannot be rolled back if the
database transaction later fails.

## Change Diff Format

Update history entries record only changed, non-hidden fields in `change_stats`
as a JSON map of old and new values:

```json
{
  "price": { "old": 1999, "new": 2499 },
  "status": { "old": "draft", "new": "published" }
}
```

Older entries that stored a flat field map (`{"field": value}`) remain supported
for display and continue to have hidden fields stripped on read.

## Global Activity Endpoint

`GET <admin api>/activity` returns recent audit log entries across models
(authentication required).

| Query Param | Default | Rules |
| :--- | :--- | :--- |
| `limit` | `50` | Integer `1`–`200`; invalid values return HTTP 400 (`invalid_limit`). |
| `offset` | `0` | Integer `>= 0`; invalid values return HTTP 400 (`invalid_offset`). |
| `model` | *(none)* | Optional model name filter. |

The response is a JSON object with `results`, `count`, `limit`, and `offset`.
Only entries for models the caller has module and view permission to access are
returned, and hidden or excluded fields are stripped from each entry's
`change_stats`. When no history manager is configured, the endpoint returns an
empty list.

**Window limitation:** The built-in history store queries at most the 1000 most
recent log entries, so `count` and offset/limit paging cover only that window.
