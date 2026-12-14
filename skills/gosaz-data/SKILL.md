---
name: gosaz-data
description: Guides Gosaz v0.6.x data modeling, schema fields, relations, lifecycle hooks, saz generate codegen, ORM querying, transactions, FilterSet filtering, and SQL or Go migrations. Use when defining models, writing ORM queries, handling transactions or filters, or generating and applying migrations. Do NOT use for REST ViewSets and serializers (use gosaz-api), admin registration (use gosaz-admin), server or identity setup (use gosaz-server), or general project routing (use gosaz).
license: MIT
compatibility: Go 1.26.11+, github.com/gosaz-dev/gosaz v0.6.x
metadata:
  author: gosaz-dev
  version: "0.6.0"
---

# Data layer in Gosaz

Covers `schema`, `orm`, `db`, `filter`, `saz generate`, `saz makemigrations`, and `saz migrate`.

## Before you write code

- Declare a single integer primary key (`schema.Int64Field("id", schema.Primary(), schema.AutoIncrement())` is required for generated REST APIs unless `schema.Meta{API: false}` or `--no-api` is used; `orm.Manager` accepts any single integer primary key column name and takes `int64` in `Get`) and embed `<Model>Generated` in every model struct.
- Keep `Fields()`, `Relations()`, and `Meta()` to direct `schema.*` calls and static literals so `saz generate` (strict by default) and `saz makemigrations` parse them cleanly.
- Generated `<Model>Objects` managers use the ORM default database that `server.WithDatabase(database)` or `orm.SetDefaultDB(database)` sets. Don't add per-manager `SetDB` calls; use `WithDB(database)` for a bound copy when one call site needs another database.
- In multi-package apps, `saz makemigrations` scans `./app` (or `apps.dir` from config) by default so sibling tables are not diffed as `DROP TABLE`; override with `--models` if your apps live elsewhere.

## Models, fields, and relations

```go
type Product struct { ProductGenerated }

func (Product) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.Int64Field("category_id", schema.Required()),
		schema.StringField("name", schema.Required(), schema.MaxLength(200)),
		schema.BoolField("is_active", schema.Default(true)),
	}
}
```

- Functional builders only: use `schema.StringField(...)`, `schema.DecimalField(...)`, and `schema.TypedField[T](name, sqlType, opts...)`. Do not use fluent `.Build()` chains or deprecated `schema.RegisterFieldType`.
- `TypedField` rules: `T` must implement `driver.Valuer` and `*T` must implement `sql.Scanner`. With `schema.Required()`, `gen.go` emits `T`; otherwise it emits `*T`. Custom PostgreSQL types (`CREATE TYPE`, `CREATE DOMAIN`) belong in a handwritten SQL migration before the table migration.
- Foreign keys and one-to-one: declare both the column in `Fields()` (typed like the target's primary key, usually `schema.Int64Field`) and the matching `schema.ForeignKeyField` or `schema.OneToOneField` in `Relations()`. A missing column is an error in `saz generate` and `saz makemigrations`. `OneToOneField` does not emit `UNIQUE` automatically; add `schema.Unique()` on the column.
- Many-to-many: declare `schema.ManyToManyField` in `Relations()` only (no column in `Fields()`). `saz makemigrations` synthesizes the join table only when the target model is in the scanned set and no model already owns that table name.
- Defaults on `Create`: `Manager.Create` writes struct values as-is and does not apply `schema.Default(...)` at insert time. Call `<Model>Objects.New()` or `orm.ApplyDefaults(m)` to populate Go-side defaults before mutating fields.
- Generated ID field name: `<Model>Generated` exposes `id` as `Id` (not `ID`) unless your struct declares `ID`.

## Lifecycle hooks

Execution order on `Manager.Create` and `Manager.Update`:

1. `BeforeCreate` or `BeforeUpdate` (direct method, then `Hooks()`)
2. `BeforeSave` (direct method, then `Hooks()`)
3. `AutoNow` timestamp refresh (on `Update` only)
4. `Clean` (skipped when `orm.WithModelValidationCompleted(ctx)` is set by REST prevalidation), then `Validate()`, then schema constraint validation
5. SQL `INSERT` or `UPDATE` (if zero rows are affected on `Update`/`Delete`, returns `NotFound` and skips after-hooks)
6. `AfterCreate` or `AfterUpdate`, then `AfterSave`

- Bypass paths: `Manager.UpdateFields`, `QuerySet.Update`, `QuerySet.BulkUpdate`, and `QuerySet.Delete` do not run hooks (`UpdateFields` still refreshes omitted `AutoNow` columns).
- After-hook timing: `After*` hooks run right after SQL executes, before an enclosing `WithTx` commits. Run external notifications or webhooks after `WithTx` returns `nil`, or use `operation.Runner` (see `gosaz-server`).

## Querying, transactions, and filtering

- Immutability and errors: `QuerySet` modifiers clone state lazily. `Manager.Filter` returns `(QuerySet[T], error)`, whereas `QuerySet.Filter` defers expression errors until a terminal call (`All`, `Get`, `First`, `Last`, `Count`, `Exists`).
- Terminal quirks: `First(ctx)` returns `(nil, nil)` on an empty set, while `Last(ctx)` returns a not-found error. `Count` and `Exists` ignore `Limit` and `Offset`.
- Dynamic field names: validate user input against an allowlist before passing strings to `orm.F`, `orm.Where`, or `OrderBy`.
- Relations: `SelectRelated` builds direct single-valued `LEFT OUTER JOIN` clauses only (no nested paths) and requires a destination field on the struct. `PrefetchRelated` supports forward FKs and many-to-many; reverse FK prefetching is not implemented.
- Aggregates and unsupported DSL: use `orm.AggregateValues(ctx, qs, orm.Count("id"), ...)` for ungrouped scalar aggregates (`Count`, `Sum`, `Avg`, `Min`, `Max`). Chaining `qs.Aggregate(...)`, grouped aggregates, `StdDev`/`Variance`, `orm.RegisterAggregate`, M2M aggregates, `Union`, `Intersection`, and `Difference` return `NotImplemented`.
- Transactions: wrap multi-step writes in `database.WithTx(ctx, func(tx *db.Tx) error { ... })` and bind every manager with `Manager.WithTx(tx)`. Unbound managers run outside the transaction. Do not reuse a tx-bound manager after `WithTx` returns. Use `tx.CreateSavepoint(name)` for partial rollback instead of nesting `WithTx`.
- `filter.FilterSet`: `filter.DefaultSecurityConfig()` sets `AllowAllFields: false`. `ApplyAST` checks complexity limits (`MaxJoinDepth`, `MaxConditions`, `MaxORBranches`) but does not enforce `AllowedFields` or `AllowedLookups`.

## Codegen and migrations

- `saz generate [app | app.Model ...]`: scans `./app` (or `apps.dir`) recursively, updates `gen.go`, scaffolds `api.go` (unless `--no-api` or `Meta{API: false}`), and syncs `app/routes_gen.go`. Strict mode is on by default; unchanged files are not rewritten; pass `--check` in CI. Never edit `gen.go` or `routes_gen.go`.
- `saz makemigrations [name] --with-down`: diffs ASTs under `./app` (or `apps.dir` / `--models`) against replayed `.sql` files. Confirm column renames with `--rename table.old:new` or `--no-rename`. Use `--go` for Go data backfills (`runner.NewGoMigration` or `runner.NewGoBatchMigration`) and keep DDL in `.sql` files.
- `saz migrate up`: runs four streams in order: framework (`gosaz_framework_migrations`), optional identity (`gosaz_identity_migrations`, only when `identity.enabled` is true or `--identity` is passed), audit (`gosaz_audit_migrations`), and app (`gosaz_migrations`). Blocks destructive SQL unless `--allow-destructive` is passed.
- Rollback and recovery: use `saz migrate rollback` (there is no `saz migrate down`); it reverts app migrations only and requires `-- gosaz:down`. For failed `-- gosaz:txmode none` runs, resolve dirty state with `saz migrate recover --version <n> --mark-applied` or `--delete-failed`, then `saz migrate recover --verify`.
- SQLite limits: SQLite migration apply is experimental and rejects `-- gosaz:txmode none`.
- Go migrations delegation: when `./migrations` has `.go` files beyond `registry.go`, `saz migrate` delegates to `go run <app-cmd> migrate ...`; wire `appcli.Handle(cfg, migrations.Source(), os.Args[1:])` in `cmd/server/main.go`.

## Docs

- [Define models](https://gosaz-dev.github.io/gosaz/docs/models)
- [Relations](https://gosaz-dev.github.io/gosaz/docs/relations)
- [Code generation](https://gosaz-dev.github.io/gosaz/docs/codegen)
- [Model lifecycle and hooks](https://gosaz-dev.github.io/gosaz/docs/lifecycle)
- [Querying and writes](https://gosaz-dev.github.io/gosaz/docs/querying)
- [Transactions](https://gosaz-dev.github.io/gosaz/docs/transactions)
- [Filtering](https://gosaz-dev.github.io/gosaz/docs/filtering)
- [Migrations](https://gosaz-dev.github.io/gosaz/docs/migrations)
- [Field reference](https://gosaz-dev.github.io/gosaz/docs/reference/fields)
- [Manager reference](https://gosaz-dev.github.io/gosaz/docs/reference/manager)
- [QuerySet reference](https://gosaz-dev.github.io/gosaz/docs/reference/queryset)
