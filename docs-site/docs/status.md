---
title: Support contract
description: What Gosaz v0.5.0 supports, how each capability is verified in CI, what is excluded, and the versioning and stability policy.
---

# Support contract

This page is the canonical statement of what Gosaz supports. Other pages, the [architecture notes](https://github.com/gosaz-dev/gosaz/blob/master/docs/ARCHITECTURE.md), and the README link here instead of repeating it. When this page and another page disagree, this page wins.

Gosaz is pre-1.0 (`v0.5.0`). See [Versioning and stability](#versioning-and-stability) for what that means for upgrades and compatibility.

## Support tiers

### Supported

Implemented and exercised by automated tests in CI on every Go change. Where a database is involved, tests run against PostgreSQL 15 with `GOSAZ_REQUIRE_DB=1` so a missing database fails the run instead of skipping it. Defects are release blockers, and the [stability policy](#versioning-and-stability) applies.

### Partially tested

Implemented and covered by automated tests, but outside the full Supported contract (for example, tested only on SQLite or mocks, or pending independent acceptance review under [`docs/REVIEWING.md`](https://github.com/gosaz-dev/gosaz/blob/master/docs/REVIEWING.md)). Cover these paths with your own tests.

### Experimental

Implemented outside the release gate. It may change or be removed in any minor release.

### Not implemented

Either no code exists, or the API rejects calls before doing work (returning `NotImplemented`, or HTTP `415` with `unsupported_capability` for admin file uploads).

CI jobs referenced below are defined in [`.github/workflows/test.yml`](https://github.com/gosaz-dev/gosaz/blob/master/.github/workflows/test.yml), [`.github/workflows/admin-e2e.yml`](https://github.com/gosaz-dev/gosaz/blob/master/.github/workflows/admin-e2e.yml), [`.github/workflows/ecommerce-sample.yml`](https://github.com/gosaz-dev/gosaz/blob/master/.github/workflows/ecommerce-sample.yml), [`.github/workflows/docs-links.yml`](https://github.com/gosaz-dev/gosaz/blob/master/.github/workflows/docs-links.yml), and [`.github/workflows/install-smoke.yml`](https://github.com/gosaz-dev/gosaz/blob/master/.github/workflows/install-smoke.yml).

In `test.yml`, `release-evidence-root` (3 shards) and `release-evidence-tests` (2 shards) run packages serially (`-p 1`) within each shard against PostgreSQL 15 with `GOSAZ_REQUIRE_DB=1`, enforce `--require-no-skip` on required packages, and upload shard-suffixed report artifacts (`release-test-reports-root-<shard>`, `release-test-reports-tests-<shard>`). The `release-gate` job requires both evidence jobs to succeed.

## Platforms

| Component | Tier | What is tested | Evidence |
| --- | --- | --- | --- |
| Go 1.26.11 and 1.27.4 | Supported | Matrix in `unit-tests`; see notes | `unit-tests`, `test.yml` |
| Go older than 1.26.11 | Not supported | Outside minimum version; see notes | [`go.mod`](https://github.com/gosaz-dev/gosaz/blob/master/go.mod) |
| PostgreSQL 15 | Supported | CI service image `postgres:15` | `integration-tests`, `cli-e2e`, `release-evidence-*` |
| PostgreSQL 16 | Partially tested | Admin browser E2E only; see notes | `Admin browser E2E result` job |
| PostgreSQL 17+ and 14 or earlier | Not supported | Not tested in CI | None |
| SQLite (`go-sqlite3`, cgo) | Partially tested | FK pragmas, table-rebuild migrations, ORM; see notes | `db/sqlite_fk_test.go`, `db/migrate`, `orm` |
| MySQL, SQL Server, other databases | Not implemented | `db.NewDBWithDriver` rejects other drivers | [`db/db.go`](https://github.com/gosaz-dev/gosaz/blob/master/db/db.go) |
| Linux (amd64) | Supported | All CI jobs run on `ubuntu-latest` | All CI workflows |
| macOS, Windows | Partially tested | Not run in CI | None |
| Admin UI browsers | Partially tested | jsdom unit tests and Chromium E2E; see notes | `frontend` job, `Admin browser E2E result` job |

Platform notes:

- Go 1.26.11 and 1.27.4: `go.mod` declares Go `1.26.11`. `unit-tests` runs Go `1.26.11` and `1.27.4`. Other Go jobs in `test.yml` use `1.27.4`; `docs-links.yml` and `install-smoke.yml` read the Go version from `go.mod`.
- Go older than 1.26.11: `go.mod` requires Go `1.26.11` or newer. Go `1.27.0`–`1.27.2` are outside the tested matrix.
- PostgreSQL 15: covered by `integration-tests`, `cli-e2e`, `release-evidence-root`, `release-evidence-tests`, `ecommerce-sample.yml`, and `install-smoke.yml`.
- PostgreSQL 16: `Admin browser E2E` (`admin-e2e.yml`) runs against `postgres:16` on pushes to `main`/`master`, manual dispatch, and pull requests matching its Go, admin UI, ecommerce, or browser-test path filters. The ORM, migration, and CLI suites do not run against 16.
- SQLite (`github.com/mattn/go-sqlite3`, requires cgo): foreign keys are enabled on pooled connections (`PRAGMA foreign_keys = ON`) unless the DSN explicitly opts out (`_foreign_keys=0` or `_fk=0`). SQLite migrations follow SQLite's table-rebuild procedure (`PRAGMA foreign_keys = OFF`, `PRAGMA foreign_key_check` before commit, restore `PRAGMA foreign_keys = ON`). ORM queries, aggregates, and some viewset paths have SQLite tests; `TestMigrationApplySQLite` in [`tests/pkg_migrations/migration_integration_test.go`](https://github.com/gosaz-dev/gosaz/blob/master/tests/pkg_migrations/migration_integration_test.go) generates and applies a two-table migration in the release gate.
- Admin UI browsers: built with Vite's default browser target. CI runs Vitest in jsdom (`frontend` job) and Playwright journeys in desktop Chromium (`1280x720`) and a `375x812` Chromium viewport against the ecommerce example on PostgreSQL 16 (`admin-e2e.yml`, [`tests/e2e/admin`](https://github.com/gosaz-dev/gosaz/tree/master/tests/e2e/admin)). Firefox and Safari are untested.

## Models, keys, and generated code

| Capability | Tier | Limits | Evidence |
| --- | --- | --- | --- |
| `int64` auto-increment primary key (`id`) | Supported | Required by `--api`; Manager accepts any integer PK | `TestValidateAPIModels_AcceptsOnlyInt64IDPrimaryKey`, `TestManager_WithTx_Commit` |
| UUID, string, or composite primary keys | Not implemented | `Create` returns `NotImplemented`; `Get` takes `int64` | [`orm/manager.go`](https://github.com/gosaz-dev/gosaz/blob/master/orm/manager.go) |
| Schema DSL and `saz generate` | Partially tested | Static AST parsing over a documented Go subset | `codegen` (`TestSupportedDSL*`), `unit-tests` |
| Typed custom fields (`schema.TypedField`) | Supported | Type must implement `driver.Valuer` and `sql.Scanner` | `TestPostgresTypedFieldDomainLifecycle`, `TestManagerTypedFieldSQLiteRoundTrip` |
| Legacy field registry (`RegisterFieldType`) | Experimental | Deprecated and runtime-only; use `schema.TypedField` | [`schema/registry.go`](https://github.com/gosaz-dev/gosaz/blob/master/schema/registry.go) |
| Projects created by `saz new` | Supported | `simple` and `advanced` templates compile and vet | `TestNewProjectCompiles` |

Model and codegen notes:

- `int64` auto-increment primary key named `id`: generated REST APIs (`saz generate --api`) require one auto-increment `int64` primary key named `id`. `orm.Manager` resolves the schema's integer primary key (including non-`id` integer column names) and rejects non-integer keys; `Manager.Get` takes `int64`. Also covered by `orm/write_column_names_test.go`.
- UUID, string, or composite primary keys: `Manager.Create` returns `NotImplemented` for non-integer keys; `Manager.Get` takes `int64`.
- Schema DSL and `saz generate`: generation parses `Fields()`, `Meta()`, and relation definitions from Go AST without executing them, so it understands a documented subset of Go expressions (see [models](./models.md)). Fixtures pin deterministic output, strict-mode diagnostics, compilation, and migration SQL matching.
- Typed custom fields (`schema.TypedField`): the Go type must implement `driver.Valuer` and its pointer must implement `sql.Scanner`. PostgreSQL custom/domain types, schema-qualified spellings, optional `*T` values, SQLite storage overrides, generated code, migration replay, and explicit-cast type changes are covered. Also covered by `codegen/typed_field_test.go`.
- Legacy custom field registry (`schema.RegisterFieldType`): deprecated and runtime-only. Use `schema.TypedField` for code generation and migrations.
- Projects created by `saz new`: both `simple` and `advanced` templates compile and vet against the current checkout.

## ORM operations

| Operation | Tier | Limits | Evidence |
| --- | --- | --- | --- |
| Core query and read methods | Supported | PostgreSQL | `TestQuerySet_Integration_*`, `TestORMCRUDWithRelations` |
| `Manager.Create`, `BulkCreate`, `Update`, `Save`, `Delete`, `UpdateFields` | Supported | Integer primary keys only | `TestORMCRUDWithRelations`, `TestManager_WithTx_*` |
| `SelectRelated`, `PrefetchRelated` | Supported | No reverse FK prefetch; see notes | `TestSelectRelated_Integration`, `TestPrefetchRelated_Integration` |
| Transactions: `db.WithTx`, `Manager.WithTx`, savepoints | Supported | Single database; no distributed (2PC/XA) transactions | `TestWithTx_*`, `TestManager_WithTx_*` |
| Scalar `AggregateValues` (`Count`, `Sum`, `Avg`, `Min`, `Max`) | Supported | Scalar only; also tested on SQLite | `TestAggregateValues*` in `orm/aggregates_test.go` |
| `QuerySet.Update`, `BulkUpdate`, `UpdateBuilder`, `Delete`, `Exists` | Supported | `BulkUpdate` runs sequentially in one transaction | `TestUpdateBuilder_Integration`, `TestBulkUpdateRollsBackAtomicallyOnError` |
| `Values`, `ValuesList`, `Only`, `Defer`, `Select`, `Distinct`, `Reverse`, `Annotate` | Supported | PostgreSQL and SQLite | `TestQuerySet_PG_ValuesAndValuesList`, `TestQuerySet_PG_OnlyDeferSelect` |
| Raw SQL (`RawQuery`, `RawExec`) | Supported | Uses active transaction with `WithTx`; see notes | `orm/manager.go` |
| Grouped/custom and M2M aggregates | Not implemented | Rejected with `NotImplemented` before SQL runs | `orm/aggregates_test.go` |
| `Union`, `Intersection`, `Difference` | Not implemented | Return `NotImplemented` | `orm/queryset_not_implemented_test.go` |
| Window functions, recursive CTEs, full-text search | Not implemented | Not modeled in the query DSL; use raw SQL | None |

ORM notes:

- Core query and read methods: `Filter`, `Exclude`, `And`/`Or`/`Not`, `OrderBy`, `Limit`, `Offset`, `All`, `Get`, `First`, `Last`, and `Count`.
- `SelectRelated` and `PrefetchRelated`: `SelectRelated` joins foreign keys and one-to-one relations; `PrefetchRelated` prefetches forward foreign keys and many-to-many relations. Accessing an unloaded relation is not flagged automatically. Reverse foreign-key collection prefetching is not implemented.
- Scalar `AggregateValues`: grouped/custom aggregates and set operations are unsupported.
- `QuerySet.Update`, `BulkUpdate`, `UpdateBuilder`, `QuerySet.Delete`, `Exists`: also covered by `TestQuerySet_PG_UpdateDeleteExistsAndBulkUpdate`.
- `Values`, `ValuesList`, `Only`, `Defer`, `Select`, `Distinct`, `Reverse`, `Annotate`: also covered by `TestQuerySet_PG_DistinctReverseAnnotate`.
- Raw SQL: `Manager.RawQuery(ctx, query, args...)` returns `*sql.Rows` and `Manager.RawExec(ctx, query, args...)` returns `sql.Result`; both use the active transaction when bound with `WithTx`. You can also use the `*sql.DB` embedded in `db.DB`.
- Grouped/custom and M2M aggregates: grouped/custom aggregates, `STDDEV`/`VARIANCE`, `orm.RegisterAggregate`, aggregates across many-to-many paths, and `Aggregate` chained into a row query are rejected with `NotImplemented` before SQL runs.

## Migrations, API, admin, and identity

| Capability | Tier | Limits | Evidence |
| --- | --- | --- | --- |
| Migrations on PostgreSQL | Supported | Ordered streams; rejects legacy v0.2.x ledgers; see notes | `db/migrate/runner`, `TestUpgradeFromPreviousRelease` |
| Migration apply on SQLite | Experimental | `-- gosaz:txmode none` is unsupported; see notes | `db/migrate/runner` SQLite tests, migration CLI tests |
| Generated REST API (`saz generate --api`) | Partially tested | Requires `int64` `id` PK; pending review; see notes | `TestCLIPostgresAppJourney`, `tests/integration/api`, `api` tests |
| Admin UI and admin REST API | Partially tested | No file uploads or plugins; see notes | `admin` tests, `frontend` job, `Admin browser E2E result` job |
| Admin file uploads | Not implemented | Returns HTTP `415`; file fields render read-only | `admin/api/rest/upload_unsupported_test.go`, `frontend` job |
| Identity: users, passwords, sessions, tokens, permissions | Supported | PostgreSQL; no OAuth/OIDC, social login, or field perms | `identity/...` in `release-evidence-root` (`--require-no-skip`) |
| API throttling | Partially tested | DB-backed via `NewServer`; custom store supported | `api/throttling`, `stores` tests |
| Shared stores (database) | Partially tested | PostgreSQL or SQLite; multi-instance tested on PG | `stores` tests, `tests/integration/stores` |
| Caching (`api/caching`) | Partially tested | In-memory only | `TestMemoryCache_*` |
| Health, readiness, and liveness endpoints | Supported | `/health/ready` pings DB when wired in `NewServer` | `TestHealthHandlers` |
| Graceful shutdown | Supported | Drains in-flight requests on `SIGINT`/`SIGTERM` | `TestServeUntilDrainsInFlightRequests` |
| Idempotency keys (`api/errors`) | Partially tested | `DatabaseStore` (PG/SQLite); `RedisStore` unsupported | `TestDatabaseStoreFrameworkMigrationsSQLite` |
| Log outputs `console` and `file` | Supported | `remote` output returns `NotImplemented` | `log` tests, `remote_output_not_implemented_test.go` |

Subsystem notes:

- Migrations on PostgreSQL: covers generate from model diffs, single-file SQL apply, Go data migrations, status, rollback, recovery, checksum verification, and destructive and out-of-order guards (see [migrations](./migrations.md)). Framework, optional identity, audit, and app migrations run as ordered independent streams. `--direct-dsn` targets a PostgreSQL primary directly; read-only/recovery targets are rejected. The native `gosaz_migrations` ledger rejects legacy `schema_migrations` and `gosaz_migration_checksums` tables from v0.2.x and earlier; native-to-native upgrades preserve applied rows and data. Also covered by `cli/commands/migrations`, `stores`, and `identity` tests.
- Migration apply on SQLite: single-file SQL migrations and transactional apply work; `-- gosaz:txmode none` is unsupported.
- Generated REST API (`saz generate --api`): dispatch, content negotiation, pagination, and error mapping are tested with an in-memory database. A freshly scaffolded `saz new` app with related models is generated with `--api --strict`, migrated, and exercised over HTTP against PostgreSQL 15 in CI (`TestCLIPostgresAppJourney` in `cli-e2e` and `release-evidence-tests`): CRUD, filters, validation, protected fields, auth and ownership denials, transaction rollback, and regeneration after a schema change. Moves to Supported after independent acceptance review per [`docs/REVIEWING.md`](https://github.com/gosaz-dev/gosaz/blob/master/docs/REVIEWING.md). Requires auto-increment `int64` `id` primary keys.
- Admin UI and admin REST API: Go handlers and the React app have unit tests. Browser journeys run in CI against PostgreSQL 16 under a custom mount prefix (login/logout, list search/filter/sort/pagination, related-object selection, create/update/delete with validation errors, read-only and auto-managed fields, object permission denials, mixed-success bulk actions, saved views, CSV/JSON export, inline related rows, change history, view tabs, and 375px layout). Not covered: file uploads, plugins. Tokens, login lockout, saved views, and history live in the database.
- Admin file uploads: admin API returns HTTP `415` with `unsupported_capability`; file fields render read-only.
- Identity: covers users, password hashing, sessions, tokens, and permissions on PostgreSQL. No OAuth/OIDC, social login, or field-level permissions.
- API throttling: standalone `api/throttling` defaults to an in-process store; `server.NewServer` wires the shared PostgreSQL/SQLite counter by default, and callers can supply a custom `throttling.Store`.
- Shared stores (database): sessions, throttling counters, and admin tokens, login lockout, saved views, and history live in PostgreSQL or SQLite; two instances on one PostgreSQL database are tested end to end.
- Health, readiness, and liveness endpoints: `/health/ready` pings the configured database automatically when wired into `server.NewServer`; `/health` and standalone `ReadinessHandler()` run only registered checks; `/health/live` returns a static success response without running checks.
- Graceful shutdown: `Server.StartWithGracefulShutdown` drains requests on `SIGINT`/`SIGTERM`; generated projects use it.
- Idempotency keys (`api/errors`): `DatabaseStore` stores keys in `idempotency_keys` (PostgreSQL or SQLite); `InMemoryStore` is for tests. `RedisStore` is an unsupported stub. In-flight deduplication in the stock middleware is process-local.

## Extension points

| Extension point | Tier | Evidence |
| --- | --- | --- |
| HTTP middleware and routes (`Router.Use`, `Server.RegisterRoutes`) | Supported | `server` tests |
| Model lifecycle hooks (`BeforeCreate`, `AfterSave`, ...) | Supported | `orm/validation_context_test.go`, `api/viewset_validate_before_hooks_test.go` |
| API authentication and permission classes, renderers, parsers, versioning | Supported | `api/authentication`, `api/permissions`, `api/renderers`, `api/parsers` tests |
| Throttling store (`throttling.Store`) | Supported | `api/throttling/store_test.go` |
| Health checks (`Server.Health()`, deprecated `server.RegisterHealthCheck`) | Supported | `TestHealthCheckRegistration` |
| Identity authentication backends (`identity/backends` registry) | Supported | `identity/backends/registry_test.go` |
| Admin login authenticator (`SetLoginAuthenticator`) | Supported | `TestHandleLogin_Authenticator*` |
| Admin actions and per-object permission hooks | Partially tested | `admin` tests |
| Admin change-history store (`core.HistoryManager`) | Partially tested | `stores/adminstore.History` (database); custom store in tests |
| Admin UI component overrides (`UIOverrides`) | Experimental | None |
| `orm.RegisterAnnotation`, `orm.RegisterQueryExpr` | Experimental | None end to end |
| Admin and API plugins (`registry.RegisterPlugin`) | Not implemented | `registry/plugin_unsupported_test.go` |

## Out of scope for v0.x

These capabilities are not implemented. Where an API stub exists, it fails before doing work (returning `NotImplemented`, or HTTP `415` with `unsupported_capability` for admin uploads):

- GraphQL.
- Background jobs, task queues, and schedulers.
- Distributed caching (Redis, Memcached) or any cache shared across processes.
- Social login, OAuth, and OIDC providers.
- Built-in multi-tenancy.
- Analytic query DSL features: grouped aggregates, window functions, set operations, recursive CTEs.
- Multiple databases per application, read replicas, and distributed transactions.
- Kubernetes manifests, Helm charts, and service mesh integration.

## Framework readiness and the example application

The tiers above describe the framework itself and are backed by framework tests. The [ecommerce example](https://github.com/gosaz-dev/gosaz/tree/master/examples/ecommerce) is a separate Go module with its own workflow (`ecommerce-sample.yml`, running `build-and-test` and `integration-test` jobs against PostgreSQL 15). It shows how the pieces connect, but a passing example does not promote a framework capability to Supported.

## Versioning and stability

Gosaz uses [Semantic Versioning 2.0.0](https://semver.org/) (`vMAJOR.MINOR.PATCH`). The current release line is `v0.5.x`.

### Public API surface

The public surface consists of:

- Exported identifiers in packages under `github.com/gosaz-dev/gosaz`, excluding `internal/...`, `cli/...`, `examples/...`, and `tests/...`.
- `saz` CLI commands, subcommands, and flags.
- Configuration keys and `GOSAZ_*` environment variables.
- Code emitted by `saz generate`.
- The single-file SQL migration format and the `gosaz_migrations` ledger tables.
- The admin extension contract (`admin.ExtensionAPIVersion`, currently `1`).
- The REST API RFC 7807 error envelope format.

Packages under `internal/`, unexported admin frontend internals, and test fixtures under `tests/testdata/` are private and may change without notice.

### Pre-1.0 policy (`v0.x`, current)

- Minor releases (`v0.4.0`, `v0.5.0`, ...) may break the public API, generated code, CLI flags, configuration keys, or migration bookkeeping. Breaking changes and upgrade steps are listed in the [changelog](./changelog.md) and [upgrading guide](./upgrading.md).
- Patch releases (`v0.5.1`, ...) contain bug and security fixes and avoid intentional breaking changes.
- Re-run `saz generate` after every upgrade. `gen.go` is overwritten on each run; an existing `api.go` is preserved, so API changes after upgrading may require manual edits to `api.go`.
- Applied migrations are never rewritten by Gosaz.

### Planned v1.x policy

The commitments below describe maintainer policy for the future v1.x line (not yet reached):

- Code that compiles against `v1.x` keeps compiling against later `v1.y` releases; breaking changes wait for `v2.0.0`.
- Regenerating with a later `v1.y` keeps user code compiling without changes.
- Migration files and ledgers written by `v1.x` apply and verify under later `v1.y` releases.
- Deprecated APIs are marked with `// Deprecated:` in Go doc comments and remain supported for at least two minor releases before removal in the next major release.
- Experimental and partially tested capabilities remain exempt from v1 compatibility guarantees until promoted to Supported.
- Raising the minimum Go or PostgreSQL version happens only in a minor release and is announced in the changelog.

### Supported versions and retracted tags

| Version | Status | Notes |
| --- | --- | --- |
| `v0.5.x` | Current | Active pre-1.0 minor series. |
| `< v0.5.0` | Unsupported | Earlier pre-1.0 releases; upgrade to `v0.5.x`. |
| `v1.0.0`, `v1.0.1` | Retracted | Retracted in `go.mod`; ignored by `@latest`. |

`v1.0.0` has no Go packages and `v1.0.1` only retracted `v1.0.0`. `go get github.com/gosaz-dev/gosaz@latest` ignores both, and the first real v1 release will be numbered above `v1.0.1`.

Maintenance and security fixes target the latest minor release (`v0.5.x`). Do not report security vulnerabilities in public issues; follow [`SECURITY.md`](https://github.com/gosaz-dev/gosaz/blob/master/SECURITY.md). The release cut and verification process is in [`docs/RELEASING.md`](https://github.com/gosaz-dev/gosaz/blob/master/docs/RELEASING.md).

## See also

- [Upgrading](./upgrading.md)
- [Changelog](./changelog.md)
- [Deployment](./deployment.md)
- [Roadmap](./roadmap.md)
