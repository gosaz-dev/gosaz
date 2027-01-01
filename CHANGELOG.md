# Changelog

All notable changes to Gosaz are documented in this file. Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

Gosaz is pre-1.0. See the [support contract](https://gosaz-dev.github.io/gosaz/docs/status) for compatibility rules and the [upgrading guide](https://gosaz-dev.github.io/gosaz/docs/upgrading) for step-by-step migration instructions.

## [Unreleased]

## [0.7.1] - 2027-01-01

### Added

- Portal-mounted `DateInput` interactive calendar and time picker for `date` and `datetime-local` inputs across record forms, inline relations, and list filters (#750).
- Collapsible toggles across record form sections, inline relations, audit history, JSON payload, record outline/metadata cards, dashboard panels, model groups, and the desktop sidebar (#750).

### Changed

- Overhauled the embedded Admin UI design tokens to a Minimalism & Swiss Style light/dark palette with Trust Cobalt default primary, complete light/dark `--primary-soft` / `--primary-ink` theme presets, Deep Slate dark surfaces, capped control corner radii, and `--switch-thumb` contrast token (#750).
- Promoted app-configured SDUI dashboards above the fold, capped `ModelsPanel` height, elevated plugin workspaces and extensions in the sidebar, and replaced the login brand emblem with the Gosaz arch (#750).
- Improved docs site SEO, structured data, favicons, and package documentation (#737).

### Fixed

- Fixed dark-mode contrast on sticky `RecordSaveBar` and `BulkBar`, eliminated the stray vertical scrollbar on `ListViewTabs`, fixed colliding/clipped X-axis bar chart labels, deduplicated plugin breadcrumbs and record ID headers, and humanized camelCase table headers and dot-notation activity verbs (#750).
- Updated Go, Admin UI (`vite`, `minimatch`, and runtime/dev packages), docs site (`postcss-selector-parser`), and GitHub Actions dependencies (#736, #740, #741, #748, #749).

## [0.7.0] - 2026-12-21

### Added

- `schema.JSON` type (`schema/json.go`) for `schema.JSONField`, implementing `json.Marshaler`, `json.Unmarshaler`, `sql.Scanner`, and `driver.Valuer` so JSON fields serialize as native JSON values instead of base64 strings across REST serializers, admin CRUD/export, validation, and ORM lookups (#705, #732).
- Pretty color-coded development console logging (`log/encoder.go`), HTTP access-log configuration (`logging.access.quiet`, `logging.access.skip_paths`, `logging.access.fields`), request-scoped `log.FromContext(ctx)` loggers carrying `request_id` via `Logger.WithRequestID`, an AST lint test (`server/no_direct_5xx_test.go`) forbidding direct 5xx writes outside error helpers, and Admin UI error detail + `Request ID` surfacing across toasts, login/export errors, and `<ErrorState />` (#637, #733).
- Admin activity feed (`/api/activity`) and per-record history (`/api/{model}/{id}/history`) now merge transactional business operation audit events from `gosaz_audit_events` (#708, #724).
- Per-request admin dashboard data provider, admin UI extension SPA fallback routing, choice field filters, and computed columns in admin lists (#707, #708, #709, #713, #721).
- `saz add model` emits active `admin.go` registrations by default with a `--no-admin` opt-out flag (#704, #720).

### Changed

- Breaking: `saz generate` now emits `schema.JSON` instead of `[]byte` for `schema.JSONField` columns, and `orm.ModelSchema` maps `schema.TypeJSON` to `schema.JSON` (`schema.BytesField` continues to generate `[]byte`). Re-run `saz generate` and update typed references or ORM field lookups for JSON columns (#705, #732).
- Breaking: `IdempotencyMiddleware` now rejects reused idempotency keys whose request payload differs with HTTP `422 Unprocessable Entity` and concurrent in-flight duplicate keys with HTTP `409 Conflict` (#717, #725).

### Fixed

- Admin `OperationOnlyFields` stay in their declared `Fieldsets` as read-only (`ReadOnly: true`, `Required: false`) instead of being hidden or shifted out of layout (#706, #723).
- Admin UI inline persistence, custom field editors, WCAG 2.2 accessibility, and widget/table polish (#708, #710, #711, #712, #713, #714, #715, #722).
- Identity logout now supports `Authorization: Bearer` tokens and CSRF-checked cookies in addition to `X-Session-Key`, and login rate-limit `429` responses include `Retry-After` (#716, #718, #719).
- Remaining direct/request-less 5xx responses across `admin`, `api/docs`, `identity`, and `server/static` now record underlying errors and include `request_id` without leaking raw error text (#637, #733).
- CI install-smoke and upgrade docs now use zero-config `saz generate` and `go list` version discovery (#702, #703).
- Updated Go (`go-sqlite3`, `golang.org/x/*`), Admin UI (`lucide-react`, `@fontsource/geist`, `postcss`, devDependencies, transitive `semver`), and GitHub Actions dependencies (#722, #726, #727, #728, #729, #730, #731).

## [0.6.0] - 2026-12-14

### Added

- Process-wide ORM default database: `orm.SetDefaultDB` and `orm.DefaultDB`. `server.NewServer` sets it from `server.WithDatabase`, and generated managers and admin sites use it without per-manager `SetDB` calls. `Manager.WithDB` returns a bound copy for tests, replicas, or tenant databases; manager and default bindings are race-safe (#604, #608).
- Typed `api.ViewSetConfig[T]` with compile-time `api.Field[T]` references (`api.Name[T]`, `api.Computed[T]`, `api.Desc[T]`, `api.FieldPaths[T]`), `ListFields`, `DetailFields`, `Searchable`, `Ordering`, `LookupField`, `GetQueryset`, `PerformCreate`, `PerformUpdate`, and `PerformDestroy` hooks, `BaseSerializer` computed fields and field/object validators, `PaginationStyle` (`PaginationAuto`, `PaginationPageNumber`, `PaginationLimitOffset`, with HTTP `400` on unsupported `?cursor=`), permission combinators (`And`, `Or`, `Not`) and `IsOwner`, startup validation in `BaseViewSet.CheckConfiguration` and `Router.Register`/`Router.Action`, and `Settings.{ThrottleRates,DefaultFormat,RequestTimeout}` wiring (#611).
- OpenAPI 3.0 introspection via `Router.DocsRoutes()` (populating fields, `ReadOnly`/`WriteOnly`/`Format`, security schemes, list query parameters, and `ReadOnly` route filtering), `OpenAPIGenerator.BaseURL` mapped to `servers`, `PATCH` partial input schemas, empty `204 No Content` responses, `OPTIONS` `Metadata` schema, `application/problem+json` `Problem` schema, and reusable `RegisterAPIRoutesOn` and `RegisterAllOn` helpers in generated `api.go` and `routes_gen.go` (#611).
- Typed `admin.Config[T]` field references bound to the model (`admin.Field[T]`), built-in user admin, swappable user model registry (`identity`), extending the built-in user table in codegen and migrations, and an external admin UI dev server proxy (#617, #630, #639, #671, #673, #677).
- Structured 5xx error logging with error-site stack traces, zap fields, and request-log improvements (#637, #681).
- Zero-config `saz generate` with default API generation and `routes_gen.go` (`RegisterAll`), `saz makemigrations` model-change detection by default, commented `config.yaml` generation for `--template advanced`, and CLI shell completion value providers (#635, #665, #668, #680).

### Changed

- Breaking: `api.ViewSetConfig[T]` is generic over the model type and takes `api.Field[T]` references; `BaseViewSet.CheckConfiguration()` and `Router.Register`/`Router.Action` panic on invalid field lists, duplicate resources, or colliding/nil actions (#611).
- Breaking: `admin.Config[T]` binds field references to the model type (`admin.Field[T]`), and `admin.Register` validates field names against the model schema at startup (#639, #663, #677).
- Breaking: `identity` enforces account lockout, login rate limiting, and session timeouts, and removes `MaxAge` and `HistoryCount` from `identity/config` (#610, #682).
- Breaking: `saz generate` generates REST APIs by default and syncs `routes_gen.go` (`RegisterAll` and `RegisterAllOn`), and `saz auth` is rewritten around the built-in identity user and `--custom` flag (#635, #680).
- Breaking: explicitly optional `DateField`, `TimeField`, and `DateTimeField` columns generate `*time.Time` fields and typed ORM accessors. Regenerate models and handle `nil` for SQL `NULL`; the REST API emits JSON `null` for these values and treats empty strings as `NULL` (#601).
- Breaking: `APIKeyAuthentication` no longer reads `api_key` from URL query parameters by default (opt in via `AllowQueryParam: true`), and `SessionAuthentication` enforces CSRF protection via `net/http.CrossOriginProtection` (#611).
- Breaking: `api/docs` error responses use media type `application/problem+json` and `DELETE` `204` responses omit response content (#611).
- Breaking: `ViewSetHandler(vs, actions)` enforces the `actions` allowlist and collection vs detail HTTP method pairing (#611).

### Removed

- Breaking: duplicate `api/serializers` (including `api/serializers/fields`), unwired `api/caching`, duplicate filter helpers (`api/filters.go`, `api/filterset.go`, `api/filter_integration.go`), unused `api.Settings` CORS fields, and deprecated `QuerySetInterface` and `ManagerInterface` (#611).
- Breaking: exported no-op middleware, `Reverse`, and `RedisStore` (#609); the `--as` root CLI flag (#629); placeholder CLI commands and flags (#667); and in-repo `examples/ecommerce` (moved to `gosaz-dev/ecommerce-example`, with self-contained admin E2E fixtures under `tests/e2e/admin/fixture`) (#676, #695).

### Fixed

- REST API fixes: pointer-to-primitive serialization (`*string`, `*int64`, `*bool`), `MultiPartParser` temp-file lifetime, `?ordering=` validation (`400` on unknown or hidden fields), multi-value filter query parameters, `AnonRateThrottle`/`UserRateThrottle`/`Retry-After` edge cases, `URLPathVersioning` false positives plus `DefaultVersion` and `AllowedVersions`, `IsOwnerOrReadOnly` pointer and numeric ID comparison, `NewPagination` `pageSize <= 0` guard, `core.Response` header tracking, `ViewSetConfig` `sync.Once` initialization, `APIClient.BaseURL`, and invalid throttle rate rejection (#611, #614).
- `saz` commands no longer create `logs/app.log` in the current directory (#623).
- Admin API requests are logged once by the server's structured request log with request IDs and RFC 7807 panic responses (#626).
- Admin UI fixes: `ErrorState` retries without blank screens or 4xx retries, safe session-expired login redirects, keyboard and screen-reader list/tab navigation, zero-time and empty foreign-key form handling, inline save retry safety, and updated web dependencies (#640, #641, #696).
- Admin backend and CLI fixes: `Config.SaveModel` on updates (#650), bootstrap password length checks and first-login guidance (#625), `saz new` running `go mod tidy` and creating only used directories (#628, #661), `saz add app --example` coexistence (#666), `saz add model` scaffolding and `admin.go` checks (#600), `server.static_files_url` and `max_idle_conns` config handling (#618), migrations leaving tables outside `--models` scope untouched, constant expression evaluation in codegen/migrations (#602), missing relation column validation (#603, #606), and database timestamp scans into string fields.

### Security

- Fail-closed credential checks in `BasicAuthentication`, `TokenAuthentication`, `APIKeyAuthentication`, and `JWTAuthentication`; `WWW-Authenticate` header on `401`; `SessionAuthentication` CSRF protection; opt-in query-parameter API keys; caller-scoped HMAC-SHA256 `IdempotencyMiddleware` keys with a 1 MiB body limit; pre-compiled PII sanitizer redacting auth tokens and secrets without corrupting validation messages; and `Router.Action`/`OPTIONS` routed through ViewSet auth, permission, throttle, and versioning checks (#611).
- `identity` account lockout, login rate limiting, and session timeouts (#610, #682).
- Admin CORS restricted to explicitly configured origins (#662).

## [0.5.0] - 2026-12-07

### Added

- Embedded compiled admin UI (`admin/ui/dist`) inside the Go module by default; pass `-tags noadminui` to omit it (#597).
- PostgreSQL `COMMENT ON TABLE` and `COMMENT ON COLUMN` generation, updates, removals (`IS NULL`), down SQL, and state replay from `schema.Meta.TableComment` and `schema.DBComment` (#598).
- `schema.TypedField[T](name, sqlType, opts...)` for custom database column types (`citext`, `vector(n)`, domains, enums) with `driver.Valuer`/`sql.Scanner` Go types, optional pointer values, and SQLite storage overrides; `schema.RegisterFieldType` is deprecated (#556).
- `saz add model --field name:type[:opt,...]` for non-interactive model scaffolding (#596).
- `ErasedManager` and `ErasedQuerySet` for type-erased ORM dispatch in viewsets (#577).

### Changed

- Breaking: generated REST collection routes serve only the trailing-slash path (for example `GET /api/v1/posts/`); slashless collection paths return `404` (#589).
- Breaking: every SQLite connection opened by Gosaz enforces foreign keys (`_foreign_keys=1`) unless explicitly opted out in the DSN; SQLite table-rebuild migrations preserve `ON DELETE CASCADE` children (#595).
- Breaking: `saz makemigrations --auto` stops on probable column renames unless `--rename table.old:new` or `--no-rename` is passed (#555).
- Breaking: `saz makemigrations --auto` stops on custom column type changes and requires a handwritten migration with a `USING` cast; `saz migrate lint` rejects custom-type `ALTER COLUMN ... TYPE` without one (#556).
- Breaking: `QuerySet.Values` and `ValuesList` return an error before SQL runs when given a name that is neither a field nor an annotation (#591).
- Breaking: `saz generate --api` writes an editable `api.go` without the `DO NOT EDIT` header and never overwrites an existing `api.go`; `saz add app` no longer creates a stub `api.go` (#579).

### Fixed

- `saz add app` imports the new app in `cmd/server/main.go`, `saz add app --example` registers the example model on the admin site, and `saz auth` wires auth routes into `cmd/server/main.go` (#554).
- CLI runtime errors print once without the usage block (#553).
- `saz migrate show` and `saz makemigrations --auto` share one planner; `saz add model` without a terminal fails with an explicit message instead of `EOF` (#596).
- SQLite migrations emit unique indexes for added `Unique()` fields, preserve generated columns during replay, emit foreign keys to framework models such as `User`, and fail with a diagnostic on unresolvable targets (#592).
- Generated `CREATE TABLE` and `DROP TABLE` statements are ordered by foreign-key dependencies (#595).
- Migration SQL type parsing handles schema-qualified, quoted, modified, array, and time-zone spellings and canonicalizes PostgreSQL aliases (#556).
- Code generation preserves `Serialize`, `OperationOnly`, `UniqueForDate`/`Month`/`Year`, `ValidationTag`, and `ErrorMessages` field options (#589).
- ORM fixes: `Offset` without `Limit` on SQLite, `Values`/`ValuesList` with annotations, and lookups on `Text`, `Email`, `URL`, `UUID`, `JSON`, `Date`, `DateTime`, and `Time` fields (#591).
- Admin extension assets load under a custom mount prefix, and a failed audit write under `audit.FailOpen` no longer aborts the PostgreSQL transaction (#590).
- Generated Go files are `gofmt`-formatted, and `saz add handler` no longer duplicates package/import preambles (#579).
- Release evidence gate runs `TestUpgradeFromPreviousRelease` against `v0.4.0` and fails if it skips (#552).

### Security

- Admin handler sends a `Content-Security-Policy` header (#590).

## [0.4.0] - 2026-12-04

### Changed

- Breaking: project renamed from Forge to Gosaz with no compatibility layer. Module path is `github.com/gosaz-dev/gosaz` and CLI is `saz` (`cmd/saz`) (#540, #543, #546).
- Breaking: configuration reads `GOSAZ_*` environment variables only; `FORGE_*` variables are ignored (#541, #543).
- Breaking: framework tables, indexes, and migration ledgers use the `gosaz_*` prefix (`gosaz_migrations`, `gosaz_framework_migrations`, `gosaz_sessions`, `gosaz_admin_tokens`, and related tables) (#542, #543).
- Breaking: migration directives are `-- gosaz:up`, `-- gosaz:down`, and `-- gosaz:txmode`; `-- forge:` directives are ignored (#543).
- Breaking: session cookie renamed to `gosaz_session`, admin meta tags to `gosaz-admin-prefix` and `gosaz-site-title`, browser saved-filter keys to `gosaz-saved-filters-*`, and project state directory to `.gosaz/` (#543).
- Breaking: generated files start with `// Code generated by gosaz. DO NOT EDIT.`; `saz generate` refuses to overwrite files with the old `forge` header (#543).
- Agent skills renamed to `skills/gosaz-*` (#545).

### Removed

- Breaking: `cmd/forge` binary entry point (#540, #543).

## [0.3.1] - 2026-12-03

### Fixed

- Restored `CGO_ENABLED=0` builds by gating SQLite error-handling code in `internal/dberrors` and `api/errors` behind cgo build tags; CI now checks `CGO_ENABLED=0 go build ./...`.

## [0.3.0] - 2026-12-03

### Added

- Go data migrations via `saz makemigrations <name> --go`, `migrations/registry.go`, and `appcli.Handle` (#535).
- `saz migrate up` and `saz migrate to` flags `--direct-dsn`, `--lock-wait`, `--ddl-lock-timeout`, `--statement-timeout`; `--allow-out-of-order` on `up`; `--with-down` on `makemigrations` (#516, #535).
- Embedded identity migrations (`saz migrate identity`, `identity.Migrate`, `identity.CheckMigrated`) tracked in `gosaz_identity_migrations` (#500).
- `saz migrate to <version>` (#514).
- `BaseViewSet` content negotiation (`Accept` and `?format=`), header/query API versioning, and `PerPage` setting (#502).
- Redesigned admin UI with pinned/recent sidebar, command palette, dashboard, saved views, filter chips, bulk action bar, keyboard navigation, record history diffs, and `GET /activity` (#489).
- Admin extension action forms and custom widgets (#514).
- `IStartsWith` and `IEndsWith` string field lookups (#498).
- Filter complexity limits and wired `errors.*` configuration into the error handler (#504).
- Reference workload benchmark suite (#530).

### Changed

- Breaking: replaced `golang-migrate` with Gosaz's native single-file migration engine (`-- gosaz:down`, per-file transactions, `-- gosaz:txmode none` on PostgreSQL, advisory locks, SHA-256 checksums, `gosaz_migrations` and `gosaz_migrations_meta` ledgers); rejects legacy `.up.sql`/`.down.sql` files and legacy ledgers (#516).
- Breaking: minimum Go version raised to `1.26.11` for `net/http` security fixes.
- Breaking: `TimeField` migrations use a timestamp column type instead of `TIME`; `EmailField` and `URLField` honor `MaxLength`; `UUIDField` uses `UUID` on PostgreSQL (#497).

### Removed

- Breaking: `security.csrf_secret_key`, CSRF cookie/header/form token helpers, and the `gorilla/csrf` dependency, replaced by `net/http.CrossOriginProtection` and `security.csrf_trusted_origins` (#511).
- Breaking: API XML and YAML renderers and the XML parser; JSON, HTML, and CSV renderers and JSON, form, and multipart parsers remain (#502).

### Fixed

- `Defer` selects all non-deferred columns; QuerySets without `OrderBy` fall back to `Meta().OrderBy` (#498).
- `BulkUpdate` runs inside one transaction (#528).
- Content negotiation handles multi-value `Accept` headers, `q=0`, and conflicting `Content-Type` (`415`); custom JSON parsers are no longer bypassed; list filters ignore version and `format` query parameters (#521).
- Error handler applies configured sanitization settings; idempotency middleware fails on missing or failing stores; JSON depth check handles whitespace in media types (#520).
- Admin date range filters include the full end day, raw-id values are range-checked, `dbinfo` omits SQLite DSN parameters, relation hiding and saved view search match config, and bulk delete cancels in-flight list queries (#510, #515, #522).
- `OPTIONS` on API routes returns route metadata as JSON (#527).
- Updated frontend and docs dependencies (#487, #499, #505, #506, #507, #508).

### Security

- Breaking: `identity.HashPassword` and `identity.HashPasswordWithCost` always hash their input and reject passwords longer than 72 bytes with `identity.ErrPasswordTooLong`; `identity.CheckPassword` returns `false` for passwords over 72 bytes (#503).

## [0.2.0] - 2026-11-29

### Added

- Database-backed shared stores (`stores`, `stores/adminstore`) for sessions, API throttling counters, admin tokens, admin login lockout, saved views, change history, saved filters, and idempotency keys, managed via embedded framework migrations (`gosaz_framework_migrations`) (#293, #298).
- `makemigrations` support for `DBIndex()`, `Meta.UniqueTogether`, `ManyToManyField` join tables (respecting explicit `Through` models), `schema.ForeignKeyField`, `Meta.Constraints`, and reversible `DROP INDEX` down migrations (#465).
- `orm.AggregateValues` support for `Sum` and `Avg` on `schema.DecimalField` (#480).
- `schema.IsDatabaseFunctionDefault`, `db.PostgresKeywordDSN`, `log.NewLoggerFromSettings`, `config.Config.SettingsWarnings`, and `config.Config.SecretWarnings` (#294, #299).
- `Server.StartWithGracefulShutdown` for `SIGINT`/`SIGTERM` request draining.
- Support contract, deployment guide, API field contract, and CI gates (PostgreSQL consumer journey, admin browser journeys, install smoke workflow).

### Changed

- Breaking: `server.stores` removed; framework state always lives in PostgreSQL or SQLite, and `server.NewServer` requires `server.WithDatabase(database)`.
- Breaking: REST API reads and writes `TimeField` as RFC 3339 timestamps instead of `15:04:05` (#299).
- Breaking: `saz makemigrations` fails instead of writing empty or comment-only migrations for unsupported PostgreSQL or SQLite column changes (#296).
- Breaking: non-function `schema.Default` strings are quoted as SQL literals; SQL expressions require `schema.DBDefault` (#296).
- Breaking: `Manager.Create`, `Save`, and `BulkCreate` write explicit zero values (`false`, `0`, `""`) for fields with a Go-side `Default`; use `manager.New()` or `orm.ApplyDefaults` to populate defaults (#291).
- Breaking: `api.Router.Register` and `RegisterRoutes` panic at startup when a viewset queryset misses required operations (#248).
- Breaking: generated and `saz add api` viewsets enable `RejectUnknownRequestFields` and return `400` on unknown keys (#245).
- Breaking: `PUT` requires every required writable field without a Go-side default; fields tagged `json:",omitempty"` are accepted under their Go name.
- Breaking: unauthenticated requests failing a permission return `401` with `WWW-Authenticate` when the first authenticator can issue a challenge (#294).
- Breaking: `app.debug` defaults to `false`, production refuses to start with debug enabled, and `/info` is off unless `server.info_endpoint: true` (#290).

### Fixed

- Static `IndexOn`/`UniqueIndexOn` preservation, strict-mode constraint constants, schema import aliases, and parser diagnostics blocking partial auto-migrations.
- Identity repositories store and compare UTC instants independently of application or PostgreSQL session timezones; changing an email clears prior verification.
- Admin write-only fields excluded from responses and new audit payloads; object permission and action-permission enforcement; database constraint errors mapped to `4xx` without leaking raw SQL text.
- `AutoNow` timestamps refresh on `Update`, `Save`, and `UpdateFields`; generated columns and `AutoNowAdd` values are preserved on updates (#291).
- `saz new` compiles without missing embedded `static`/`templates` directories, wires `logging.*` settings, pins the installed CLI version, and uses `StartWithGracefulShutdown` (#286, #294).
- `saz add app --example` embeds `ExampleGenerated`; `saz add api` sanitizes hyphenated names into valid Go identifiers (#294).
- `saz makemigrations` stops re-proposing unchanged columns, cast/operator defaults, or renamed tables/columns (#292, #296).
- `Filter(Or(a, b)).Filter(c)` preserves the `OR` group; list filters parse numeric query values as numbers.
- Health endpoints return `unhealthy`/`not ready` without leaking internal error strings; API error handler logs SQLSTATE and constraint names instead of raw row values (#290).

### Security

- Breaking: `server.RealIP` and admin login lockout trust `X-Forwarded-For` and `X-Real-IP` only from peers listed in `server.trusted_proxies` (#290, #298).
- Session cookies set `Secure` for any spelling of `app.env: production`.
- Minimum Go version updated to `1.26.10` (and patched `1.27.x`).

## [0.1.1] - 2026-09-28

### Fixed

- `saz generate` emits exported `schema` constructors so generated models compile (#285).
- Updated `go-playground/validator` to `10.30.5`, admin UI packages, and GitHub Actions (#276, #280, #281, #282, #283).

## [0.1.0] - 2026-09-28

### Added

- Initial release of `github.com/gosaz-dev/gosaz` at the repository root (`go install github.com/gosaz-dev/gosaz/cmd/saz@v0.1.0`).
- `saz generate --api` with atomic file writes (#235, #258).
- `saz migrate recover --verify` and `saz migrate baseline` (#238).
- Scalar `orm.AggregateValues` (`Count`, `Sum`, `Avg`, `Min`, `Max`) (#240).
- `saz generate --strict` diagnostics (#242).
- Release evidence CI job failing when PostgreSQL is unavailable (#236).
- Redesigned admin UI (#204).

### Changed

- Breaking: Go module moved to the repository root and CLI entry point moved to `cmd/saz` (#279).
- Breaking: unimplemented features return `NotImplemented` instead of no-oping (queryset set operations, migration squash, remote log output, admin/API plugins, grouped/custom aggregates) (#217, #220, #230, #240).
- Breaking: `saz new` writes random secrets to `.env` instead of shipping a hardcoded signing key, and production refuses to start without explicit secrets (#241).
- Retracted stray `v1.0.0` tag in `go.mod` (#279).

### Fixed

- ORM writes use schema column names and real primary keys, to-many filters avoid duplicate rows, and `First`/`Last` default to primary-key order (#211, #215, #217, #225).
- Migration status, SQLite DDL handling, model/field removal, and atomic migration file writes (#213, #223, #224, #227).
- API JSON `null` decoding and pagination links; admin writable-field filtering and custom mount prefixes; log output flushing (#209, #218, #221, #234).

### Security

- Access logs redact secrets, admin login is rate-limited, expired sessions are purged, password backend avoids account enumeration, and API owner/admin permissions reject unknown tokens (#212, #219, #222).

## Retracted tags (`v1.0.0` and `v1.0.1`)

`v1.0.0` and `v1.0.1` were tagged before the Go module lived at the repository root (`v1.0.0` contains no Go packages; `v1.0.1` only retracts `v1.0.0`). Both are retracted in `go.mod` and ignored by `go get github.com/gosaz-dev/gosaz@latest`. They are not Gosaz 1.0.
