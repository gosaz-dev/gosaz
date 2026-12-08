---
title: Introduction
description: What Gosaz is, who it is for, how models connect to migrations, REST APIs, and the admin UI, and where to go next.
---

# Introduction

Gosaz is a pre-1.0 (`v0.5.0`) Go web framework for database-backed applications. It brings a schema DSL, code generation, an ORM, SQL migrations, a REST API layer, an identity package, an HTTP server, and an embedded React admin into one module (`github.com/gosaz-dev/gosaz`) and one CLI (`saz`).

Use Gosaz if you are building a PostgreSQL-backed service or internal tool in Go and want models, migrations, CRUD endpoints, and an admin panel wired around one schema definition. Skip Gosaz if you need MySQL or SQL Server, non-`int64` primary keys, GraphQL, background job queues, or a post-1.0 stability guarantee. The [support contract](./status.md) records the test tier and limits of every capability.

## Schema and generated queries

You define each model as a Go struct that embeds its generated struct and returns its schema from `Fields()`:

```go
type Article struct {
	ArticleGenerated
}

func (Article) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("title", schema.MaxLength(200)),
		schema.TextField("content"),
		schema.TimeField("published_at", schema.AutoNow()),
	}
}
```

Run `saz generate` to write `gen.go` with `ArticleGenerated`, `ArticleObjects`, and `ArticleFieldsInstance`. A generated field expression checks the value type at compile time:

```go
a := models.ArticleFieldsInstance

qs, err := models.ArticleObjects.Filter(a.Title.Contains("Go"))
if err != nil {
	return err
}
articles, err := qs.OrderBy(a.PublishedAt.Desc()).Limit(10).All(ctx)
```

Gosaz also accepts string field names at run time through `orm.Where`, `orm.F`, `OrderBy`, and relation loaders. Invalid dynamic names fail during query construction or execution rather than at compile time.

## From model to migrations, API, and admin

The same model drives migrations, HTTP endpoints, and the admin UI.

Generate and apply a SQL migration:

```bash
saz makemigrations add_articles --auto --models ./models
saz migrate up
```

`saz makemigrations --auto` compares your model definitions against the existing migration files and writes a numbered `.sql` migration. `saz migrate up` applies pending framework, optional identity, audit, and application migrations in order.

Generate editable REST API scaffolding on the first run:

```bash
saz generate --api
```

`saz generate` overwrites `gen.go` on every run. With `--api`, it creates an editable `api.go` containing serializers, viewsets, and `RegisterAPIRoutes` when `api.go` does not exist yet, and leaves an existing `api.go` untouched on later runs. Generated managers use the ORM's default database, which `server.NewServer(..., server.WithDatabase(database))` sets, so mounting the routes is all that's left:

```go
srv.RegisterRoutes(func(router *server.Router) {
	models.RegisterAPIRoutes(router) // serves /api/v1/articles/
})
```

Register the model on an `admin.Site` and mount its handler to serve the embedded React admin UI:

```go
site := admin.NewSite("blog")

_, err := admin.RegisterWithSite(site, &admin.Config[models.Article]{
	ListDisplay:  []admin.Field{models.ArticleFieldsInstance.Title},
	SearchFields: []admin.Field{models.ArticleFieldsInstance.Title},
})
if err != nil {
	return err
}

srv.RegisterRoutes(func(router *server.Router) {
	router.Mount("/admin", site.Handler())
})
```

## What Gosaz does not do yet

PostgreSQL 15 is the primary CI-gated database; PostgreSQL 16 and SQLite are partially tested, and SQLite migration apply is experimental. Generated REST APIs and the admin UI are partially tested.

Gosaz does not implement MySQL or SQL Server drivers, UUID/string/composite primary keys, grouped or custom aggregates, window functions, set operations (`Union`, `Intersection`, `Difference`), full-text search, admin file uploads, GraphQL, background task queues, OAuth/OIDC login, distributed caching, or multi-database routing. See the [support contract](./status.md) for the exact boundaries and test evidence.

## Capabilities by area

- [Models and schema DSL](./models.md): functional field builders (`schema.StringField`, `schema.ForeignKeyField`, `schema.TypedField`, `schema.GeneratedColumn`), indexes, constraints, and [lifecycle hooks](./lifecycle.md) (`BeforeCreate`, `BeforeSave`, `Clean`, `AfterSave`).
- [Code generation](./codegen.md): `saz generate` parses model ASTs to write `gen.go` (managers, typed fields) and, with `--api`, an initial editable `api.go`. Generated APIs require an auto-increment `int64` primary key named `id`.
- [ORM and querying](./querying.md): typed `QuerySet` chaining, `SelectRelated` and `PrefetchRelated` ([relations](./relations.md)), `Values`/`ValuesList`, `Only`/`Defer`, `Annotate`, `BulkUpdate`, `UpdateBuilder`, scalar `AggregateValues`, raw SQL via `Manager.RawQuery`/`RawExec` or `*sql.DB`, and [transactions](./transactions.md) with savepoints.
- [Migrations](./migrations.md): AST-driven SQL diffing (`saz makemigrations --auto`), Go data migrations (`--go`), single-file `.sql` migrations with SHA-256 checksums, `-- gosaz:down` rollbacks, `saz migrate up`, `to`, `rollback`, `status`, `show`, `lint`, `baseline`, and `recover`.
- [Filtering](./filtering.md): `filter.FilterSet[T]` parses HTTP query parameters into ORM expressions using explicit field and lookup allowlists and complexity validation.
- [REST API](./api/overview.md): `api.BaseViewSet` ([viewsets](./api/viewsets.md)), [serializers](./api/serializers.md), page-number [pagination](./api/pagination.md), [authentication](./api/authentication.md) (token, session, JWT, Basic, API key), [permissions](./api/permissions.md), [throttling](./api/throttling.md), [versioning](./api/versioning.md), [renderers and parsers](./api/renderers-parsers.md), [OpenAPI](./api/openapi.md) metadata, and RFC 7807 [errors](./api/errors.md) with idempotency middleware.
- [Admin](./admin/overview.md): embedded React 19 [admin UI](./admin/ui.md) and REST API with configurable list columns, filters, forms, [actions](./admin/actions.md), exports, saved views, inline related rows, [change history](./audit-log.md), and [UI extensions](./admin/extensions.md).
- [Identity](./identity.md): users, groups, permissions, bcrypt password hashing, sessions, tokens, and pluggable authentication backends.
- [Server and operations](./server/overview.md): `server.NewServer` installs request IDs, `RealIP`, error handling, CSRF origin protection, and optional logging (when a logger is provided), request size limits, sessions (when `security.session_secret` is set), [health endpoints](./server/health.md), static files, and graceful shutdown. See [middleware](./server/middleware.md), [configuration](./configuration.md), [security](./security.md), [logging](./logging.md), [operations](./operations.md), [deployment](./deployment.md), and [testing](./testing.md).
- [CLI](./cli.md): `saz` scaffolds projects, apps, models, APIs, handlers, services, and auth; runs codegen, migrations, tests, static checks, superuser creation, and an inspection shell. See the [CLI reference](./reference/cli.md).

## Next

- [Installation](./installation.md)
- [Models and schema DSL](./models.md)
- [Support contract](./status.md)
- [Compare Gosaz with Django and Go frameworks](./compare.md)
