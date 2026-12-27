---
title: Testing Go apps with SQLite and PostgreSQL
sidebar_label: Testing Gosaz applications
description: Open isolated SQLite or PostgreSQL test databases in Go, apply migrations in tests, build model helpers, and isolate writes with rollback transactions.
keywords: [testing go web apps, go database testing, postgresql test rollback go, gosaz testing]
---

# Testing Gosaz applications

Gosaz tests use Go's standard `testing` package alongside small helpers for databases, framework stores, and rollback transactions. For in-process HTTP and ViewSet tests, see [Testing APIs](./api/testing.md).

## Run tests and checks

Run the test suite with Go directly or through `saz`:

```bash
go test -race ./...
saz test --verbose --coverage
saz check
```

In CI, set `GOSAZ_REQUIRE_DB=1` so database-backed tests fail instead of skipping when PostgreSQL is unavailable:

```bash
GOSAZ_TEST_DATABASE_URL="postgres://postgres:postgres@127.0.0.1:5432/postgres?sslmode=disable" \
  GOSAZ_REQUIRE_DB=1 go test -race ./...
```

## Open a test database

Choose between in-memory SQLite for fast model and service unit tests, and PostgreSQL 15 for migration, constraint, and production SQL coverage.

### In-memory SQLite

`db.NewDBWithDriver` opens an in-memory SQLite database via `github.com/mattn/go-sqlite3` (requires cgo). Pin `db.WithMaxOpenConns(1)` so every query shares the same in-memory database:

```go
package catalog_test

import (
	"testing"

	"github.com/gosaz-dev/gosaz/db"
)

func openSQLiteTestDB(t *testing.T) *db.DB {
	t.Helper()
	database, err := db.NewDBWithDriver("sqlite3", ":memory:?_foreign_keys=1", db.WithMaxOpenConns(1))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	return database
}
```

When a test also needs framework store tables (`gosaz_sessions`, `gosaz_rate_limits`, `gosaz_admin_tokens`, `gosaz_admin_saved_views`, `gosaz_admin_log`, `gosaz_saved_filters`, `idempotency_keys`), call `storestest.OpenMemory(t)` from `github.com/gosaz-dev/gosaz/stores/storestest`. It opens a single-connection in-memory SQLite database, applies `stores.Migrate`, and closes the connection in `t.Cleanup`.

:::warning
Applying generated SQL migrations on SQLite is experimental; see the [support contract](./status.md). Run migration and constraint tests against PostgreSQL 15.
:::

### Isolated PostgreSQL schemas with `storestest`

`github.com/gosaz-dev/gosaz/stores/storestest` isolates each PostgreSQL test in its own schema inside the database named by `GOSAZ_TEST_DATABASE_URL` (falling back to `DATABASE_URL`). Each call to `storestest.PostgresDSN(t)` runs `CREATE SCHEMA`, returns a DSN with `search_path` set to that schema, and drops the schema with `CASCADE` in `t.Cleanup`:

```go
package catalog_test

import (
	"testing"

	"github.com/gosaz-dev/gosaz/stores/storestest"
)

func openPostgresTestDB(t *testing.T) {
	dsn := storestest.PostgresDSN(t)
	database := storestest.Open(t, "postgres", dsn)
	storestest.Migrate(t, database)
	// database is closed and its schema is dropped automatically when t finishes.
}
```

If neither `GOSAZ_TEST_DATABASE_URL` nor `DATABASE_URL` is set, or PostgreSQL cannot be reached, `PostgresDSN` skips the test unless `GOSAZ_REQUIRE_DB=1` is set, in which case it fails.

To run the same test against both SQLite and PostgreSQL, loop over `storestest.Backends()` and call `backend.OpenMigrated(t)`.

### Identity database helper

For tests that exercise `github.com/gosaz-dev/gosaz/identity`, `identity/testutils.SetupTestDB(t)` creates a temporary PostgreSQL database from `GOSAZ_TEST_DATABASE_URL` (defaulting to `postgres://postgres:123@127.0.0.1:5432/postgres?sslmode=disable`), applies the embedded identity migrations, and drops the database with `WITH (FORCE)` in `t.Cleanup`. It follows the same `GOSAZ_REQUIRE_DB=1` skip-or-fail rule.

## Run migrations in tests

Apply embedded framework migrations and your application's SQL migrations directly in test setup instead of shelling out to `saz`:

```go
package catalog_test

import (
	"context"
	"testing"

	auditmigrations "github.com/gosaz-dev/gosaz/audit/migrations"
	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/db/migrate/runner"
	"github.com/gosaz-dev/gosaz/stores"
)

func migrateTestDB(t *testing.T, database *db.DB, migrationsDir string) {
	t.Helper()
	ctx := context.Background()

	if err := stores.Migrate(ctx, database); err != nil {
		t.Fatalf("framework migrations: %v", err)
	}
	if err := auditmigrations.Migrate(ctx, database); err != nil {
		t.Fatalf("audit migrations: %v", err)
	}

	r, err := runner.New(database.DB, runner.Config{
		Driver: runner.DriverPostgres,
	}, runner.DirSource(migrationsDir))
	if err != nil {
		t.Fatalf("init migration runner: %v", err)
	}
	if err := r.Apply(ctx); err != nil {
		t.Fatalf("apply app migrations: %v", err)
	}
}
```

Pass `runner.FSSource(fsys, ".")` if your migrations are embedded with `embed.FS`.

## Build test data with factory helpers

Gosaz does not ship a fixture loader or model factory package. Write small constructor helpers in `*_test.go` that fill valid defaults, accept an optional override function, and insert through the model's manager:

```go
func createProduct(t *testing.T, mgr *orm.Manager[Product], overrides ...func(*Product)) *Product {
	t.Helper()
	p := &Product{
		ProductGenerated: ProductGenerated{
			Sku:     "SKU-" + t.Name(),
			Name:    "Standing Desk",
			Price:   499.0,
			InStock: true,
		},
	}
	for _, fn := range overrides {
		fn(p)
	}
	if err := mgr.Create(context.Background(), p); err != nil {
		t.Fatalf("create product: %v", err)
	}
	return p
}
```

Passing the `*orm.Manager[Product]` into the helper avoids mutating a package-level manager across parallel subtests and works with both pool-backed and transaction-bound managers.

## Isolate tests with rollback transactions

For unit tests against a shared migrated database, `apitest.WithRollback(t, database)` starts a `*db.Tx` and registers `t.Cleanup` to roll it back when the test finishes. Bind each manager with `Manager.WithTx(tx)` so every query and write stays inside that transaction:

```go
package catalog_test

import (
	"context"
	"testing"

	apitest "github.com/gosaz-dev/gosaz/api/testing"
)

func TestPriceUpdateRollsBack(t *testing.T) {
	tx := apitest.WithRollback(t, sharedTestDB)
	products := ProductObjects.WithTx(tx)

	p := createProduct(t, products)
	p.Price = 549.0
	if err := products.Update(context.Background(), p); err != nil {
		t.Fatal(err)
	}
}
```

Any code path that calls a package-level manager directly without `WithTx(tx)` runs on the connection pool outside `tx`: it will not see uncommitted rows and its writes will not roll back. For HTTP handlers, ViewSets, or multi-instance tests that open their own connections, isolate each test in its own schema with `storestest.PostgresDSN(t)` instead of a rollback transaction.

Outside a transaction, give each test its own binding with `ProductObjects.WithDB(database)`, which leaves the shared manager untouched. A suite that runs everything against one database can call `orm.SetDefaultDB(database)` once during setup and `orm.SetDefaultDB(nil)` during teardown.

## Next

- [Testing APIs](./api/testing.md): `apitest.App`, `apitest.APIClient`, principal injection, and `httptest`
- [Transactions](./transactions.md): `WithTx`, `Manager.WithTx`, and savepoints
- [Migrations](./migrations.md): SQL migration format and ledger behavior
