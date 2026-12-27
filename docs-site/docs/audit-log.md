---
title: Transactional database audit log in Go
sidebar_label: Audit log
description: Write durable transaction-aware audit events in Go with gosaz_audit_events, fail-closed policies, and admin activity history integration.
keywords: [go audit log, postgresql audit trail go, transactional audit log go, gosaz audit]
---

# Audit log

Package `audit` writes durable, transaction-aware audit events to the `gosaz_audit_events` table. `operation.Runner` uses `audit.Sink` automatically, and application code can write events directly with `audit.SQLSink` and `audit.Record`.

## Table and migration stream

`saz migrate up` applies the embedded `audit/migrations` stream automatically for PostgreSQL and SQLite, recording applied versions in the `gosaz_audit_migrations` ledger table.

When running without `saz migrate up` (for example in tests or standalone binaries), call `(*audit.SQLSink).EnsureSchema(ctx)` during startup. It calls `audit/migrations.CheckMigrated` and applies `audit/migrations.Migrate` if the table is not yet present.

The `000001_create_gosaz_audit_events.sql` migration creates `gosaz_audit_events` with these columns:

| Column | Type (PostgreSQL / SQLite) | Nullable | Purpose |
|---|---|---|---|
| `id` | `BIGSERIAL` / `INTEGER PRIMARY KEY AUTOINCREMENT` | No | Event primary key |
| `occurred_at` | `TIMESTAMP` | No | UTC timestamp when the event occurred |
| `actor_id` | `TEXT` | No | Identifier of the acting user or system |
| `actor_kind` | `TEXT` | No | Actor category (for example user, service, cli) |
| `operation` | `TEXT` | No | Stable operation name (for example `orders.approve`) |
| `model` | `TEXT` | Yes | Target model or table name |
| `object_id` | `TEXT` | Yes | Target record identifier |
| `object_repr` | `TEXT` | Yes | Human-readable target label |
| `outcome` | `TEXT` | No | `"success"`, `"denied"`, or `"failed"` |
| `changes` | `TEXT` | Yes | Optional serialized change details |
| `correlation_id` | `TEXT` | No | Request or correlation identifier |
| `source` | `TEXT` | No | Entry point (for example `api`, `admin`, `cli`) |

The migration also creates `gosaz_audit_events_target_idx` on `(model, object_id, occurred_at)`.

Gosaz does not prune or archive `gosaz_audit_events`. Plan retention policies and database table permissions for your deployment.

## Recording events

Create a sink with `audit.NewSQLSink(database)` and record events through `audit.Record`:

```go
sink := audit.NewSQLSink(database)

err := audit.Record(ctx, sink, tx, audit.Event{
	ActorID:    actor.ID(),
	ActorKind:  actor.Kind(),
	Operation:  "orders.refund",
	Model:      "orders",
	ObjectID:   "42",
	ObjectRepr: "Order #42",
	Outcome:    audit.OutcomeSuccess,
	Source:     "api",
}, audit.FailClosed, audit.Options{})
```

`tx` (`audit.DBTX`, implemented by `*db.Tx` and `*sql.Tx`) binds the audit insert to your business transaction so both commit or roll back together. Passing `nil` writes directly through the sink's `*db.DB`. The sink never commits or rolls back a transaction.

Defaults applied during recording:

- `OccurredAt`: set to `time.Now().UTC()` when zero.
- `CorrelationID`: populated from `api/errors.GetRequestIDFromContext(ctx)` when empty and `ctx` carries a request ID.
- `Model`, `ObjectID`, `ObjectRepr`, and `Changes`: empty strings are stored as SQL `NULL`.

## Failure policies

`audit.Record` and `audit.HandleError` enforce one of two policies:

- `audit.FailClosed` (zero value, default): returns sink write errors to the caller so the business transaction rolls back.
- `audit.FailOpen`: logs `"audit write failed"` with `correlation_id` and `error` to `options.Logger` (default `slog.Default()`), increments `options.Counter` (`*audit.Counter`, read with `Count()`) when provided, and returns `nil` so the operation can continue.

In `admin/core`, model create, update, and delete run the model write and admin history write in one transaction when the ORM manager has a database. `Config.AuditPolicy` defaults to `audit.FailClosed`. When set to `audit.FailOpen`, a `core.TransactionalHistoryManager` (including the built-in database history store) writes inside a savepoint (`gosaz_admin_history`) so a failed history write rolls back only the savepoint and PostgreSQL can still commit the model write. Custom `core.HistoryManager` implementations that do not implement `TransactionalHistoryManager` receive `LogAction` while the model transaction is open and cannot guarantee atomic rollback.

## Reading recorded events

`audit.SQLSink` implements `audit.Reader` via `List(ctx, audit.Query)`, returning matching rows ordered newest first (`occurred_at DESC, id DESC`):

```go
sink := audit.NewSQLSink(database)
events, err := sink.List(ctx, audit.Query{
	Model:    "orders",
	ObjectID: "42",
	Outcome:  audit.OutcomeSuccess,
	Limit:    50,
})
```

Filtering by `Model` and `ObjectID` uses `gosaz_audit_events_target_idx`.

The admin activity endpoints (`GET /admin/api/activity` and `GET /admin/api/<model>/{id}/history`) merge admin CRUD history (`gosaz_admin_log`) with successful (`outcome = "success"`) `gosaz_audit_events` for registered models the signed-in staff user is permitted to view. Denied/failed audit events and unregistered models remain excluded from the operational activity feed, and non-serializable fields are redacted from `changes` before returning responses. On a database-backed `admin.Site`, `gosaz_audit_events` is queried automatically once the audit migration is applied (or you can provide a custom reader with `site.SetAuditReader`).

## See also

- [Business operations](./operations.md): transactional operations that write audit events automatically
- [Migrations](./migrations.md): how `saz migrate up` applies framework and audit streams
- [Admin actions](./admin/actions.md): admin history and activity endpoints
