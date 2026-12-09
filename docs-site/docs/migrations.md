---
title: Migrations
description: Generate, apply, inspect, lint, and recover single-file SQL and Go migrations in Gosaz.
---

# Migrations

Gosaz manages schema changes with single-file numbered migrations (`000001_name.sql`) and optional Go data migrations (`000002_backfill.go`). Automatic generation parses Go model ASTs and diffs them against schema state replayed from existing `.sql` files on disk.

## Generate migrations with `saz makemigrations`

`saz makemigrations [name]` detects model changes and writes the next sequential file into `./migrations` (override with `--path`). Choose one mode:

- Default (no mode flag): diffs model ASTs under `--models` (defaults to `apps.dir` from config, else `./app`, walked recursively) against replayed up SQL from `--path`. Writes nothing if no executable changes are detected. When `[name]` is omitted, uses `initial` for the first migration and `auto_YYYYMMDD_HHMM` (UTC) for later migrations. Pass `--verbose` to print the generated up SQL.
- `--empty`: creates a blank SQL migration file (requires `<name>`).
- `--go`: creates a Go data-migration skeleton (`00000N_<name>.go`) and generates `registry.go` in the migrations directory if absent (requires `<name>`).

`--empty` and `--go` are mutually exclusive. Pass `--with-down` to include a `-- gosaz:down` section (or a Go down callback); without it, the generated migration is forward-only.

When `saz makemigrations` detects a dropped and added column with a matching definition, it stops before writing a file. Confirm a rename with `--rename table.old:new` (repeatable), or pass `--no-rename` to keep the add/drop SQL. By default, `--models` scans `./app` (or `apps.dir` from config) so all apps in a multi-package project are included together and sibling tables are not treated as removals.

```bash
saz makemigrations --with-down
saz migrate up --dry-run
saz migrate up
saz migrate status
```

## SQL file format

A SQL migration is one file containing up statements and an optional rollback section after `-- gosaz:down`:

```sql
CREATE TABLE widgets (
    id BIGINT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    name VARCHAR(120) NOT NULL
);

-- gosaz:down
DROP TABLE widgets;
```

By default, the runner executes each file inside one transaction (`txmode file`). Add `-- gosaz:txmode none` at the top of a file for PostgreSQL statements that cannot run inside a transaction, such as `CREATE INDEX CONCURRENTLY`. SQLite rejects `txmode none`.

The recorded up checksum is a SHA-256 hash of the effective transaction mode and trimmed up SQL. Do not edit an applied migration file; add a new migration instead.

Custom PostgreSQL types (`CREATE TYPE`, `CREATE DOMAIN`, `CREATE EXTENSION`) belong in a handwritten SQL migration before the generated table migration that references them. Replay skips those setup statements and preserves the column type text. Changing an existing column to or from a custom type is not auto-generated because the cast is application-specific; write `ALTER TABLE ... ALTER COLUMN ... TYPE ... USING ...` in a manual migration. `saz migrate lint` flags `ALTER COLUMN ... TYPE` targeting a custom type without `USING`.

## Migration streams and execution order

`saz migrate up` and `saz migrate to <version>` run four independent streams in fixed order, each with its own ledger:

1. Framework store tables (`gosaz_framework_migrations`)
2. Built-in identity tables (`gosaz_identity_migrations`), included when `identity.enabled` is true in config or `--identity` is passed on the command line
3. Audit log tables (`gosaz_audit_migrations`)
4. Application migrations (`gosaz_migrations`)

Each stream also maintains a `<ledger_table>_meta` table (for example `gosaz_migrations_meta`). On PostgreSQL, the ledger schema defaults to `current_schema()` and falls back to `public` unless `--schema` is set.

`saz migrate rollback` reverts only the application stream (`gosaz_migrations`). It does not roll back framework, identity, or audit migrations.

## CLI subcommands

Every subcommand under `saz migrate` (alias `saz migrations`) as implemented in `cli/commands/migrations/`:

| Command | Behavior |
| --- | --- |
| `saz migrate up` (alias `apply`) | Applies pending framework, optional identity, audit, and app migrations. |
| `saz migrate to <version>` | Applies all streams through `<version>`; fails if below current version. |
| `saz migrate rollback` | Reverts applied app migrations via `--steps N` or `--to <version>`. |
| `saz migrate status` | Lists migration files and app, framework, and identity ledger status. |
| `saz migrate show [version]` | Previews pending model diff, or prints one version's details and SQL. |
| `saz migrate lint` | Runs offline checks on `--path` and exits non-zero on errors. |
| `saz migrate makemigrations [name]` | Same command as top-level `saz makemigrations [name]`. |
| `saz migrate identity` | Applies only the built-in identity stream (`gosaz_identity_migrations`). |
| `saz migrate recover` | Inspects and resolves incomplete app ledger entries, or runs `--verify`. |
| `saz migrate baseline` | Verifies recorded app up checksums via `Plan` (`--adopt` unavailable). |
| `saz migrate force <version>` | Unavailable stub; directs you to `saz migrate recover`. |
| `saz migrate fake [version]` | Unavailable stub; directs you to `saz migrate up` or `recover`. |
| `saz migrate squash <start> <end> <name>` | Not implemented stub; returns a not-implemented error. |

Subcommand notes:

- `saz migrate up`: accepts `--dry-run`, `--allow-destructive`, `--allow-out-of-order`, `--identity`, and the shared ledger flags below.
- `saz migrate rollback`: defaults to `--steps 1`. `--to 0` reverts all; a nonzero `--to <version>` must already be applied. Requires down SQL or a Go down callback for every reverted version.
- `saz migrate status`: falls back to file-only output if the DB is unavailable; does not report audit stream status.
- `saz migrate show [version]`: with no argument, previews the pending model diff (`--models`, `--sql`, `--verbose`). With `<version>`, prints that file's metadata, checksum, ledger status, and SQL.
- `saz migrate lint`: `--verbose` prints SQL parse diagnostics.
- `saz migrate recover`: resolves entries with `--version <v>` plus `--mark-applied` or `--delete-failed`, or runs `--verify`.
- `saz migrate baseline`: `--adopt` is unavailable and returns an error.
- `saz migrate fake [version]`: returns an error directing you to `saz migrate up` or `saz migrate recover`.

Ledger flags shared by `up`, `to`, `rollback`, `status`, `recover`, and `baseline`:

- `--path`: migrations directory (default `./migrations`; rejected when running embedded migrations from an app binary)
- `--schema`: PostgreSQL schema for ledger and advisory lock
- `--direct-dsn`: PostgreSQL-only direct connection string used for all four streams (for setups where the app DSN points at a pooler or replica)
- `--lock-wait`: advisory lock wait timeout (default `15m`)
- `--ddl-lock-timeout`: PostgreSQL `SET LOCAL lock_timeout` per migration
- `--statement-timeout`: PostgreSQL statement timeout per migration
- `--app-cmd`: Go package path for delegating Go migrations (default `./cmd/server`, or `migrate.app_cmd` in config)

`saz migrate up --dry-run` previews at most 20 lines of SQL per pending `.sql` file and prints metadata only for `.go` migrations. `saz migrate up` blocks detected destructive SQL (and Go migrations marked with `runner.WithGoDestructive()`) unless `--allow-destructive` is set, and rejects versions lower than the highest applied version unless `--allow-out-of-order` is set.

## Go migrations

Use `--go` for data backfills that need Go logic. Keep schema DDL in `.sql` files because `saz makemigrations` replays only `.sql` files.

```go
package migrations

import (
	"context"

	"github.com/gosaz-dev/gosaz/db/migrate/runner"
)

func init() {
	Register(runner.NewGoMigration(2, "backfill_slugs", up000002BackfillSlugs,
		runner.WithGoDown(down000002BackfillSlugs),
	))
}

func up000002BackfillSlugs(ctx context.Context, db runner.DBTX) error {
	_, err := db.ExecContext(ctx, "UPDATE products SET slug = lower(sku) WHERE slug = ''")
	return err
}

func down000002BackfillSlugs(ctx context.Context, db runner.DBTX) error {
	return nil
}
```

For large backfills that should commit in chunks, use `runner.NewGoBatchMigration(version, name, fn, ...)` (`txmode none`), which receives a `runner.BatchHandle` with `InTx(ctx, func(runner.DBTX) error)` and accepts `runner.WithGoBatchDown(...)` and `runner.WithGoDestructive()`.

Go migration checksums hash only the migration identity (`go:v1`, version, name, txmode), not the Go function body.

When `./migrations` contains `.go` files (other than `registry.go` and `*_test.go`), `saz migrate` subcommands `up`, `to`, `status`, `rollback`, `recover`, and `baseline` delegate to `go run <app-cmd> migrate ...`. Your `main.go` must call `appcli.Handle(cfg, migrations.Source(), os.Args[1:])` after loading config and before starting the server so it answers the `migrate __protocol` handshake. Delegated mode rejects a custom `--path` outside `./migrations`. In production, run your compiled binary directly (`./myapp migrate up`) with no Go toolchain installed.

## Locking and bookkeeping

Before writing to PostgreSQL, the runner pins a session connection, verifies `pg_is_in_recovery()` is false and `transaction_read_only` is not `on`, and acquires a session advisory lock keyed by the FNV-64a hash of `database:schema:table`.

The application ledger (`gosaz_migrations`) stores `version`, `applied_seq`, `name`, `direction`, `status` (`running`, `applied`, `failed`), `up_sha256`, `applied_statements`, `total_statements`, `error_message`, `execution_ms`, and `applied_at`.

If `gosaz_migrations` does not exist yet and the runner finds a legacy `schema_migrations` table with `(version, dirty)` columns (or `gosaz_migration_checksums`, or an incompatible ledger table missing the 11 required columns), it stops with `runner.ErrLegacyLedger` rather than adopting old rows.

## SQLite limits

:::warning
SQLite migration apply is experimental. See [Support contract](./status.md) for current platform coverage.
:::

- `txmode none` is rejected on SQLite.
- For each migration step on the pinned connection, the runner checks whether `PRAGMA foreign_keys` is currently enabled, sets `PRAGMA foreign_keys = OFF` before `BEGIN IMMEDIATE`, runs the migration, validates integrity with `PRAGMA foreign_key_check` before `COMMIT` (rolling back on violations), and restores `PRAGMA foreign_keys = ON` only if it was enabled beforehand.
- SQLite cannot alter many existing columns or constraints in place; write explicit table-rebuild migrations where needed and run only one migration process at a time.

## Recovery after a failed migration

A failed transactional (`txmode file`) migration rolls back both its SQL and the ledger write, leaving no dirty row in `gosaz_migrations`.

A failed non-transactional (`txmode none`) migration records a `running` or `failed` row in `gosaz_migrations` and blocks subsequent applies until you resolve it:

1. Inspect the incomplete entry with `saz migrate recover` and inspect the database directly to see which statements actually ran.
2. If all up changes are present and the migration file still matches its recorded up checksum, mark it applied:

```bash
saz migrate recover --path ./migrations --version 3 --mark-applied
```

3. If the up changes are absent (or you reverted partial changes manually), delete the incomplete entry:

```bash
saz migrate recover --path ./migrations --version 3 --delete-failed
```

4. Verify the ledger state with `saz migrate recover --verify`. (`--verify` runs `app.Plan`, so it fails on checksum mismatches, dirty entries, or pending destructive SQL.)

Programmatic callers can preview diffs with `generate.MigrationGenerator.Plan` and gate application startup on applied migrations with `(*runner.Runner).CheckMigrated(ctx)`.

## Next

- [Models](./models.md): schema declarations that feed `saz makemigrations`
- [Support contract](./status.md): PostgreSQL vs SQLite migration guarantees
- [CLI reference](./reference/cli.md): full `saz` command list
