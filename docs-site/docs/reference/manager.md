---
title: Manager reference
description: Lookup reference for every exported constructor and method on orm.Manager[T], plus custom manager embedding.
---

# Manager reference

`orm.Manager[T]` in `github.com/gosaz-dev/gosaz/orm` is the table gateway for model `T`. Codegen declares a package-level manager (`<Model>Objects`) in `gen.go` for each model.

## Constructors

| Function | Signature | Behavior |
| --- | --- | --- |
| `NewManager` | `NewManager[T any](tableName string) (*Manager[T], error)` | Creates a manager for `T` that uses the ORM default database (`orm.SetDefaultDB`); defaults `tableName` to the model schema's table name when empty. |
| `MustNewManager` | `MustNewManager[T any](tableName string) *Manager[T]` | Calls `NewManager` and panics on schema error. |
| `NewManagerWithDB` | `NewManagerWithDB[T any](tableName string, db *db.DB) (*Manager[T], error)` | Creates a manager already bound to `db`; returns `ConfigurationError` if `db` is nil. |

## Connection and transaction binding

| Method | Signature | Behavior |
| --- | --- | --- |
| `SetDB` | `SetDB(database *db.DB)` | Binds this shared manager to `database` for every caller; `SetDB(nil)` returns it to the default database. |
| `WithDB` | `WithDB(database *db.DB) *Manager[T]` | Returns a copy bound to `database`, leaving the receiver unchanged; `WithDB(nil)` returns a copy that uses the default. |
| `WithTx` | `WithTx(tx *db.Tx) *Manager[T]` | Returns a shallow copy bound to `tx`; CRUD, spawned querysets, `RawQuery`, and `RawExec` run on that transaction. |
| `Database` | `Database() *db.DB` | Returns the bound `*db.DB`, falling back to `orm.DefaultDB()`; `nil` when bound to a transaction or when no database is available. |

A query resolves its handle in this order: the transaction from `WithTx`, then the database from `SetDB` or `WithDB`, then `orm.DefaultDB()`. With none of them it fails with a `ConfigurationError` that names the model and table.

| Function | Signature | Behavior |
| --- | --- | --- |
| `orm.SetDefaultDB` | `SetDefaultDB(database *db.DB)` | Sets the process-wide default database; `nil` clears it. `server.NewServer` calls it for `server.WithDatabase`. |
| `orm.DefaultDB` | `DefaultDB() *db.DB` | Returns the default database, or `nil`. |

## Single-record CRUD and bulk insert

| Method | Signature | Behavior |
| --- | --- | --- |
| `New` | `New() (*T, error)` | Allocates `*T` and applies compatible Go schema defaults via `ApplyDefaults` (skips recognized SQL-function defaults). |
| `Create` | `Create(ctx context.Context, instance *T) error` | Runs `BeforeCreate`, `BeforeSave`, validation/clean (unless pre-validated), `INSERT`, populates the integer PK on `instance`, then runs `AfterCreate` and `AfterSave`. |
| `Get` | `Get(ctx context.Context, id int64) (*T, error)` | Fetches one row by primary key; returns `NotFoundError` if missing. |
| `Update` | `Update(ctx context.Context, instance *T) error` | Requires non-zero ID; runs `BeforeUpdate`, `BeforeSave`, refreshes `AutoNow` on `instance`, validates, runs `UPDATE`, then runs `AfterUpdate` and `AfterSave`. |
| `Save` | `Save(ctx context.Context, instance *T) error` | Calls `Update` when `instance` has a non-zero ID, or `Create` when ID is zero. |
| `Delete` | `Delete(ctx context.Context, instance *T) error` | Requires non-zero ID; runs `BeforeDelete`, `DELETE`, and `AfterDelete`. Returns `NotFoundError` if no row was deleted. |
| `UpdateFields` | `UpdateFields(ctx context.Context, id int64, updates UpdateMap) error` | Updates named fields for one ID via `UpdateBuilder` and refreshes omitted `AutoNow` fields; does not run model hooks. |
| `BulkCreate` | `BulkCreate(ctx context.Context, instances []*T) error` | Runs before-hooks and validation, inserts in one multi-row `INSERT` (or per-row if the first row has only default columns), populates IDs, then runs after-hooks. Has no batch-size argument. |

## QuerySet shortcuts and raw SQL

| Method | Signature | Behavior |
| --- | --- | --- |
| `QuerySet` | `QuerySet() QuerySet[T]` | Returns a fresh queryset carrying the manager's DB or transaction handle (subject to `Meta.OrderBy` on evaluation). |
| `All` | `All(ctx context.Context) ([]*T, error)` | Executes `QuerySet().All(ctx)`. |
| `Count` | `Count(ctx context.Context) (int64, error)` | Executes `QuerySet().Count(ctx)`. |
| `Filter` | `Filter(expr Expression) (QuerySet[T], error)` | Spawns a queryset and applies `Filter(expr)`; expression resolution errors are still deferred on the returned queryset. |
| `Exclude` | `Exclude(expr Expression) QuerySet[T]` | Spawns a queryset and applies `Exclude(expr)`. |
| `OrderBy` | `OrderBy(fields ...any) QuerySet[T]` | Spawns a queryset and applies `OrderBy(fields...)`. |
| `SelectRelated` | `SelectRelated(relations ...any) QuerySet[T]` | Spawns a queryset and applies `SelectRelated(relations...)`. |
| `RawQuery` | `RawQuery(ctx context.Context, query string, args ...any) (*sql.Rows, error)` | Executes parameterized SQL on the manager's active `*db.DB` or `*db.Tx`, rebinding `$1, $2, ...` for its dialect. |
| `RawExec` | `RawExec(ctx context.Context, query string, args ...any) (sql.Result, error)` | Executes a parameterized SQL statement on the manager's active `*db.DB` or `*db.Tx`, rebinding `$1, $2, ...` for its dialect. |

## Metadata and type erasure

| Method | Signature | Behavior |
| --- | --- | --- |
| `GetModelSchema` | `GetModelSchema() *ModelSchema` | Returns the cached `*ModelSchema` for `T`. |
| `FieldAccessor` | `FieldAccessor() (*FieldAccessor[T], error)` | Returns a dynamic field accessor for `T`. |
| `GetFieldAccessor` | `GetFieldAccessor() (*FieldAccessor[T], error)` | Deprecated alias for `FieldAccessor()`. |
| `Erase` | `Erase() ErasedManager` | Returns a type-erased `ErasedManager` adapter for generic framework code (such as admin or API internals). |

## Custom managers

Embed `*orm.Manager[T]` in a struct to add reusable domain query methods:

```go
type CustomProductManager struct {
	*orm.Manager[Product]
}

func (m *CustomProductManager) InStockOnly() (orm.QuerySet[Product], error) {
	p := ProductFieldsInstance
	return m.Filter(orm.And(p.InStock.Eq(true), p.Stock.Gt(0)))
}
```

## See also

- [Querying and writes](../querying.md): lookups, relations, aggregates, and bulk operations
- [QuerySet reference](./queryset.md): every exported `QuerySet[T]` method
- [Transactions](../transactions.md): `WithTx`, savepoints, and hook timing
- [Model lifecycle](../lifecycle.md): hook order, `Clean`, and defaults
