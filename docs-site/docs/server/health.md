---
title: Go health, readiness, and liveness checks
sidebar_label: Health checks and ops endpoints
description: Built-in /health, /health/ready, /health/live, metrics, info, and pprof endpoints in Gosaz server.NewServer with database readiness probes.
keywords: [go health check endpoint, go readiness probe, kubernetes health check go, gosaz health]
---

# Health checks and operational endpoints

`server.NewServer` mounts health, readiness, and liveness routes automatically, and can mount metrics, server info, and `pprof` profiling routes when enabled in configuration.

## Endpoints

| Endpoint | Config key | Default | Behavior |
|---|---|---|---|
| `GET /health` | `server.health_check_path` | `"/health"` | Runs registered checks (5s timeout); `200` or `503`. |
| `GET /health/ready` | `server.health_check_path` + `"/ready"` | `"/health/ready"` | Pings DB and runs registered checks (5s timeout). |
| `GET /health/live` | `server.health_check_path` + `"/live"` | `"/health/live"` | Returns `200` with `"status": "alive"` and uptime. |
| `GET /metrics` | `server.metrics_enabled`, `server.metrics_path` | Disabled (`"/metrics"`) | Returns `200` with `{"uptime": "..."}` only. |
| `GET /info` | `server.info_endpoint` | Disabled (`false`) | Returns `200` with runtime metadata and uptime. |
| `/debug/*` | `server.enable_profiling` + `app.debug` | Disabled (`false`) | Serves `net/http/pprof` routes when both are `true`. |

Endpoint details:

- `GET /health`: runs every registered health check under a 5-second timeout and returns `200` when all pass or `503` when any fails. Does not ping the database unless you register a check.
- `GET /health/ready`: pings the server's database (from `server.WithDatabase`, or the ORM default) via `database.Ping(ctx)` and runs every registered health check under a 5-second timeout, returning `200` when ready or `503` when the database or any check fails.
- `GET /health/live`: runs no checks.
- `GET /metrics`: mount your own Prometheus or OpenTelemetry handler for application metrics.
- `GET /info`: returns `name`, `version`, `environment`, `debug`, and `uptime`. Off by default because it exposes runtime environment metadata.
- `/debug/*`: only mounted when both `server.enable_profiling` and `app.debug` are `true`; `NewServer` rejects `app.debug=true` when `app.env` is `production`.

Set `server.health_check_path` to `""` to disable `/health`, `/health/ready`, and `/health/live`.

## Response bodies

Health, readiness, and liveness endpoints return `application/json` serialized from `server.HealthStatus`.

`GET /health` when healthy (`200 OK`):

```json
{
  "status": "healthy",
  "timestamp": "2026-04-01T12:00:00Z",
  "checks": {
    "cache": "healthy"
  },
  "message": "Server uptime: 4m12s"
}
```

`checks` is omitted when no custom checks are registered. If any check returns an error, the status code is `503 Service Unavailable`, `"status"` is `"unhealthy"`, and the failing entry in `"checks"` is `"unhealthy"`.

`GET /health/ready` when the database is unreachable (`503 Service Unavailable`):

```json
{
  "status": "not ready",
  "timestamp": "2026-04-01T12:00:00Z",
  "checks": {
    "database": "not ready"
  }
}
```

When the database ping and all registered checks pass, `/health/ready` returns `200 OK` with `"status": "ready"` and each check marked `"ready"`.

`GET /health/live` (`200 OK`):

```json
{
  "status": "alive",
  "timestamp": "2026-04-01T12:00:00Z",
  "message": "Server uptime: 4m12s"
}
```

`GET /info` (`200 OK`, when `server.info_endpoint` is `true`):

```json
{
  "name": "storefront",
  "version": "1.2.0",
  "environment": "staging",
  "debug": false,
  "uptime": "4m12.304s"
}
```

Failure error strings are never written to HTTP responses because health endpoints are typically unauthenticated and driver errors can disclose hostnames or credentials. Instead, each failing check is logged to the standard Go logger as `server: <kind> check "<name>" failed: "<err>"`.

## Registering custom checks

Register checks on the server's per-app registry returned by `srv.Health()`:

```go
srv.Health().RegisterFunc("redis", func(ctx context.Context) error {
	return redisClient.Ping(ctx).Err()
})
```

You can also pass a type implementing `server.HealthChecker` (`CheckHealth(ctx context.Context) error`) to `srv.Health().Register(name, checker)`, and remove a check with `srv.Health().Unregister(name)`. Registered checks run on both `/health` and `/health/ready`.

`server.RegisterHealthCheck`, `server.RegisterHealthCheckFunc`, and `server.UnregisterHealthCheck` are deprecated process-wide helpers. If any global checks are registered, `NewServer` merges them with `srv.Health()`, and a per-server check overrides a global check with the same name.

For standalone routers outside `server.NewServer`, `server.HealthHandler()`, `server.ReadinessHandler()`, `server.LivenessHandler()`, `server.MetricsHandler()`, `server.ServerInfoHandler(settings)`, and `server.SimpleHealthHandler()` (plain text `200 OK`) can be mounted directly. The standalone `server.ReadinessHandler()` has no database reference and only runs registered checks.

## See also

- [Server overview](./overview.md): server construction and graceful shutdown
- [Configuration](../configuration.md#server): `server.health_check_path`, `server.metrics_enabled`, `server.info_endpoint`, and `server.enable_profiling`
- [Deployment](../deployment.md): probe configuration and production startup checks
