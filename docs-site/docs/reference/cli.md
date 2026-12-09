---
title: CLI reference
description: Generated reference of every saz command, subcommand, and flag.
---

# CLI reference

This file is generated from `cli.BuildRootCommand()`. Regenerate it with `go run ./internal/tools/clidocs`.

## `saz`

Gosaz framework CLI

Command-line interface for the Gosaz framework

```text
saz
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--as` |  | `string` |  | run business commands as an existing username |

## `saz add`

Add components to your project

Add apps, models, handlers, APIs, and services to your Gosaz project

```text
saz add
```

### `saz add api`

Add a new API endpoint to an app

Add a new REST API endpoint (viewset + serializer) to an app's api.go file

```text
saz add api [resource-name] [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--app` |  | `string` |  | App name (auto-detected if in app directory) |
| `--dry-run` |  | `bool` | `false` | Preview changes without writing files |
| `--graphql` |  | `bool` | `false` | Write a placeholder comment only; GraphQL is not supported |
| `--model` |  | `string` |  | Model name for the API |
| `--resource` |  | `string` |  | URL resource path (default: resource-name) |

### `saz add app`

Add a new app to the project

Create a new app directory with models.go and admin.go files

```text
saz add app [app-name] [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--example` |  | `bool` | `false` | Include an example model in models.go |

### `saz add handler`

Add a new HTTP handler to an app

Add a new HTTP handler function to an app's handlers.go file

```text
saz add handler [handler-name] [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--app` |  | `string` |  | App name (auto-detected if in app directory) |
| `--dry-run` |  | `bool` | `false` | Preview changes without writing files |
| `--method` |  | `string` | `GET` | HTTP method (GET, POST, PUT, DELETE, PATCH) |
| `--path` |  | `string` |  | URL path for the handler |

### `saz add model`

Add a new model to an app

Add a new model definition to an app's models.go file

```text
saz add model [model-name] [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--app` |  | `string` |  | App name (auto-detected if in app directory) |
| `--dry-run` |  | `bool` | `false` | Preview changes without writing files |
| `--field` |  | `stringArray` | `[]` | Field definition in name\:type[\:opt,...] format (repeatable; opts: required, unique, max_length=N, default=V) |
| `--table` |  | `string` |  | Table name (default: pluralized model name) |

### `saz add service`

Add a new service to an app or domain

Add a new service (business logic layer) to an app or domain

```text
saz add service [service-name] [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--app` |  | `string` |  | App name (for app-level service) |
| `--domain` |  | `string` |  | Domain name (for domain-level service) |
| `--dry-run` |  | `bool` | `false` | Preview changes without writing files |
| `--inject` |  | `bool` | `false` | Write a manual dependency wiring placeholder only; no automatic injection |

## `saz auth`

Scaffold authentication app

Create a complete authentication app with users, sessions, and JWT support

```text
saz auth
```

## `saz check`

Run code quality checks

Run static analysis and code quality checks (go vet, staticcheck, golangci-lint)

```text
saz check [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--all` |  | `bool` | `false` | Run all available checks |
| `--golangci-lint` |  | `bool` | `false` | Run golangci-lint (requires golangci-lint to be installed) |
| `--path` |  | `string` | `.` | Path to check (default: current directory) |
| `--staticcheck` |  | `bool` | `false` | Run staticcheck (requires staticcheck to be installed) |
| `--vet` |  | `bool` | `true` | Run go vet |

## `saz completion`

Generate the autocompletion script for the specified shell

Generate a shell completion script for saz. Load it into your shell; it is not meant to be read.

    # bash (needs the bash-completion package), current user:
    echo 'source &lt;(saz completion bash)' &gt;&gt; ~/.bashrc
    # zsh
    saz completion zsh &gt; "$\{fpath[1]\}/_saz"
    # fish
    saz completion fish &gt; ~/.config/fish/completions/saz.fish
    # PowerShell
    saz completion powershell | Out-String | Invoke-Expression

```text
saz completion
```

### `saz completion bash`

Generate the autocompletion script for bash

Generate the autocompletion script for the bash shell.

This script depends on the 'bash-completion' package.
If it is not installed already, you can install it via your OS's package manager.

To load completions in your current shell session:

	source &lt;(saz completion bash)

To load completions for every new session, execute once:

#### Linux:

	saz completion bash &gt; /etc/bash_completion.d/saz

#### macOS:

	saz completion bash &gt; $(brew --prefix)/etc/bash_completion.d/saz

You will need to start a new shell for this setup to take effect.

```text
saz completion bash
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--no-descriptions` |  | `bool` | `false` | disable completion descriptions |

### `saz completion fish`

Generate the autocompletion script for fish

Generate the autocompletion script for the fish shell.

To load completions in your current shell session:

	saz completion fish | source

To load completions for every new session, execute once:

	saz completion fish &gt; ~/.config/fish/completions/saz.fish

You will need to start a new shell for this setup to take effect.

```text
saz completion fish [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--no-descriptions` |  | `bool` | `false` | disable completion descriptions |

### `saz completion powershell`

Generate the autocompletion script for powershell

Generate the autocompletion script for powershell.

To load completions in your current shell session:

	saz completion powershell | Out-String | Invoke-Expression

To load completions for every new session, add the output of the above command
to your powershell profile.

```text
saz completion powershell [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--no-descriptions` |  | `bool` | `false` | disable completion descriptions |

### `saz completion zsh`

Generate the autocompletion script for zsh

Generate the autocompletion script for the zsh shell.

If shell completion is not already enabled in your environment you will need
to enable it.  You can execute the following once:

	echo "autoload -U compinit; compinit" &gt;&gt; ~/.zshrc

To load completions in your current shell session:

	source &lt;(saz completion zsh)

To load completions for every new session, execute once:

#### Linux:

	saz completion zsh &gt; "$\{fpath[1]\}/_saz"

#### macOS:

	saz completion zsh &gt; $(brew --prefix)/share/zsh/site-functions/_saz

You will need to start a new shell for this setup to take effect.

```text
saz completion zsh [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--no-descriptions` |  | `bool` | `false` | disable completion descriptions |

## `saz createsuperuser`

Create admin superuser

Create a superuser account for the admin interface

```text
saz createsuperuser
```

## `saz generate`

Generate code from schema definitions

Parse schema definitions and generate type-safe models, managers, and querysets

```text
saz generate [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--api` |  | `bool` | `false` | Generate REST API ViewSets, Serializers, and routes |
| `--models` |  | `string` |  | Directory containing schema definitions (default: ./app if it exists, otherwise ./models) |
| `--output` |  | `string` |  | Output directory for generated code (default: same as --models) |
| `--strict` |  | `bool` | `false` | Fail when model expressions cannot be evaluated during generation |

## `saz makemigrations`

Create a new migration file

Detect model changes and create a sequential migration file (for example, 000001_initial.sql). Pass a name to override the default, --empty for a blank SQL file, or --go for a Go data migration.

```text
saz makemigrations [name] [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--empty` |  | `bool` | `false` | Create an empty SQL migration file |
| `--go` |  | `bool` | `false` | Create a Go data migration skeleton |
| `--models` |  | `string` |  | Directory containing the apps' models (default: apps.dir from config, else ./app) |
| `--no-rename` |  | `bool` | `false` | Keep add/drop SQL for probable column renames |
| `--path` |  | `string` | `./migrations` | Path to migrations directory |
| `--rename` |  | `stringSlice` | `[]` | Treat a column change as a rename (table.old\:new); repeat for multiple columns |
| `--verbose` |  | `bool` | `false` | Print the SQL of each generated migration |
| `--with-down` |  | `bool` | `false` | Include a rollback section or Go down callback |

## `saz migrate`

Migration management commands

Commands for managing database migrations

Aliases: `migrations`

```text
saz migrate
```

### `saz migrate baseline`

Verify recorded migration up checksums

```text
saz migrate baseline [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--adopt` |  | `bool` | `false` | Unsupported with the native migration ledger |
| `--app-cmd` |  | `string` |  | Go package path for delegating Go migrations (default ./cmd/server) |
| `--ddl-lock-timeout` |  | `duration` | `0s` | PostgreSQL SET LOCAL lock_timeout per migration |
| `--direct-dsn` |  | `string` |  | Use a direct PostgreSQL connection for migration streams |
| `--lock-wait` |  | `duration` | `0s` | Advisory lock wait timeout across all streams (default 15m) |
| `--path` |  | `string` | `./migrations` | Path to migrations directory |
| `--schema` |  | `string` |  | PostgreSQL schema for migration ledger and advisory lock (default current_schema(), or public) |
| `--statement-timeout` |  | `duration` | `0s` | PostgreSQL statement timeout per migration (default connection setting) |

### `saz migrate fake`

Legacy command unavailable with the native ledger

```text
saz migrate fake [version] [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--fake-initial` |  | `bool` | `false` | Unsupported with the native migration ledger |
| `--path` |  | `string` | `./migrations` | Path to migrations directory |

### `saz migrate force`

Use recover to resolve an incomplete migration

```text
saz migrate force <version> [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--path` |  | `string` | `./migrations` | Path to migrations directory |

### `saz migrate identity`

Apply built-in identity migrations

Apply embedded migrations for the built-in identity tables (users, sessions, permissions, groups, and tokens)

```text
saz migrate identity
```

### `saz migrate lint`

Lint migration files

Check migration files for common issues and best practices

```text
saz migrate lint [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--path` |  | `string` | `./migrations` | Path to migrations directory |
| `--verbose` |  | `bool` | `false` | Enable verbose output including parse errors |

### `saz migrate makemigrations`

Create a new migration file

Detect model changes and create a sequential migration file (for example, 000001_initial.sql). Pass a name to override the default, --empty for a blank SQL file, or --go for a Go data migration.

```text
saz migrate makemigrations [name] [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--empty` |  | `bool` | `false` | Create an empty SQL migration file |
| `--go` |  | `bool` | `false` | Create a Go data migration skeleton |
| `--models` |  | `string` |  | Directory containing the apps' models (default: apps.dir from config, else ./app) |
| `--no-rename` |  | `bool` | `false` | Keep add/drop SQL for probable column renames |
| `--path` |  | `string` | `./migrations` | Path to migrations directory |
| `--rename` |  | `stringSlice` | `[]` | Treat a column change as a rename (table.old\:new); repeat for multiple columns |
| `--verbose` |  | `bool` | `false` | Print the SQL of each generated migration |
| `--with-down` |  | `bool` | `false` | Include a rollback section or Go down callback |

### `saz migrate recover`

Inspect or resolve incomplete migrations

```text
saz migrate recover [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--app-cmd` |  | `string` |  | Go package path for delegating Go migrations (default ./cmd/server) |
| `--ddl-lock-timeout` |  | `duration` | `0s` | PostgreSQL SET LOCAL lock_timeout per migration |
| `--delete-failed` |  | `bool` | `false` | Remove an incomplete version after verifying its up changes are absent |
| `--direct-dsn` |  | `string` |  | Use a direct PostgreSQL connection for migration streams |
| `--lock-wait` |  | `duration` | `0s` | Advisory lock wait timeout across all streams (default 15m) |
| `--mark-applied` |  | `bool` | `false` | Mark an incomplete version applied after verifying its up changes |
| `--path` |  | `string` | `./migrations` | Path to migrations directory |
| `--schema` |  | `string` |  | PostgreSQL schema for migration ledger and advisory lock (default current_schema(), or public) |
| `--statement-timeout` |  | `duration` | `0s` | PostgreSQL statement timeout per migration (default connection setting) |
| `--verify` |  | `bool` | `false` | Verify applied versions against their recorded up checksums |
| `--version` |  | `uint64` | `0` | Version to resolve (required with either recovery action) |

### `saz migrate rollback`

Roll back applied application migrations

```text
saz migrate rollback [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--app-cmd` |  | `string` |  | Go package path for delegating Go migrations (default ./cmd/server) |
| `--ddl-lock-timeout` |  | `duration` | `0s` | PostgreSQL SET LOCAL lock_timeout per migration |
| `--direct-dsn` |  | `string` |  | Use a direct PostgreSQL connection for migration streams |
| `--lock-wait` |  | `duration` | `0s` | Advisory lock wait timeout across all streams (default 15m) |
| `--path` |  | `string` | `./migrations` | Path to migrations directory |
| `--schema` |  | `string` |  | PostgreSQL schema for migration ledger and advisory lock (default current_schema(), or public) |
| `--statement-timeout` |  | `duration` | `0s` | PostgreSQL statement timeout per migration (default connection setting) |
| `--steps` |  | `int` | `1` | Number of migrations to revert in reverse application order |
| `--to` |  | `uint64` | `0` | Revert applied versions above this version (0 reverts all) |

### `saz migrate show`

Show migration plan or specific migration

Display the migration plan that would be generated, or show a specific migration file

```text
saz migrate show [version] [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--models` |  | `string` |  | Directory containing the apps' models (default: apps.dir from config, else ./app) |
| `--path` |  | `string` | `./migrations` | Path to migrations directory |
| `--sql` |  | `bool` | `false` | Show raw SQL (for specific migration, shows both up and down) |
| `--verbose` |  | `bool` | `false` | Enable verbose output including parse errors |

### `saz migrate squash`

Migration squashing is not implemented yet

Migration squashing is not implemented yet.

```text
saz migrate squash <start_version> <end_version> <name> [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--path` |  | `string` | `./migrations` | Reserved migration directory path (squash is not implemented yet) |

### `saz migrate status`

Show applied, failed, and pending migrations

```text
saz migrate status [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--app-cmd` |  | `string` |  | Go package path for delegating Go migrations (default ./cmd/server) |
| `--ddl-lock-timeout` |  | `duration` | `0s` | PostgreSQL SET LOCAL lock_timeout per migration |
| `--direct-dsn` |  | `string` |  | Use a direct PostgreSQL connection for migration streams |
| `--lock-wait` |  | `duration` | `0s` | Advisory lock wait timeout across all streams (default 15m) |
| `--path` |  | `string` | `./migrations` | Path to migrations directory |
| `--schema` |  | `string` |  | PostgreSQL schema for migration ledger and advisory lock (default current_schema(), or public) |
| `--statement-timeout` |  | `duration` | `0s` | PostgreSQL statement timeout per migration (default connection setting) |

### `saz migrate to`

Apply application migrations through a target version

```text
saz migrate to <version> [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--allow-destructive` |  | `bool` | `false` | Apply migrations that delete data |
| `--allow-out-of-order` |  | `bool` | `false` | Apply pending versions lower than an applied version |
| `--app-cmd` |  | `string` |  | Go package path for delegating Go migrations (default ./cmd/server) |
| `--ddl-lock-timeout` |  | `duration` | `0s` | PostgreSQL SET LOCAL lock_timeout per migration |
| `--direct-dsn` |  | `string` |  | Use a direct PostgreSQL connection for migration streams |
| `--identity` |  | `bool` | `false` | Include built-in identity migrations (defaults to identity.enabled) |
| `--lock-wait` |  | `duration` | `0s` | Advisory lock wait timeout across all streams (default 15m) |
| `--path` |  | `string` | `./migrations` | Path to migrations directory |
| `--schema` |  | `string` |  | PostgreSQL schema for migration ledger and advisory lock (default current_schema(), or public) |
| `--statement-timeout` |  | `duration` | `0s` | PostgreSQL statement timeout per migration (default connection setting) |

### `saz migrate up`

Apply pending migrations

Aliases: `apply`

```text
saz migrate up [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--allow-destructive` |  | `bool` | `false` | Apply migrations that delete data |
| `--allow-out-of-order` |  | `bool` | `false` | Apply pending versions lower than an applied version |
| `--app-cmd` |  | `string` |  | Go package path for delegating Go migrations (default ./cmd/server) |
| `--ddl-lock-timeout` |  | `duration` | `0s` | PostgreSQL SET LOCAL lock_timeout per migration |
| `--direct-dsn` |  | `string` |  | Use a direct PostgreSQL connection for migration streams |
| `--dry-run` |  | `bool` | `false` | Preview migrations without applying them |
| `--identity` |  | `bool` | `false` | Include built-in identity migrations (defaults to identity.enabled) |
| `--lock-wait` |  | `duration` | `0s` | Advisory lock wait timeout across all streams (default 15m) |
| `--path` |  | `string` | `./migrations` | Path to migrations directory |
| `--schema` |  | `string` |  | PostgreSQL schema for migration ledger and advisory lock (default current_schema(), or public) |
| `--statement-timeout` |  | `duration` | `0s` | PostgreSQL statement timeout per migration (default connection setting) |

## `saz new`

Create a new Gosaz project

Create a new Gosaz project with the specified name. Choose between Simple (default) or Advanced template.

```text
saz new [project-name] [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--database` |  | `string` |  | Database type: postgres or sqlite (default: postgres) |
| `--docker` |  | `bool` | `false` | Include Docker setup (Dockerfile and compose.yaml) |
| `--path` |  | `string` |  | Path where project will be created (default: project-name) |
| `--skip-tidy` |  | `bool` | `false` | Don't run go mod tidy (for offline use); run it yourself before building |
| `--template` |  | `string` |  | Project template: simple or advanced (default: simple) |

## `saz runserver`

Run development server

Start the development web server

```text
saz runserver [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--port` |  | `string` |  | Port to run server on (overrides config) |

## `saz shell`

Interactive shell

Start an interactive shell with framework context

```text
saz shell
```

## `saz test`

Run tests

Run all tests in the project using go test

```text
saz test [dir] [flags]
```

| Name | Shorthand | Type | Default | Usage |
| --- | --- | --- | --- | --- |
| `--coverage` |  | `bool` | `false` | Show coverage |
| `--verbose` |  | `bool` | `false` | Verbose output |

## `saz version`

Print the version number of Gosaz

Print the Gosaz version.

```text
saz version
```
