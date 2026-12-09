---
title: Using the saz CLI
description: Install saz and run the project scaffolding, code generation, migration, and local development workflows.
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

`saz add model` accepts repeatable `--field name:type[:opt,...]` flags with types `string`, `int64` (`int`), `bool`, `time`, and `float64` (`float`), and options `required`, `unique`, `max_length=N` (strings only), and `default=V`. Without `--field`, it prompts interactively on a TTY and returns an error on non-TTY stdin unless you pass `--dry-run`.

The model is appended to `app/<name>/models.go`, which is created if missing, with the `schema` import added. The struct embeds `<Model>Generated`, and the table name defaults to the snake_case model name plus `s` (`OrderItem` becomes `order_items`) unless you pass `--table`. The scaffold always adds an `int64` auto-increment `id` primary key (passing `--field id:...` is an error) and empty `Relations()` and `Hooks()` methods. It then inserts a commented `admin.Register(&admin.Config[<Model>]{})` hint into `app/<name>/admin.go`, which you enable yourself. If `admin.go` is missing, it still writes `models.go`, leaves `admin.go` untouched, and prints the registration call to add (#621). Run `saz generate` next to create `gen.go`; the model does not compile until `<Model>Generated` exists.

Other scaffolding commands under `saz add` and `saz auth`:

- `saz add api <name>`: adds a ViewSet and serializer scaffold to `app/<app>/api.go`.
- `saz add handler <name>`: adds an HTTP handler to `app/<app>/handlers.go` (`--method`, `--path`).
- `saz add service <name>`: adds a service interface and implementation under an app (`--app`) or domain (`--domain`).
- `saz auth`: scaffolds `app/auth` and wires auth routes into `cmd/server/main.go` if that file exists (skipped without error if `cmd/server/main.go` is absent).

## Generate model and API code

After editing a model's `Fields()` or `Meta()`, run `saz generate`:

```bash
saz generate --models ./app/catalog --output ./app/catalog
```

When `--models` is omitted, `saz generate` inspects `./app` if it exists and falls back to `./models`. When `--output` is omitted, it writes into the same directory as `--models`.

Pass `--api` to write an editable `api.go` with serializers, a ViewSet, and route registration. `saz generate` always rewrites `gen.go`, and preserves an existing `api.go` so your edits stay intact. Pass `--strict` to fail if the AST parser encounters a schema expression it cannot evaluate. See [Code generation](./codegen.md) for the full contract.

## Create and apply migrations

Generate a sequential SQL migration from your models with `saz makemigrations`, then preview and apply pending streams with `saz migrate`:

```bash
saz makemigrations initial --auto --models ./app --with-down
saz migrate status
saz migrate up --dry-run
saz migrate up
```

For a multi-app project, pass the parent `--models` directory that covers all apps so sibling tables are not diffed as removals. See [Migrations](./migrations.md) for all `makemigrations` modes, `saz migrate` subcommands (`to`, `rollback`, `show`, `lint`, `recover`, `baseline`, `identity`), ledger streams, and flags, and [CLI reference](./reference/cli.md) for every flag signature.

## Superusers, dev server, and local checks

Create a staff superuser in the identity tables with `saz createsuperuser`:

```bash
saz createsuperuser
```

`saz createsuperuser` writes a superuser through `identity.SetupIdentitySystem`. Admin login uses that account only when your app wires an identity-backed login authenticator; the default `saz new` scaffold uses `GOSAZ_ADMIN_USERNAME` and `GOSAZ_ADMIN_PASSWORD` instead. If the database has no `users` table yet, the command fails before prompting with `users table not found: run "saz auth", then "saz makemigrations auth --auto --models ./app" and "saz migrate up" before creating a superuser`.

Run the local server from the project root:

```bash
saz runserver --port 8080
```

`saz runserver` executes `go run cmd/server/main.go` and passes `--port` via `GOSAZ_SERVER_PORT`. It does not watch files or auto-reload.

Other development commands:

- `saz test [dir]`: runs `go test ./...` with optional `--verbose` and `--coverage`.
- `saz check`: runs `go vet` by default, with optional `--staticcheck`, `--golangci-lint`, or `--all`.
- `saz shell`: starts an interactive prompt with `help`, `history`, `clear`, `models` (parses project models from AST), and `dbinfo` (prints database config).
- `--as <username>`: persistent root flag that resolves an existing identity user into the command context for CLI commands built on `cli/core.OperationCommand`.

## Stubs and unavailable commands

These commands and flags are registered on the CLI tree, but do not perform the work their names suggest:

- Migration stubs (`saz migrate squash`, `fake`, `force`, and `baseline --adopt`): return unavailable or not-implemented errors; see [Migrations](./migrations.md#cli-subcommands).
- `saz add api --graphql`: writes a placeholder comment only; GraphQL is not supported.
- `saz add service --inject`: writes a manual wiring placeholder comment only; there is no automatic dependency injection.
- `saz makemigrations --verbose`: reserved flag with no effect.

## Next

- [CLI reference](./reference/cli.md): generated list of every command, subcommand, and flag
- [Code generation](./codegen.md): what `saz generate` writes and how `--api` behaves
- [Migrations](./migrations.md): SQL format, Go data migrations, and recovery
