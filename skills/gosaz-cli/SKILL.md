---
name: gosaz-cli
description: Use the Gosaz CLI (`saz`) for project scaffolding, app/model/api generation, AST codegen, SQL migrations, dev server, checks, and superuser creation. Trigger on `saz new`, `saz add`, `saz auth`, `saz generate`, `saz makemigrations`, `saz migrate`, `saz runserver`, `saz createsuperuser`, `saz check`, `saz test`, or `saz version`. Do NOT use for modifying the Gosaz framework repository itself (use `gosaz-contributor`).
license: MIT
compatibility: Go 1.26.11+, github.com/gosaz-dev/gosaz v0.3.x
metadata:
  author: gosaz-dev
  version: "0.2"
---

# Gosaz CLI

`saz` is the command-line workflow for scaffolding projects, generating type-safe model/API code, managing SQL migrations, and running the server.

## Command Surface

| Command | Purpose | Key Flags |
|---|---|---|
| `saz version` | Print CLI version | — |
| `saz new <name>` | Scaffold a new project | `--database` (`postgres`/`sqlite`), `--template` (`simple`/`advanced`), `--docker=false` |
| `saz add app <name>` | Create `app/<name>/` (`models.go`, `admin.go`) | `--example` |
| `saz add model <name>` | Add a model to an app | `--app <name>` |
| `saz add api <name>` | Add an API file to an app | `--app <name>` |
| `saz add handler <name>` | Add an HTTP handler | `--app <name>` |
| `saz add service <name>` | Add a service | `--app <name>` |
| `saz auth` | Scaffold `app/auth` and wire auth routes in root `main.go` (silently skipped if root `main.go` is absent) | — |
| `saz generate` | AST-parse models and emit `gen.go` (and editable `api.go` with `--api` if absent) | `--models`, `--output`, `--api`, `--strict` |
| `saz makemigrations <name>` | Diff models vs migration history and write a single `<version>_<name>.sql` file | `--auto`, `--models`, `--path`, `--with-down`, `--empty` |
| `saz migrate up` | Apply framework, enabled identity, audit, then app migrations | `--path`, `--schema`, `--dry-run`, `--allow-destructive`, `--allow-out-of-order`, `--direct-dsn`, `--lock-wait`, `--ddl-lock-timeout`, `--statement-timeout` |
| `saz migrate to <version>` | Apply migrations through a target version | Same flags as `migrate up` |
| `saz migrate rollback` | Roll back application migrations | `--path`, `--steps`, `--to` |
| `saz migrate status` | Show migration files and framework, identity, and app state | `--path` |
| `saz migrate show` | Preview planned migration SQL from current models | `--sql`, `--verbose` |
| `saz migrate lint` | Lint migration files | `--verbose` |
| `saz migrate fake` / `force` / `baseline` | Legacy commands unavailable with the native migration ledger | — |
| `saz migrate recover` | Inspect or resolve incomplete app migrations; verify up checksums | `--version`, `--mark-applied`, `--delete-failed`, `--verify` |
| `saz createsuperuser` | Create an admin/superuser account | — |
| `saz runserver` | Run `cmd/server/main.go` | — |
| `saz check` | Run Go static analysis (`go vet`, optional linters) | `--vet`, `--staticcheck`, `--golangci-lint`, `--all`, `--path` |
| `saz test` | Run project Go tests | — |

## Golden-Path Workflow

```bash
`saz new myapp --database postgres --template simple --docker=false
cd myapp
`saz add app blog --example
`saz generate --models ./app/blog --output ./app/blog
`saz makemigrations initial --auto --models ./app/blog
`saz migrate up
go run ./cmd/server
```

## Hard Guardrails

- **Version command**: Use `saz version` (there is no `--version` flag).
- **`makemigrations` requires `<name>`**: Always pass a migration name (e.g., `saz makemigrations initial --auto`).
- **`migrate up` requires `up`**: Always run `saz migrate up` (not bare `saz migrate`). Application rollback is `saz migrate rollback`; `saz migrate squash` is not implemented.
- **Native migration files and ledger**: use one `000001_name.sql` file with optional `-- gosaz:down`. `-- gosaz:txmode none` disables the per-file transaction for PostgreSQL. Pre-v1 `schema_migrations` and `gosaz_migration_checksums` ledgers are incompatible: back up required data, recreate the database/schema, and reapply migrations.
- **Pass `--models` and `--output` together**: `saz generate` defaults `--models` to `./app` if it exists (else `./models`) and `--output` to `./models`. When targeting an app directory, pass both: `saz generate --models ./app/blog --output ./app/blog`.
- **`--api` PK rule**: `saz generate --api` rejects any model whose primary key is not a single auto-increment `int64` named `id`.
- **`saz shell`**: Currently a minimal 5-command loop (`help`, `history`, `clear`, `models`, `dbinfo` where `models`/`dbinfo` print `"pending"`); do not rely on it as a Go REPL.

## References

- [Installation & project layout](references/installation.md)
- [Quickstart walkthrough](references/quickstart.md)
- [AST code generation details](references/code-generation.md)
