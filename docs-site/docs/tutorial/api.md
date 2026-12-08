---
title: REST API
description: Generate viewsets and serializers for Category and Product, register them on the server router, and test CRUD requests.
---

# REST API

Generate editable REST viewsets and serializers for `app/catalog`, mount the routes in `cmd/server/main.go`, and send requests against the running server.

## Generate viewsets and serializers

Run `saz generate` with `--api`:

```bash
saz generate --api --models ./app/catalog --output ./app/catalog
```

This updates `app/catalog/gen.go` and creates `app/catalog/api.go` with:

- `CategorySerializer` / `NewCategorySerializer` and `ProductSerializer` / `NewProductSerializer`
- `CategoryViewSet` / `NewCategoryViewSet` and `ProductViewSet` / `NewProductViewSet`
- `RegisterCategoryRoutes`, `RegisterProductRoutes`, and `RegisterAPIRoutes`

Each generated viewset sets `ExcludeResponseFields`, `ReadOnlyRequestFields`, `Filterable`, and `RejectUnknownRequestFields = true`, so client typos return HTTP `400` instead of being ignored.

`saz generate --api` creates `api.go` only when the file does not exist yet. Later runs overwrite `gen.go` and leave `api.go` untouched so your edits survive regeneration.

## Register the API routes

The generated `RegisterAPIRoutes` registers both viewsets under `/api/v1`. The managers behind them need no setup: they use the ORM's default database, which the scaffold sets by passing `server.WithDatabase(database)` to `server.NewServer`.

Add `"shop/app/catalog"` to the imports of `cmd/server/main.go` (matching the module path in `go.mod`) and call `catalog.RegisterAPIRoutes(router)` inside `srv.RegisterRoutes`, before the admin mount block:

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

## Start the server and test the endpoints

Start the development server:

```bash
saz runserver
```

Expected output:

```text
Starting development server...
Starting server on localhost:8000
```

Pass `--port 8080` to override the configured port without editing `config/config.yaml`.

Create a category, create a product in that category, and list products:

```bash
curl -sS -X POST http://localhost:8000/api/v1/categories/ \
  -H 'Content-Type: application/json' \
  -d '{"name":"Furniture","slug":"furniture"}'

curl -sS -X POST http://localhost:8000/api/v1/products/ \
  -H 'Content-Type: application/json' \
  -d '{"category_id":1,"sku":"DESK-01","name":"Standing Desk","price":499.99,"is_active":true}'

curl -sS http://localhost:8000/api/v1/products/
```

Collection routes require a trailing slash (`/api/v1/products/`), while detail routes omit it (`/api/v1/products/1`). Both endpoints are unauthenticated by default; see [Authentication](../api/authentication.md) and [Permissions](../api/permissions.md) before exposing write routes outside local development.

## Next

- [Admin interface](./admin.md)
- [REST API overview](../api/overview.md)
- [ViewSets](../api/viewsets.md)
- [Serializers](../api/serializers.md)
