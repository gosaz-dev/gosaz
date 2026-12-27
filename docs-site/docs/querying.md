---
title: Go ORM querying, filters, and writes
sidebar_label: Querying and writes
description: Query and mutate Go models with typed ORM managers, immutable querysets, compile-time lookups, SelectRelated, PrefetchRelated, aggregates, and raw SQL.
keywords: [go orm, golang orm, typed go queryset, go postgresql query builder, gosaz orm]
---

# Querying and writes

Every generated model exposes a package-level `orm.Manager[T]` (for example `catalog.ProductObjects`) and a struct of typed `orm.ModelField[M, V]` accessors (`catalog.ProductFields`). Managers handle single-record CRUD and spawn `orm.QuerySet[T]` values for filtered reads, projections, aggregates, and set-based writes.

Managers run on the ORM's default database, which `server.WithDatabase(database)` or `orm.SetDefaultDB(database)` sets at startup. To use another database, take a bound copy with `WithDB(database)` or construct one with `orm.NewManagerWithDB[T](tableName, database)`. A QuerySet picks its connection when you create it (transaction, then bound database, then default), so build querysets after startup wiring and don't keep one across `orm.SetDefaultDB` calls. See [Choosing a database](./models.md#choosing-a-database).

## Managers and querysets

QuerySets are lazy. Calling `Filter`, `Exclude`, `OrderBy`, `Reverse`, `Limit`, `Offset`, `Distinct`, `Select`, `Only`, `Defer`, `SelectRelated`, `PrefetchRelated`, or `Annotate` does not run SQL until you call a terminal method (`All`, `Get`, `First`, `Last`, `Count`, `Exists`, `Update`, `BulkUpdate`, or `Delete`).

Each fluent modifier clones the QuerySet state, so you can branch a base query without mutating it. (`SetDB` is the exception: it mutates the receiver in place.)

```go
p := catalog.ProductFields
activeProducts, err := catalog.ProductObjects.Filter(p.IsActive.Eq(true))
if err != nil {
	return err
}

budgetItems, err := activeProducts.
	Filter(p.Price.Lte(25.00)).
	OrderBy(p.Price.Asc()).
	Limit(10).
	All(ctx)

premiumItems, err := activeProducts.
	Filter(p.Price.Gte(500.00)).
	All(ctx)
```

`Manager.Filter` returns `(QuerySet[T], error)`, while `QuerySet.Filter` and `QuerySet.Exclude` return a cloned `QuerySet[T]` and defer expression resolution errors until execution. Always check the error returned by the terminal call even when `Manager.Filter` succeeded.

`QuerySet.Get(ctx)` requires exactly one match and returns an error on zero or multiple rows; use `Manager.Get(ctx, id)` for primary-key lookup. `First(ctx)` returns `(nil, nil)` when no rows match, while `Last(ctx)` returns a not-found error on an empty set. Both `First` and `Last` fall back to primary-key ordering when no explicit `OrderBy` or `Meta.OrderBy` is set.

`Count(ctx)` and `Exists(ctx)` ignore `Limit` and `Offset`. A queryset with `Limit(0)` still returns the full matching count and `true` from `Exists`.

## Lookups and expressions

Generated `orm.Field[T]` values check comparison types at compile time and bind all values as SQL parameters.

| Method | SQL | Notes |
| --- | --- | --- |
| `Eq`, `Ne`, `Gt`, `Gte`, `Lt`, `Lte` | `=`, `!=`, `>`, `>=`, `<`, `<=` | Available on every `Field[T]` |
| `In(vals...)`, `NotIn(vals...)` | `IN (...)`, `NOT IN (...)` | Empty argument list emits `1=0` (`In`) or `1=1` (`NotIn`); pass slices with `vals...` |
| `Range(min, max)` | `BETWEEN` | Inclusive range on `Field[T]` |
| `Contains`, `StartsWith`, `EndsWith` | `LIKE` | `Field[string]` only |
| `IExact`, `IContains`, `IStartsWith`, `IEndsWith` | PostgreSQL `ILIKE`; SQLite `LOWER(col) LIKE LOWER(?)` | `Field[string]` only |
| `IsNull`, `IsNotNull` | `IS NULL`, `IS NOT NULL` | No arguments |

When a field name is chosen at runtime, use `orm.F(fieldPath)` (a `FieldRef` with the same lookup methods except `IExact` and `Range`) or `orm.Where(field, op, value)`. Validate user-supplied field names against an allowlist before passing them to `orm.F` or `orm.Where`.

## Boolean logic and Q expressions

Combine expressions with `orm.And(...)`, `orm.Or(...)`, and `orm.Not(...)`, or build trees incrementally with `orm.NewQ(expr)`:

```go
p := catalog.ProductFields

// Functional composition
expr := orm.And(
	orm.Or(p.Price.Lt(50.00), p.Stock.Gt(0)),
	p.IsActive.Eq(true),
)

// Equivalent Q tree
q := orm.NewQ(p.Price.Lt(50.00)).
	Or(orm.NewQ(p.Stock.Gt(0))).
	And(orm.NewQ(p.IsActive.Eq(true)))

products, err := catalog.ProductObjects.QuerySet().Filter(q).All(ctx)
```

`q.And(other)`, `q.Or(other)`, and `q.Not()` each return a new `*orm.Q`. An empty `Q` emits `1=1`.

## Ordering and distinct

`OrderBy` accepts typed directions (`p.Price.Asc()`, `p.Price.Desc()`), `orm.Asc("price")` / `orm.Desc("price")`, `orm.Field[T]` (defaults to ascending), or strings with an optional `-` prefix (`"-price"`). Calling `OrderBy` overrides the model's `Meta.OrderBy`; repeated `OrderBy` calls append terms. `Reverse()` flips the direction of every active ordering term (or flips `Meta.OrderBy` if no explicit `OrderBy` was set).

Plain string names passed to `OrderBy` are not rejected against the model schema before SQL runs, so validate dynamic sort keys before calling `OrderBy`.

`Distinct()` emits `SELECT DISTINCT` across the selected columns on both PostgreSQL and SQLite. Passing field arguments does not emit PostgreSQL `DISTINCT ON`.

## Loading related records

Gosaz loads relations only when you ask for them. Accessing an unloaded relation struct field returns its Go zero value without raising an error.

`SelectRelated(relations...)` builds `LEFT OUTER JOIN` clauses for single-valued relations declared on the model (foreign keys and one-to-one). Each argument is resolved as a direct relation on the root model, not as a multi-hop path. Unknown relation names are silently skipped; relations without a resolvable foreign key column are skipped and logged once. To hydrate joined data, the model struct needs a matching destination field for the related struct.

```go
qs := catalog.ProductObjects.SelectRelated("Category").Filter(p.IsActive.Eq(true))
products, err := qs.All(ctx)
```

`PrefetchRelated(relations...)` runs separate batched queries (`WHERE ... IN (...)`) after the main query and assigns the related values in Go. It supports forward foreign keys and many-to-many relations. Reverse foreign-key collections are not dispatched by `PrefetchRelated`; query the child manager with a filter on the foreign-key column instead.

## Projections, Only, Defer, and Values

Limit the columns selected from the database with one of four mechanisms:

- `Only(fields...)` and `Select(fields...)` restrict the `SELECT` column list while still scanning into `*T`.
- `Defer(fields...)` omits listed columns from the `SELECT` list (they keep their Go zero values). The primary key is never deferred, unknown field names return an error at execution, and `Only` or `Select` takes precedence over `Defer`.
- `Values(fields...)` returns a `ValuesQuerySet[T]` whose `All`, `Get`, and `First` methods return `map[string]any` rows. `ValuesList(fields...)` returns `[][]any` tuples, plus `Flat(ctx)` when exactly one field is selected. Both accept model fields, related paths such as `"category__name"`, and annotation aliases.
- `orm.Project[T, P](qs)` scans directly into a custom Go struct `P`, matching exported fields by `db` tag or snake-cased field name:

```go
type ProductSummary struct {
	ID    int64   `db:"id"`
	Name  string  `db:"name"`
	Price float64 `db:"price"`
}

rows, err := orm.Project[catalog.Product, ProductSummary](
	catalog.ProductObjects.QuerySet().Filter(p.IsActive.Eq(true)),
).All(ctx)
```

`Annotate(anns...)` attaches computed expressions built with `orm.NewAnnotation` or `orm.NewExpressionAnnotation`. Annotation aliases are returned by `Values` and `ValuesList`; model struct scans discard aliases that do not match a mapped struct field.

## Aggregates and set operations

Run ungrouped scalar aggregates with `orm.AggregateValues(ctx, qs, aggs...)`. The supported constructors are `orm.Count`, `orm.Sum`, `orm.Avg`, `orm.Min`, and `orm.Max`. Each returns an `orm.Aggregate` struct whose public `Name` field sets the result map key (default `<func>_<field>`).

```go
qs, err := catalog.ProductObjects.Filter(p.IsActive.Eq(true))
if err != nil {
	return err
}

stats, err := orm.AggregateValues(ctx, qs,
	orm.Count("id"),
	orm.Avg("price"),
	orm.Max("price"),
	orm.Min("price"),
	orm.Sum("stock"),
)
```

`AggregateValues` ignores `OrderBy`, `Limit`, and `Offset`. `Sum` and `Avg` require numeric fields.

Do not chain `qs.Aggregate(...)` into a row query (`All`, `Get`, `First`, `Count`, `Exists`). Calling `qs.Aggregate(...)` records a deferred `NotImplemented` error (`QuerySet.Aggregate chained into a row query; use AggregateValues`) that fails when the queryset executes.

The following are not implemented and return `NotImplemented` errors:

- Grouped aggregates, `StdDev`, `Variance`, and custom functions registered via `orm.RegisterAggregate` when executed through `AggregateValues`.
- Aggregates across many-to-many relation paths.
- `QuerySet.Union`, `QuerySet.Intersection`, and `QuerySet.Difference`.

## Updates and deletes

Single-record writes go through `Manager`: `Create`, `Update`, `Save`, `Delete`, `UpdateFields`, and `BulkCreate`. `Create`, `Update`, `Save`, `Delete`, and `BulkCreate` run model hooks and validation; `UpdateFields` updates named columns for one ID and refreshes omitted `AutoNow` fields. `BulkCreate` uses one multi-row `INSERT` when columns match, and falls back to per-row inserts if the first row relies solely on database defaults. See [Model lifecycle](./lifecycle.md) for hook order and defaults.

Set-based writes run through `QuerySet` in one SQL statement and do not run model hooks or refresh `AutoNow` fields:

```go
// Map-based bulk update
affected, err := catalog.ProductObjects.QuerySet().
	Filter(p.Stock.Eq(0)).
	Update(ctx, orm.UpdateMap{"in_stock": false})

// Builder-based update with database-side arithmetic
ub, err := catalog.ProductObjects.QuerySet().
	Filter(p.IsActive.Eq(true)).
	UpdateBuilder()
if err != nil {
	return err
}
orm.SetFieldValue(ub, p.InStock, true)
affected, err = ub.Increment("stock", 10).Execute(ctx)

// Bulk delete
deleted, err := catalog.ProductObjects.QuerySet().
	Filter(p.Archived.Eq(true)).
	Delete(ctx)
```

`UpdateBuilder[T]` supports `Set`, `SetExpr`, `SetField`, `Increment`, `Decrement`, and the generic helper `orm.SetFieldValue(ub, field, value)`. Validation errors on builder methods are deferred until `Execute(ctx)`.

`QuerySet.BulkUpdate(ctx, updates)` applies a slice of `UpdateMap` values sequentially against the queryset's `WHERE` clause, wrapping them in a transaction when the queryset is bound to `*db.DB` or `*sql.DB`.

:::warning
`QuerySet.Update` and `QuerySet.Delete` reject filters on related fields and ignore `OrderBy`, `Limit`, and `Offset`. Calling either on an unfiltered queryset updates or deletes every row in the table.
:::

## Raw SQL

For SQL that does not fit the QuerySet API (window functions, recursive CTEs, full-text search, grouped aggregates), use `Manager.RawQuery` and `Manager.RawExec`. Both run on the manager's active `*db.DB` or `*db.Tx` and rebind `$1, $2, ...` placeholders for the connection's dialect:

```go
rows, err := catalog.ProductObjects.RawQuery(ctx,
	"SELECT id, name FROM products WHERE price > $1 ORDER BY price DESC",
	100.0,
)
if err != nil {
	return err
}
defer rows.Close()
```

You can also access the underlying `*sql.DB` embedded in `*db.DB` directly.

## Context and timeouts

Every terminal query, write, and raw SQL method accepts a `context.Context` and passes it to `database/sql` (`QueryContext`, `QueryRowContext`, `ExecContext`). Cancel queries or enforce per-operation deadlines with `context.WithTimeout` before calling the ORM method:

```go
qctx, cancel := context.WithTimeout(ctx, 2*time.Second)
defer cancel()

products, err := catalog.ProductObjects.QuerySet().
	Filter(p.IsActive.Eq(true)).
	All(qctx)
```

For connection pool limits (`WithMaxOpenConns`, `WithMaxIdleConns`, `WithConnMaxLifetime`, `WithConnMaxIdleTime`, `WithPoolConfig`) and runtime pool inspection (`PoolStats`), configure `*db.DB` when opening the connection or set the corresponding `database.*` keys in [Configuration](./configuration.md#database).

## Next

- [Transactions](./transactions.md): `WithTx`, savepoints, and hook timing inside transactions
- [QuerySet reference](./reference/queryset.md): every exported `QuerySet[T]` method and signature
- [Manager reference](./reference/manager.md): every exported `Manager[T]` method and custom managers
- [Filtering](./filtering.md): HTTP query parameter parsing with `FilterSet`
