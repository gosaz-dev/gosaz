---
title: Models, migrations, and queries
description: Define Category and Product models, generate typed managers, apply SQL migrations, and run a typed query.
---

# Models, migrations, and queries

Define the `Category` and `Product` models in `app/catalog/models.go`, generate their boilerplate and query helpers, apply the initial migration, and query rows using the generated manager.

## Define Category and Product

Create `app/catalog/models.go`. Each model embeds its `<Model>Generated` struct, which `saz generate` creates in `gen.go` alongside the model file:

```go title="app/catalog/models.go"
package catalog

import "github.com/gosaz-dev/gosaz/schema"

type Category struct {
	CategoryGenerated
}

func (Category) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("name", schema.Required(), schema.MaxLength(120), schema.Unique()),
		schema.StringField("slug", schema.Required(), schema.MaxLength(120), schema.Unique()),
	}
}

func (Category) Meta() schema.Meta {
	return schema.Meta{
		TableName:         "categories",
		VerboseName:       "Category",
		VerboseNamePlural: "Categories",
	}
}

type Product struct {
	ProductGenerated
}

func (Product) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.Int64Field("category_id", schema.Required()),
		schema.StringField("sku", schema.Required(), schema.MaxLength(64), schema.Unique()),
		schema.StringField("name", schema.Required(), schema.MaxLength(200)),
		schema.Float64Field("price", schema.Required()),
		schema.BoolField("is_active", schema.Default(true)),
	}
}

func (Product) Meta() schema.Meta {
	return schema.Meta{
		TableName:         "products",
		VerboseName:       "Product",
		VerboseNamePlural: "Products",
	}
}

func (Product) Relations() []schema.Relation {
	return []schema.Relation{
		schema.ForeignKeyField("category_id", "Category", schema.OnDelete(schema.CascadePROTECT)),
	}
}
```

Both models declare an `int64` auto-increment primary key named `id`, which `saz generate --api` requires (`orm.Manager` accepts any single integer primary key column name and takes `int64` in `Get`). `CategoryGenerated` and `ProductGenerated` embed `schema.BaseSchema`, so you only implement `Relations()` or `Hooks()` when a model needs them. Models scaffolded by `saz add model` include both as empty stubs.

## Generate model code

Run `saz generate` and `go mod tidy` from the project root:

```bash
saz generate --models ./app/catalog --output ./app/catalog
go mod tidy
```

`saz generate` writes `app/catalog/gen.go` with:

- `CategoryGenerated` and `ProductGenerated` (struct fields and `db`/`json` tags)
- `CategoryObjects` and `ProductObjects` (`*orm.Manager[T]` instances bound to `"categories"` and `"products"`)
- `CategoryFieldsInstance` and `ProductFieldsInstance` (typed `orm.Field[T]` query fields; `id` becomes `Id`)
- `(*Category).Validate()` and `(*Product).Validate()`

`go mod tidy` creates `go.sum` so subsequent `go build` and `saz runserver` calls succeed.

## Create and apply the migration

Generate an initial SQL migration from the models, then apply it:

```bash
saz makemigrations initial --auto --models ./app/catalog
saz migrate up
```

`saz makemigrations` writes `migrations/000001_initial.sql` from the parsed models. `saz migrate up` then applies the framework store tables, audit log tables, and your application migrations in order.

Check the ledger state with `saz migrate status`. It should report current version `1` with no pending or dirty migrations.

## Query with the generated manager

`catalog.ProductObjects` runs its queries on the ORM's default database. The scaffolded `cmd/server/main.go` sets it by passing `server.WithDatabase(database)` to `server.NewServer`. A standalone program calls `orm.SetDefaultDB(database)` once at startup. `ProductFieldsInstance` checks filter value types at compile time:

```go
f := catalog.ProductFieldsInstance

qs, err := catalog.ProductObjects.Filter(
	orm.And(
		f.IsActive.Eq(true),
		f.Price.Gte(100),
	),
)
if err != nil {
	return err
}
products, err := qs.OrderBy(f.Id.Desc()).Limit(10).All(ctx)
```

Passing a string to `f.Price.Gte(...)` or a number to `f.IsActive.Eq(...)` fails to compile. Note that the generated primary key field accessor is `f.Id`, not `f.ID`.

## Next

- [REST API](./api.md)
- [Define models](../models.md)
- [Querying with the ORM](../querying.md)
- [Migrations](../migrations.md)
