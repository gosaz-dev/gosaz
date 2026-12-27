<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs-site/static/img/brand/gosaz-horizontal-dark.svg">
  <img src="docs-site/static/img/brand/gosaz-horizontal-light.svg" alt="Gosaz Go web framework" width="320">
</picture>

Schema-first Go web framework. Define a model once to get migrations, typed ORM queries, a REST API and an admin panel.

[![Tests](https://github.com/gosaz-dev/gosaz/actions/workflows/test.yml/badge.svg?branch=master)](https://github.com/gosaz-dev/gosaz/actions/workflows/test.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/gosaz-dev/gosaz.svg)](https://pkg.go.dev/github.com/gosaz-dev/gosaz)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

[Documentation](https://gosaz-dev.github.io/gosaz/docs/) ·
[Tutorial](https://gosaz-dev.github.io/gosaz/docs/tutorial) ·
[Status](https://gosaz-dev.github.io/gosaz/docs/status) ·
[Example app](https://github.com/gosaz-dev/ecommerce-example)

</div>

Gosaz is a Go web framework for PostgreSQL and SQLite with AST code generation, a typed ORM, single-file SQL migrations, DRF-style REST viewsets and an embedded React admin panel. It is pre-1.0 (`v0.7.0`): public APIs, generated code and CLI flags can change between minor releases. PostgreSQL 15 is the CI-gated database; SQLite is partially tested and SQLite migration apply is experimental. Check the [support status](https://gosaz-dev.github.io/gosaz/docs/status) before deploying.

## Install

Gosaz requires Go 1.26.11 or later.

```bash
go install github.com/gosaz-dev/gosaz/cmd/saz@latest
```

Add the library to an existing Go module:

```bash
go get github.com/gosaz-dev/gosaz@latest
```

## Example

A model:

```go
package catalog

import "github.com/gosaz-dev/gosaz/schema"

type Product struct {
	ProductGenerated
}

func (Product) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("name", schema.Required(), schema.MaxLength(200)),
		schema.Float64Field("price", schema.Required()),
		schema.BoolField("is_active", schema.Default(true)),
	}
}

func (Product) Meta() schema.Meta {
	return schema.Meta{TableName: "products"}
}
```

Run `saz generate` to write `gen.go` with `ProductGenerated`, `ProductObjects` and typed field accessors, and add `--api` on the first run to generate an editable `api.go`.

A typed query, using the code `saz generate` writes for it:

```go
p := catalog.ProductFields

qs, err := catalog.ProductObjects.Filter(orm.And(p.IsActive.Eq(true), p.Price.Lte(150)))
if err != nil {
	return err
}
products, err := qs.OrderBy(p.Price.Desc()).Limit(20).All(ctx)
```

Register the model with the admin site:

```go
admin.Register(&admin.Config[catalog.Product]{
	ListDisplay:  []admin.Field[catalog.Product]{p.Name, p.Price, p.IsActive},
	SearchFields: []admin.Field[catalog.Product]{p.Name},
})
```

Generate and apply SQL migrations from the model:

```bash
saz makemigrations
saz migrate up
```

## Start a project

```bash
saz new myapp --database postgres --template simple --docker=false
cd myapp
saz add app blog --example
go mod tidy
saz makemigrations
saz migrate up
```

To try a larger application first, run the standalone [ecommerce example](https://github.com/gosaz-dev/ecommerce-example) (models, migrations, REST endpoints, identity and the embedded React admin).

## Documentation

- [Introduction](https://gosaz-dev.github.io/gosaz/docs/) and [Installation](https://gosaz-dev.github.io/gosaz/docs/installation)
- [Tutorial](https://gosaz-dev.github.io/gosaz/docs/tutorial): models, REST API and admin panel
- [Models](https://gosaz-dev.github.io/gosaz/docs/models), [Querying](https://gosaz-dev.github.io/gosaz/docs/querying) and [Migrations](https://gosaz-dev.github.io/gosaz/docs/migrations)
- [REST API](https://gosaz-dev.github.io/gosaz/docs/api/overview), [Admin](https://gosaz-dev.github.io/gosaz/docs/admin/overview) and [Identity](https://gosaz-dev.github.io/gosaz/docs/identity)
- [CLI guide](https://gosaz-dev.github.io/gosaz/docs/cli), [Deployment](https://gosaz-dev.github.io/gosaz/docs/deployment) and [Support status](https://gosaz-dev.github.io/gosaz/docs/status)
- [Architecture and contributor docs](docs/README.md)

## Contributing and security

Read [CONTRIBUTING.md](CONTRIBUTING.md) for local setup, test gates and pull request expectations. Report security vulnerabilities privately by following [SECURITY.md](SECURITY.md).

Gosaz is created and maintained by Hamidreza Abedi ([@hamidrabedi](https://github.com/hamidrabedi)). Contact: [hamidrezaabedi80@gmail.com](mailto:hamidrezaabedi80@gmail.com) or [Telegram](https://t.me/hamidr_abd).

## License

MIT. See [LICENSE](LICENSE).
