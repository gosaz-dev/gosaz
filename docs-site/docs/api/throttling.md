---
title: Go REST API rate limiting and throttling
sidebar_label: Throttling
description: Limit Go REST API request rates with fixed-window throttles, shared PostgreSQL or SQLite counters, custom stores, and HTTP 429 responses.
keywords: [go api rate limiting, go throttling, http 429 go, gosaz throttling]
---

# Throttling

Throttles cap how many requests a client can make in a fixed time window. They run on `BaseViewSet` actions after authentication and permissions, before the view executes, and answer over-limit requests with `429 Too Many Requests`.

## Attach throttles

Set throttles on one viewset or as the global default for viewsets whose `Throttles` field is `nil`:

```go
package catalog

import (
	"github.com/gosaz-dev/gosaz/api"
	"github.com/gosaz-dev/gosaz/api/throttling"
)

func configureThrottling(vs *api.BaseViewSet) {
	// Default for viewsets that leave Throttles nil.
	api.SetDefaultThrottles(throttling.NewUserRateThrottle("1000/hour"))

	// Override on one viewset: every throttle in the slice must allow the request.
	vs.Throttles = []throttling.Throttle{
		throttling.NewAnonRateThrottle("60/min"),
		throttling.NewUserRateThrottle("1000/hour"),
	}
}
```

A `nil` slice on `vs.Throttles` inherits the global defaults from `api.SetDefaultThrottles`. A non-nil empty slice (`vs.Throttles = []throttling.Throttle{}`) disables throttling for that viewset even when defaults are configured.

When multiple throttles are attached, `throttling.CheckThrottles` checks them in order and stops at the first denial.

## Built-in throttles

Package `github.com/gosaz-dev/gosaz/api/throttling` provides two fixed-window throttles:

| Constructor | Counts per | Bucket key | Default store namespace |
|---|---|---|---|
| `throttling.NewAnonRateThrottle(rate)` | Client IP on every request | `throttle_anon_<ip>` | `anon/<rate>` |
| `throttling.NewUserRateThrottle(rate)` | Authenticated user ID, or client IP when unauthenticated | `throttle_user_<id or ip>` | `user/<rate>` |

`AnonRateThrottle` counts every request passing through it, including authenticated requests, keyed by client IP. `UserRateThrottle` extracts the user ID from `GetID()` or struct field `ID` / `Id`, falling back to the client IP when no user is attached.

Client IP extraction uses `netutil.ClientIP(r, netutil.TrustedProxies())`, which honors `X-Forwarded-For` and `X-Real-IP` only from peers listed in `server.trusted_proxies`. Behind a reverse proxy, add the proxy address or CIDR to `server.trusted_proxies` so clients do not share one IP bucket.

## Rate syntax

A rate string has the form `<limit>/<period>`, where `<limit>` is a positive integer and `<period>` is matched case-insensitively by prefix:

- `sec`: 1 second (`"10/sec"`, `"10/second"`)
- `min`: 1 minute (`"60/min"`, `"60/minute"`)
- `hour` or `hr`: 1 hour (`"1000/hour"`, `"1000/hr"`)
- `day`: 24 hours (`"10000/day"`, `"10000/days"`)

Windows are fixed: the counter for a key starts on its first request and resets when the window ends.

:::note
`NewAnonRateThrottle`, `NewUserRateThrottle`, and their `WithStore` variants panic on an invalid rate string so bad literals fail at startup. Call `throttling.ValidateRate(rate)` first to validate rates that come from configuration.
:::

## Backing stores

A throttle without an explicit store resolves its counter through the process-wide default store factory:

- In standalone tests or without `server.NewServer`, the default factory is `nil`, which creates an in-memory fixed-window counter per throttle.
- When you start a server with `server.NewServer(cfg, settings, logger, server.WithDatabase(db))` (or with the ORM default database set), Gosaz calls `throttling.SetDefaultStoreFactory` so every default-store throttle uses `stores.Stores.RateLimiter("api:"+name, limit, window)` backed by the `gosaz_rate_limits` table. All instances sharing that database share the same counters. Run `saz migrate up` before startup so the framework store tables exist.

`throttling.SetDefaultStoreFactory` applies to throttles created both before and after the call (they switch on their next request). Passing `nil` restores the in-memory default.

### Database timeouts and failure behavior

`*stores.RateLimiter` enforces `stores.DefaultQueryTimeout` (2 seconds) per check; call `WithTimeout(d)` to change it, or pass `0` to rely only on the request context.

If the database is unreachable or times out, the error is logged and the request is allowed so a database outage does not block API traffic. If the client disconnects while the check is in flight (`r.Context().Err() != nil`), the query is canceled and the request is refused without logging.

### Custom stores

Pass a custom store to one throttle with `WithStore`, `NewAnonRateThrottleWithStore(rate, store)`, or `NewUserRateThrottleWithStore(rate, store)`:

```go
throttle := throttling.NewUserRateThrottle("100/min").WithStore(customStore)
```

Implement `throttling.Store` for in-memory backends, or `throttling.ContextStore` for backends that perform I/O:

```go
type Store interface {
	Allow(key string) (allowed bool, retryAfter time.Duration)
}

type ContextStore interface {
	Store
	AllowContext(ctx context.Context, key string) (allowed bool, retryAfter time.Duration, err error)
}
```

## Rate limit response (`429`)

An over-limit request returns `429 Too Many Requests` as an RFC 7807 problem response with a `Retry-After` header containing the whole seconds until the window resets:

```http
HTTP/1.1 429 Too Many Requests
Content-Type: application/problem+json
Retry-After: 42

{
  "type": "https://api.example.com/problems/rate-limit-error",
  "title": "Rate Limit Exceeded",
  "status": 429,
  "detail": "Request was throttled",
  "instance": "/api/v1/products/",
  "code": "RATE_LIMIT_EXCEEDED",
  "meta": {
    "retry_after_seconds": 42
  }
}
```

Configure the problem `type` base URL with `errors.problem_details.type_base_url` (or `HandlerConfig.TypeBaseURL`), and control the `Retry-After` header with `errors.http.include_retry_after` (defaults to `true`). See [Errors](./errors.md) for error configuration.

## See also

- [Permissions](./permissions.md)
- [Errors](./errors.md)
- [Security](../security.md)
