---
sidebar_position: 12
title: Go database migrations and disaster recovery
sidebar_label: Migrations & Disaster Recovery
description: Generate, apply, inspect, and recover Gosaz SQL migrations.
image: /social-card.png
---

# Migrations & Disaster Recovery

Gosaz generates SQL migrations from Go model ASTs and reconstructs schema state from the migration files. A migration is one file named `000001_name.sql`; it can contain both the up and down SQL. `saz migrate up` executes four independent streams in this order: embedded framework migrations (`gosaz_framework_migrations`), built-in identity migrations when identity is enabled (`gosaz_identity_migrations`), audit migrations (`gosaz_audit_migrations`), and application migrations from `./migrations` (or `--path`). Each stream tracks its own ledger.

## Generate and apply

```bash
saz makemigrations initial --auto --models ./app/blog
saz migrate up --dry-run
saz migrate up
saz migrate status
saz migrate rollback
```

`makemigrations` requires a name and writes the next numbered file. `--auto` diffs models against migrations; `--empty` creates a blank SQL migration; `--go` creates a Go data-migration skeleton (and `migrations/registry.go` if absent); `--with-down` adds a rollback section or Go down callback. Without down SQL/callback, a migration is forward-only. Go migrations are **data-only** (keep DDL in `.sql` files so schema diffs stay accurate). When `--auto` finds a dropped and added column with the same definition, it stops before writing a file. Confirm the data-preserving operation with `--rename customers.name:full_name` (repeat `--rename` for more columns), or pass `--no-rename` to deliberately keep the destructive add/drop migration and its warning. When `./migrations` contains `.go` migrations, `saz migrate ...` delegates to `go run ./cmd/server migrate ...` (configurable via `--app-cmd`), while `./myapp migrate ...` runs embedded SQL and Go migrations directly in production with no Go toolchain required. A hand-written SQL file can use this form:

```sql
-- SQL before the down directive is applied by migrate up.
CREATE TABLE widgets (id BIGINT PRIMARY KEY);

-- gosaz:down
DROP TABLE widgets;
```

`-- gosaz:down` separates the rollback statements. The `-- gosaz:txmode none` header opts out of the default per-file transaction; use it for PostgreSQL statements that cannot run inside a transaction, such as `CREATE INDEX CONCURRENTLY`. This mode is unsupported for SQLite. A failure in a non-transactional migration can leave partial changes, which must be inspected and repaired before recovery.

Generated and handwritten SQL is committed alongside the models. Review it before applying, especially operations that can delete data. `saz migrate up` blocks detected destructive operations unless `--allow-destructive` is supplied. When branch merges leave pending versions below the applied version, the default is to refuse; after reviewing the order, `--allow-out-of-order` permits application.

## Safe schema changes

Treat generated SQL as a proposal and review it against the live data and deployment plan. For probable column renames, use `--rename table.old:new`; unrelated field or table changes can still be represented as a drop and an add, so write an explicit data-preserving migration when the data must move. Adding constraints can fail on existing rows; clean or backfill those rows before enforcing the constraint. Take a database backup before production changes. Down SQL is not a backup and cannot restore dropped data.

For multi-package applications, point `--models` at the parent directory containing the complete model tree (e.g., `--models ./app`, since AST parsing walks subdirectories recursively) rather than a single subpackage, so sibling tables are not mistaken for removals.

### Custom PostgreSQL types

Create PostgreSQL objects that define a column type in a handwritten SQL
migration before the generated migration that creates a table using it. This
includes `CREATE TYPE`, `CREATE EXTENSION`, and `CREATE DOMAIN`:

```sql
-- 000001_short_code_type.sql
CREATE DOMAIN short_code AS varchar(16);

-- gosaz:down
DROP DOMAIN short_code;
```

After that migration exists, declare the field with
`schema.TypedField[ShortCode]("code", "short_code", ...)` and run
`makemigrations --auto`. Migration-state replay recognizes the preceding type
setup while the generated table migration records the column's exact SQL type.

Changing a column to or from a custom type is not auto-generated because the
correct data conversion is application-specific. `makemigrations --auto` stops
with an error such as:

```text
custom column type change posts.body: CITEXT -> TEXT needs a handwritten USING cast; write it in a SQL migration (saz makemigrations <name> --empty) and re-run
```

Create the migration and write the conversion explicitly:

```bash
saz makemigrations body_to_text --empty
```

```sql
ALTER TABLE posts
    ALTER COLUMN body TYPE text USING body::text;
```

After applying that migration, the SQL parser records the new type, so the next
automatic run is a no-op. `saz migrate lint` also reports an error when an
`ALTER COLUMN ... TYPE` targets a custom type without an explicit `USING`
clause.

Type comparison is case- and whitespace-insensitive outside quoted identifiers,
preserves modifiers and array dimensions, and recognizes these builder types:
`BIGINT`, `INTEGER`, `SMALLINT`, `TEXT`, `VARCHAR`, `CHAR`, `BOOLEAN`, `REAL`,
`DOUBLE PRECISION`, `FLOAT`, `NUMERIC`, `DATE`, `TIMESTAMP` and its time-zone
forms, `TIME` and its time-zone forms, `UUID`, `JSON`, `JSONB`, `BYTEA`, and
`BLOB`. PostgreSQL aliases canonicalize as follows:

| Accepted spelling | Compared as |
| --- | --- |
| `INT8` | `BIGINT` |
| `INT4`, `INT` | `INTEGER` |
| `INT2` | `SMALLINT` |
| `BOOL` | `BOOLEAN` |
| `FLOAT8` | `DOUBLE PRECISION` |
| `FLOAT4` | `REAL` |
| `TIMESTAMPTZ` | `TIMESTAMP WITH TIME ZONE` |
| `TIMETZ` | `TIME WITH TIME ZONE` |
| `CHARACTER VARYING` | `VARCHAR` |
| `DECIMAL` | `NUMERIC` |

`pg_catalog` qualification is treated as the built-in type. Other
schema-qualified names, such as `public.short_code`, remain custom types.

## Database target and safeguards

`saz migrate up --direct-dsn "$MIGRATION_DSN"` uses the supplied PostgreSQL connection for all four migration streams. This is intended for deployments where the application's normal DSN targets a read replica or a connection pooler that should not run schema changes. The flag is PostgreSQL-only. Before PostgreSQL writes, the runner checks that the target is not in recovery and is not transaction-read-only; PostgreSQL application migrations are serialized with an advisory lock. These checks do not replace selecting the intended primary database and verifying the target. `saz migrate up` and `saz migrate to` also accept `--lock-wait`, `--ddl-lock-timeout`, and `--statement-timeout`.

The application ledger is `gosaz_migrations` (with format metadata in `gosaz_migrations_meta`, pinned to `--schema` on PostgreSQL, defaulting to `current_schema()` or `public` when unset). It records the version, application sequence, name, direction, status, up checksum, statement progress, errors, and timing. Applied up checksums are checked before further application or rollback. Do not edit an applied migration; add a new one instead. `saz migrate status` reports files, ledger state and pending work. `saz migrate recover --verify` verifies recorded up checksums.

### Pre-v1 ledger reset

The native engine is incompatible with the previous `schema_migrations` and `gosaz_migration_checksums` ledgers, and with a `gosaz_framework_migrations` table written by v0.2.0. **Before using this migration engine on a database migrated by the old engine, back up required data and recreate the database/schema, then reapply the single-file migrations.** The new engine stops when it finds any of these tables; it does not convert or adopt old ledger rows. Restore only your application tables' data (for example `pg_restore --data-only -t <table>`), then move each identity column's sequence past the restored rows with `SELECT setval(pg_get_serial_sequence('<table>', 'id'), (SELECT max(id) FROM <table>));`. The framework and identity streams also use their own migration state, so include their data and migrations in your recovery plan.

## Recovery

When a migration fails, the ledger records an incomplete entry and blocks subsequent writes until resolved. Inspect both the database and `saz migrate recover` output. If the up changes are fully present, verify the original up checksum and use `saz migrate recover --path ./migrations --version <version> --mark-applied`. If the changes are absent, use `--delete-failed` instead. Do not mark an absent migration applied or delete an entry while its changes remain. Non-transactional migrations may have partially executed, so determine their actual state before choosing either action.

```bash
saz migrate recover
saz migrate recover --path ./migrations --version 3 --mark-applied
# or, only after confirming the up changes are absent:
saz migrate recover --path ./migrations --version 3 --delete-failed
saz migrate recover --verify
```

`saz migrate rollback --steps 1` rolls back in reverse application order. `--to <version>` rolls back applied application migrations above the target. Rollback requires down SQL for every selected migration; framework and identity streams are not rolled back by this command.

## SQLite status

SQLite migration apply remains experimental. Transactions are used by default; `txmode none` is rejected. For each SQLite migration step, the runner follows SQLite's documented `ALTER TABLE` procedure on the pinned connection: it executes `PRAGMA foreign_keys = OFF` before `BEGIN IMMEDIATE`, runs the migration, validates integrity with `PRAGMA foreign_key_check` before `COMMIT` (rolling back on any violation), and restores `PRAGMA foreign_keys = ON` after commit or rollback. This keeps table-rebuild migrations from cascade-deleting child rows and allows parent/child rollbacks safely. SQLite cannot add or change many existing constraints and columns without a table rebuild, so inspect generated SQL and write rebuild migrations explicitly where needed. Run one migration process at a time for SQLite databases.

See the [support contract](/docs/status/#migrations-api-admin-and-identity) for current test coverage and platform status.
