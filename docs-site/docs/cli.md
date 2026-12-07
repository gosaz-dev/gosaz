---
title: Gosaz CLI reference
sidebar_label: CLI Reference
description: Complete command and flag reference for the saz CLI.
image: /social-card.png
---

# CLI reference

Install the `saz` CLI:

```bash
go install github.com/gosaz-dev/gosaz/cmd/saz@latest
saz version
```

## Projects and scaffolding

| Command | Description | Key Flags |
|---|---|---|
| `saz new <name>` | Scaffold a new Gosaz project | `--database` (`postgres`/`sqlite`), `--template` (`simple`/`advanced`), `--docker` |
| `saz add app <name>` | Add `app/<name>/` (`models.go`, `admin.go`) | `--example` |
| `saz add model <name>` | Add a model to an app (prompts interactively for fields only on a TTY; non-TTY runs require `--field`) | `--app <name>`, `--table <name>`, `--field name:type[:opt,...]` (repeatable), `--dry-run` |
| `saz add api <name>` | Add an API ViewSet/serializer file | `--app <name>` |
| `saz add handler <name>` | Add an HTTP handler | `--app <name>` |
| `saz add service <name>` | Add a service interface and implementation | `--app <name>`, `--inject` |
| `saz auth` | Scaffold `app/auth` and wire auth routes in `main.go` at project root (silently skipped if root `main.go` does not exist) | None |

Non-interactive model scaffolding example:

```bash
saz add model Post --app blog \
  --field title:string:required,max_length=200 \
  --field slug:string:required,unique,max_length=120 \
  --field published:bool:default=false
```

Supported `--field` types are `string`, `int64` (`int`), `bool`, `time`, and `float64` (`float`), with optional comma-separated options `required`, `unique`, `max_length=N` (string only), and `default=V`. When no `--field` flag is passed, `saz add model` prompts interactively only if stdin is a TTY; otherwise it exits with an error instructing you to pass `--field`.

## Code generation

```bash
`saz generate --models ./app/blog --output ./app/blog
`saz generate --models ./app/blog --output ./app/blog --api --strict
```

| Flag | Default | Description |
|---|---|---|
| `--models` | `./app` (if exists) else `./models` | Directory containing model `.go` files |
| `--output` | Same as `--models` | Output directory for `gen.go` and `api.go` |
| `--api` | `false` | Generate editable REST serializers, ViewSets, and route registration (`api.go`, skipped if it already exists) |
| `--strict` | `false` | Fail on any schema expression the AST parser cannot evaluate |

See [Code Generation](/docs/codegen/) for full details and caveats.

## Migrations

| Command | Description |
|---|---|
| `saz makemigrations <name> --auto --models <dir>` | Diff models vs migration SQL history and write a single `000001_name.sql` file (use `--with-down` for `-- gosaz:down`; use `--rename table.old:new` for each confirmed column rename, or `--no-rename` to keep destructive add/drop SQL; use `--go` for a Go data migration) |
| `saz migrate up [--identity[=false]] [--dry-run]` | Apply all pending migrations, framework store tables, and audit tables; also applies built-in identity migrations (`gosaz_identity_migrations`) when `identity.enabled` is `true` in config. Pass `--identity` or `--identity=false` to override `identity.enabled` for a single run |
| `saz migrate to <version>` | Apply application migrations through a target version |
| `saz migrate identity` | Apply embedded migrations for the built-in identity tables (`gosaz_identity_migrations`) |
| `saz migrate rollback` | Roll back the last applied migration |
| `saz migrate status` | Show applied, pending, and `DIRTY` versions |
| `saz migrate show [--sql] [--verbose]` | Preview planned migration changes from current models |
| `saz migrate lint [--verbose]` | Lint migration files and report state-loader warnings |
| `saz migrate fake [version]` | Legacy command; returns unavailable error with `gosaz_migrations` |
| `saz migrate force <version>` | Legacy command; returns unavailable error with `gosaz_migrations` |
| `saz migrate recover [--verify \| --version <n> --mark-applied \| --version <n> --delete-failed]` | Inspect/resolve incomplete state and verify SHA-256 up checksums |
| `saz migrate baseline` | Verify recorded migration up checksums (`--adopt` is unavailable) |
| `saz migrate squash <start_version> <end_version> <name>` | Registered command; returns `NotImplemented` |

> For a multi-package project, pass the package directory containing the models, such as `--models ./app/blog`. Use `--models ./app` only when the models are directly in that package. Passing one subpackage when other apps already have migrations can make `makemigrations` emit `DROP TABLE` statements for sibling tables.

## Server, admin, and development

| Command | Description |
|---|---|
| `saz runserver` | Run `cmd/server/main.go` |
| `saz createsuperuser` | Create an admin/superuser account |
| `saz check` | Run `go vet` and optional Go linters (`--staticcheck`, `--golangci-lint`) |
| `saz test` | Run project Go tests |
| `saz shell` | Interactive shell with `help`, `history`, `clear`, `models` (lists project models from AST), `dbinfo` (shows database config) |
| `saz version` | Print CLI version |
