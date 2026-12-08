# Gosaz Ecommerce Example

This reference application defines 57 models across 10 apps (`catalog`, `customers`, `orders`, `inventory`, `marketing`, `commerce`, `engagement`, `promotions`, `support` and `users`), with generated ORM code, REST resources, custom catalog and order endpoints, and the embedded React admin UI.

This is a development example. The `/api/v1/` model resources accept writes without authentication; the admin API requires an admin login. Do not expose this app to untrusted clients without adding API authentication and permissions.

## Run with Docker

```bash
cd examples/ecommerce
docker compose up --build
```

Open `http://localhost:8020/admin/` and sign in with the demo credentials configured in `config/config.yaml` (`admin` / `admin123`, overridable via `GOSAZ_ADMIN_USERNAME` and `GOSAZ_ADMIN_PASSWORD`).

## Run locally

Build the local `saz` binary from the repository root and put it on `PATH` (Go 1.26.11 or newer):

```bash
go build -o /tmp/saz ./cmd/saz
export PATH="/tmp:$PATH"
cd examples/ecommerce
```

### Database configuration

`config/config.yaml` defaults to SQLite (`./ecommerce.sqlite`), which requires cgo (`github.com/mattn/go-sqlite3`).

To use PostgreSQL, create a database first and set the `GOSAZ_DATABASE_*` variables:

```bash
export GOSAZ_DATABASE_DRIVER=postgres
export GOSAZ_DATABASE_HOST=127.0.0.1
export GOSAZ_DATABASE_PORT=5432
export GOSAZ_DATABASE_USER=postgres
export GOSAZ_DATABASE_PASSWORD='<your password>'
export GOSAZ_DATABASE_NAME=gosaz_ecommerce
```

If `database.driver` is `postgres` and the PostgreSQL maintenance database is unreachable on startup, `main.go` logs `Falling back to SQLite` and switches to SQLite at `database.sqlite_path`. Check the startup log to confirm which database is active.

### Build, migrate and start

```bash
make install
make generate
make makemigrations
make migrate
make admin-ui
```

`make makemigrations` generates a single SQL file under `migrations/` for the active driver with a `-- gosaz:down` section for `make migrate-down`. Do not reuse a PostgreSQL migration on SQLite or vice versa. `main.go` also runs `SetupSchema` on startup.

Optional: populate demo data with `make seed` (`go run scripts/seed.go`) or pass `--seed` when starting the server.

Start the server (default port `8020`, overridable with `GOSAZ_SERVER_PORT`):

```bash
export GOSAZ_SERVER_PORT=8020
make run-go
```

For a standalone binary with the built admin UI embedded, run `make build-embed` and start `./ecommerce`.

Endpoints:

- Homepage: `/`
- Admin UI: `/admin/` (configurable via `admin.path` or `GOSAZ_ADMIN_PATH`)
- OpenAPI spec: `/api/openapi.json`
- REST API prefix: `/api/v1/` (prefix only; not an index page)
- Health: `/health`

Admin login credentials come from `admin.username` and `admin.password` in `config/config.yaml`, or `GOSAZ_ADMIN_USERNAME` and `GOSAZ_ADMIN_PASSWORD`. `saz createsuperuser` manages Gosaz's separate `identity` user table and does not configure this example's admin login.

## Exercise the REST API

Collection URLs end with `/`; detail URLs take an ID without a trailing `/`.

```bash
BASE=http://localhost:8020
curl "$BASE/api/v1/categories/"
curl "$BASE/api/v1/products/"
curl "$BASE/api/openapi.json"
```

Create a customer, category, brand and two products. Capture the returned IDs rather than assuming `1`. Setting `brand_id` and a positive `stock_quantity` lets `/api/v1/catalog/search` return the product (the search handler skips rows with a `NULL` `brand_id` and filters by `stock_quantity > 0` when `in_stock=true`).

```bash
CUST_ID=$(curl -sS -X POST "$BASE/api/v1/customers/" \
  -H 'Content-Type: application/json' \
  -d '{"email":"alex@example.com","first_name":"Alex","last_name":"Engineer","password_hash":"hashed_pwd_abc123","is_active":true}' | jq -r '.id')

CAT_ID=$(curl -sS -X POST "$BASE/api/v1/categories/" \
  -H 'Content-Type: application/json' \
  -d '{"name":"Computing","slug":"computing"}' | jq -r '.id')

BRAND_ID=$(curl -sS -X POST "$BASE/api/v1/brands/" \
  -H 'Content-Type: application/json' \
  -d '{"name":"Acme","slug":"acme"}' | jq -r '.id')

PROD_ID=$(curl -sS -X POST "$BASE/api/v1/products/" \
  -H 'Content-Type: application/json' \
  -d "{\"name\":\"Developer Laptop 16\",\"slug\":\"developer-laptop-16\",\"sku\":\"DEV-LAPTOP-16\",\"description\":\"Workstation\",\"price\":1999.00,\"stock_quantity\":50,\"category_id\":$CAT_ID,\"brand_id\":$BRAND_ID}" | jq -r '.id')

TEMP_PROD_ID=$(curl -sS -X POST "$BASE/api/v1/products/" \
  -H 'Content-Type: application/json' \
  -d "{\"name\":\"Temporary Item\",\"slug\":\"temporary-item\",\"sku\":\"TMP-001\",\"description\":\"Removable\",\"price\":19.99,\"stock_quantity\":1,\"category_id\":$CAT_ID,\"brand_id\":$BRAND_ID}" | jq -r '.id')
```

Query, filter, search and update:

```bash
curl "$BASE/api/v1/products/$PROD_ID"
curl "$BASE/api/v1/products/?category_id=$CAT_ID&price__gte=100"
curl "$BASE/api/v1/products/?search=laptop&ordering=-created_at"
curl "$BASE/api/v1/catalog/search?q=laptop&min_price=100&in_stock=true"
curl "$BASE/api/v1/catalog/stats"
curl -X PATCH "$BASE/api/v1/products/$PROD_ID" \
  -H 'Content-Type: application/json' -d '{"price":1899.00}'
```

Direct field filters such as `category_id`, `price__gte`, `status` and `status__in` work on model resources. Relation-path filters such as `category__name` and `customer__email` are not enabled on these ViewSets.

Create an order with line items through `/api/v1/orders/checkout`. The ordinary `POST /api/v1/orders/` ViewSet does not enable strict unknown-field rejection, so an `items` key passed there is ignored and creates no line items.

```bash
curl -X POST "$BASE/api/v1/orders/checkout" \
  -H 'Content-Type: application/json' \
  -d "{\"customer_id\":$CUST_ID,\"customer_email\":\"alex@example.com\",\"customer_first_name\":\"Alex\",\"customer_last_name\":\"Engineer\",\"items\":[{\"product_id\":$PROD_ID,\"product_name\":\"Developer Laptop 16\",\"sku\":\"DEV-LAPTOP-16\",\"quantity\":2,\"unit_price\":1899.00}]}"
curl "$BASE/api/v1/orders/?status=pending"
curl "$BASE/api/v1/orders/summary"
```

Delete the unreferenced product (`$PROD_ID` is now referenced by an order line item):

```bash
curl -X DELETE "$BASE/api/v1/products/$TEMP_PROD_ID"
```

## Admin API

The admin API returns `401` without a bearer token. Sign in via `/admin/api/login` and pass the returned token:

```bash
TOKEN=$(curl -sS -X POST "$BASE/admin/api/login" \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin123"}' | jq -r '.token')
curl "$BASE/admin/api/categories" -H "Authorization: Bearer $TOKEN"
```

## Running tests

Build the admin UI first (`make admin-ui`), then run the Go and Playwright suites from `examples/ecommerce/`:

```bash
make test
cd ui-tests && npm ci && npx playwright install chromium && cd ..
make ui-test
```

`ui-tests/playwright.config.ts` defaults its origin to `http://localhost:${GOSAZ_SERVER_PORT:-8020}` (overridable with an origin-only `GOSAZ_SERVER_BASE_URL`, without `/admin/`, since `playwright.config.ts` always appends `/admin/`), starts `go run .` if nothing is listening, and reuses an already-running server on that URL. `ui-tests/global-setup.ts` reads `GOSAZ_SERVER_PORT` (ignoring `GOSAZ_SERVER_BASE_URL`) and deletes returned categories and brands before the suite runs, so point browser tests at a disposable database.
