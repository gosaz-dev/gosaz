---
title: Go ORM Manager API reference
sidebar_label: Manager reference
description: Lookup reference for every exported constructor and method on orm.Manager[T], including CRUD writes, raw SQL, and custom manager embedding.
keywords: [go orm manager, orm manager reference, gosaz manager methods]
---

# Manager reference

`orm.Manager[T]` in `github.com/gosaz-dev/gosaz/orm` is the table gateway for model `T`. Codegen declares a package-level manager (`<Model>Objects`) in `gen.go` for each model.

## Constructors

| Function | Signature | Behavior |
| --- | --- | --- |
| `NewManager` | `NewManager[T any](tableName string) (*Manager[T], error)` | Creates a manager using the ORM default database. |
| `MustNewManager` | `MustNewManager[T any](tableName string) *Manager[T]` | Calls `NewManager` and panics on schema error. |
| `NewManagerWithDB` | `NewManagerWithDB[T any](tableName string, db *db.DB) (*Manager[T], error)` | Creates a manager bound to `db`; errors if `db` is nil. |

`NewManager` uses `orm.SetDefaultDB` and defaults `tableName` to the model schema's table name when empty. `NewManagerWithDB` returns `ConfigurationError` if `db` is nil.

## Connection and transaction binding

| Method | Signature | Behavior |
| --- | --- | --- |
| `SetDB` | `SetDB(database *db.DB)` | Binds this shared manager to `database` (`nil` uses default). |
| `WithDB` | `WithDB(database *db.DB) *Manager[T]` | Returns a copy bound to `database` (`nil` uses default). |
| `WithTx` | `WithTx(tx *db.Tx) *Manager[T]` | Returns a shallow copy bound to `tx`. |
| `Database` | `Database() *db.DB` | Returns the bound `*db.DB`, falling back to `orm.DefaultDB()`. |

`SetDB` mutates the receiver for every caller; `WithDB` leaves the receiver unchanged. A manager from `WithTx` runs CRUD, spawned querysets, `RawQuery`, and `RawExec` on that transaction. `Database` returns `nil` when bound to a transaction or when no database is available.

A query resolves its handle in this order: the transaction from `WithTx`, then the database from `SetDB` or `WithDB`, then `orm.DefaultDB()`. With none of them it fails with a `ConfigurationError` that names the model and table.

| Function | Signature | Behavior |
| --- | --- | --- |
| `orm.SetDefaultDB` | `SetDefaultDB(database *db.DB)` | Sets the process-wide default database (`nil` clears it). |
| `orm.DefaultDB` | `DefaultDB() *db.DB` | Returns the default database, or `nil`. |

`server.NewServer` calls `orm.SetDefaultDB` when configured with `server.WithDatabase`.

## Single-record CRUD and bulk insert

| Method | Signature | Behavior |
| --- | --- | --- |
| `New` | `New() (*T, error)` | Allocates `*T` and applies compatible Go schema defaults. |
| `Create` | `Create(ctx context.Context, instance *T) error` | Runs hooks and validation, inserts, populates PK, runs after-hooks. |
| `Get` | `Get(ctx context.Context, id int64) (*T, error)` | Fetches one row by primary key; `NotFoundError` if missing. |
| `Update` | `Update(ctx context.Context, instance *T) error` | Requires non-zero ID; refreshes `AutoNow`, validates, updates. |
| `Save` | `Save(ctx context.Context, instance *T) error` | Calls `Update` if ID is non-zero, or `Create` if ID is zero. |
| `Delete` | `Delete(ctx context.Context, instance *T) error` | Requires non-zero ID; runs hooks and `DELETE`. |
| `UpdateFields` | `UpdateFields(ctx context.Context, id int64, updates UpdateMap) error` | Updates named fields for one ID; skips model hooks. |
| `BulkCreate` | `BulkCreate(ctx context.Context, instances []*T) error` | Validates, runs multi-row `INSERT`, populates IDs, runs hooks. |

Notes:

- `New` applies defaults via `ApplyDefaults` and skips recognized SQL-function defaults.
- `Create` runs `BeforeCreate`, `BeforeSave`, validation/clean (unless pre-validated), `INSERT`, populates the integer PK on `instance`, then runs `AfterCreate` and `AfterSave`.
- `Update` runs `BeforeUpdate`, `BeforeSave`, refreshes `AutoNow` on `instance`, validates, runs `UPDATE`, then runs `AfterUpdate` and `AfterSave`.
- `Delete` runs `BeforeDelete`, `DELETE`, and `AfterDelete`; returns `NotFoundError` if no row was deleted.
- `UpdateFields` updates via `UpdateBuilder` and refreshes omitted `AutoNow` fields without running model hooks.
- `BulkCreate` runs before-hooks and validation, inserts in one multi-row `INSERT` (or per-row if the first row has only default columns), populates IDs, then runs after-hooks. It has no batch-size argument.

## QuerySet shortcuts and raw SQL

| Method | Signature | Behavior |
| --- | --- | --- |
| `QuerySet` | `QuerySet() QuerySet[T]` | Returns a fresh queryset with the manager's DB or tx handle. |
| `All` | `All(ctx context.Context) ([]*T, error)` | Executes `QuerySet().All(ctx)`. |
| `Count` | `Count(ctx context.Context) (int64, error)` | Executes `QuerySet().Count(ctx)`. |
| `Filter` | `Filter(expr Expression) (QuerySet[T], error)` | Spawns a queryset and applies `Filter(expr)`. |
| `Exclude` | `Exclude(expr Expression) QuerySet[T]` | Spawns a queryset and applies `Exclude(expr)`. |
| `OrderBy` | `OrderBy(fields ...any) QuerySet[T]` | Spawns a queryset and applies `OrderBy(fields...)`. |
| `SelectRelated` | `SelectRelated(relations ...any) QuerySet[T]` | Spawns a queryset and applies `SelectRelated(relations...)`. |
| `RawQuery` | `RawQuery(ctx context.Context, query string, args ...any) (*sql.Rows, error)` | Runs parameterized SQL on the active `*db.DB` or `*db.Tx`. |
| `RawExec` | `RawExec(ctx context.Context, query string, args ...any) (sql.Result, error)` | Runs a parameterized SQL statement on `*db.DB` or `*db.Tx`. |

Notes:

- `QuerySet` respects `Meta.OrderBy` on evaluation.
- `Filter` still defers expression resolution errors on the returned queryset.
- `RawQuery` and `RawExec` rebind `$1, $2, ...` placeholders for the active dialect.

## Metadata and type erasure

| Method | Signature | Behavior |
| --- | --- | --- |
| `GetModelSchema` | `GetModelSchema() *ModelSchema` | Returns the cached `*ModelSchema` for `T`. |
| `FieldAccessor` | `FieldAccessor() (*FieldAccessor[T], error)` | Returns a dynamic field accessor for `T`. |
| `GetFieldAccessor` | `GetFieldAccessor() (*FieldAccessor[T], error)` | Deprecated alias for `FieldAccessor()`. |
| `Erase` | `Erase() ErasedManager` | Returns a type-erased `ErasedManager` adapter for generic code. |

`Erase` is used by generic framework code such as admin and API internals.

## Custom managers

Embed `*orm.Manager[T]` in a struct to add reusable domain query methods:

```go
type CustomProductManager struct {
	*orm.Manager[Product]
}

func (m *CustomProductManager) InStockOnly() (orm.QuerySet[Product], error) {
	p := ProductFields
	return m.Filter(orm.And(p.InStock.Eq(true), p.Stock.Gt(0)))
}
```

## See also

- [Querying and writes](../querying.md): lookups, relations, aggregates, and bulk operations
- [QuerySet reference](./queryset.md): every exported `QuerySet[T]` method
- [Transactions](../transactions.md): `WithTx`, savepoints, and hook timing
- [Model lifecycle](../lifecycle.md): hook order, `Clean`, and defaults
