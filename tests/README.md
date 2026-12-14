# Gosaz Test Suite

`tests/` is a separate Go module (`github.com/gosaz-dev/gosaz/tests`) that exercises Gosaz across packages against real PostgreSQL and SQLite databases, generated CLI projects, documentation code samples and the admin browser UI.

## Prerequisites

- Go 1.26.11 or newer (`tests/go.mod`)
- PostgreSQL 15 for integration, CLI E2E and release-evidence tests (default connection in CI: `127.0.0.1:5432`, user `postgres`, password `123`, overridable with `GOSAZ_TEST_DATABASE_URL` or `POSTGRES_HOST`, `POSTGRES_PORT`, `POSTGRES_USER`, `POSTGRES_PASSWORD`)
- Node.js 26.8.1 and Chromium (via Playwright) for `tests/e2e/admin/`

## Directory layout

```text
tests/
├── bench/           # Benchmark workloads
├── cmd_saz/         # CLI command tests
├── docsamples/      # Compiles Go samples extracted from docs-site/docs/
├── e2e/
│   ├── admin/       # Playwright browser journeys against gosaz-dev/ecommerce-example
│   └── cli/         # End-to-end saz CLI tests (scaffolding, Postgres app, upgrades)
├── infra/           # Shared database, Docker and filesystem test setup
├── integration/     # Cross-package integration suites (api, db, migrate, orm, principal, schema, stores)
├── pkg_migrations/  # Migration lifecycle, concurrency, order, checksum and TypedField Postgres tests
├── testdata/models/ # Model fixtures used by integration and migration tests
└── testhelpers/     # Postgres setup, CLI builder, filesystem and SQL assertion helpers
```

## Running tests

Run all Go packages in `tests/`:

```bash
cd tests
go test ./...
```

Run individual suites:

```bash
cd tests

# Integration suites (PostgreSQL 15)
POSTGRES_HOST=127.0.0.1 POSTGRES_PORT=5432 POSTGRES_USER=postgres POSTGRES_PASSWORD=123 \
  go test -timeout 15m ./integration/...

# Documentation code samples
go test ./docsamples/...

# Migration lifecycle and Postgres tests
go test ./pkg_migrations/...
```

CLI end-to-end tests use a `saz` built once from the working tree; set `GOSAZ_TEST_SAZ_BIN` to test another binary. CI sets it to the prebuilt `$GITHUB_WORKSPACE/bin/saz` so the suite exercises that binary instead of rebuilding. To match `.github/workflows/test.yml`:

```bash
RUN_POSTGRES_TESTS=1 \
  POSTGRES_HOST=127.0.0.1 POSTGRES_PORT=5432 POSTGRES_USER=postgres POSTGRES_PASSWORD=123 \
  go test -C tests ./e2e/cli/...
```

Admin browser E2E tests run Playwright against [`gosaz-dev/ecommerce-example`](https://github.com/gosaz-dev/ecommerce-example) built with the admin UI bundle (`.github/workflows/admin-e2e.yml` checks it out, points its `go.mod` at this repo, and runs it on PostgreSQL 16):

```bash
(cd admin/ui/web && npm ci && npm run build)
# Clone gosaz-dev/ecommerce-example alongside this repo, replace gosaz with the local checkout, and build:
(cd ../ecommerce-example && go build -o ecommerce ./cmd/server)
cd tests/e2e/admin
npm ci
npx playwright install --with-deps chromium
npx playwright test
```

## Release evidence gate

CI runs root and `tests/` packages serially (`-p 1`) with `GOSAZ_REQUIRE_DB=1` so a missing database causes `t.Fatalf` instead of `t.Skipf`. Serial execution is required because packages share `GOSAZ_TEST_DATABASE_URL` and cleanup helpers truncate tables.

To run the `tests/` release-evidence command locally against a scratch database:

```bash
go build -o /tmp/testreport ./internal/tools/testreport

set -o pipefail
cd tests
GOSAZ_REQUIRE_DB=1 \
GOSAZ_TEST_DATABASE_URL='postgres://USER:PASS@127.0.0.1:5432/SCRATCH_DB?sslmode=disable' \
  go test -count=1 -p 1 -json ./... | /tmp/testreport --out /tmp/tests-report.txt \
  --require-no-skip '^github.com/gosaz-dev/gosaz/tests/(integration|pkg_migrations|e2e)'
```

`--require-no-skip` fails the run if any matching package skips a test not exempted by `--allow-skip`.

## Environment variables

- `GOSAZ_REQUIRE_DB=1`: turns unavailable-database skips into test failures.
- `GOSAZ_TEST_DATABASE_URL`: overrides `POSTGRES_*` variables and defaults; query parameters such as `sslmode` are preserved across per-test databases (`tests/testhelpers/local_postgres.go`).
- `RUN_POSTGRES_TESTS=1`: enables PostgreSQL CLI E2E journeys in `tests/e2e/cli/`.
- `GOSAZ_TEST_SAZ_BIN`: path to an alternate `saz` binary for CLI E2E tests (defaults to a build from the working tree; CI points it at the prebuilt `bin/saz`).
- `TEST_DB_DRIVER` and `TEST_DB_DSN`: configure `tests/infra/database/testdb.go` (`sqlite3` by default, or `postgres`).

## Shared helpers

Use the helpers in `tests/testhelpers/` rather than duplicating setup:

- `testhelpers.RequirePostgresURL(t)` and `testhelpers.StartPostgresContainer(ctx, opts)` for PostgreSQL connections and per-test databases
- `testhelpers.TempDirInTests(t, prefix)` for isolated scratch directories
- `testhelpers.SkipOrFailNoDB(t, ...)` so tests honor `GOSAZ_REQUIRE_DB=1`
- `testhelpers/sql_assertions.go` and `testhelpers/migration_helper.go` for schema and migration assertions

Register teardown with `t.Cleanup()` or `defer cleanup()` and give database operations a bounded context timeout.

## References

- [Contributing](../CONTRIBUTING.md)
- [Architecture](../docs/ARCHITECTURE.md)
- [Documentation style](../docs/DOCS-STYLE.md)
