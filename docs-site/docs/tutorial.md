---
title: Go REST API and admin tutorial
sidebar_label: Build your first app
description: Build a PostgreSQL-backed Go catalog app with Gosaz, from saz new and models to SQL migrations, typed queries, a REST API, and an admin panel.
keywords: [go web framework tutorial, go rest api tutorial, go admin panel tutorial, postgresql go tutorial, gosaz tutorial]
---

# Build your first app

This page builds a small product catalog with two models, `Category` and `Product`. You start from `saz new` and finish with a REST API and an admin panel, all generated from one model file.

You need Go `1.26.11` or newer, the `saz` CLI ([Installation](./installation.md)) and a PostgreSQL 15 server.

## Create the project

```bash
saz new shop --template simple --database postgres --docker=false
cd shop
createdb shop_db
```

`saz new` writes `go.mod` pinned to your CLI's Gosaz version and generates local development secrets into `.env`, which `.gitignore` already excludes.

Point `config/config.yaml` at your database:

```yaml title="config/config.yaml"
database:
  driver: postgres
  host: localhost
  port: 5432
  user: postgres
  password: postgres
  name: shop_db
  sslmode: disable
```

Any setting can also come from a `GOSAZ_DATABASE_*` environment variable, such as `GOSAZ_DATABASE_NAME=shop_db`.

## Define Category and Product

Create `app/catalog/models.go`. Each model embeds a `<Model>Generated` struct that `saz generate` writes in the next step:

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

Generated REST APIs need an auto-increment `int64` primary key named `id`, so both models declare one.

## Generate code and migrate

```bash
saz generate
go mod tidy
saz makemigrations
saz migrate up
```

`saz generate` writes `app/catalog/gen.go`, which holds the generated structs, the `CategoryObjects` and `ProductObjects` managers, and the typed query fields `CategoryFields` and `ProductFields`. It updates `gen.go` only when the generated output changes.

By default it also creates `app/catalog/api.go` with serializers, viewsets, and `RegisterAPIRoutes`, and updates `app/routes_gen.go` so `app.RegisterAll(router)` mounts every app's generated API automatically. `api.go` is yours to edit: later runs leave it alone. To opt a model out of API generation, set `API: false` in its `Meta()`.

`saz makemigrations` writes `migrations/000001_initial.sql`, and `saz migrate up` applies it along with the framework's own tables. `saz migrate status` should now report version `1`.

## Query with the generated manager

The generated fields check value types at compile time:

```go
f := catalog.ProductFields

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

Passing a string to `f.Price.Gte` does not compile. The primary key accessor is `f.Id`, not `f.ID`.

Managers run on the ORM's default database. The scaffolded `cmd/server/main.go` sets it through `server.WithDatabase(database)`; a standalone program calls `orm.SetDefaultDB(database)` once at startup.

## Register the API routes

In `cmd/server/main.go`, import `"shop/app/catalog"` and call `catalog.RegisterAPIRoutes(router)` inside `srv.RegisterRoutes`:

```go title="cmd/server/main.go (excerpt)"
srv.RegisterRoutes(func(router *server.Router) {
	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Welcome to shop!")
	})

	catalog.RegisterAPIRoutes(router)

	if settings.Admin.Enabled {
		router.Mount(settings.Admin.Path, adminSite.Handler())
	}
})
```

This serves `/api/v1/categories/` and `/api/v1/products/`. Generated viewsets reject unknown request fields with HTTP `400`, so a typo in a client payload fails loudly.

## Register models with the admin

The scaffold already mounts the admin at `/admin`. Create `app/catalog/admin.go` to list your models there:

```go title="app/catalog/admin.go"
package catalog

import "github.com/gosaz-dev/gosaz/admin"

func RegisterAdmin() error {
	if _, err := admin.Register(&admin.Config[Category]{
		ListDisplay: []admin.Field[Category]{
			CategoryFields.Name,
			CategoryFields.Slug,
		},
		SearchFields: []admin.Field[Category]{
			CategoryFields.Name,
			CategoryFields.Slug,
		},
	}); err != nil {
		return err
	}

	if _, err := admin.Register(&admin.Config[Product]{
		ListDisplay: []admin.Field[Product]{
			ProductFields.Sku,
			ProductFields.Name,
			ProductFields.Price,
			ProductFields.IsActive,
		},
		ListFilter: []admin.Field[Product]{
			ProductFields.IsActive,
		},
		SearchFields: []admin.Field[Product]{
			ProductFields.Sku,
			ProductFields.Name,
		},
	}); err != nil {
		return err
	}

	return nil
}
```

Call it from `cmd/server/main.go`:

```go title="cmd/server/main.go (excerpt)"
if err := catalog.RegisterAdmin(); err != nil {
	stdlog.Fatal(err)
}
```

Admin login stays disabled until you give it credentials. For local development, add them to `.env`:

```bash
GOSAZ_ADMIN_USERNAME=admin
GOSAZ_ADMIN_PASSWORD=change-me-local
```

There is no default password. To sign in with database users from `saz createsuperuser` instead, see [Admin login](./admin/overview.md#login-and-authentication).

## Run it

```bash
saz runserver
```

Create a category and a product, then list products:

```bash
curl -sS -X POST http://localhost:8000/api/v1/categories/ \
  -H 'Content-Type: application/json' \
  -d '{"name":"Furniture","slug":"furniture"}'

curl -sS -X POST http://localhost:8000/api/v1/products/ \
  -H 'Content-Type: application/json' \
  -d '{"category_id":1,"sku":"DESK-01","name":"Standing Desk","price":499.99,"is_active":true}'

curl -sS http://localhost:8000/api/v1/products/
```

Collection routes end with a slash (`/api/v1/products/`); detail routes do not (`/api/v1/products/1`). These endpoints have no authentication yet. Read [Authentication](./api/authentication.md) and [Permissions](./api/permissions.md) before exposing them.

Open `http://localhost:8000/admin/` and sign in. Categories and Products are in the sidebar, with search, filters, edit forms and change history.

## Where to go next

- [Project layout](./project-layout.md): what each generated file is for
- [Models](./models.md) and [Querying](./querying.md)
- [REST API](./api/overview.md)
- [Admin](./admin/overview.md)
