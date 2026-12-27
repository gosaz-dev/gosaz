---
title: Transactional Go business operations
sidebar_label: Business operations
description: Run transactional, authorized, audited business operations with post-commit effects and HTTP idempotency keys in Go using Gosaz.
keywords: [go transactional operations, go idempotency key middleware, go domain operations, gosaz operations]
---

# Business operations

Package `operation` runs multi-step business writes inside one authorized, audited database transaction, with post-commit effects that execute only after the commit succeeds. Use it for actions whose invariants span multiple tables or require explicit authorization and audit trails beyond single-model CRUD.

## Defining and running an operation

Construct a `*operation.Runner` with your database and an `audit.Sink`, declare a typed `operation.Operation[In, Out]`, attach an `operation.Actor` to the context, and call `operation.Run`:

```go
package orders

import (
	"context"

	"github.com/gosaz-dev/gosaz/audit"
	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/operation"
)

type ApproveInput struct {
	OrderID int64 `json:"order_id"`
}

type ApprovalResult struct {
	OrderID int64  `json:"order_id"`
	Status  string `json:"status"`
}

func NewRunner(database *db.DB) *operation.Runner {
	return operation.NewRunner(database, audit.NewSQLSink(database))
}

func ApproveOrderOp() operation.Operation[ApproveInput, ApprovalResult] {
	return operation.Operation[ApproveInput, ApprovalResult]{
		Name:       "orders.approve",
		Permission: "orders.approve_order",
		Audit: operation.AuditDetails{
			Model:  "orders",
			Source: "api",
		},
		Run: func(ctx context.Context, tx operation.Transaction, actor operation.Actor, in ApproveInput) (ApprovalResult, []operation.Effect, error) {
			if _, err := tx.ExecContext(ctx, "UPDATE orders SET status = 'approved' WHERE id = $1", in.OrderID); err != nil {
				return ApprovalResult{}, nil, err
			}
			result := ApprovalResult{OrderID: in.OrderID, Status: "approved"}
			effect := func(ctx context.Context) error {
				return notifyOrderApproved(ctx, result.OrderID)
			}
			return result, []operation.Effect{effect}, nil
		},
	}
}
```

Execute the operation with an actor in context:

```go
ctx = operation.WithActor(ctx, actor)
result, err := operation.Run(ctx, runner, ApproveOrderOp(), ApproveInput{OrderID: 42})
```

`operation.NewRunner(database, sink, opts...)` accepts four options:

- `WithActorResolver(resolver)`: replaces the default context resolver (`operation.WithActor`) with a custom `operation.ActorResolver`.
- `WithAuditPolicy(policy)`: selects `audit.FailClosed` (default) or `audit.FailOpen`.
- `WithLogger(logger)`: sets the `*log.Logger` used when a post-commit effect fails (defaults to `log.QuickLogger()`).
- `WithBeginner(beginner)`: replaces the database transaction provider (`operation.Beginner`), useful in tests or custom transaction wrappers.

`operation.Actor` requires three methods: `ID() string`, `Kind() string`, and `HasPermission(context.Context, string) (bool, error)`. Authorization fails closed: an empty `Operation.Permission`, missing actor, error from `ResolveActor` or `HasPermission`, or `false` permission result returns `operation.ErrDenied`.

## Execution order and failure handling

`operation.Run` follows this sequence:

1. Validates that the runner (`beginner`, `sink`, `resolver`) and operation (`Name`, `Run`) are configured; otherwise returns `operation.ErrInvalidOperation`.
2. Resolves the actor and checks `op.Permission`. On denial, attempts to record an `audit.OutcomeDenied` event in its own short transaction and returns `operation.ErrDenied` (joined with any audit error under `audit.FailClosed`).
3. Begins a transaction. The callback receives `operation.Transaction` (only `ExecContext`), so transaction ownership stays with the runner and the callback cannot commit or roll back early.
4. Calls `op.Run(ctx, tx, actor, input)`. If it returns an error or panics, the runner rolls back the transaction, attempts an `audit.OutcomeFailed` event in a separate short transaction, and returns the error (or re-panics after rollback and audit).
5. Records an `audit.OutcomeSuccess` event inside the business transaction via `audit.Record`. Under `audit.FailClosed`, a sink failure rolls back the business transaction and attempts a `failed` event outside it.
6. Commits the transaction. A commit error triggers a `failed` audit event outside the transaction.
7. Runs each non-nil `operation.Effect` sequentially. Effect errors are logged and never undo the committed transaction.

Sentinel errors exported by `operation`:

- `operation.ErrDenied`: authorization failed.
- `operation.ErrConflict`: optimistic-concurrency or state conflict; wrap this error inside `Run` so adapters map it to HTTP 409 or CLI exit code 4.
- `operation.ErrInvalidOperation`: missing runner dependencies, empty `Name`, or nil `Run`.

The runner manages transaction boundaries, while your `Run` callback owns domain validation, state checks, and row locking (such as `SELECT ... FOR UPDATE`) when concurrent writes can conflict.

## Admin, REST, and CLI adapters

Three adapters expose the same `operation.Operation[In, Out]` across entry points:

- `admin/core.OperationAction[In, Out]`: holds `Runner`, `Operation`, and `RequiresConfirmation`. `Execute(ctx, params, confirmed)` reads the request principal with `api/core.PrincipalFromContext(ctx)` and adapts it via `principal.Actor`. Missing required confirmation returns `*core.ActionHTTPError` with status `400` before calling the runner; `ErrDenied` maps to `403`, `ErrConflict` maps to `409`, and callback errors stay wrapped for `errors.Is`.
- `api.OperationAction(runner, op, resolve)`: returns a JSON `POST` `http.HandlerFunc` that decodes a single JSON value (1 MiB body limit), resolves the actor via `resolve(r)` (which must fail closed when no principal is present), runs the operation, and writes the result as JSON. Invalid JSON or `ErrInvalidOperation` returns HTTP `400`, `ErrDenied` returns `403`, and `ErrConflict` returns `409` in RFC 7807 Problem Details format. Register the handler on `api.Router` with `Router.Action`.
- `cli/core.OperationCommand[In, Out]`: decodes one JSON value from `Input` (typically `os.Stdin`), adapts `cli.Principal`, and encodes the result as JSON to `Output`. Failures return `*core.OperationError` with stable categories and exit codes: `denied` (`2`), `invalid_input` (`3`), `conflict` (`4`), and `failed` (`5`).

## Idempotency

`operation.Run` does not deduplicate retried calls on its own. For HTTP endpoints such as `api.OperationAction` routes, mount `server.IdempotencyMiddlewareFromSettings` on the route or group after authentication and authorization:

```go
idempotencyMW, err := server.IdempotencyMiddlewareFromSettings(settings.Errors.Idempotency, database)
if err != nil {
	return err
}

srv.RegisterRoutes(func(r *server.Router) {
	r.Route("/api/v1/orders", func(r *server.Router) {
		r.Use(authMiddleware)
		r.Use(idempotencyMW)
		r.Post("/approve", api.OperationAction(runner, ApproveOrderOp(), resolveActor))
	})
})
```

`IdempotencyMiddlewareFromSettings` wraps `api/errors.IdempotencyMiddleware` and behaves as follows:

- Applies to `POST`, `PUT`, `PATCH`, and `DELETE` requests that include the configured header (default `Idempotency-Key`, max 255 characters). Requests without the header pass through.
- Keys idempotency records by `(HTTP method, URL path, caller scope, idempotency key)` and stores a SHA-256 request fingerprint (query string + body) alongside the cached response.
- Rejects reusing an idempotency key with a different body or query string with HTTP `422 Unprocessable Entity` (`IDEMPOTENCY_CONFLICT`, RFC 7807 Problem Details) without executing the handler or overwriting the original cached response.
- Rejects JSON bodies deeper than `errors.idempotency.max_nesting_depth` (default `10`) with HTTP `400`.
- Coalesces concurrent retries with matching payloads within the same process instance, and returns HTTP `409 Conflict` (`IDEMPOTENCY_IN_PROGRESS`) when another instance holds an active database claim on the key.
- Caches responses with status `< 500` for `errors.idempotency.cache_ttl` seconds (default `3600`), stripping `Set-Cookie` and the request ID header before caching and replaying.

`errors.idempotency.store_type` supports `"memory"` (default, `errors.NewInMemoryStore()`) and `"database"` (`errors.NewDatabaseStore(database, "")`, default table `idempotency_keys`). Framework migrations (`saz migrate up` or `stores.Migrate`) create `idempotency_keys` automatically; call `EnsureSchema(ctx)` only if you construct a standalone `errors.NewDatabaseStore` without running framework migrations.

## See also

- [Audit log](./audit-log.md): `gosaz_audit_events` schema, `SQLSink`, and failure policies
- [Transactions](./transactions.md): ORM and database transaction helpers
- [Middleware](./server/middleware.md): mounting opt-in middleware on server routes
- [Configuration](./configuration.md#errors): `errors.idempotency.*` keys and defaults
