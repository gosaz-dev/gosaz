---
title: Using the saz CLI for Go codegen and migrations
sidebar_label: Using the saz CLI
description: Install the saz CLI and run Go project scaffolding, AST code generation, SQL migration workflows, shell completion, and local dev checks.
keywords: [saz cli, go scaffold cli, go migration cli, gosaz cli]
---

# Using the saz CLI

`saz` is the command-line tool for scaffolding Gosaz projects, generating model and API code, managing migrations, and running local checks. This page walks through the everyday workflows. For every subcommand, usage line, and flag default, see the [CLI reference](./reference/cli.md).

## Install `saz`

Install the CLI with Go 1.26.11 or later:

```bash
go install github.com/gosaz-dev/gosaz/cmd/saz@latest
saz version
```

Inside an existing project, pin `saz` to the same version as the `github.com/gosaz-dev/gosaz` module in `go.mod` so code generation and migrations match the library:

```bash
go install github.com/gosaz-dev/gosaz/cmd/saz@$(go list -m -f '{{.Version}}' github.com/gosaz-dev/gosaz)
```

### Shell completion

Generate and load the completion script into your shell (it is not meant to be read) to complete commands, flags, and the values of `--database`, `--template`, and directory flags:

```bash
# bash (needs the bash-completion package), current user:
echo 'source <(saz completion bash)' >> ~/.bashrc
# zsh
saz completion zsh > "${fpath[1]}/_saz"
# fish
saz completion fish > ~/.config/fish/completions/saz.fish
# PowerShell
saz completion powershell | Out-String | Invoke-Expression
```

## Create a project and scaffold apps

`saz new` creates a project directory with `cmd/server/main.go`, `config/config.yaml`, a local `.env`, `go.mod`, and `migrations/registry.go`. Without flags, it prompts for template (`simple` or `advanced`), database (`postgres` or `sqlite`), and whether to include Docker files (`Dockerfile` and `compose.yaml`). Pass flags to skip the prompts:

```bash
saz new shop --template simple --database postgres --docker=false
cd shop
go mod tidy
```

The generated `.env` includes commented-out bootstrap admin login keys (`GOSAZ_ADMIN_USERNAME`, `GOSAZ_ADMIN_PASSWORD`) for logging into `/admin/` until a superuser exists in the users table; the generated README explains the same.

Run `go mod tidy` before your first build because the scaffold writes `go.mod` without a `go.sum`.

Add an app directory under `app/<name>/` with `saz add app`, then append models with `saz add model`:

```bash
saz add app catalog
saz add model Product --app catalog \
  --field sku:string:required,unique,max_length=64 \
  --field name:string:required,max_length=200 \
  --field price:float64:required \
  --field in_stock:bool:default=true
```

`saz add model` is flags-only: pass `--app <name>` (unless running inside `app/<name>`) and at least one repeatable `--field name:type[:opt,...]` flag with types `string`, `int64` (`int`), `bool`, `time`, and `float64` (`float`), and options `required`, `unique`, `max_length=N` (strings only), and `default=V`.

The model is appended to `app/<name>/models.go`, which is created if missing, with the `schema` import added. The struct embeds `<Model>Generated`, and the table name defaults to the snake_case model name plus `s` (`OrderItem` becomes `order_items`) unless you pass `--table`. The scaffold always adds an `int64` auto-increment `id` primary key (passing `--field id:...` is an error) and empty `Relations()` and `Hooks()` methods. It then inserts a commented `admin.Register(&admin.Config[<Model>]{})` hint into `app/<name>/admin.go`, which you enable yourself. If `admin.go` is missing, it still writes `models.go`, leaves `admin.go` untouched, and prints the registration call to add (#621). Run `saz generate` next to create `gen.go`; the model does not compile until `<Model>Generated` exists.

Other scaffolding commands:

- `saz generate`: generates `gen.go`, editable `api.go`, and `app/routes_gen.go` for all apps under `./app` (see [Generate model and API code](#generate-model-and-api-code)).
- `saz auth`: enables `identity.enabled: true` in `config/config.yaml` and wires the built-in `identity/models.User`, `admin/useradmin`, and `backends.NewStaffLoginAuthenticator` into `cmd/server/main.go` (pass `--custom` to scaffold an extending `app/auth` `User` model, generate `gen.go`, set `auth.user_model: auth.User`, and wire `identity.UseUserModel[auth.User]()`).

## Generate model and API code

After editing a model's `Fields()` or `Meta()`, run `saz generate`:

```bash
saz generate
```

With no arguments, `saz generate` recursively discovers every app under `apps.dir` (default `./app`), writes `gen.go` and an editable `api.go` next to each app's models, and updates `app/routes_gen.go` with `RegisterAll(router)`. Pass app or `app.Model` arguments to filter (for example `saz generate catalog` or `saz generate catalog.Product`).

Files whose contents did not change are not rewritten. Use `--check` in CI to fail if any generated file is stale, `--dry-run` to preview changes, and `--no-api` (or `schema.Meta{API: false}` on a model) to opt out of REST API scaffolding. `--strict` is enabled by default so unsupported schema expressions fail before writing. See [Code generation](./codegen.md) for the full contract.

## Create and apply migrations

Generate a sequential SQL migration from your models with `saz makemigrations`, then preview and apply pending streams with `saz migrate`:

```bash
saz makemigrations --with-down
saz migrate status
saz migrate up --dry-run
saz migrate up
```

By default, `saz makemigrations` scans `./app` (or `apps.dir` from config) so all apps in a multi-app project are included together and sibling tables are not diffed as removals; override the root with `--models` when needed. See [Migrations](./migrations.md) for all `makemigrations` modes, `saz migrate` subcommands (`to`, `rollback`, `show`, `lint`, `recover`, `baseline`, `identity`), ledger streams, and flags, and [CLI reference](./reference/cli.md) for every flag signature.

## Superusers, dev server, and local checks

Create a staff superuser in the identity tables with `saz createsuperuser`:

```bash
saz createsuperuser
```

`saz createsuperuser` writes a superuser through `identity.SetupIdentitySystem`. Run `saz auth` and `saz migrate up` to create the `users` table and wire database-backed admin login; without `saz auth`, the default `saz new` scaffold uses `GOSAZ_ADMIN_USERNAME` and `GOSAZ_ADMIN_PASSWORD` instead. If the database has no `users` table yet, the command fails before prompting with `users table not found: run "saz auth" and "saz migrate up" before creating a superuser`.

Run the local server from the project root:

```bash
saz runserver --port 8080
```

`saz runserver` executes `go run cmd/server/main.go` and passes `--port` via `GOSAZ_SERVER_PORT`. It does not watch files or auto-reload.

Other development commands:

- `saz test [dir]`: runs `go test ./...` with optional `--verbose` and `--coverage`.
- `saz check`: runs `go vet` by default, with optional `--staticcheck`, `--golangci-lint`, or `--all`.
- `saz shell`: starts an interactive prompt with `help`, `history`, `clear`, `models` (parses project models from AST), and `dbinfo` (prints database config).
- Commands built on `cli/core.OperationCommand` run as the `cli` system principal; the CLI has no option to act as a user.

## Next

- [CLI reference](./reference/cli.md): generated list of every command, subcommand, and flag
- [Code generation](./codegen.md): what `saz generate` writes and how API scaffolding behaves
- [Migrations](./migrations.md): SQL format, Go data migrations, and recovery
