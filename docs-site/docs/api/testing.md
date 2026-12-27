---
title: Testing Go REST APIs with httptest
sidebar_label: Testing APIs
description: Test Gosaz Go REST endpoints in-process using github.com/gosaz-dev/gosaz/api/testing and standard library net/http/httptest.
keywords: [testing go rest api, go httptest api, gosaz api testing]
---

# Testing APIs

Test Gosaz APIs in-process without starting a TCP listener. The `github.com/gosaz-dev/gosaz/api/testing` package wraps `*server.Router` and `net/http/httptest` for JSON requests, principal injection, and rollback transactions; plain `httptest` handles raw payloads and non-JSON requests.

Because the package name is `testing`, import it with an alias such as `apitest`:

```go
import (
	"testing"

	apitest "github.com/gosaz-dev/gosaz/api/testing"
)
```

## Using `apitest.App` and `apitest.APIClient`

`apitest.NewApp` creates an isolated test app around a fresh `*server.Router`. Pass `apitest.WithRoutes`, `apitest.WithDB`, or `apitest.WithHandler`, then call `app.Client()` to send JSON requests:

```go
package catalog_test

import (
	"testing"

	"github.com/gosaz-dev/gosaz/api"
	apitest "github.com/gosaz-dev/gosaz/api/testing"
	"github.com/gosaz-dev/gosaz/server"
)

func TestProductListAndCreate(t *testing.T) {
	app := apitest.NewApp(t, apitest.WithRoutes(func(r *server.Router) {
		apiRouter := api.NewRouter("/api/v1")
		apiRouter.Register("products", newTestProductViewSet(t))
		apiRouter.RegisterRoutes(r)
	}))

	client := app.Client()

	created := client.Post("/api/v1/products/", map[string]any{
		"sku":   "DESK-01",
		"name":  "Standing Desk",
		"price": 499.0,
	})
	apitest.AssertAllowed(t, created)
	if created.Status() != 201 {
		t.Fatalf("status = %d, body = %s", created.Status(), string(created.Body))
	}

	listed := client.Get("/api/v1/products/")
	apitest.AssertAllowed(t, listed)
	body := listed.JSON()
	if body["count"] != float64(1) {
		t.Fatalf("count = %v", body["count"])
	}
}
```

### `APIClient` methods

`apitest.NewAPIClient(handler)` works with any `http.Handler`, including `*server.Router` or `app.Handler()`.

- `Get(path)`, `Delete(path)`: send a request without a body.
- `Post(path, data)`, `Put(path, data)`, `Patch(path, data)`, `Request(method, path, data)`: JSON-marshal `data` and set `Content-Type: application/json`.
- `SetHeader(key, value)`: add a default header to every request sent by that client.
- `SetAuth(token)`: set `Authorization: Token <token>`.
- `AsPrincipal(p principal.Principal) *APIClient`: return a copy of the client that attaches `p` to each request context via `api/core.WithPrincipal`, leaving the original client unauthenticated.

Each request returns `*apitest.Response` with `StatusCode`, `Body`, `Headers`, and `Error`, plus `Status()` and `JSON() map[string]interface{}`. `JSON()` returns `nil` if `Error != nil` and ignores JSON decode errors, so unmarshal `resp.Body` with `encoding/json` when you need strict decoding or non-object payloads.

### Status assertion helpers

- `apitest.AssertAllowed(t, resp)`: fails unless `resp.StatusCode` is `2xx`.
- `apitest.AssertUnauthorized(t, resp)`: fails unless `resp.StatusCode` is `401`.
- `apitest.AssertForbidden(t, resp)`: fails unless `resp.StatusCode` is `403`.

## Testing authenticated requests

Use `AsPrincipal` when testing handlers or middleware that read `principal.PrincipalFromContext(r.Context())` (or its `api/core.PrincipalFromContext` wrapper):

```go
user := principal.Principal{
	ID:   "42",
	Kind: principal.KindUser,
}

anonClient := app.Client()
apitest.AssertUnauthorized(t, anonClient.Get("/api/v1/orders/"))

userClient := anonClient.AsPrincipal(user)
apitest.AssertAllowed(t, userClient.Get("/api/v1/orders/"))
```

When testing viewsets backed by `api/authentication` (JWT, Token, API key, or Basic), send the real header with `SetAuth(token)` or `SetHeader("Authorization", "Bearer "+jwt)` so the authenticator and `WWW-Authenticate` challenge paths run end to end.

## Database isolation with `WithRollback`

For tests against a shared database, `apitest.WithRollback(t, database)` starts a transaction and registers `t.Cleanup` to roll it back when the test finishes:

```go
tx := apitest.WithRollback(t, database)
```

`WithDB(database)` attaches a `*db.DB` to `App.DB` without closing it on cleanup; the caller owns the connection. For fast unit tests that do not need PostgreSQL-specific SQL, you can also open an in-memory SQLite database with `db.NewDBWithDriver("sqlite3", ":memory:", db.WithMaxOpenConns(1))` and close it in `t.Cleanup`.

## Testing viewset configuration

`Router.Register` and `Router.RegisterRoutes` panic on misconfigured viewsets. In unit tests, call `vs.CheckConfiguration()` directly to assert on the returned `error` without catching a panic:

```go
if err := vs.CheckConfiguration(); err != nil {
	t.Fatalf("viewset configuration failed: %v", err)
}
```

## Testing with plain `httptest`

Use `net/http/httptest` directly when you need control over raw request bodies (malformed JSON, oversized payloads, form or multipart uploads, custom `Accept` headers) or want zero test-helper indirection:

```go
rec := httptest.NewRecorder()
req := httptest.NewRequest(http.MethodPost, "/api/v1/products/", strings.NewReader(`{"price":`))
req.Header.Set("Content-Type", "application/json")
router.ServeHTTP(rec, req)

if rec.Code != http.StatusBadRequest {
	t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
}
```

## Next

- [ViewSets](./viewsets.md): startup checks, CRUD routes, and custom actions
- [Authentication](./authentication.md): testing token, JWT, basic, session, and API-key headers
- [Errors](./errors.md): asserting on RFC 7807 problem responses
