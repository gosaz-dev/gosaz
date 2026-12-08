---
title: QuerySet reference
description: Lookup reference for every exported method on orm.QuerySet[T], ValuesQuerySet[T], ValuesListQuerySet[T], and UpdateBuilder[T].
---

# QuerySet reference

`orm.QuerySet[T]` is the lazy query interface in `github.com/gosaz-dev/gosaz/orm`. Fluent modifiers clone the queryset and carry deferred validation errors to execution; `SetDB` mutates the receiver in place. Construct a queryset from a manager (`Manager.QuerySet()`) or with `orm.NewQuerySet[T](tableName)`.

## Connection, filtering, and ordering

| Method | Signature | Behavior |
| --- | --- | --- |
| `SetDB` | `SetDB(db interface{}) QuerySet[T]` | Sets the database or transaction handle on the receiver in place. |
| `Filter` | `Filter(expr Expression) QuerySet[T]` | Clones and appends `expr` to `WHERE`; defers expression resolution errors until execution. |
| `Exclude` | `Exclude(expr Expression) QuerySet[T]` | Clones and appends `NOT (expr)` to `WHERE`; defers resolution errors until execution. |
| `OrderBy` | `OrderBy(fields ...any) QuerySet[T]` | Clones and appends ordering terms (typed `OrderFieldExpr`, `Asc`/`Desc`, `Field`, or `"-col"` string), overriding `Meta.OrderBy`. |
| `Reverse` | `Reverse() QuerySet[T]` | Clones and flips `ASC`/`DESC` on active ordering (or on `Meta.OrderBy` if no explicit `OrderBy` was set). |
| `Limit` | `Limit(n int) QuerySet[T]` | Clones and sets `LIMIT n`. Ignored by `Count`, `Exists`, `AggregateValues`, `Update`, and `Delete`. |
| `Offset` | `Offset(n int) QuerySet[T]` | Clones and sets `OFFSET n` (emits `LIMIT -1 OFFSET n` on SQLite when no limit is set). |
| `Distinct` | `Distinct(fields ...any) QuerySet[T]` | Clones and enables `SELECT DISTINCT` across the projection (does not emit PostgreSQL `DISTINCT ON`). |

## Field selection, relations, and annotations

| Method | Signature | Behavior |
| --- | --- | --- |
| `Select` | `Select(fields ...any) QuerySet[T]` | Clones and restricts the `SELECT` column list to the given fields. |
| `Only` | `Only(fields ...any) QuerySet[T]` | Clones and restricts the `SELECT` column list; takes precedence over `Defer`. |
| `Defer` | `Defer(fields ...any) QuerySet[T]` | Clones and omits listed columns from `SELECT` (primary key is never deferred; empty call clears deferred fields). |
| `SelectRelated` | `SelectRelated(relations ...any) QuerySet[T]` | Clones and adds direct single-valued `LEFT OUTER JOIN` relations; unknown relations are skipped. |
| `PrefetchRelated` | `PrefetchRelated(relations ...any) QuerySet[T]` | Clones and registers forward foreign-key or many-to-many relations for batched `IN` queries after `All`. |
| `Annotate` | `Annotate(anns ...AnnotationExpr) QuerySet[T]` | Clones and appends computed annotations (`NewAnnotation`, `NewExpressionAnnotation`); exposed via `Values` and `ValuesList`. |
| `Aggregate` | `Aggregate(aggs ...Aggregate) QuerySet[T]` | Clones and sets a deferred `NotImplemented` error for row queries; use `orm.AggregateValues(ctx, qs, aggs...)` instead. |
| `Values` | `Values(fields ...any) ValuesQuerySet[T]` | Returns a projection queryset yielding `map[string]interface{}` rows (`All`, `Get`, `First`). |
| `ValuesList` | `ValuesList(fields ...any) ValuesListQuerySet[T]` | Returns a projection queryset yielding `[]interface{}` tuples (`All`, `Get`, `First`, and `Flat` for a single field). |

For typed struct projections, call the package function `orm.Project[T, P](qs).All(ctx)` instead of a method on `QuerySet[T]`.

## Terminal reads

| Method | Signature | Behavior |
| --- | --- | --- |
| `All` | `All(ctx context.Context) ([]*T, error)` | Runs the `SELECT` query, scans rows into `[]*T`, and executes any `PrefetchRelated` batches. |
| `Get` | `Get(ctx context.Context) (*T, error)` | Fetches up to 2 rows and returns the match; errors on 0 rows (`NotFoundError`) or more than 1 row. |
| `First` | `First(ctx context.Context) (*T, error)` | Orders by primary key if unordered, runs `LIMIT 1`, and returns `(nil, nil)` when no rows match. |
| `Last` | `Last(ctx context.Context) (*T, error)` | Orders by primary key if unordered, reverses ordering, runs `LIMIT 1`, and returns `NotFoundError` when empty. |
| `Count` | `Count(ctx context.Context) (int64, error)` | Returns the count of matching rows, ignoring `Limit` and `Offset`. |
| `Exists` | `Exists(ctx context.Context) (bool, error)` | Runs `SELECT 1 ... LIMIT 1` and returns whether at least one matching row exists, ignoring `Limit` and `Offset`. |

## Writes and set operations

| Method | Signature | Behavior |
| --- | --- | --- |
| `Update` | `Update(ctx context.Context, updates UpdateMap) (int64, error)` | Runs one `UPDATE` across matching rows; rejects related-field filters, ignores `OrderBy`/`Limit`/`Offset`, and skips model hooks. |
| `UpdateBuilder` | `UpdateBuilder() (*UpdateBuilder[T], error)` | Returns a builder with `Set`, `SetExpr`, `SetField`, `Increment`, `Decrement`, `orm.SetFieldValue`, and `Execute(ctx)`. |
| `BulkUpdate` | `BulkUpdate(ctx context.Context, updates []UpdateMap) error` | Runs each `UpdateMap` sequentially against the queryset's `WHERE` clause inside a transaction when bound to `*db.DB` or `*sql.DB`. |
| `Delete` | `Delete(ctx context.Context) (int64, error)` | Runs one `DELETE` across matching rows; rejects related-field filters, ignores `OrderBy`/`Limit`/`Offset`, and skips model hooks. |
| `Union` | `Union(other QuerySet[T]) QuerySet[T]` | Clones and records a deferred `NotImplemented` error. |
| `Intersection` | `Intersection(other QuerySet[T]) QuerySet[T]` | Clones and records a deferred `NotImplemented` error. |
| `Difference` | `Difference(other QuerySet[T]) QuerySet[T]` | Clones and records a deferred `NotImplemented` error. |

## See also

- [Querying and writes](../querying.md): examples, lookups, relations, aggregates, and projections
- [Manager reference](./manager.md): single-record CRUD and queryset constructors
- [Transactions](../transactions.md): running querysets inside `WithTx`
