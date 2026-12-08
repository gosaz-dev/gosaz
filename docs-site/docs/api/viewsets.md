---
title: ViewSets
description: Configure BaseViewSet and ViewSetConfig for CRUD endpoints, custom actions, queryset scoping, data-access checks, and list filtering.
---

# ViewSets

`api.BaseViewSet` serves CRUD routes for a single model from a serializer factory, a manager or queryset, and a model pointer. Create one with `api.NewBaseViewSet(serializerFactory, manager, &Model{})` or declare it with `api.ViewSetConfig`, then register it on an `api.Router`.

## Standard CRUD routes

Registering a viewset with `apiRouter := api.NewRouter("/api/v1")`, `apiRouter.Register("products", viewset)`, and `apiRouter.RegisterRoutes(router)` mounts seven endpoints:

| Method | Path | Handler | Action name |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/products/` | `List` | `list` |
| `POST` | `/api/v1/products/` | `Create` | `create` |
| `GET` | `/api/v1/products/{id}` | `Retrieve` | `retrieve` |
| `PUT` | `/api/v1/products/{id}` | `Update` | `update` |
| `PATCH` | `/api/v1/products/{id}` | `PartialUpdate` | `partial_update` |
| `DELETE` | `/api/v1/products/{id}` | `Destroy` | `destroy` |
| `OPTIONS` | `/api/v1/products/` | `docs.OptionsHandler` | `metadata` |

Collection routes require the trailing slash (`/api/v1/products` returns `404`), and detail routes omit it (`/api/v1/products/{id}/` returns `404`). Detail routes parse `{id}` as `int64` and return `400` if it is missing or non-numeric. Generated REST APIs (`saz generate --api`) require a single auto-increment `int64` primary key named `id`.

`PUT` replaces all writable fields: omitted optional fields reset to their Go-side schema default or zero value, and omitted required fields fail with `400`. `PATCH` updates only the fields present in the request body. See [Serializers](./serializers.md#put-and-patch) for the exact field rules.

## BaseViewSet and ViewSetConfig

You can configure a viewset by setting fields on `*api.BaseViewSet` or by passing an `*api.ViewSetConfig` (which implements `api.ViewSet` and builds a `*api.ConfigurableViewSet` lazily).

| Field | `BaseViewSet` | `ViewSetConfig` | Purpose |
| :--- | :--- | :--- | :--- |
| `Model` | Yes | Yes | Non-nil pointer to the model struct (for example `&Product{}`) |
| `Queryset` | Yes | Yes | Manager or queryset providing data-access methods |
| `Serializer` | `func() Serializer` | `Serializer` | Factory on `BaseViewSet`; prototype cloned via `New()` on `ViewSetConfig` |
| `Filterable` | Yes | Yes | Allowlist of filterable field names; `nil` defaults to serialized schema fields |
| `PerPage` | Yes | Yes | Per-viewset default page size (capped by `Settings.MaxPageSize`) |
| `ReadOnly` | Yes | Yes | Allows only `list` and `retrieve`; writes return `405` with `Allow: GET` |
| `RejectUnknownRequestFields` | Yes | Yes | Rejects unknown request keys with `400` (`false` by default; `true` in generated viewsets) |
| `OperationOnlyFields` | Yes | Yes | Field names rejected on `PUT`/`PATCH` with `403` (`operation_only_field`) |
| `ExcludeResponseFields` | Yes | No | Extra response keys removed after schema visibility rules |
| `ReadOnlyRequestFields` | Yes | No | Request keys ignored on create and update |
| `Authentication` | Yes | Yes | Authenticators; `nil` inherits global defaults, `[]...{}` disables |
| `Permissions` | Yes | Yes | Permissions; `nil` inherits global defaults, `[]...{}` disables |
| `Throttles` | Yes | Yes | Throttles; `nil` inherits global defaults, `[]...{}` disables |
| `Parsers` | Yes | Yes | Request parsers; `nil` inherits defaults or `[JSON]` |
| `Renderers` | Yes | Yes | Response renderers; `nil` inherits defaults or `[JSON]` |
| `Versioning` | Yes | Yes | Versioning strategy; `nil` inherits `Settings.DefaultVersioning` |
| `ErrorWriter` | Yes | Yes | Custom error writer overriding `api/errors.WriteError` |

:::note
`ViewSetConfig` also declares `ListFields`, `DetailFields`, `Searchable`, and `Ordering`, but `NewConfigurableViewSet` does not copy them to `BaseViewSet`. Use serializer `Fields()`, `api/filters.SearchFilter`, and `api/filters.OrderingFilter` instead.
:::

During a request, read the active action name from context with `api.GetActionFromRequest(r)` or `api.ActionFromContext(ctx)`. Inside permission and throttle checks, `BaseViewSet` passes a request-scoped copy so `GetAction()` is safe under concurrent requests.

## Data access and startup checks

`BaseViewSet` does not require `Queryset` to satisfy a single Go interface. It resolves methods by name at runtime and validates their signatures at startup so mistakes fail immediately instead of returning `500` on the first request.

| Action | Route | Methods required on `Queryset` |
| :--- | :--- | :--- |
| `list` | `GET /resource/` | `Count(context.Context) (int64, error)` and `All(context.Context) ([]T, error)` |
| `retrieve` | `GET /resource/{id}` | `Get(context.Context, int64) (*T, error)` |
| `create` | `POST /resource/` | `Create(context.Context, *T) error` |
| `update`, `partial_update` | `PUT`/`PATCH /resource/{id}` | `Get`, then `Update(context.Context, *T) error` |
| `destroy` | `DELETE /resource/{id}` | `Get`, then `Delete(context.Context, *T) error` |

Parameter types can be wider than shown (`interface{}` for `*T`, any interface satisfied by `context.Context`). On writable viewsets, `Get` must return a pointer or interface so the viewset can populate the loaded record in place.

`List` also calls optional chain methods when present, and checks their signatures:

| Method | Required signature | Used for |
| :--- | :--- | :--- |
| `Filter` | `Filter(orm.Expression) Q` | `?field=value` query filters |
| `OrderBy` | `OrderBy(...string) Q` | `?ordering=` and default ordering |
| `Offset`, `Limit` | `Offset(int) Q`, `Limit(int) Q` | SQL pagination |

When `Queryset` lacks `Offset` or `Limit` but defines a zero-argument `QuerySet()` method, `List` runs against the value returned by `QuerySet()`. That is how `orm.Manager[T]` paginates in SQL: `Count`, `All`, `Filter`, `OrderBy`, `Offset`, and `Limit` are called on `orm.QuerySet[T]`.

### Read-only viewsets

Set `ReadOnly: true` to expose only `List` and `Retrieve`:

```go
vs := api.NewBaseViewSet(NewReportSerializer, ReportObjects, &Report{})
vs.ReadOnly = true
apiRouter.Register("reports", vs)
```

A read-only viewset requires only `Count`, `All`, and `Get`. `POST`, `PUT`, `PATCH`, and `DELETE` return `405 Method Not Allowed` with `Allow: GET` after authentication, permission, and throttle checks run.

### When `CheckConfiguration` runs

- `Router.Register` calls `CheckConfiguration()` and panics on any mismatch.
- `Router.RegisterRoutes` checks every registered viewset again before mounting any route, catching fields mutated after `Register`.
- Call `vs.CheckConfiguration()` directly in tests when you want the error instead of a panic.

The check rejects nil or typed-nil viewsets, nil or panicking serializer factories, nil or non-struct-pointer `Model` values, nil `Queryset` values, and missing or mismatched methods. Error messages report resource names, Go type names, and method signatures without formatting runtime values.

Custom viewsets that implement `api.ViewSet` without embedding `*api.BaseViewSet` are checked only for nil. Passing `*api.ViewSetConfig` directly to `Router.Register` also skips startup `CheckConfiguration()` validation because `*api.ViewSetConfig` builds its underlying `*api.ConfigurableViewSet` lazily on the first request; call `api.NewConfigurableViewSet(cfg)` before registering when you want startup checks. Types that embed `*api.BaseViewSet` inherit `CheckConfiguration()` and can override it if they handle some actions differently.

## Scoping the records a viewset serves

`BaseViewSet` has no per-request queryset hook. To restrict every route to a fixed subset of records, embed `*orm.Manager[T]` and override `QuerySet()` (used by `List`) and `Get` (used by `Retrieve`, `Update`, `PartialUpdate`, and `Destroy`):

```go
type ActiveProducts struct {
	*orm.Manager[Product]
}

func (m ActiveProducts) QuerySet() orm.QuerySet[Product] {
	return m.Manager.QuerySet().Filter(orm.F("archived").Eq(false))
}

func (m ActiveProducts) Get(ctx context.Context, id int64) (*Product, error) {
	return m.QuerySet().Filter(orm.F("id").Eq(id)).Get(ctx)
}

viewset := api.NewBaseViewSet(NewProductSerializer, ActiveProducts{ProductObjects}, &Product{})
```

Archived products do not appear in `GET /api/v1/products/`, and `GET /api/v1/products/{id}` returns `404` for them. For scoping that depends on the request (such as the signed-in user), embed `*api.BaseViewSet` in your own struct and override the handlers that need request context.

## Adding custom action routes

`Router.Action` registers extra endpoints alongside a resource's CRUD routes. Set `Detail: true` to mount under `/{id}/`. `Methods` defaults to `[]string{http.MethodGet}` and panics on unknown HTTP methods; `URLPath` defaults to the action name. Register actions before calling `RegisterRoutes`:

```go
import (
	"net/http"
	"strconv"

	"github.com/gosaz-dev/gosaz/api"
	"github.com/gosaz-dev/gosaz/orm"
	"github.com/gosaz-dev/gosaz/server"
	"github.com/go-chi/chi/v5"
)

func RegisterProductActions(apiRouter *api.Router) {
	// GET /api/v1/products/featured
	apiRouter.Action("products", "featured", api.ActionConfig{}, func(w http.ResponseWriter, r *http.Request) {
		featured, err := ProductObjects.QuerySet().
			Filter(orm.F("is_featured").Eq(true)).
			Limit(6).
			All(r.Context())
		if err != nil {
			_ = server.SendError(w, http.StatusInternalServerError, "could not load products")
			return
		}
		_ = server.SendJSON(w, http.StatusOK, api.SerializeMany(featured))
	})

	// POST /api/v1/products/{id}/apply-discount
	apiRouter.Action("products", "apply_discount", api.ActionConfig{
		Methods: []string{http.MethodPost},
		Detail:  true,
		URLPath: "apply-discount",
	}, func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil {
			_ = server.SendError(w, http.StatusBadRequest, "invalid id")
			return
		}
		var body struct {
			Percent float64 `json:"percent"`
		}
		if err := server.GetJSON(r, &body); err != nil || body.Percent <= 0 || body.Percent >= 100 {
			_ = server.SendError(w, http.StatusBadRequest, "percent must be between 0 and 100")
			return
		}
		product, err := ProductObjects.Get(r.Context(), id)
		if err != nil {
			_ = server.SendError(w, http.StatusNotFound, "not found")
			return
		}
		product.Price = product.Price * (1 - body.Percent/100)
		if err := ProductObjects.Update(r.Context(), product); err != nil {
			_ = server.SendError(w, http.StatusInternalServerError, "could not save product")
			return
		}
		_ = server.SendJSON(w, http.StatusOK, api.SerializeModel(product))
	})
}
```

`Router.Action` mounts a plain `http.HandlerFunc`. The viewset's authentication, permissions, throttles, and serializer do not run for action routes. Use `api.SerializeModel` or `api.SerializeMany` in custom actions so schema `Serialize(false)` visibility rules still apply.

For domain operations built with the `operation` package, `api.OperationAction[In, Out](runner, op, resolve)` returns a JSON `POST` handler that decodes a single JSON object (up to 1 MiB), resolves the actor via `OperationActorResolver`, runs the operation, and maps `operation.ErrDenied` (`403`), `operation.ErrInvalidOperation` (`400`), and `operation.ErrConflict` (`409`) to RFC 7807 errors.

## Filtering, search, and ordering

`BaseViewSet.List` accepts query parameters for pagination (`page`, `page_size`), ordering (`ordering`), response format (`format`), and field filters (`<field>` or `<field>__<lookup>`).

- Filterable fields: restricted to `Filterable` when set, or `api.FilterableFields(model)` (schema fields with `Serialize: true`) when `nil`. Unknown or hidden fields return `400`.
- Supported lookups: `exact`, `ne`, `gt`, `gte`, `lt`, `lte`, `contains`, `icontains`, `startswith`, `istartswith`, `endswith`, `iendswith`, `in`, and `isnull`. Unsupported lookups return `400`.
- Condition limit: at most `api.MaxFilterConditions` (20) filter values per request; exceeding it returns `400` with code `filter_too_complex`.
- Ordering: `?ordering=-price,name` sorts by comma-separated serialized fields (prefix `-` for descending). When `?ordering=` is omitted, `List` uses the model's `Meta` ordering or falls back to the primary key. When `?ordering=` is supplied without the primary key, `List` appends the primary key as a tiebreak.
- Search: `BaseViewSet.List` treats `search` as a control parameter and ignores it; it does not run a text search on `?search=`. To support `?search=`, apply `api/filters.NewSearchFilter(fields)` in a custom list handler, or integrate `filter.FilterSet` with `api.NewFilterSetIntegration(fs)`. `api/filters.NewOrderingFilter(fields)` is also available when you need an explicit ordering allowlist.

See [Filtering](../filtering.md) for the differences between `BaseViewSet`, `filter.FilterSet`, and admin filtering.

## Hooks and validation order

On `Create`, `Update`, and `PartialUpdate`, `BaseViewSet` runs model validation (`Clean()`, schema `Clean` hook, `Validate()`, and schema constraints) before calling the manager's `Create` or `Update`. An invalid payload fails with `400` without triggering `BeforeCreate`, `BeforeUpdate`, or `BeforeSave`. See [Lifecycle and hooks](../lifecycle.md#rest-api-prevalidation) for the full hook order and [Serializers](./serializers.md#validation-order) for the complete request step sequence.

## Reflection method caching

`BaseViewSet` does not cache HTTP responses. Internally, `api/viewset_cache.go` maintains a thread-safe `MethodCache` (`api.GetGlobalCache()`) that caches `reflect.Method` and `reflect.StructField` lookups for queryset and manager types. You can warm the cache at startup with `api.PreCacheQuerySetType(qs)` or `api.PreCacheManagerType(manager)`.

If you need application-level TTL caching inside custom handlers, `github.com/gosaz-dev/gosaz/api/caching` provides `caching.NewMemoryCache()` (call `Close()` on shutdown to stop its cleanup goroutine).

## Next

- [Serializers](./serializers.md): field visibility, read-only and write-only rules, and validation
- [Pagination](./pagination.md): page-number pagination, limits, and custom handlers
- [Filtering](../filtering.md): `FilterSet[T]`, lookup syntax, and security limits
- [Testing APIs](./testing.md): testing viewsets with `api/testing` and `httptest`
