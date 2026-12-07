---
sidebar_position: 30
description: gosaz release notes and updates.
---

# Changelog

Gosaz is pre-1.0; see the [support contract](/docs/status/) for what a v0.x
minor or patch release may change. Entries cite the pull request that made
the change.

## Unreleased

### Breaking

- Explicitly optional `DateField`, `TimeField`, and `DateTimeField` columns
  now generate `*time.Time` fields and typed ORM accessors. Regenerate models
  and update callers to handle nil for SQL NULL. The API emits JSON null for
  these values (#601).

### Fixed

- `saz add model` scaffolds a schema import, embeds the generated model fields,
  and uses snake_case plural table names by default ([#600](https://github.com/gosaz-dev/gosaz/issues/600)).
- `saz generate` and `saz makemigrations --auto` now report an error
  when a `ForeignKeyField` or `OneToOneField` has no matching column in
  `Fields()`. They also validate column types against known integer and UUID
  primary keys. [#603](https://github.com/gosaz-dev/gosaz/issues/603)
- Code generation and automatic migrations evaluate package constants and
  constant expressions in field options. A runtime `Default` now stops
  generation with a source-positioned error (#602).
- The API treats empty strings as NULL for optional `*time.Time` fields.
- Code generation resolves defaults from imported constants and emits wide
  integer defaults that compile on 32-bit Go targets.
- Server startup sets a process-wide ORM default database for unbound model
  managers and admin sites. Manager and default bindings are race-safe.
  Use `Manager.WithDB` to bind a copy for tests, replicas, or multi-tenant
  operations (#604).

## v0.5.0 (2026-12-07)

v0.5.0 fixes a set of migration, ORM, admin and CLI defects, ships the built
admin UI inside the Go module, and adds PostgreSQL comments, custom column
types and non-interactive `saz add model`. It is a minor release with
breaking changes: follow **Upgrading from v0.4.x** below before you update.

### Breaking

- Generated REST collection routes are served only at the trailing-slash path
  (for example `GET /api/v1/posts/`); the slashless form returns `404`, as the
  model docs already stated. Update clients that call collection URLs without
  the slash (#589, fixes #557).
- Every SQLite connection opened by Gosaz enforces foreign keys
  (`_foreign_keys=1` in the DSN). Inserts, updates and deletes that leave a
  dangling reference now fail, and a migration that leaves one fails. SQLite
  migrations that rebuild a table follow SQLite's documented procedure, so
  `ON DELETE CASCADE` children survive (#595, fixes #569).
- `saz makemigrations --auto` stops when it sees a probable column rename (a
  dropped and an added column with the same definition on one table). Pass
  `--rename table.old:new` to emit `RENAME COLUMN`, or `--no-rename` to keep
  the drop and add (#555).
- `saz makemigrations --auto` stops when a custom column type changes and asks
  for a handwritten migration with a `USING` cast; migration lint rejects a
  custom-type `ALTER COLUMN ... TYPE` without one (#556).
- `QuerySet.Values` and `ValuesList` return an error for a name that is
  neither a field nor an annotation, before any SQL runs (#591, fixes #560).
- `saz generate --api` writes an editable `api.go` without the
  `DO NOT EDIT` header and never overwrites an existing `api.go`. `saz add app`
  no longer creates a stub `api.go` (#579, closes #578).

### Added

- The compiled admin UI (`admin/ui/dist`) is part of the Go module and
  embedded by default, so applications built from the module cache serve the
  real admin instead of the placeholder page. `-tags noadminui` serves the
  placeholder for smaller binaries; the old `embed` tag is no longer needed
  (#597, fixes #572).
- `saz makemigrations` writes `schema.Meta.TableComment` and
  `schema.DBComment` to PostgreSQL as `COMMENT ON TABLE` and
  `COMMENT ON COLUMN`, including changes, removals (`IS NULL`) and down SQL.
  Migration state reads them back, so regenerating reports no changes.
  SQLite ignores comments (#598, fixes #565).
- `schema.TypedField[T](name, sqlType, opts...)` declares a column of a
  database type Gosaz does not model (citext, `vector(n)`, domains, enums),
  backed by a Go type with its own `Scanner`/`Valuer`, with optional pointer
  values and SQLite storage overrides. `schema.RegisterFieldType` is
  deprecated (#556, closes #533).
- `saz add model --field name:type[:opt,...]` (repeatable; options
  `required`, `unique`, `max_length=N`, `default=V`) for non-interactive use.
  Field names must be snake_case and `id` is reserved (#596, fixes #570).
- `ErasedManager` and `ErasedQuerySet` let code that holds models as `any`
  use an ORM manager or queryset without knowing its type; ORM-backed
  viewsets dispatch through them instead of reflection (#577, closes #580).
- The admin handler sends a `Content-Security-Policy` header (#590,
  fixes #566).

### Fixed

- `saz add app` imports the new app in `cmd/server/main.go`, and
  `--example` registers the example model with the admin site; `saz auth`
  wires the auth API into `cmd/server/main.go` (#554, fixes #550).
- CLI runtime errors print once, without the usage block (#553, fixes #537).
- `saz migrate show` and `saz makemigrations --auto` share one planner, so
  `show` no longer reports changes (PostgreSQL) or fails (SQLite) when
  `makemigrations` finds none. `saz add model` without a terminal fails with
  a clear message instead of `EOF` (#596, fixes #568, #570).
- Migrations on SQLite: adding a `Unique()` field emits a unique index
  instead of an invalid `ADD COLUMN ... UNIQUE`; generated columns survive
  state replay; foreign keys to framework models such as the identity `User`
  are emitted, and an unresolvable target fails with a diagnostic (#592,
  fixes #563, #564, #573).
- Generated `CREATE TABLE` and `DROP TABLE` statements are ordered by
  foreign-key dependencies (#595).
- Migration SQL type parsing handles schema-qualified, quoted, modified,
  array and time-zone spellings and canonicalizes PostgreSQL aliases, so
  equivalent spellings no longer produce `ALTER COLUMN TYPE` (#556).
- Generated schema code keeps the `Serialize`, `OperationOnly`,
  `UniqueForDate/Month/Year`, `ValidationTag` and `ErrorMessages` field
  options (#589, fixes #562).
- ORM: `Offset` without `Limit` produces valid SQL on SQLite; `Values` and
  `ValuesList` select annotation expressions; lookups work on Text, Email,
  URL, UUID, JSON, Date, DateTime and Time fields (#591, fixes #559, #560,
  #561).
- Admin: extension assets load when the site is mounted under a prefix, and
  a failed audit write under `audit.FailOpen` no longer aborts the
  PostgreSQL transaction (#590, fixes #571, #574).
- All generated Go files are `gofmt`-formatted, and `saz add handler` no
  longer duplicates the package and import preamble (#579).
- Docs: identity migrations and password reset are described as they behave,
  and the upgrade guide covers v0.3.x to v0.4.0 (#593, fixes #558, #576).
- The release evidence gate runs the upgrade test against v0.4.0 and fails
  if it skips (#552).

### Upgrading from v0.4.x

**Who is affected:** API clients that call collection URLs without a trailing
slash, SQLite applications with dangling foreign-key data, scripts that run
`saz makemigrations --auto` unattended, and projects with a generated
`api.go`.

1. Update the CLI and the library:
   `go install github.com/gosaz-dev/gosaz/cmd/saz@v0.5.0` and
   `go get github.com/gosaz-dev/gosaz@v0.5.0 && go mod tidy`.
2. Regenerate: `saz generate --models ./app/<name> --output ./app/<name>`.
   `gen.go` changes only in formatting and in field options that v0.4.0
   dropped. `saz generate --api` leaves an existing `api.go` alone; to get the
   new editable file, delete a generated `api.go` you never edited and run it
   again.
3. Code changes: call collection endpoints with the trailing slash
   (`/api/v1/posts/`). Replace `schema.RegisterFieldType` with
   `schema.TypedField[T]` when convenient (the old call still works).
   Remove `-tags embed` from builds; it is no longer used.
4. SQLite: check for dangling references before upgrading:
   `sqlite3 app.db 'PRAGMA foreign_key_check;'` must print nothing. Fix or
   delete the rows it lists, or the next write that touches them fails.
5. Migrations: if `saz makemigrations --auto` stops with a probable rename,
   rerun it with `--rename table.old:new` or `--no-rename`. In CI, pass the
   flag explicitly.
6. Configuration changes: none.
7. Verify: `go build ./... && go vet ./...`, `saz migrate recover --verify`,
   `saz migrate status`, then your smoke check.

## v0.4.0 (2026-12-04)

v0.4.0 renames the project from Forge to Gosaz. It is a minor release with
breaking changes and no compatibility layer: Forge names are not read any
more. Follow **Upgrading from v0.3.x** below before you update.

### Breaking

- The module is `github.com/gosaz-dev/gosaz` and the CLI is `saz`
  (`go install github.com/gosaz-dev/gosaz/cmd/saz@latest`); `cmd/forge` is
  removed (#540, #543, #546).
- Configuration is read only from `GOSAZ_*` environment variables; `FORGE_*`
  variables are ignored (#541, #543).
- Framework tables, indexes and migration ledgers are named `gosaz_*`
  (`gosaz_migrations`, `gosaz_framework_migrations`, `gosaz_sessions`,
  `gosaz_admin_tokens` and the rest) (#542, #543).
- Migration file directives are `-- gosaz:up`, `-- gosaz:down` and
  `-- gosaz:txmode`; `-- forge:` lines are not recognized (#543).
- The session cookie is `gosaz_session`, so existing sessions end. The admin
  meta tags are `gosaz-admin-prefix` and `gosaz-site-title`, saved-filter
  browser storage keys start with `gosaz-saved-filters-`, and generated
  projects keep their state in `.gosaz/` (#543).
- Generated files start with `// Code generated by gosaz. DO NOT EDIT.`.
  `saz generate` treats a file with the old `forge` header as handwritten
  and refuses to overwrite it (#543).
- The agent skills are `skills/gosaz-*` (#545).

### Upgrading from v0.3.x

1. Back up the database (`pg_dump -Fc`).
2. Install the new CLI and move your code to the new module:

   ```bash
   go install github.com/gosaz-dev/gosaz/cmd/saz@v0.4.0
   grep -rl 'github.com/forgego/forge' --include='*.go' --include=go.mod . \
     | xargs sed -i 's#github.com/forgego/forge#github.com/gosaz-dev/gosaz#g'
   go get github.com/gosaz-dev/gosaz@v0.4.0 && go mod tidy
   ```

   Also change `//go:generate forge generate` lines to `saz generate`.
3. Rename `FORGE_*` environment variables to `GOSAZ_*` in `.env`, your
   deployment and CI, and rename the project's `.forge/` directory to `.gosaz/`.
4. Delete each generated `gen.go` (it carries the old `forge` header), then
   regenerate: `saz generate --models ./app/<name> --output ./app/<name>`.
   The output differs from v0.3.x only in import paths and the header line.
5. If a migration file uses `-- forge:` directives, change them to
   `-- gosaz:`. Note that editing an applied file changes its checksum.
6. Rename the framework tables, indexes and sequences in the database. Run
   this once, in the schema Gosaz uses, before starting v0.4.0:

   ```sql
   DO $$
   DECLARE r record;
   BEGIN
     FOR r IN SELECT c.relname, c.relkind FROM pg_class c
              JOIN pg_namespace n ON n.oid = c.relnamespace
              WHERE n.nspname = current_schema() AND c.relname LIKE 'forge\_%'
                AND c.relkind IN ('r', 'i', 'S')
     LOOP
       EXECUTE format('ALTER %s %I RENAME TO %I',
         CASE r.relkind WHEN 'r' THEN 'TABLE' WHEN 'i' THEN 'INDEX' ELSE 'SEQUENCE' END,
         r.relname, 'gosaz_' || substr(r.relname, 7));
     END LOOP;
   END $$;
   ```

   Your own tables are not touched unless their names start with `forge_`.
7. Verify: `go build ./... && go vet ./...`, `saz migrate recover --verify`,
   `saz migrate status`, then your smoke check. Users sign in again because
   the session cookie changed.

### Known issues

- `saz add app <name> --example` does not register the example model with
  the admin site, so the admin lists no models until you register it with
  `admin.RegisterWithSite` (also in v0.3.x) (#550).

## v0.3.1 (2026-12-03)

v0.3.1 is a patch release. Upgrade from v0.3.0 if you build with `CGO_ENABLED=0`, which the generated Dockerfile does.

### Fixed

- Projects build with `CGO_ENABLED=0` again. In v0.3.0 the SQLite error
  handling in `internal/dberrors` and `api/errors` needed cgo, so the
  generated Dockerfile, which builds the server with `CGO_ENABLED=0`, failed
  with `undefined: sqlite3.Error`. The SQLite parts now build only with cgo.
  CI builds the module without cgo to catch this again.

## v0.3.0 (2026-12-03)

v0.3.0 is a minor release with breaking changes. The migration engine is new
and does not read databases or migration files from v0.2.0 without the steps in
**Upgrading from v0.2.0** below. Read them before you update.

### Upgrading from v0.2.0

1. Use Go 1.26.11 or newer (CI tests 1.26.11 and 1.27.4). Go 1.26.10 has a
   `net/http` denial-of-service bug (CVE-2026-97054). Update `go.mod` and the
   `FROM golang:` line of your Dockerfile.
2. Update the module and regenerate:

   ```bash
   go get github.com/gosaz-dev/gosaz@v0.3.0 && go mod tidy
   saz generate --models ./app/<name> --output ./app/<name>
   ```

3. Convert migration files. Each `NNNNNN_name.up.sql` and `NNNNNN_name.down.sql`
   pair becomes one `NNNNNN_name.sql` file: the up SQL first, then a
   `-- gosaz:down` line, then the down SQL. The new loader rejects `.up.sql`
   and `.down.sql` files.
4. Recreate the database. The new engine keeps its ledger in
   `gosaz_migrations` and stops if it finds the old `schema_migrations` or
   `gosaz_migration_checksums` tables, or a `gosaz_framework_migrations` table
   written by v0.2.0; it does not import them. Back up your data, recreate the
   database or schema, run `saz migrate up`, and restore only your
   application tables' data (for example `pg_restore --data-only -t <table>`).
   Then move each identity column's sequence past the restored rows:
   `SELECT setval(pg_get_serial_sequence('<table>', 'id'), (SELECT max(id) FROM <table>));`.
   See [Pre-v1 ledger reset](/docs/migrations/#pre-v1-ledger-reset).
5. Apply the identity tables with `saz migrate identity`, or call
   `identity.Migrate(ctx, database)` before `identity.SetupIdentitySystem`.
   They are tracked in `gosaz_identity_migrations`.
6. Remove the CSRF secret. Delete `security.csrf_secret_key`,
   `GOSAZ_SECURITY_CSRF_SECRET_KEY` and any `CSRFSecretKey` fields. Replace
   `server.NewCSRF(key, options...)` with `server.NewCSRF()`, and stop sending
   the CSRF cookie, `X-CSRF-Token` header and hidden form field. A browser
   frontend on another origin needs its origin in
   `security.csrf_trusted_origins`. See the
   [CSRF upgrade guide](/docs/server/security/).
7. If your API used the XML or YAML renderers or the XML parser, remove them
   from your viewsets; they no longer exist. Requests that ask for those
   formats now get 406.
8. Passwords longer than 72 bytes are rejected with
   `identity.ErrPasswordTooLong`. Tell users of your sign-up form.

### Breaking

- The migration engine is new. It replaces golang-migrate with Gosaz's own
  runner: one SQL file per migration with a `-- gosaz:down` section, one
  transaction per file on PostgreSQL and SQLite (`-- gosaz:txmode none` opts
  out), an advisory lock, checksums of every applied file, and the ledger
  tables `gosaz_migrations` and `gosaz_migrations_meta`. Old ledgers and
  `.up.sql`/`.down.sql` files are rejected; see the upgrade steps
  ([#516](https://github.com/gosaz-dev/gosaz/pull/516)).
- `server.NewServer` uses Go's `net/http.CrossOriginProtection` for CSRF. The
  CSRF signing secret, cookie, header and form token helpers are removed, and
  gorilla/csrf is no longer a dependency
  ([#511](https://github.com/gosaz-dev/gosaz/pull/511)).
- The API XML and YAML renderers and the XML parser are removed. The JSON,
  HTML and CSV renderers and the JSON, form and multipart parsers remain ([#502](https://github.com/gosaz-dev/gosaz/pull/502)).
- `identity.HashPassword` and `identity.HashPasswordWithCost` always hash their
  input. Before, input that already looked like a bcrypt hash was stored as is.
  Hashing a password over 72 bytes returns `identity.ErrPasswordTooLong`, and
  `identity.CheckPassword` returns false for one
  ([#503](https://github.com/gosaz-dev/gosaz/pull/503)).
- Migrations generated for `TimeField` now use the same column type as
  `DateTimeField` (a point in time), not `TIME`. `EmailField` and `URLField`
  respect `MaxLength`, and `UUIDField` is `UUID` on PostgreSQL. Review the next
  `makemigrations --auto` output for these columns
  ([#497](https://github.com/gosaz-dev/gosaz/pull/497)).

### Added

- Go data migrations. `saz makemigrations <name> --go` writes a Go migration
  and `migrations/registry.go`. `saz migrate` runs them through
  `go run ./cmd/server migrate` (change it with `--app-cmd`), and the built
  application binary runs them in production without a Go toolchain
  ([#535](https://github.com/gosaz-dev/gosaz/pull/535)). Projects created
  before v0.3.0 must change `cmd/server/main.go` first: call
  `appcli.Handle(cfg, migrations.Source(), os.Args[1:])` right after
  `config.NewConfig()` and return when it reports the command as handled, as
  new projects do. SQL-only projects do not need this.
- `saz migrate up` and `saz migrate to` accept `--direct-dsn`,
  `--lock-wait`, `--ddl-lock-timeout` and `--statement-timeout`, and
  `saz migrate up` also accepts `--allow-out-of-order`.
  `saz makemigrations --with-down` writes a down
  section ([#516](https://github.com/gosaz-dev/gosaz/pull/516),
  [#535](https://github.com/gosaz-dev/gosaz/pull/535)).
- Identity tables ship as embedded migrations, applied by
  `saz migrate identity` or `identity.Migrate`, and checked with
  `identity.CheckMigrated` ([#500](https://github.com/gosaz-dev/gosaz/pull/500)).
- `saz migrate to <version>` ([#514](https://github.com/gosaz-dev/gosaz/pull/514)).
- `BaseViewSet` does content negotiation (`Accept` and `?format=`), API
  versioning by header or query parameter, and a `PerPage` setting. An
  unmatched format returns 406 before any write
  ([#502](https://github.com/gosaz-dev/gosaz/pull/502)).
- The admin UI is redesigned: a sidebar with pinned and recent models, a
  command palette (Ctrl/Cmd K), a dashboard, saved views, filter chips, a bulk
  action bar, keyboard navigation, record history with field diffs, and an
  activity page backed by the new `GET /activity` endpoint
  ([#489](https://github.com/gosaz-dev/gosaz/pull/489)).
- Admin extension actions can declare forms and custom widgets
  ([#514](https://github.com/gosaz-dev/gosaz/pull/514)).
- `IStartsWith` and `IEndsWith` lookups on string fields
  ([#498](https://github.com/gosaz-dev/gosaz/pull/498)).
- Filter complexity limits, and the `errors.*` settings now reach the error
  handler ([#504](https://github.com/gosaz-dev/gosaz/pull/504)).
- A reference workload benchmark suite
  ([#530](https://github.com/gosaz-dev/gosaz/pull/530)).

### Fixed

- `Defer` selects every column except the deferred ones, and a QuerySet without
  `OrderBy` uses the model's `Meta().OrderBy`
  ([#498](https://github.com/gosaz-dev/gosaz/pull/498)).
- `BulkUpdate` runs in one transaction, so a failure leaves no rows changed
  ([#528](https://github.com/gosaz-dev/gosaz/pull/528)).
- Content negotiation reads every `Accept` header value, honours `q=0`, and
  returns 415 for conflicting `Content-Type` values. Custom parsers are no
  longer bypassed for JSON, and list filtering ignores the configured version
  and `format` query parameters
  ([#521](https://github.com/gosaz-dev/gosaz/pull/521)).
- Error settings are applied exactly as configured, including turning
  sanitization off. The idempotency middleware returns an error for a missing
  or failing store instead of passing requests through, and the JSON depth
  check can no longer be skipped with whitespace in the media type
  ([#520](https://github.com/gosaz-dev/gosaz/pull/520)).
- Admin date ranges include the whole end day, raw-id values are range-checked,
  and SQLite DSN parameters are not printed by `dbinfo`
  ([#522](https://github.com/gosaz-dev/gosaz/pull/522)).
- Admin config fields, relation hiding and saved view search work as documented
  ([#515](https://github.com/gosaz-dev/gosaz/pull/515)).
- Bulk delete in the admin cancels list queries that are still loading
  ([#510](https://github.com/gosaz-dev/gosaz/pull/510)).
- `OPTIONS` on an API route returns its metadata as JSON
  ([#527](https://github.com/gosaz-dev/gosaz/pull/527)).
- Documentation: corrected feature claims, plain-language rewrites of the core
  pages, and comparison pages for Django and other Go frameworks
  ([#487](https://github.com/gosaz-dev/gosaz/pull/487),
  [#501](https://github.com/gosaz-dev/gosaz/pull/501),
  [#531](https://github.com/gosaz-dev/gosaz/pull/531),
  [#534](https://github.com/gosaz-dev/gosaz/pull/534)).
- Dependencies: `@tanstack/react-query`, `cross-spawn`, `serialize-javascript`,
  `webpack-dev-middleware` and `http-proxy-middleware` updated
  ([#487](https://github.com/gosaz-dev/gosaz/pull/487),
  [#499](https://github.com/gosaz-dev/gosaz/pull/499),
  [#505](https://github.com/gosaz-dev/gosaz/pull/505),
  [#506](https://github.com/gosaz-dev/gosaz/pull/506),
  [#507](https://github.com/gosaz-dev/gosaz/pull/507),
  [#508](https://github.com/gosaz-dev/gosaz/pull/508)).

### Known issues

- There is no tool that converts v0.2.0 migration files or ledgers. Step 3 and
  step 4 of the upgrade are manual.
- Migration schema/type and round-trip limitations remain tracked in
  [#292](https://github.com/gosaz-dev/gosaz/issues/292).
- Typed custom fields are not supported yet
  ([#533](https://github.com/gosaz-dev/gosaz/issues/533)).

## v0.2.0 (2026-11-29)

The v0.2.0 release notes were written when the release was prepared on
2026-09-29; the tag was published on 2026-11-29. The first part below lists
what merged between those two dates; the original notes start at
**Upgrading from v0.1.1**.

v0.2.0 is a minor release because it contains breaking changes. Read
**Upgrading from v0.1.1** below before you update.

### Merged after release preparation

#### Breaking

- The `server.stores` setting is removed. Framework state always lives in the database. Applications must pass `server.WithDatabase(database)` to `server.NewServer`. Upgrade step: run `saz migrate up` before starting the new version.

#### Fixed

- Static `IndexOn`/`UniqueIndexOn` metadata is preserved during generation,
  including genuine schema import aliases. Dynamic arguments still fail static
  analysis. Integration fixtures now verify composite indexes and every complex
  model column instead of silently accepting omitted declarations.
- Enhanced serializers parse JSON tag options before checking configured
  write-only fields and honor schema response exclusions.
- Unsupported Meta expressions such as concatenated table names produce a
  diagnostic; automatic migrations refuse reported parser diagnostics before
  writing files, preventing a partial model from generating unintended drops.
- Schema-derived validators resolve concrete model fields and aliases instead
  of silently skipping them; required scalar values accept zero/false, nil inputs
  return validation errors, and custom schema validators run.
- Admin object permission checkers and declared action permissions are enforced;
  detail and history endpoints check the loaded object's view permission.
- Admin write-only values are excluded from detail/list/CRUD/bulk/export output
  and new audit payloads. Legacy audit payloads are filtered when read; stored
  historical payloads are not rewritten by this change.
- Changing an identity email address clears its previous verification. Proof
  tokens are checked against the current canonical address before verification.
- Strict generation accepts public schema constraint constants and schema import
  aliases, including composite uniqueness and check constraints.
- Generated required numeric/boolean fields accept explicit zero/false. API
  creation rejects omitted or null required writable fields without a default.
- Per-user throttling recognizes generated models' pointer-receiver `GetID`,
  so different authenticated users receive independent allowances.
- Identity repositories preserve UTC instants in their timezone-less timestamp
  columns. Non-UTC application clocks no longer shift token/session expiry or
  user security dates. Expiry selection and cleanup are also independent of
  the PostgreSQL session timezone.
- Hidden-only or empty API sort fields fall back to an internal primary-key
  order. Hidden fields still cannot control the requested sort direction.
- The public documentation checker excludes the exact local working notes
  listed by the documentation policy while continuing to check public guides.

#### Security and upgrade requirements

- Rewrite reported unsupported model expressions into supported static DSL
  before automatic migration generation. Review any migration drafts generated
  with unsupported expressions by earlier versions; no existing migration is
  rewritten automatically. Reviewed handwritten SQL remains a separate path.
- Configure an admin permission checker for action-specific permissions granted
  to non-superusers; change permission alone no longer grants those actions.
  History requests now require an existing, viewable object and return 404 for
  missing/deleted objects. Review historical audit storage separately if it held
  write-only values; response filtering does not erase old stored data.
- Schema tags emitted by `validation.GenerateValidationTag` use `schema_required`
  with Gosaz's `validation.NewValidator` to accept required numeric zero/false
  while rejecting missing values. Explicit application tags retain their rules.
- Update build toolchains to Go 1.26.10 or a patched Go 1.27 release (CI uses
  1.27.4), including generated projects (`saz new` templates) and Docker builders.
  Dependency updates remove the admin npm audit findings and docs-site critical findings.
- `makemigrations` now emits indexes for field-level `DBIndex()`, unique indexes for
  `Meta.UniqueTogether`, join tables for `ManyToManyField` (or uses an explicit
  `Through` model when present), and reversible `DROP INDEX` down migrations
  ([#465](https://github.com/gosaz-dev/gosaz/pull/465)).
- `orm.AggregateValues` supports `Sum` and `Avg` on `schema.DecimalField`
  ([#480](https://github.com/gosaz-dev/gosaz/pull/480)).
- Before rolling out the identity UTC fix, use UTC for every database session
  and external writer that relies on timestamp defaults. Switch all application
  writers consistently. Existing UTC rows need no conversion. Existing rows
  written in local time have no stored offset: determine their original
  timezone before converting them, or revoke outstanding sessions and reset/
  verification tokens and review account password-expiry/lockout dates. No
  automatic data conversion or revocation is performed.

#### Known issues

- Consumer acceptance on 2026-10-20 found that regenerating all apps with
  `--api` after `saz auth` duplicates its handwritten user serializer. Generate
  the auth model without `--api` and target other apps separately.
- Strict generation alone does not certify a schema; review generated SQL before
  applying to production.
- The published v0.1.1 scaffold fails its default build with missing embedded
  static files; the current checkout fixes that template but is unpublished.
- Docs-site npm audit still reports high findings from the unpatched `braces`
  dependency; see [contributor guidance](/docs/contributing/development/).
- Migration schema/type and round-trip limitations remain tracked in
  [#292](https://github.com/gosaz-dev/gosaz/issues/292).

### Upgrading from v0.1.1

**Who is affected:** every project. The changes that most often need action
are `server.trusted_proxies` behind a reverse proxy, `app.debug` now
defaulting to `false`, and the foreign keys the next `saz makemigrations`
adds.

1. Update the CLI and the library:
   `go install github.com/gosaz-dev/gosaz/cmd/saz@v0.2.0` and
   `go get github.com/gosaz-dev/gosaz@v0.2.0 && go mod tidy`.
   Projects created by v0.1.1 pin `v0.1.0` in `go.mod`, so check that the
   `require` line now says `v0.2.0`.
2. Regenerate each app: `saz generate --models ./app/<app> --output ./app/<app>`
   (plus `--api` if you use it). Expected
   changes in generated code: whitespace in `gen.go`; `api_gen.go` viewsets
   set `RejectUnknownRequestFields`.
3. Code changes:
   - Projects created by v0.1.0 or v0.1.1 do not compile until you delete the
     `//go:embed static templates` line, the `staticFiles` variable and the
     `embed` import from `cmd/server/main.go`.
   - An app created with `saz add app --example` declares
     `type Example struct { schema.BaseSchema }`, so the ORM and the admin
     read and write no columns. Change it to
     `type Example struct { ExampleGenerated }` and run `saz generate`.
   - Code that relied on a schema `Default` filling a field left at its zero
     value in `Manager.Create`, `Save` or `BulkCreate` must build the
     instance with `manager.New()` or call `orm.ApplyDefaults` first. Neither
     touches a default naming a database function (`now()`,
     `gen_random_uuid()`, ...): the database fills the column on insert, and a
     `Required` field with such a default may be left empty.
   - A `Default("...")` holding an SQL expression other than the known
     functions (`now()`, `CURRENT_TIMESTAMP`, `gen_random_uuid()`, ...)
     becomes `DBDefault("...")`.
   - `PUT` requests must send every required writable field; use `PATCH` for
     partial updates. Clients of generated viewsets must stop sending unknown
     keys, which are now a 400.
   - Clients of the REST API receive and send `TimeField` values as RFC 3339
     timestamps (`2026-09-19T14:30:05Z`) instead of `14:30:05`; a bare time
     of day is now a 400.
   - Anonymous requests that fail a permission answer 401 with a
     `WWW-Authenticate` challenge when the first authentication class can
     issue one (token, JWT, basic), instead of 403. Clients that treated 403
     as "log in" must accept 401.
   - `api.Router.Register` panics at startup when a viewset's queryset lacks
     an operation its routes need; set `ReadOnly` or complete the queryset.
   - The admin API answers 503 instead of 401 when its token or lockout store
     cannot be reached.
   - Optional: replace `srv.Start()` with `srv.StartWithGracefulShutdown()`
     to drain requests on SIGTERM.
4. Configuration changes:
   - `server.trusted_proxies` (`GOSAZ_SERVER_TRUSTED_PROXIES`): list your
     reverse proxy, or every request appears to come from it and forwarding
     headers are ignored.
   - `app.debug` defaults to `false`. Set `GOSAZ_APP_DEBUG=true` for local
     development; a production server refuses to start with it on.
   - `/info` is off unless `server.info_endpoint: true`.
   - New and optional: `server.stores` (`memory` by default). To share state
     between instances, set it to `database`, pass
     `server.WithDatabase(database)` to `server.NewServer`, call
     `adminSite.UseStores(ctx, settings.Server.Stores)` after `SetDB`, and run
     `saz migrate up` (see the [deployment guide](/docs/deployment/)).
5. Migrations: back up first. Then run
   `saz makemigrations upgrade --auto --models ./app/<app>`: it now emits
   the foreign keys and `Meta.Constraints` it used to skip, so the migration
   fails on rows that violate them; delete or fix orphan rows first. A column
   change it cannot express (on PostgreSQL: adding or removing `Unique`, the
   primary key, identity, a generated expression or `DBColumn`; on SQLite:
   any column change) is an error instead of an empty or comment-only
   migration: write that migration by hand (see the migrations guide). A
   SQLite project with an earlier comment-only migration for a column change
   must replace it with a hand-written table rebuild. v0.1.1 could leave an
   empty migration pair behind after `makemigrations --auto` found no
   changes; `saz migrate up` rejects a pending up file with `SQL is empty`,
   so delete each empty pair (both files) before applying. Then run
   `saz migrate up`.
   With `server.stores: database`, `saz migrate up` also creates the
   `gosaz_*` framework tables.
6. Verify: `saz migrate status` reports `Status: OK` (a failed migration
   leaves it dirty; follow `saz migrate recover`), then run the smoke check
   from the [deployment guide](/docs/deployment/).

**Rolling back:** reinstall and require `v0.1.1`, then regenerate with the
v0.1.1 CLI, for each app: `saz generate --models ./app/<app> --output
./app/<app>` (add `--api` for generated API code):
code generated by v0.2 refers to fields that v0.1.1 does not have. The generated foreign key
and constraint migrations have down migrations: undo them with
`saz migrate rollback` (one migration per run) before switching back. The framework tables are not touched by
`saz migrate rollback`; if you enabled database stores, set
`server.stores: memory` and drop `gosaz_sessions`, `gosaz_rate_limits`,
`gosaz_admin_tokens`, `gosaz_admin_saved_views`, `gosaz_admin_log` and
`gosaz_framework_migrations` by hand. Keep `gosaz_migration_checksums`: it
holds the recorded hashes of your applied migrations.

### Breaking

- The REST API reads and writes `TimeField` as an RFC 3339 timestamp, like
  `DateTimeField`, and the admin edits it as a date and time. `TimeField` is
  a timestamp column; the API formatted it as `15:04:05`, so a response sent
  back as a `PUT` body stored the time with a zero date (#299).
- `saz makemigrations` fails instead of writing a comment-only migration
  for a SQLite column change, and instead of an empty migration for a
  PostgreSQL column change it cannot express (`Unique`, primary key,
  identity, generated expression, `DBColumn`). A SQLite project whose history
  already holds such a comment-only migration must hand-write the table
  rebuild before `makemigrations` succeeds again; the migrations guide covers
  renames and hand-written SQLite table rebuilds (#296).
- A `Default` string is quoted as a literal unless it is one of the known
  SQL functions (`now()`, `CURRENT_TIMESTAMP`, `gen_random_uuid()` and the
  like). A model with an expression default such as
  `Default("uuid_generate_v7()")` must switch to `DBDefault(...)` before the
  next `makemigrations`, which would otherwise propose changing the column
  default to the quoted text (#296).
- `server.RealIP`, part of `DefaultMiddlewares`, honors `X-Forwarded-For`
  and `X-Real-IP` only from peers listed in `server.trusted_proxies`. Before,
  it trusted the headers from any client, so a request could set its own
  `RemoteAddr`. Behind a reverse proxy, list the proxy there to keep seeing
  client addresses (#298).
- `Manager.Create`, `Save` and `BulkCreate` write explicit zero values
  (`false`, `0`, `""`) on fields with a schema `Default`, instead of leaving
  the column out, so the column's `DEFAULT` clause no longer replaces them
  (required fields were already written). Code that relied on a `Default`
  filling a field the struct left at zero must build the instance with
  `manager.New()`
  (or call `orm.ApplyDefaults`) first. The admin create endpoint and the
  public REST API apply the schema `Default` to a field the request omits.
  Optional fields without a `Default`, zero foreign keys, `nil` pointers,
  zero `time.Time` values, zero unique optional fields, zero `DBDefault`
  fields and `""` on non-text columns (UUID, JSON, decimal, date and time,
  non-text custom `DBType`) are still left to the database, so they store
  `NULL` or the column default as before (#291).
- `api.Router.Register` and `RegisterRoutes` panic when a viewset's data
  access is misconfigured, naming the resource and each missing operation.
  Before, the route answered 500 per request. Set `ReadOnly` for list and
  retrieve only, or complete the queryset (#248).
- Generated and `saz add api` viewsets reject unknown request keys with a
  400 (`RejectUnknownRequestFields`). Hand-written viewsets keep ignoring
  them unless they opt in (#245).
- `PUT` is a full update: a body missing a required, request-writable field
  without a Go-side `Default` is a 400. A field with only a `DBDefault` is
  still required, and a required write-only field such as a password must be
  sent again on every `PUT`. Read-only fields (including the serializer's
  `ReadonlyFields()`) and fields a request cannot write are not required.
  `PATCH` is unchanged.
- A field tagged `json:",omitempty"` is accepted in requests under its Go
  name, the name responses use, so a response can be sent back as a `PUT`
  body. Such a field whose schema is neither serialized nor editable stays
  unwritable.
- `saz makemigrations` now emits the foreign keys declared with
  `schema.ForeignKeyField` and `Meta.Constraints`, which it silently skipped.
  In an existing project the next migration adds them and fails if rows
  violate them; clean orphan rows first.
- `/info` is no longer registered by default. Set `server.info_endpoint:
  true` to expose it (#290).
- `app.debug` defaults to `false`, and `Server.Start` refuses to listen with
  `app.debug` true when `app.env` is production. Projects from `saz new`
  turn it on in the local `.env`; older projects that relied on the default
  set `GOSAZ_APP_DEBUG=true` for development (#290).
- An unauthenticated request that fails a permission answers 401 Not
  Authenticated with a `WWW-Authenticate` challenge when the first
  authentication class can issue one (`Token` for `TokenAuthentication`,
  `Bearer` for JWT, `Basic realm="api"` for basic auth), as in Django REST
  framework. With session or API key authentication first, or none, it stays
  403. Authenticated requests that fail a permission stay 403 (#294).

### Fixed

- A `Default` naming a database function (`now()`, `CURRENT_TIMESTAMP`,
  `gen_random_uuid()`, ... as the migration writes it unquoted) is left for
  the database: `Manager.New`, `orm.ApplyDefaults`, the REST API and the
  admin no longer assign the function name as text (a UUID column stored
  `gen_random_uuid()`) or fail converting it to `time.Time` (every admin
  create returned 500), and `Create` leaves such a column out of the INSERT.
  The new `schema.IsDatabaseFunctionDefault` reports these defaults (#299).
- A malformed `logging.outputs` value, which `config.LoadSettings` ignores so
  logs go to the console, is reported as a warning when the server starts.
  The new `config.Config.SettingsWarnings` returns it. Before, it was
  silently ignored.
- The API field contract documents which zero values `POST` still leaves to
  the database: `DBDefault` fields, optional foreign keys and optional unique
  fields, whether the key is omitted or sent as zero.
- The REST API overview and ViewSets pages use the real API
  (`api.NewBaseViewSet`, `api.NewRouter`, `Router.Register`, `Router.Action`
  and `throttling.NewUserRateThrottle`) instead of `api.ModelViewSet[T]`,
  `api.RegisterViewSet`, `CustomActions` and a `GetQuerySet` override, which
  do not exist. Detail routes are documented without a trailing slash.
- The ecommerce example (server and seed script) builds its PostgreSQL
  connection string with the new exported `db.PostgresKeywordDSN`, and the
  test database helper builds an escaped URL, so a password or database name
  with spaces or quotes connects. Before, both formatted unquoted
  keyword/value strings.
- The admin create form starts with each field's schema `Default` (from the
  metadata `default_value`), and the admin create endpoint applies the
  `Default` of a field the request omits, as the public REST API does. Before,
  a `Default(true)` checkbox started unchecked and an omitted field stored
  the zero value. Admin metadata no longer fails to encode for a model with
  a callable `Default` such as `time.Now`; that field reports no
  `default_value` (#298).
- Creating a record with a boolean unchecked, a number set to 0 or a text
  left empty stores that value instead of the column default, in the ORM,
  the admin and the REST API (#291).
- `AutoNow` fields such as `updated_at` are refreshed on every
  `Manager.Update`, `Save` and `UpdateFields` (including admin edits), in the
  database and on the struct. Updates no longer write generated columns or
  clear a zero `AutoNowAdd` timestamp (#291).
- The warnings about generated ephemeral secrets are printed when the server
  starts, not by every CLI command (`saz generate`, `saz version`, ...)
  that loads the config. `config.Config.SecretWarnings` returns them (#294).
- The `saz new` scaffold builds its logger from the `logging.*` keys with
  the new `log.NewLoggerFromSettings`, and its `config.yaml` has a `logging`
  section (`level: debug`, `format: console`). `config.LoadSettings` now reads
  `logging.outputs`. Before, `main.go` ignored every `logging.*` key (#294).
- The ecommerce example shuts down gracefully with
  `StartWithGracefulShutdown`, draining in-flight requests on SIGINT or
  SIGTERM and closing its database, instead of `log.Fatal(ListenAndServe())`
  (#294).
- The API docs describe only what exists: list responses use page-number
  pagination (there is no limit/offset or cursor pagination), and the
  OpenAPI document has the `info` block only, with no Swagger UI and no
  `saz routes` command (#294).
- `saz add api blog-posts` emits `RegisterBlogPostsAPI` instead of the
  invalid `RegisterBlog-PostsAPI`; the URL segment stays `blog-posts`. Names
  that cannot form a Go identifier are rejected (#294).
- `api.Router.Register` also checks the types a queryset's `Filter`,
  `OrderBy`, `Offset` and `Limit` return, so a chain result without the
  `Count` or `All` that `list` calls on it fails at startup. A result declared
  as an interface is checked per request: a mismatch answers 500 and logs the
  resource and the problem instead of panicking in reflection (#294).
- `saz version` prints the version the binary was installed from, and
  `saz new` pins that version in the new project's `go.mod` instead of
  `v0.1.0` (#286).
- `saz generate` warns about struct fields that have no schema entry (#287).
- `saz add app --example` writes a model that embeds `ExampleGenerated`,
  so the ORM and the admin see its columns. Before, `Example` declared only
  `schema.BaseSchema`: lists returned empty objects and creates wrote no
  columns.
- Generated ID methods follow Go's promotion rules, and pointer-embedded ID
  holders are rejected at generate time instead of panicking in `Create`
  (#259).
- Projects created by `saz new` compile again: the generated `main.go` no
  longer embeds `static` and `templates` directories that do not exist next
  to it.
- `Server.StartWithGracefulShutdown` handles SIGINT and SIGTERM: it stops
  accepting connections and waits up to `server.graceful_timeout` for
  in-flight requests; a second signal during that wait ends the process at
  once. Projects created by `saz new` use it.
- `saz new --docker` builds with `golang:1.26-alpine`, and its compose
  file sets `GOSAZ_SERVER_HOST=0.0.0.0` so the published port reaches the
  server.
- Session and CSRF cookies are marked `Secure` for any spelling of
  `app.env: production`.
- `saz makemigrations` on unchanged models writes nothing and prints
  `No changes detected`; it no longer re-types columns, re-adds foreign keys
  or drops `created_at` defaults, and it prints the files it actually wrote.
- `saz makemigrations` on PostgreSQL no longer fails when a model drops a
  relation or a `Meta` constraint; the down migration re-adds it. A
  constraint whose CHECK condition or UNIQUE fields change is dropped and
  re-added, and a string default that changes only in case is migrated.
- `saz makemigrations` reads dropped and altered columns, array types such
  as `TEXT[]`, and defaults containing spaces, commas or quotes back from
  migration files, so it no longer repeats those changes on every run.
- SQLite migrations declare a new table's constraints inside `CREATE TABLE`
  and default auto timestamps to `CURRENT_TIMESTAMP`, so they apply. Adding
  a constraint to, or changing a foreign key of, an existing SQLite table
  is an error instead of invalid SQL.
- `saz migrate recover` no longer advises marking a rolled-back failed
  migration clean.
- `gen.go` for models with relations compiles.
- `saz add api` emits a viewset that compiles and registers.
- `IsOwnerOrReadOnly` finds owner fields on the embedded generated struct.
- List filters parse `?field=1` as a number, not a boolean.
- Admin: configured read-only fields are shown read-only; constraint,
  validation and invalid-value (PostgreSQL data exception) failures return
  4xx errors without raw database text, in single and bulk create and update
  alike, and other database errors are a generic 500;
  deleting a referenced record returns 400 (`in_use`), as does a bulk delete in which every
  record is referenced. Bulk result items carry the classified code
  (`validation_error`, `conflict`, `invalid_reference`) instead of
  `create_failed` or `update_failed`. Edits send only changed fields;
  partially applied bulk actions list each skipped record; the foreign-key
  picker is labelled; fonts load under a custom mount prefix.
- ORM: `Filter(Or(a, b)).Filter(c)` keeps the OR group intact.
- `/health` and `/health/ready` report a failing check as `unhealthy` or
  `not ready` without its error text; the cause is logged instead (#290).
- The admin login lockout keys on the client IP resolved through the new
  `server.trusted_proxies` setting, so clients behind a trusted reverse proxy
  no longer share one lockout; forwarding headers from other peers are
  ignored (#290).
- `db.NewDBFromConfig` quotes the PostgreSQL connection values, so a
  password with spaces, quotes or backslashes connects, and an empty
  password no longer swallows the database name (#290).
- The API error handler logs PostgreSQL and SQLite driver errors by type,
  SQLSTATE or SQLite code and constraint name instead of their message,
  which can contain row values (#290).
- `saz makemigrations` no longer re-proposes a change on every run for
  cast and operator DB defaults (`DBDefault("'{}'::jsonb")` on a `JSONB`
  column,
  `DBDefault("'x' || 'y'")`), a changed or added `DBDefault` on PostgreSQL,
  a table dropped and later created again, or a hand-written
  `ALTER TABLE .. RENAME COLUMN` or `RENAME TO` (#296, #292).
- `saz makemigrations` writes no migration when the changes render no SQL.
  The down migration of a foreign key whose target table changed restores
  the old target (#296).

### Added

- The [support contract](/docs/status/), the [deployment guide](/docs/deployment/),
  the [API field contract](/docs/api/field-contract/),
  [data-access requirements](/docs/api/data-access/) and the release
  process (`docs/RELEASING.md` in the repository).
- CI gates: a fresh `saz new` PostgreSQL application exercised over HTTP,
  a PostgreSQL schema lifecycle test, schema DSL fixtures, admin browser
  journeys against PostgreSQL, and an install smoke test from the public
  module proxy on every tag and weekly.
- Shared stores for running more than one instance (#293, #298). With the new
  `server.stores: database` setting, sessions (`gosaz_sessions` table,
  `gosaz_session` cookie), API throttling counters (`gosaz_rate_limits`), admin
  bearer tokens (`gosaz_admin_tokens`), the admin login lockout
  (`gosaz_rate_limits`), saved views (`gosaz_admin_saved_views`), and admin
  change history (`gosaz_admin_log`) — along with `gosaz_saved_filters` and
  `idempotency_keys` from framework migration `000002` — are kept in PostgreSQL
  or SQLite instead of process memory, so they survive restarts and are shared
  by every instance on the database. Throttle counts are one atomic upsert per
  request and expired rows are deleted by the instances without a cron job. The
  tables are framework migrations embedded in Gosaz: `saz migrate up` applies
  them before the application's migrations and tracks them in
  `gosaz_framework_migrations` (`stores.Migrate` does the same from Go), and
  `saz migrate status` shows their version. `saz new` projects set
  `stores: database` and pass the database to the server and the admin
  (`server.WithDatabase`, `admin.Site.UseStores`). The library default stays
  `memory`, so existing projects are unchanged; to switch, add those two
  calls to `main.go`, set `server.stores: database` and run
  `saz migrate up`. With database stores, `server.NewServer` and
  `UseStores` fail at startup until the tables exist. New APIs: package
  `stores` and `stores/adminstore`, `server.Option`, `Server.SessionManager`,
  `throttling.SetDefaultStoreFactory`, `throttling.ContextStore`, `rest.TokenStore`,
  `rest.SavedViewStore`, `rest.LoginAttemptStore` and `Router.SetStores`.
  The admin API answers 503 instead of 401 when its token or lockout store
  cannot be reached, and admin history records a logged-in admin by username
  instead of the printed user map.
  Database throttle and admin lockout queries are bound to the request's
  context and to `stores.DefaultQueryTimeout` (two seconds, changed with
  `WithTimeout`), so a stalled database cannot hold requests: a throttle then
  allows the request and logs the error, and admin login answers 503. A server created with
  `server.stores: memory` resets throttles to process memory even after an
  earlier server in the process used the database, and
  `Site.UseStores(ctx, "memory")` (or the new `Site.UseMemoryStores`) undoes
  an earlier `UseDatabaseStores`. `saz migrate up --dry-run` rejects an
  invalid `server.stores` like the real run does.
- The admin create endpoint no longer replaces an explicit `null` with the
  field's schema `Default`: a nullable (pointer) field stores `NULL`, and a
  non-pointer field stores its zero value (`false`, `0`, `""`), as it did
  before defaults were applied on create. A sent list or map replaces the
  default instead of being merged into it.
- Admin field metadata carries `has_default`, set for any schema `Default`
  including a callable one such as `time.Now`. The create form no longer
  requires such a field in the browser, since the server fills it.

### Known issues

- `saz makemigrations` skips `schema.Check(...)` and `schema.UniqueOn(...)`
  helper calls in `Meta` and prints `No changes detected`; only
  `saz generate` warns about them. Write constraints as
  `schema.Constraint{...}` literals.
- `saz add api <name> --model <Model>` followed by `saz generate --api`
  declares `<Model>Serializer` twice, so the package does not compile;
  delete one of the two.
- `saz add app` does not validate the name as a Go package name.
- The `saz new` next-step hint prints `saz makemigrations` without the
  migration name and `--models` argument an `app/` project needs.
- A schema `Default` given as a Go function (`Default(time.Now)`) is applied by
  the ORM and the admin but not by the REST API: a `POST` that omits the
  field answers 400. Send the field, or set the value in a `BeforeCreate` hook.
- `saz createsuperuser` fails in a fresh project until a `users` table
  exists.
- `/info` reports `app.version` (default `0.1.0`), not the Gosaz version.

## v0.1.1 (2026-09-28)

### Fixed

- `saz generate` writes models with constructors the `schema` package
  exports, so generated models compile (#285).
- Dependency updates: `go-playground/validator` 10.30.5 (#281), admin UI
  packages (#280, #282, #283) and GitHub Actions (#276).

### Known issues

- `saz version` prints `v0.1.0`, and `saz new` pins
  `github.com/gosaz-dev/gosaz v0.1.0` in new projects. Fixed after v0.1.1 (#286).
- Projects created by `saz new` fail to build with `pattern static: no
  matching files found`. Remove the `//go:embed` line, the `staticFiles`
  variable and the `embed` import from `cmd/server/main.go`. Fixed after
  v0.1.1.

## v0.1.0 (2026-09-28)

The first release of `github.com/gosaz-dev/gosaz` as a Go module at the
repository root, installable with
`go install github.com/gosaz-dev/gosaz/cmd/saz@v0.1.0`.

### Breaking

- The module moved from a `gosaz` subdirectory to the repository root and
  the CLI entry point from `cli/cmd` to `cmd/saz`, so `go install` produces
  a binary named `saz`. Import paths are unchanged (#279).
- The stray v1.0.0 tag, which contained no Go packages, is retracted (#279).
- Unfinished features fail with `NotImplemented` instead of silently doing
  nothing: queryset set operations (#217); migration squash, remote log
  output and the idempotency database store (#220); admin and API plugins
  (#230); grouped and custom aggregates (#240).
- Generated projects no longer ship a signing key: `saz new` writes random
  secrets to a git-ignored `.env`, and production refuses to start without
  explicit secrets (#241).

### Added

- `saz generate --api` writes serializers, viewsets and routes; generated
  files are written atomically (#235, #258).
- `saz migrate recover --verify` checks applied migrations against the
  checksums recorded when they were applied, and `saz migrate baseline
  --adopt` records a baseline for databases migrated before checksums
  existed (#238).
- `orm.AggregateValues` computes ungrouped Count, Sum, Avg, Min and Max (#240).
- Code generation reports model expressions it cannot evaluate, and
  `--strict` makes that an error (#242).
- The release evidence job fails when the test database is unavailable
  instead of skipping database tests (#236).
- Redesigned admin UI (#204).

### Fixed

- Security: secrets are redacted from access logs, admin login is rate
  limited and expired sessions are purged (#212); the password backend no
  longer reveals whether an account exists (#219); owner and admin API
  permissions match real users and unknown tokens are rejected (#222).
- ORM: writes use schema column names and the real primary key (#225);
  to-many relation filters no longer duplicate rows (#215); lookup SQL, date
  parts and relation-path joins (#211); `First`/`Last` default to primary-key
  order (#217).
- Migrations: SQLite migrations emit SQLite DDL or fail (#224); status reports
  real versions (#223); removing a model or field no longer aborts generation
  (#227); safe SQL statement splitting and atomic migration pairs (#213).
- API: a JSON `null` no longer panics the viewset decoder; pagination links
  are valid (#221).
- Admin: create and update write only writable fields (#218); the SPA works
  under a custom mount prefix (#209).
- Logging: outputs are flushed and closed (#234).

## v1.0.0 and v1.0.1 (retracted)

Tagged by mistake before the module lived at the repository root; v1.0.0
contains no Go packages and v1.0.1 points at the v0.1.0 commit. Both are retracted in `go.mod`, and
`go get github.com/gosaz-dev/gosaz@latest` skips them. They are not
Gosaz 1.0.
