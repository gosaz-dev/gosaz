---
title: RFC 7807 errors and validation in Go APIs
sidebar_label: Errors and validation
description: Handle RFC 7807 problem+json responses, validation errors, database constraint mapping, and custom error codes in Go REST APIs.
keywords: [go rfc 7807 errors, problem json go, go api validation errors, gosaz errors]
---

# Errors and validation

Gosaz formats REST API errors as RFC 7807 Problem Details (`application/problem+json`, or `application/problem+xml` when `Accept` prefers XML without JSON or wildcards). Error types and handlers live in `github.com/gosaz-dev/gosaz/api/errors`, `github.com/gosaz-dev/gosaz/api/exceptions`, `github.com/gosaz-dev/gosaz/errors`, and `github.com/gosaz-dev/gosaz/validate` (`package validation`).

## Error response shape

`api/errors.Handler` writes `*api/errors.Problem` responses:

```http
HTTP/1.1 400 Bad Request
Content-Type: application/problem+json
X-Request-ID: 7e8b1a92-4c3e-4b9f-9f0a-2d1a0d7b2c1e
Link: <https://api.example.com/docs/errors>; rel="help"

{
  "type": "https://api.example.com/problems/validation-error",
  "title": "Validation Failed",
  "status": 400,
  "detail": "Validation failed",
  "instance": "/api/v1/products/",
  "code": "VALIDATION_ERROR",
  "request_id": "7e8b1a92-4c3e-4b9f-9f0a-2d1a0d7b2c1e",
  "meta": {
    "request_id": "7e8b1a92-4c3e-4b9f-9f0a-2d1a0d7b2c1e"
  },
  "errors": {
    "price": [
      {
        "message": "must be greater than 0",
        "code": "INVALID_FIELD"
      }
    ]
  }
}
```

Response headers added by `api/errors.Handler`:

- `Content-Type`: `application/problem+json` by default (`application/json` if `errors.http.problem_json_content_type` is `false`; `application/problem+xml` when the client requests XML).
- `X-Request-ID` (or `errors.request_id.header_name`): echoed when `errors.request_id.include_in_response` is `true`.
- `Link`: `<LinkHeaderURL>; rel="help"` when `errors.http.include_link_header` is `true`.
- `Retry-After`: integer seconds on `429` responses when `errors.http.include_retry_after` is `true` and `meta.retry_after_seconds` is present.
- `WWW-Authenticate`: set by `BaseViewSet` on `401` responses when the first configured authenticator provides a challenge.

`Handler.HandleError` rebases framework-generated `type` URIs to `HandlerConfig.TypeBaseURL` (set via `errors.problem_details.type_base_url`, default `"https://api.example.com/problems"`). `api/errors.SetTypeBaseURL` only affects direct `NewProblem` or `ErrorMapper.MapError` calls that do not go through `Handler.HandleError`.

## Error codes emitted by the framework

`api/errors.ErrorMapper` converts `*exceptions.*` values into `*errors.Problem` responses:

| Input error | HTTP status | `code` | `type` suffix |
|---|---|---|---|
| `*exceptions.ValidationError` | `400` | `VALIDATION_ERROR` | `validation-error` |
| `*exceptions.ParseError` | `400` | `INVALID_JSON` | `bad-request-error` |
| `*exceptions.AuthenticationFailed` | `401` | `AUTHENTICATION_FAILED` | `authentication-error` |
| `*exceptions.NotAuthenticated` | `401` | `TOKEN_MISSING` | `authentication-error` |
| `*exceptions.PermissionDenied` | `403` | `PERMISSION_DENIED` | `authorization-error` |
| `*exceptions.NotFound` | `404` | `NOT_FOUND` | `not-found-error` |
| `*exceptions.MethodNotAllowed` | `405` | `METHOD_NOT_ALLOWED` | `method-not-allowed-error` |
| `*exceptions.NotAcceptable` | `406` | `NOT_ACCEPTABLE` | `not-acceptable-error` |
| `*exceptions.UnsupportedMediaType` | `415` | `UNSUPPORTED_MEDIA_TYPE` | `unsupported-media-type-error` |
| `*exceptions.Throttled` | `429` | `RATE_LIMIT_EXCEEDED` | `rate-limit-error` |
| `*exceptions.APIException` | `err.Status` | `err.Code` | `bad-request-error` (4xx) or `internal-error` (5xx) |
| Any other error or panic | `500` | `INTERNAL_ERROR` | `internal-error` |

`*exceptions.APIException` carries its own `Code` string. The framework emits `"conflict"` (`409`), `"invalid_request"` (`400`), and `"operation_only_field"` (`403`) through `APIException`.

`api/errors` also maintains a global error code registry pre-populated with all `Code*` constants in `api/errors/codes.go` and `api/errors/validation.go`. Register application codes with `RegisterErrorCode` or `RegisterErrorCodeWithVersion`, look them up with `GetErrorCode` / `GetAllErrorCodes`, or export reference docs with `GenerateMarkdown(version)` and `GenerateJSON(version)`.

## Validation errors and `validate/`

`BaseViewSet` produces two different `400` response shapes depending on where validation fails:

- Schema constraints, model `Clean()` / `Validate()`, missing required fields, unknown fields (when `RejectUnknownRequestFields` is `true`), and persistence validation errors return an RFC 7807 `Problem` with `code: "VALIDATION_ERROR"` and `errors` shaped as `map[string][]FieldError` (each entry has `message` and `code`, defaulting to `"INVALID_FIELD"`).
- Failures returned by `serializer.Validate()` bypass `Problem` and return `400` with a plain JSON object: `{"errors": {"price": ["must be positive"]}}`.

For standalone field or struct validation, import `github.com/gosaz-dev/gosaz/validate`. Its declared package name is `validation`, not `validate`:

```go
package catalog

import (
	"github.com/gosaz-dev/gosaz/validate"
)

func checkSKU(sku string) error {
	v := validation.NewValidator()
	return v.ValidateField(sku, "required,min=3")
}
```

`validation.NewValidator()` wraps `go-playground/validator/v10`, reports field names from `json` struct tags, and registers custom tags: `schema_required`, `slug`, `phone`, `choices`, `decimal_max_digits`, `decimal_places`, and `unique`. The package also provides generic `validation.For[T]()` and `validation.FromSchema[T]()`, and its `init()` registers schema-constraint validation with the ORM.

## Persistence error mapping

When a `BaseViewSet` manager call fails, `persistenceException` (and `deleteException` on `Destroy`) in `api/persistence_error.go` maps domain and database errors before writing the response:

| Source error | Mapped HTTP status | `code` | Client detail |
|---|---|---|---|
| `ProblemError`, `*api/errors.Problem`, `*exceptions.*` | Unchanged | Unchanged | Unchanged |
| Delete protection (`PROTECT` foreign key) | From protection error | From protection error | From protection error |
| `*errors.InvalidInputError` | `400` | `VALIDATION_ERROR` | Field error under `Field` (or `"non_field_errors"`) |
| `*errors.NotFoundError` | `404` | `NOT_FOUND` | `"Not found"` |
| `*validation.ValidationError` / `*validation.ValidationErrors` | `400` | `VALIDATION_ERROR` | Grouped by field (empty field becomes `"non_field_errors"`) |
| Unique or primary-key violation (`dberrors.Unique`) | `409` | `"conflict"` | `"Resource conflicts with an existing value"` |
| Foreign-key, `NOT NULL`, or `CHECK` violation | `400` | `"invalid_request"` | `"Request violates a database constraint"` |
| Data exceptions (PostgreSQL class 22) and all other errors | `500` | `INTERNAL_ERROR` | `"An internal error occurred"` (raw SQL is not exposed) |

The root package `github.com/gosaz-dev/gosaz/errors` defines domain error types used by the ORM and config layers: `NotFoundError`, `MultipleObjectsReturnedError`, `InvalidInputError`, `DatabaseError`, `ConfigurationError`, and `NotImplementedError`. Its `Is*` helper functions perform direct type assertions rather than unwrapping; use `errors.As` when inspecting wrapped errors.

## Returning your own errors

In HTTP handlers, write any `ProblemError`, `*api/errors.Problem`, or `*exceptions.*` with `api/errors.WriteError(w, r, err)`:

```go
package catalog

import (
	"net/http"

	apierrors "github.com/gosaz-dev/gosaz/api/errors"
	"github.com/gosaz-dev/gosaz/api/exceptions"
)

func handleArchiveProduct(w http.ResponseWriter, r *http.Request) {
	// Return a Problem directly.
	if r.Header.Get("X-Confirm") != "yes" {
		err := apierrors.NewFieldValidationError("confirm", "confirmation header is required", apierrors.CodeRequiredFieldField)
		apierrors.WriteError(w, r, err)
		return
	}

	// Or return an API exception.
	apierrors.WriteError(w, r, exceptions.NewNotFound("Product not found"))
}
```

`apierrors.WriteError` uses the `*apierrors.Handler` attached to the request by `server.ErrorHandler` middleware (which `server.NewServer` mounts automatically) and falls back to `defaultHandler` outside a server.

To customize error mapping or formatting:

- Set `HandlerConfig.CustomMapper func(err error, r *http.Request) *Problem` to map domain errors to custom problems before `ErrorMapper` runs.
- Override error writing on a single viewset by setting `vs.ErrorWriter = apierrors.NewWriter(cfg)`.
- Use `apierrors.NewErrorHandlerBuilder()` or `apierrors.ProductionErrorHandler(logger, typeBaseURL, linkURL)` when wiring a standalone `http.Handler`.

## Error settings

`config.ErrorSettings` configures `server.ErrorHandlerOptionsFromSettings` and `server.RequestIDMiddlewareFromSettings` when `server.NewServer` starts.

:::note
When constructing `config.ErrorSettings` in Go, start from `config.DefaultErrorSettings()`. A zero struct uses defaults, while a partially filled struct applies every field literally (including `false` booleans).
:::

### Problem details (`errors.problem_details`)

| Key | Default | Effect |
|---|---|---|
| `errors.problem_details.type_base_url` | `"https://api.example.com/problems"` | Base URI for framework problem `type` fields |
| `errors.problem_details.include_stack_trace` | `false` | Adds `meta.stack_trace` on `5xx` responses |
| `errors.problem_details.include_internal_details` | `false` | Exposes sanitized error messages on `500` responses and recovered panics |

### Request IDs (`errors.request_id`)

| Key | Default | Effect |
|---|---|---|
| `errors.request_id.header_name` | `"X-Request-ID"` | Header read and written by `RequestIDMiddleware` |
| `errors.request_id.generate_if_missing` | `true` | Generates a UUID when the request header is absent |
| `errors.request_id.include_in_response` | `true` | Echoes the request ID on HTTP responses |

### Sanitization (`errors.sanitization`)

| Key | Default | Effect |
|---|---|---|
| `errors.sanitization.hide_database_errors` | `true` | Replaces recognized SQL and driver error patterns with generic messages |
| `errors.sanitization.hide_stack_traces` | `true` | Stored for compatibility; `Sanitizer` always strips recognized stack-trace patterns |
| `errors.sanitization.redact_pii` | `true` | Redacts matching PII keys and patterns (see below) |

`redact_pii` redacts passwords, tokens, secrets, emails, phones, SSNs, and any custom `PIIPatterns`.

### HTTP headers (`errors.http`)

| Key | Default | Effect |
|---|---|---|
| `errors.http.include_retry_after` | `true` | Adds `Retry-After` on `429` responses |
| `errors.http.include_link_header` | `true` | Adds `Link: <url>; rel="help"` header |
| `errors.http.problem_json_content_type` | `true` | Uses `application/problem+json` instead of `application/json` |

### Idempotency (`errors.idempotency`)

:::warning
Idempotency middleware is partially tested (see [Support contract](../status.md)). `server.NewServer` does not mount it automatically.
:::

Mount `server.IdempotencyMiddlewareFromSettings` on individual mutating routes or groups after authentication and authorization. It caches and replays responses for mutating methods (`POST`, `PUT`, `PATCH`, `DELETE`) and coalesces concurrent retries within one middleware instance. With cookie-based authentication, isolate the store per principal. When `errors.idempotency.enabled` is `false`, it returns a pass-through middleware.

```go
idempotencyMW, err := server.IdempotencyMiddlewareFromSettings(settings.Errors.Idempotency, database)
if err != nil {
	return err
}
router.With(idempotencyMW).Post("/api/v1/orders/", createOrder)
```

| Key | Default | Effect |
|---|---|---|
| `errors.idempotency.enabled` | `true` | Enables idempotency middleware (returns pass-through when `false`) |
| `errors.idempotency.header_name` | `"Idempotency-Key"` | Header carrying the client idempotency key (hashed with SHA-256 for storage) |
| `errors.idempotency.cache_ttl` | `3600` | Cached response TTL in seconds |
| `errors.idempotency.store_type` | `"memory"` | `"memory"` or `"database"` (see note below) |
| `errors.idempotency.max_nesting_depth` | `10` | Maximum JSON nesting depth accepted on idempotent requests |

`"database"` requires a non-nil migrated database; any value other than `"memory"` or `"database"` returns an error.

## See also

- [Renderers and parsers](./renderers-parsers.md)
- [Throttling](./throttling.md)
- [Configuration](../configuration.md)
- [Support contract](../status.md)
