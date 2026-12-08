---
name: gosaz
description: Routes Gosaz v0.5.x application tasks to the right domain skill and states project-wide workflow, scaffolding, codegen ownership, primary-key rules, and known framework gaps. Use when starting a new Gosaz app, running saz CLI commands, planning cross-cutting features, or choosing between Gosaz skills. Do NOT use for deep model, ORM, or migration work (use gosaz-data), REST API endpoints (use gosaz-api), admin configuration (use gosaz-admin), or server, config, identity, and deployment setup (use gosaz-server).
license: MIT
compatibility: Go 1.26.11+, github.com/gosaz-dev/gosaz v0.5.x
metadata:
  author: gosaz-dev
  version: "0.5.0"
---

# Gosaz application router

Gosaz (`github.com/gosaz-dev/gosaz`, CLI `saz`) is a pre-1.0 Go web framework (`v0.5.0`) targeting Go `1.26.11+` and PostgreSQL 15. Start here to pick the right skill and follow project-wide invariants.

## Before you write code

- Check `go.mod` for the installed `github.com/gosaz-dev/gosaz` version and pin `saz` to the same version (`go install github.com/gosaz-dev/gosaz/cmd/saz@<version>`).
- Verify whether the target database is PostgreSQL 15 (CI-supported) or SQLite (partially tested; SQLite migration apply is experimental and requires cgo). MySQL and SQL Server are not implemented.
- Confirm every model uses a single auto-increment `int64` primary key named `id` before running `saz generate --api` (`orm.Manager` accepts any single integer primary key column name and takes `int64` in `Get`).
- Pick the domain skill below before editing models, APIs, admin, or server code.

## Which skill to use

| Skill | Use when working on |
|---|---|
| `gosaz-data` | Models, `schema.*Field`, relations, hooks, `saz generate`, `orm.Manager`, `orm.QuerySet`, transactions, `filter.FilterSet`, `saz makemigrations`, `saz migrate` |
| `gosaz-api` | `api.BaseViewSet`, `api.ViewSetConfig`, serializers, `api.Router`, auth, permissions, throttling, pagination, versioning, RFC 7807 errors, OpenAPI, `api/testing` |
| `gosaz-admin` | `admin.Site`, `admin.Config[T]`, admin actions, filters, saved views, login and lockout, embedded React UI, `admin.Extension` |
| `gosaz-server` | `server.NewServer`, middleware, health probes, `config.NewConfig`, `GOSAZ_*` env vars, `log`, `identity`, `operation`, deployment |

## Canonical project workflow

1. Scaffold the project and resolve dependencies:
   `saz new shop --template simple --database postgres --docker=false && cd shop && go mod tidy`
2. Add an app and define models under `app/<name>/models.go` (or run `saz add app` and `saz add model`).
3. Generate struct fields, managers, and typed field accessors into `gen.go`:
   `saz generate --strict`
4. Generate a sequential SQL migration from model diffs:
   `saz makemigrations initial --auto --models ./app --with-down`
5. Preview and apply framework, optional identity, audit, and app migrations:
   `saz migrate up --dry-run && saz migrate up`
6. Scaffold editable REST serializers, viewsets, and route registration into `api.go`:
   `saz generate --api`
7. Pass `server.WithDatabase(database)` to `server.NewServer` (it sets the ORM default that `<Model>Objects` and the admin use; never add per-manager `SetDB` calls), mount API routes and `admin.Site`, and run `saz runserver --port 8080`.

## Hard rules

- `id` primary key: `saz generate --api` requires `schema.Int64Field("id", schema.Primary(), schema.AutoIncrement())`; `orm.Manager` accepts any single integer primary key column name (`Manager.Get` takes `int64`). UUID, string, and composite primary keys return `NotImplemented`.
- Embed `<Model>Generated`: declare `type Product struct { ProductGenerated }` so `saz generate` supplies fields, tags, and `Validate()`.
- Never edit `gen.go`: `saz generate` overwrites `gen.go` on every run and refuses to overwrite it if the generated header is removed.
- Own `api.go`: `saz generate --api` creates `api.go` once when absent and leaves it untouched on later runs. When you add or rename models later, update `api.go` by hand.
- Functional schema builders: write `schema.StringField("name", schema.Required(), schema.MaxLength(200))`. Fluent `.Build()` chains do not exist.
- Static AST parsing: keep `Fields()`, `Relations()`, and `Meta()` to direct `schema.*` calls and literals. Helpers, `for` loops, and `if` branches cannot be evaluated by `saz generate` or `saz makemigrations --auto`.
- Commit generated files: commit `gen.go`, `api.go`, and `migrations/`; never commit `.env` or local `*.db` files.
- CLI stubs to avoid: `saz migrate squash`, `saz migrate fake`, `saz migrate force`, `saz migrate baseline --adopt`, `saz add api --graphql`, and `saz add service --inject` do not perform real work.

## Known gaps in v0.5.0

Do not rely on these unimplemented or ignored APIs:

- `server.RateLimit`, `server.Metrics`, and `server.ConditionalGet` are no-op middleware (#609). Use `server.RateLimitByIP`, `server.RateLimitByUser`, `api/throttling`, or `server.ETag`.
- `identity/config.IdentityConfig` fields `LockoutConfig`, `RateLimitConfig`, `SessionTimeout`, `PasswordPolicy.MaxAge`, and `PasswordPolicy.HistoryCount` are not enforced (#610).
- `api.ViewSetConfig` fields `ListFields`, `DetailFields`, `Searchable`, and `Ordering` are ignored (#611). Use serializer `Fields()`, `api/filters.SearchFilter`, and `api/filters.OrderingFilter`.
- `api/versioning` `Reverse()` returns `""` on all built-in strategies (#612).
- `api/errors.RedisStore` is a stub (#613). Use `api/errors.DatabaseStore` for idempotency keys.
- `admin.Config.SaveModel` runs on create only (#615); `UpdateObject` calls `manager.UpdateFields` directly.
- `admin.UISourceExternal` mounts no UI handler (#617). Use `UISourceEmbedded` or `UISourceStatic`.
- `server.static_files_url` is ignored (#618); `server.static_files_path` always mounts at `/static`.

## Docs

- [Introduction](https://gosaz-dev.github.io/gosaz/docs/introduction)
- [Support contract](https://gosaz-dev.github.io/gosaz/docs/status)
- [Project layout](https://gosaz-dev.github.io/gosaz/docs/project-layout)
- [Using the saz CLI](https://gosaz-dev.github.io/gosaz/docs/cli)
- [CLI reference](https://gosaz-dev.github.io/gosaz/docs/reference/cli)
- [Tutorial: build a catalog app](https://gosaz-dev.github.io/gosaz/docs/tutorial)
- [Upgrading](https://gosaz-dev.github.io/gosaz/docs/upgrading)
- [Machine-readable index (`llms.txt`)](https://gosaz-dev.github.io/gosaz/llms.txt)
