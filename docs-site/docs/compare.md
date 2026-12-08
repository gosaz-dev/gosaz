---
title: Compare Gosaz with Django and Go frameworks
description: Factual comparison of Gosaz v0.5.0 against Django, Django REST Framework, Beego, GoFrame, and Ent.
---

# Compare Gosaz with Django and Go frameworks

Gosaz (`v0.5.0`, pre-1.0) combines schema-defined models, generated typed queries, SQL migrations, a REST API layer, identity, an HTTP server, and an embedded React admin in Go. This page compares Gosaz with Django and with three Go options: Beego, GoFrame, and Ent. For Gosaz's test tiers and limits, see the [support contract](./status.md).

## Coming from Django and Django REST Framework

Developers familiar with [Django](https://docs.djangoproject.com/en/stable/) and [Django REST Framework (DRF)](https://www.django-rest-framework.org/) will recognize the overall workflow, with one structural difference: Gosaz uses an ahead-of-time code generation step (`saz generate`) instead of runtime model discovery.

| Django / DRF concept | Gosaz equivalent | Gosaz docs |
| --- | --- | --- |
| [Models](https://docs.djangoproject.com/en/stable/topics/db/models/) (`models.Model`) | Structs embedding `<Model>Generated` and implementing `schema.Schema` (`Fields()`, `Relations()`, `Meta()`, `Hooks()`) with functional builders (`schema.StringField`, `schema.Int64Field`, `schema.TypedField`) | [Models](./models.md) |
| [Migrations](https://docs.djangoproject.com/en/stable/topics/migrations/) (`makemigrations`, `migrate`) | `saz makemigrations` (AST model diffing to single-file `.sql` or `--go` data migrations) and `saz migrate up`, `to`, `rollback`, `status`, `recover` (Supported on PostgreSQL 15; SQLite apply is experimental) | [Migrations](./migrations.md) |
| [QuerySets and Managers](https://docs.djangoproject.com/en/stable/topics/db/queries/) (`objects`) | Generated `<Model>Objects` (`orm.Manager`) and `orm.QuerySet` with generated typed field expressions (`Filter`, `Exclude`, `OrderBy`, `SelectRelated`, `PrefetchRelated`, `Count`, `Exists`, scalar `AggregateValues`) | [Querying](./querying.md) |
| [Django admin](https://docs.djangoproject.com/en/stable/ref/contrib/admin/) (`admin.site.register`, `ModelAdmin`) | `admin.Site` with `admin.Register` / `admin.RegisterWithSite` and `admin.Config[T]`, serving an embedded React 19 UI and admin REST API (partially tested) | [Admin overview](./admin/overview.md) |
| [DRF serializers and viewsets](https://www.django-rest-framework.org/api-guide/viewsets/) | `api.ModelSerializer` / `api.BaseSerializer`, `api.BaseViewSet`, and `api.Router`, with initial scaffolding from `saz generate --api` (partially tested) | [REST API overview](./api/overview.md) |
| [Authentication](https://docs.djangoproject.com/en/stable/topics/auth/) (`django.contrib.auth`) and [DRF auth](https://www.django-rest-framework.org/api-guide/authentication/) | `identity` package (users, bcrypt password hashing, sessions, tokens, groups, permissions; Supported on PostgreSQL) and `api/authentication` (`Token`, `Session`, `JWT`, `Basic`, `APIKey`) | [Identity](./identity.md), [Authentication](./api/authentication.md) |
| [Signals](https://docs.djangoproject.com/en/stable/topics/signals/) and `clean()` | `Hooks() *schema.ModelHooks`: `BeforeCreate`, `AfterCreate`, `BeforeUpdate`, `AfterUpdate`, `BeforeSave`, `AfterSave`, `BeforeDelete`, `AfterDelete`, and `Clean` | [Lifecycle hooks](./lifecycle.md) |
| `django-filter` `FilterSet` | `filter.FilterSet[T]` parsing allowed query parameters into ORM expressions with explicit field and lookup allowlists | [Filtering](./filtering.md) |

### Differences from Django

Code generation is explicit. `saz generate` parses model Go files via AST without executing them, writes `gen.go` on every run, and creates an editable `api.go` on the first `--api` run (leaving an existing `api.go` untouched). Because AST parsing evaluates a documented subset of Go expressions, dynamic field-building loops are rejected (see [Models](./models.md)).

Primary keys are restricted. Generated REST APIs require a single auto-increment `int64` primary key named `id`, and `orm.Manager` only supports integer primary keys (`Manager.Get` takes `int64`). UUID, string, and composite primary keys are not implemented.

Database support is narrower. PostgreSQL 15 is the CI-gated database; PostgreSQL 16 and SQLite (via `github.com/mattn/go-sqlite3`, requiring cgo) are partially tested, and SQLite migration apply is experimental. MySQL, MariaDB, and SQL Server are not implemented.

Several Django features do not exist in Gosaz `v0.5.0`:

- Admin file uploads (the admin API returns HTTP `415` with `unsupported_capability`; file fields render read-only).
- Multiple databases, read replicas, and distributed transactions.
- Grouped/custom aggregates, `STDDEV`/`VARIANCE`, QuerySet set operations (`Union`, `Intersection`, `Difference`), window functions, recursive CTEs, and full-text search.
- Background task queues, schedulers, social/OAuth/OIDC login, GraphQL, distributed caching (Redis/Memcached), multi-tenancy, and admin/API plugins (`registry.RegisterPlugin` returns `NotImplemented`).

Choose Django when you want a mature post-1.0 Python framework with broad database support, third-party packages, and no code-generation step. Choose Gosaz when you want a compiled Go binary with typed query expressions and a single PostgreSQL-backed stack, and can accept pre-1.0 churn.

## Comparing Go options

| Project | Scope | Data access and migrations | Tooling and built-in layers |
| --- | --- | --- | --- |
| Gosaz (`v0.5.0`) | Full-stack web framework (pre-1.0) | Schema DSL, `saz generate` typed queries, AST-diffed SQL and Go migrations; Supported on PostgreSQL 15, partially tested on PostgreSQL 16 and SQLite (SQLite apply experimental) | `saz` CLI, identity, HTTP middleware, health checks, REST API layer (partially tested), embedded React admin UI (partially tested) |
| [Beego](https://github.com/beego/beego) | MVC web framework for web apps, REST APIs, and backend services | [`client/orm`](https://pkg.go.dev/github.com/beego/beego/v2/client/orm) supporting MySQL, PostgreSQL, and SQLite | `bee` CLI, annotation router, auto API docs, [`core/admin`](https://pkg.go.dev/github.com/beego/beego/v2/core/admin) (health checks, profiling, task commands) |
| [GoFrame](https://github.com/gogf/gf) | Modular application framework usable as a full framework or standalone packages | [`gf gen dao`](https://goframe.org/en/docs/cli/gen-dao) generates DAO, entity, and model code from database tables | `gf` CLI, modular HTTP server, config, logging, and database packages |
| [Ent](https://entgo.io/docs/getting-started) | Entity framework / ORM (not a web framework) | Schema as Go code with statically typed generated client; supports MySQL, MariaDB, TiDB, PostgreSQL, CockroachDB, SQLite, and Gremlin; [automatic](https://entgo.io/docs/migrate) and [versioned](https://entgo.io/docs/versioned-migrations) migrations | Code generator focused on graph-based entity modeling and queries |

### When to choose each

Choose [Beego](https://github.com/beego/beego) if you want an MVC Go web framework with an annotation router, the `bee` tool, and MySQL support in its ORM.

Choose [GoFrame](https://github.com/gogf/gf) if you prefer database-first code generation (`gf gen dao`) or want modular packages you can adopt independently.

Choose [Ent](https://entgo.io/docs/getting-started) if you want a dedicated schema-as-code ORM with graph traversals and support for MySQL, MariaDB, TiDB, CockroachDB, or Gremlin, and prefer wiring your own HTTP router, auth, and admin UI.

Choose Gosaz if you are targeting PostgreSQL 15, accept pre-1.0 minor-release breaking changes, and want schema-first models, generated typed queries, SQL migrations, a REST API layer, identity, and an embedded React admin in one framework.

## See also

- [Support contract](./status.md)
- [Introduction](./introduction.md)
- [Roadmap](./roadmap.md)
