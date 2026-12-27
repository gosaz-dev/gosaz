---
title: Go ORM QuerySet API reference
sidebar_label: QuerySet reference
description: Lookup reference for every exported method on orm.QuerySet[T], ValuesQuerySet[T], ValuesListQuerySet[T], and UpdateBuilder[T] in Gosaz.
keywords: [go orm queryset, orm queryset reference, gosaz queryset methods]
---

# QuerySet reference

`orm.QuerySet[T]` is the lazy query interface in `github.com/gosaz-dev/gosaz/orm`. Fluent modifiers clone the queryset and carry deferred validation errors to execution; `SetDB` mutates the receiver in place. Construct a queryset from a manager (`Manager.QuerySet()`) or with `orm.NewQuerySet[T](tableName)`.

## Connection, filtering, and ordering

| Method | Signature | Behavior |
| --- | --- | --- |
| `SetDB` | `SetDB(db interface{}) QuerySet[T]` | Sets the database or transaction handle on the receiver in place. |
| `Filter` | `Filter(expr Expression) QuerySet[T]` | Clones and appends `expr` to `WHERE`; defers resolution errors. |
| `Exclude` | `Exclude(expr Expression) QuerySet[T]` | Clones and appends `NOT (expr)` to `WHERE`; defers resolution errors. |
| `OrderBy` | `OrderBy(fields ...any) QuerySet[T]` | Clones and appends ordering terms, overriding `Meta.OrderBy`. |
| `Reverse` | `Reverse() QuerySet[T]` | Clones and flips `ASC`/`DESC` on active ordering (or `Meta.OrderBy`). |
| `Limit` | `Limit(n int) QuerySet[T]` | Clones and sets `LIMIT n`; ignored by aggregate and write terminals. |
| `Offset` | `Offset(n int) QuerySet[T]` | Clones and sets `OFFSET n` (see SQLite note below). |
| `Distinct` | `Distinct(fields ...any) QuerySet[T]` | Clones and enables `SELECT DISTINCT` across the projection. |

Notes:

- `Filter` and `Exclude` defer expression resolution errors until execution.
- `OrderBy` accepts typed `OrderFieldExpr`, `Asc`/`Desc`, `Field`, or `"-col"` strings.
- `Reverse` flips `Meta.OrderBy` when no explicit `OrderBy` was set.
- `Limit` is ignored by `Count`, `Exists`, `AggregateValues`, `Update`, and `Delete`.
- `Offset` emits `LIMIT -1 OFFSET n` on SQLite when no limit is set.
- `Distinct` does not emit PostgreSQL `DISTINCT ON`.

## Field selection, relations, and annotations

| Method | Signature | Behavior |
| --- | --- | --- |
| `Select` | `Select(fields ...any) QuerySet[T]` | Clones and restricts the `SELECT` column list to the given fields. |
| `Only` | `Only(fields ...any) QuerySet[T]` | Clones and restricts the `SELECT` column list; overrides `Defer`. |
| `Defer` | `Defer(fields ...any) QuerySet[T]` | Clones and omits listed columns from `SELECT` (never defers PK). |
| `SelectRelated` | `SelectRelated(relations ...any) QuerySet[T]` | Clones and adds single-valued `LEFT OUTER JOIN` relations. |
| `PrefetchRelated` | `PrefetchRelated(relations ...any) QuerySet[T]` | Clones and registers relations for batched `IN` queries after `All`. |
| `Annotate` | `Annotate(anns ...AnnotationExpr) QuerySet[T]` | Clones and appends computed annotations for `Values`/`ValuesList`. |
| `Aggregate` | `Aggregate(aggs ...Aggregate) QuerySet[T]` | Clones and sets a deferred `NotImplemented` error for row queries. |
| `Values` | `Values(fields ...any) ValuesQuerySet[T]` | Returns a projection queryset yielding `map[string]interface{}` rows. |
| `ValuesList` | `ValuesList(fields ...any) ValuesListQuerySet[T]` | Returns a projection queryset yielding `[]interface{}` tuples. |

Notes:

- `Defer` never defers the primary key; an empty call clears deferred fields.
- `SelectRelated` skips unknown relations.
- `PrefetchRelated` supports forward foreign-key and many-to-many relations.
- `Annotate` accepts `NewAnnotation` and `NewExpressionAnnotation`, exposed via `Values` and `ValuesList`.
- `Aggregate` is unsupported on row queries; use `orm.AggregateValues(ctx, qs, aggs...)` instead.
- `Values` exposes `All`, `Get`, and `First`. `ValuesList` exposes `All`, `Get`, `First`, and `Flat` (for a single field).

For typed struct projections, call the package function `orm.Project[T, P](qs).All(ctx)` instead of a method on `QuerySet[T]`.

## Terminal reads

| Method | Signature | Behavior |
| --- | --- | --- |
| `All` | `All(ctx context.Context) ([]*T, error)` | Runs `SELECT`, scans into `[]*T`, and runs `PrefetchRelated` batches. |
| `Get` | `Get(ctx context.Context) (*T, error)` | Fetches up to 2 rows; errors on 0 (`NotFoundError`) or >1 rows. |
| `First` | `First(ctx context.Context) (*T, error)` | Runs `LIMIT 1` (PK order if unordered); returns `(nil, nil)` if empty. |
| `Last` | `Last(ctx context.Context) (*T, error)` | Reverses ordering (PK if unordered), `LIMIT 1`; `NotFoundError` if empty. |
| `Count` | `Count(ctx context.Context) (int64, error)` | Returns matching row count, ignoring `Limit` and `Offset`. |
| `Exists` | `Exists(ctx context.Context) (bool, error)` | Runs `SELECT 1 ... LIMIT 1`, ignoring `Limit` and `Offset`. |

## Writes and set operations

| Method | Signature | Behavior |
| --- | --- | --- |
| `Update` | `Update(ctx context.Context, updates UpdateMap) (int64, error)` | Runs one `UPDATE` across matching rows; skips model hooks. |
| `UpdateBuilder` | `UpdateBuilder() (*UpdateBuilder[T], error)` | Returns a fluent builder for expression-based updates. |
| `BulkUpdate` | `BulkUpdate(ctx context.Context, updates []UpdateMap) error` | Runs each `UpdateMap` sequentially against the queryset's `WHERE`. |
| `Delete` | `Delete(ctx context.Context) (int64, error)` | Runs one `DELETE` across matching rows; skips model hooks. |
| `Union` | `Union(other QuerySet[T]) QuerySet[T]` | Clones and records a deferred `NotImplemented` error. |
| `Intersection` | `Intersection(other QuerySet[T]) QuerySet[T]` | Clones and records a deferred `NotImplemented` error. |
| `Difference` | `Difference(other QuerySet[T]) QuerySet[T]` | Clones and records a deferred `NotImplemented` error. |

Notes:

- `Update` and `Delete` reject related-field filters, ignore `OrderBy`/`Limit`/`Offset`, and skip model hooks.
- `UpdateBuilder` provides `Set`, `SetExpr`, `SetField`, `Increment`, `Decrement`, `orm.SetFieldValue`, and `Execute(ctx)`.
- `BulkUpdate` runs inside a transaction when bound to `*db.DB` or `*sql.DB`.

## See also

- [Querying and writes](../querying.md): examples, lookups, relations, aggregates, and projections
- [Manager reference](./manager.md): single-record CRUD and queryset constructors
- [Transactions](../transactions.md): running querysets inside `WithTx`
