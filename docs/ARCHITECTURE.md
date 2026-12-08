# Gosaz Architecture

This document maps the repository packages, traces the HTTP request path and the model-to-migration pipeline, and defines the runtime contracts for Gosaz's extension points. For capability tiers and platform support, see the [support status](https://gosaz-dev.github.io/gosaz/docs/status).

## Package map

Gosaz is a single Go module (`github.com/gosaz-dev/gosaz`) at the repository root. `tests/` and `examples/ecommerce/` are separate modules with local `replace` directives.

| Package | Responsibility |
| --- | --- |
| `schema/` | Functional schema DSL (`Field`, `Meta`, `TypedField`, `GeneratedColumn`, relations) |
| `codegen/` | Go AST parser (`ASTParser`) and templates that emit `gen.go` and initial `api.go` |
| `orm/` | Typed `BaseQuerySet[T]`, `Manager[T]`, field expressions, hooks, relations, aggregates |
| `db/` | PostgreSQL and SQLite connection wrapper (`DB`), transactions, and `db/migrate/` engine |
| `filter/` | Shared filter AST, allowlist parser (`Parser`), complexity validation, and SQL translation |
| `api/` | REST `Router`, ViewSets, serializers, pagination, throttling, renderers/parsers, OpenAPI, `api/errors/` |
| `admin/` | Admin `Site`, model registry (`admin/core/`), REST API (`admin/api/rest/`), UI extensions, embedded React SPA (`admin/ui/`) |
| `identity/` | Users, groups, permissions, sessions, tokens, pluggable auth backends (`identity/backends/`), `identity/principal/` |
| `audit/` | Transaction-aware audit event `Sink`, `NewSQLSink`, and failure policies (`FailClosed`, `FailOpen`) |
| `operation/` | Authorized, transactional write runner (`Operation[In, Out]`, `Run`) with audit and post-commit `Effect` callbacks |
| `server/` | HTTP `Server`, `Router`, middleware stack, sessions, CSRF, health registry, graceful shutdown |
| `stores/` | Database-backed shared stores (sessions, throttling, admin history/tokens/saved views/lockout) |
| `config/` | Viper-backed `Config` and typed `Settings` loader (`GOSAZ_*` environment overrides) |
| `log/` | Structured logging wrapper (`Logger`) and HTTP request logging middleware |
| `errors/` | Shared framework error types |
| `validate/` | Struct and schema validation |
| `netutil/` | Trusted proxy list and client IP resolution |
| `registry/` | Global extension registry (`ExtensionRegistry`) |
| `cli/`, `cmd/saz/` | Cobra CLI (`saz`) for scaffolding, code generation, migrations, and dev commands |
| `utils/` | Shared helpers |

## Request path

`server.NewServer` (`server/server.go`) validates production secrets, configures `security.csrf_trusted_origins` and `netutil.SetTrustedProxies`, initializes shared stores and throttling, and registers middleware on a `chi`-backed `Router` in this order:

1. `RequestIDMiddlewareFromSettings`
2. `RealIP`
3. `ErrorHandler`
4. `log.Middleware` (when `logger != nil`)
5. `RequestSizeLimit` (when `settings.Server.MaxRequestSize > 0`)
6. `SessionManager.Middleware` (when `settings.Security.SessionSecret != ""`; sets `Cookie.Secure` in production)
7. CSRF protection with configured `security.csrf_exempt_paths`
8. `Profiler` on `/debug` (when both `settings.Server.EnableProfiling` and `settings.App.Debug` are true)

Opt-in middleware (`CORS`, `SecureHeaders`, `RateLimitByIP`, `RateLimitByUser`, authentication) is mounted by the application inside `Router.Route`, `Router.Group`, or `Router.With` on `server.NewServer` (built-in routes register before `RegisterRoutes`, so top-level `Router.Use` panics in `chi/v5`).

Built-in server routes register after middleware: health endpoints (`/health`, `/health/ready`, `/health/live` when `HealthCheckPath` is non-empty), optional metrics, optional `/info`, and optional static files. Application routes mount on the same router:

- REST API routes (`api.Router`): parse request bodies, enforce authentication, permissions and throttling, validate serializer fields, and execute ORM or service operations. `Router.Register` validates each viewset's serializer, model and queryset methods at registration time and panics on mismatch.
- Admin routes (`admin.Site`): serve the embedded React SPA and `/api/*` REST endpoints protected by bearer tokens (`rest.TokenStore`) and per-object permission hooks.
- Write operations: model writes through `orm.Manager` execute hooks in fixed order: `BeforeCreate` or `BeforeUpdate`, then `BeforeSave`, then `Clean`, then SQL, then `AfterCreate` or `AfterUpdate`, then `AfterSave` (and `BeforeDelete`, SQL, `AfterDelete` on delete). Multi-step authorized writes can run inside `operation.Run`, which wraps authorization, transaction management, audit recording and post-commit effects.

## Model, codegen and migration flow

Gosaz separates schema authoring from runtime reflection through static AST parsing:

1. Schema definition (`schema/`): Models embed `<Model>Generated` (which embeds `schema.BaseSchema`), and declare `Fields()`, `Relations()` (optional) and `Meta()` using functional builders (`schema.StringField`, `schema.ForeignKeyField`, `schema.TypedField`, `schema.GeneratedColumn`).
2. Code generation (`codegen/`): `saz generate` runs `ASTParser` (`codegen/ast_parser.go`, package `generator`) on the models directory without executing user code. `Generator` (`codegen/generator.go`) renders `codegen/templates/` into a single `gen.go` per package containing `<Model>Generated`, `<Model>FieldsInstance` and `<Model>Objects`. Regeneration overwrites `gen.go`. When `--api` is passed and `api.go` does not exist yet, the generator validates that every model uses a single `int64` auto-increment primary key named `id` and writes an editable `api.go`; existing `api.go` files are preserved.
3. State reconstruction and diffing (`db/migrate/`): `saz makemigrations --auto` reconstructs the prior schema from existing SQL migration files via `db/migrate/state/loader.go` (no live database required), diffs the current models against that state, and emits driver-specific SQL through `db/migrate/sql/postgres.go` or `db/migrate/sql/sqlite.go`.
4. Execution (`db/migrate/runner/`): Each SQL migration lives in one `<version>_<name>.sql` file with an optional `-- gosaz:down` section and, on PostgreSQL only, optional `-- gosaz:txmode none`. The runner records applied versions and normalized up checksums in `gosaz_migrations`. `saz migrate up` applies streams in order: framework, optional identity, audit, and application migrations. Go data migrations use `runner.NewGoMigration` or `runner.NewGoBatchMigration` and run through `db/migrate/appcli`.

## Extension contracts

Every contract below is derived from the current runtime call sites. Ownership follows one rule across all extension points: the application creates and closes any underlying connections or resources; registries store references and do not close them.

### Authentication backends (`identity/backends`)

Types in `identity/backends/interface.go` and `identity/backends/registry.go`: `AuthenticationBackend` (`Authenticate`, `GetUser`, `Supports`, `Name`) and `BackendRegistry`.

- Registration: Register backends at startup before serving traffic. Duplicate backend names are ignored.
- Selection and concurrency: `BackendRegistry.Authenticate` is called concurrently by `identity/middleware/auth.go` and `identity/service/auth.go` (`identity/handlers/auth.go` delegates to the service). When credentials contain multiple types, the registry checks `token`, then `oauth_token`, then `password`.
- Errors: If a backend returns an error or `nil` user, `BackendRegistry.Authenticate` continues to the next candidate and returns `"authentication failed"` only if all fail. `StaffLoginAuthenticator.AuthenticateAdmin` (`identity/backends/staff_login.go`) maps `ErrInvalidCredentials`, `ErrUserInactive`, `ErrUserLocked` and missing `IsStaff`/`IsSuperuser` flags to `*AdminLoginDeniedError`.
- Tests: `identity/backends/registry_test.go`, `password_test.go`, `staff_login_test.go`.

### Principal adapters (`identity/principal`)

Types and functions in `identity/principal/principal.go`: `Principal`, `Kind` (`KindUser`, `KindService`, `KindAnonymous`, `KindSystem`), `FromUser`, `FromBackend`, `Actor`, `Anonymous`, `System`, `WithPrincipal`, `PrincipalFromContext`.

- Semantics: `FromUser` rejects inactive or locked users and returns the account state error. `FromBackend` returns `(Principal{}, false)` when the extracted ID is empty or the account is disabled. `WithPrincipal` normalizes a principal with an empty `ID` or `Kind` to `Anonymous()`.
- Concurrency: `Roles()` and `Permissions()` return defensive slice copies. The exported `RoleNames` and `PermissionNames` fields are slices that share backing arrays across value copies, so treat `Principal` values as read-only after construction.
- Tests: `identity/principal/principal_test.go`.

### Admin UI extensions (`admin`) and registry extensions (`registry`)

Admin UI extensions (`admin/extension.go`): `Extension` (`Name`, `Assets fs.FS`, `Version`), `ExtensionAPIVersion = 1`, `RegisterExtension`, `(*Site).RegisterExtension`, `Validate`.

- Registration: Register extensions before building the admin HTTP handler (`admin/site.go`), which snapshots extension metadata and routes at mount time. Unregistering is not supported.
- Validation and serving: `Validate` requires `Name` matching `^[a-z0-9-]+$`, `Version == 1`, non-nil `Assets`, and an openable non-directory `index.js`. Duplicate names fail registration. The asset handler serves `GET` and `HEAD` only (405 otherwise), rejects traversal or directories with 404, and sets `X-Content-Type-Options: nosniff`. `Assets` must be safe for concurrent reads.
- Tests: `admin/extension_test.go`.

Registry extensions (`registry/extensions.go`): `ExtensionRegistry`, `Extension`, `FieldExtension`, `RelationExtension`, `QuerySetExtension`, `ManagerExtension`, `AdminExtension`, `RegisterExtension`, `GetExtension`, `GetAllExtensions`.

- Registration: Guarded by `sync.RWMutex`; duplicate names return an error; unregistering is not supported. Extensions must handle their own concurrency if invoked across goroutines.
- Tests: `registry/extensions_test.go`.

### Health checkers (`server`)

Types in `server/health.go`: `HealthChecker` (`CheckHealth(ctx context.Context) error`), `HealthCheckFunc`, `HealthRegistry`, exposed per server via `(*Server).Health()`. Global `RegisterHealthCheck*` functions are deprecated; per-server checks override same-named global checks.

- Execution and concurrency: Checkers within one request run sequentially under a 5-second cooperative timeout, while concurrent HTTP requests execute checkers in parallel. Implementations must be concurrency-safe and honor context cancellation.
- Endpoints: `/health/live` (`LivenessHandler`) returns 200 without invoking registered checks. `/health` runs registered checks and returns 503 if any fail, logging details server-side without exposing raw errors in the JSON body. `/health/ready` runs registered checks and also pings the configured database when wired through `server.NewServer`.
- Tests: `server/health_test.go`, `server/health_registry_test.go`.

### Idempotency stores (`api/errors`)

Types in `api/errors/idempotency.go` and `api/errors/idempotency_stores.go`: `IdempotencyStore` (`Get`, `Set`, `Delete`), `CachedResponse`, `InMemoryStore`, `DatabaseStore`. `RedisStore` is an unsupported stub.

- Middleware behavior: The idempotency middleware calls `Get` and `Set` (it does not call `Delete`) concurrently across requests. Missing or expired entries return `errors.ErrIdempotencyMiss` (or `nil, nil`).
- Multi-instance caveat: Stock middleware performs in-flight deduplication in process and does not call `DatabaseStore.Claim`, so simultaneous first requests across multiple replicas can both execute.
- Cleanup: `DatabaseStore.Cleanup()` deletes expired rows using a bound `time.Now()` parameter; callers schedule cleanup themselves.
- Tests: `api/errors/idempotency_test.go`, `api/errors/idempotency_database_test.go`.

### Audit sinks (`audit`)

Types in `audit/sink.go`, `audit/event.go` and `audit/sqlsink.go`: `Sink` (`Record(ctx context.Context, tx DBTX, event Event) error`), `DBTX`, `Event`, `Policy` (`FailClosed`, `FailOpen`), `NewSQLSink`.

- Concurrency: `Sink.Record` is called concurrently across goroutines; when `tx` is non-nil, the sink participates in the caller's transaction.
- Failure policy: `FailClosed` (zero value) returns sink errors to the caller and rolls back `operation.Runner` transactions. `FailOpen` logs the error, increments `Options.Counter`, and suppresses the returned error; on PostgreSQL, a failing SQL statement inside a shared transaction can still abort that transaction and cause `Commit` to fail.
- Tests: `audit/audit_test.go`.

### Operations (`operation`)

Types in `operation/operation.go` and `operation/runner.go`: `Operation[In, Out]`, `Actor`, `ActorResolver`, `RunFunc[In, Out]`, `Effect`, `Transaction` (embeds `audit.DBTX`), `Runner`, `Run`, and sentinels `ErrDenied`, `ErrConflict`, `ErrInvalidOperation`.

- Execution order in `operation.Run`:
  1. Validate runner and operation fields (`ErrInvalidOperation` if incomplete).
  2. Resolve actor and check non-empty `op.Permission`; failure records `audit.OutcomeDenied` outside the transaction and returns `ErrDenied`.
  3. Begin transaction; `RunFunc` receives `Transaction` (which omits `Commit`/`Rollback` statically). Errors or panics roll back the transaction, record `audit.OutcomeFailed` outside the transaction, and return the error or re-panic.
  4. Record `audit.OutcomeSuccess` inside the transaction.
  5. Commit. If commit fails, the runner clears its active flag, records `audit.OutcomeFailed` outside the transaction, and returns the commit error without a second rollback attempt.
  6. Execute returned `Effect` callbacks sequentially after commit. Returned effect errors are logged without changing the committed result; a panic in an `Effect` rethrows after commit.
- Concurrency: `RunFunc`, `Actor.HasPermission` and `Effect` may run concurrently across requests. `Operation` exposes mutable fields (including the `Fields` slice), so do not mutate a shared `Operation` value after creation.
- Tests: `operation/runner_test.go`.
