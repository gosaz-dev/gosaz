---
title: Upgrading Gosaz
description: How to upgrade between Gosaz releases, regenerate model and API code, and verify migrations.
---

# Upgrading Gosaz

Gosaz is pre-1.0 (`v0.7.0`). Minor releases can break the public API, generated code, CLI flags, configuration keys, or migration bookkeeping. Follow the standard checklist on every upgrade, then apply the version-specific notes for each minor release you cross.

## Standard upgrade checklist

Keep the `saz` CLI at the same version as `github.com/gosaz-dev/gosaz` in `go.mod`:

```bash
go get github.com/gosaz-dev/gosaz@latest
go mod tidy
go install github.com/gosaz-dev/gosaz/cmd/saz@$(go list -m -f '{{.Version}}' github.com/gosaz-dev/gosaz)
saz version
```

Regenerate code for every app package. `saz generate` overwrites `gen.go` on every run and leaves an existing `api.go` untouched:

```bash
saz generate
```

Applied migrations are never rewritten by Gosaz. Verify your migration history and ledger before and after deploying:

```bash
saz migrate status
saz migrate lint --verbose
saz migrate recover --verify
```

`saz migrate up` applies new framework store migrations (`gosaz_framework_migrations`), optional identity and audit migrations, and your application migrations in order.

## Upgrading from `v0.6.x` to `v0.7.0`

1. Update both the Go module and the `saz` CLI to `v0.7.0`:

   ```bash
   go get github.com/gosaz-dev/gosaz@v0.7.0
   go mod tidy
   go install github.com/gosaz-dev/gosaz/cmd/saz@v0.7.0
   ```

2. Regenerate every app package with `saz generate`. Columns declared with `schema.JSONField` now generate `schema.JSON` instead of `[]byte` (binary `schema.BytesField` columns continue to generate `[]byte`). Update any Go code assigning raw `[]byte` literals or using `orm.NewField[[]byte]` on JSON columns to use `schema.JSON` (or `schema.NewJSON(...)`). REST API and admin endpoints now serialize JSON fields as native JSON objects/arrays/primitives instead of base64-encoded strings.
3. If clients reuse an `Idempotency-Key` header with a different request payload, `IdempotencyMiddleware` now returns `422 Unprocessable Entity` (and `409 Conflict` while an identical key is still in flight). Update any client retry or error-handling logic that previously expected the cached response on payload mismatch.
4. Optional: configure `logging.access.quiet`, `logging.access.skip_paths` (defaults to `["/static/", "/admin/assets/"]`, omitting `< 400` asset logs while always logging 4xx/5xx), or `logging.access.fields` (`bytes`, `ip`, `user_agent` in `console` mode) if you want to customize development access logging.

## Upgrading from `v0.5.x` to `v0.6.0`

1. Update both the Go module and the `saz` CLI to `v0.6.0`:

   ```bash
   go get github.com/gosaz-dev/gosaz@v0.6.0
   go mod tidy
   go install github.com/gosaz-dev/gosaz/cmd/saz@v0.6.0
   ```

2. Regenerate every app package with `saz generate`. Date, time, and datetime fields declared with `Optional()` now generate `*time.Time` instead of `time.Time`. Update callers to handle `nil` (SQL `NULL`); the REST API now returns JSON `null` for these values. Notice `saz generate` now enables API generation by default (pass `--no-api` to opt out) and updates `routes_gen.go` with `RegisterAll` and `RegisterAllOn`.
3. If `saz generate` or `saz makemigrations --auto` reports that a `ForeignKeyField` or `OneToOneField` has no column, add the column to `Fields()` with the target primary key's type, for example `schema.Int64Field("customer_id")`. Earlier releases skipped the column and its foreign key, so also run `saz makemigrations --auto` to add them.
4. If `saz generate` stops with `Default(...) requires a static string, boolean, real number, or nil`, replace the runtime value with a literal or constant.
5. Update typed `admin.Config[T]` and `api.ViewSetConfig[T]` registrations to pass `admin.Field[T]` and `api.Field[T]` references instead of bare string field names (use `admin.Name[T]` or `api.Name[T]` where an escape hatch is needed). Both `admin.Register` and `BaseViewSet.CheckConfiguration()` validate configured field names against the model schema at startup and fail loudly on typos or duplicates.
6. Remove imports of deleted REST packages (`api/serializers`, `api/serializers/fields`, `api/caching`) and removed filter helpers (`api.NewFilterSet`, `api.FilterSetIntegration`, `api.ApplyFilterSetToViewSet`, `api.EnhanceResponseWithFilters`), `api.Settings` CORS fields, `api.QuerySetInterface`, `api.ManagerInterface`, exported no-op middleware, `Reverse`, and `RedisStore`. Use `api.BaseSerializer`, `api.ModelSerializer`, `filter.FilterSet[T]`, `server.Cors`, and `stores` instead.
7. If you rely on `?api_key=` query parameters with `authentication.NewAPIKeyAuthentication`, set `AllowQueryParam = true` explicitly (`X-API-Key` header is now required by default). `SessionAuthentication` also enforces CSRF origin checks on unsafe methods (`POST`, `PUT`, `PATCH`, `DELETE`).
8. If you use `identity`, check the new default account lockout, login rate-limiting, and session timeout settings in your configuration and tests, and remove any references to the removed `MaxAge` and `HistoryCount` fields on `identity/config`.
9. Remove `--as` from `saz` invocations and update any scripts calling `saz auth` (which now targets the built-in identity user by default, with `--custom` for custom user models).
10. Optional cleanup: generated managers and admin sites now use the ORM default database set by `server.WithDatabase(database)`. Calls such as `ProductObjects.SetDB(database)` and `site.SetDB(database)` still work but are no longer needed when they pass the server's database.

## Upgrading from `v0.4.x` to `v0.5.0`

1. Update both the CLI and the Go module to `v0.5.0`:

   ```bash
   go get github.com/gosaz-dev/gosaz@v0.5.0
   go mod tidy
   go install github.com/gosaz-dev/gosaz/cmd/saz@v0.5.0
   ```

2. Regenerate each app package with `saz generate`. In `v0.4.0`, `saz generate --api` wrote `api_gen.go`. In `v0.5.0`, `saz generate --api` creates an editable `api.go` when absent and leaves an existing `api.go` untouched. Delete any legacy `api_gen.go` (or unedited `api.go` stub from `saz add app`) before running `saz generate --api` so Gosaz writes the new editable `api.go`.
3. Update API clients calling collection endpoints to include the trailing slash. `GET /api/v1/products/` works; `GET /api/v1/products` now returns `404`.
4. If you use SQLite, Gosaz now enforces foreign keys on pooled connections (`_foreign_keys=1`). Run `sqlite3 app.db 'PRAGMA foreign_key_check;'` before upgrading and fix or remove any rows it reports.
5. `saz makemigrations --auto` stops on probable column renames and on custom column type changes. Pass `--rename table.old:new` or `--no-rename` for renames, and write a handwritten migration with a `USING` cast for custom column type changes.
6. The compiled admin UI (`admin/ui/dist`) is embedded by default. Remove `-tags embed` from build scripts, or pass `-tags noadminui` to omit the embedded UI.
7. Replace deprecated `schema.RegisterFieldType` calls with `schema.TypedField[T]` when convenient.

## Upgrading from `v0.3.x` to `v0.4.0`

`v0.4.0` renamed the project from Forge to Gosaz with no compatibility layer.

1. Back up the database (for example with `pg_dump -Fc`).
2. Install `saz`, replace `github.com/forgego/forge` with `github.com/gosaz-dev/gosaz` in `go.mod` and `.go` files, update any `//go:generate forge generate` directives to `saz generate`, and tidy dependencies:

   ```bash
   go install github.com/gosaz-dev/gosaz/cmd/saz@v0.4.0
   grep -rl 'github.com/forgego/forge' --include='*.go' --include=go.mod . \
     | xargs sed -i 's#github.com/forgego/forge#github.com/gosaz-dev/gosaz#g'
   go get github.com/gosaz-dev/gosaz@v0.4.0 && go mod tidy
   ```

3. Rename `FORGE_*` environment variables to `GOSAZ_*` (`FORGE_*` is ignored) and rename `.forge/` to `.gosaz/`. Existing browser sessions expire because the session cookie is now `gosaz_session`.
4. Delete each old `gen.go` (which carries the `forge` generated header) and regenerate with `saz generate`. `saz generate` refuses to overwrite a `gen.go` that lacks the `// Code generated by gosaz. DO NOT EDIT.` header.
5. Replace `-- forge:` migration directives (`-- forge:up`, `-- forge:down`, `-- forge:txmode`) with `-- gosaz:`. Changing only the directive prefix preserves the SHA-256 checksum as long as the parsed up SQL and transaction mode stay unchanged; confirm with `saz migrate recover --verify`.
6. Rename `forge_*` framework tables, indexes, and sequences in PostgreSQL to `gosaz_*` before starting `v0.4.0`:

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

7. Run `go build ./... && go vet ./...`, `saz migrate recover --verify`, and `saz migrate status`.

## Upgrading from `v0.2.x` to `v0.3.0`

1. Upgrade Go to `1.26.11` or newer (CI tests `1.26.11` and `1.27.4`). Update `go.mod` and any Dockerfile base images.
2. Convert each `.up.sql` and `.down.sql` pair into one `.sql` file with the up SQL first, a `-- gosaz:down` marker, and the down SQL below it. The native migration engine rejects legacy `.up.sql`/`.down.sql` files and legacy `schema_migrations` or `gosaz_migration_checksums` ledgers. Back up application data, recreate the database or schema, run `saz migrate up`, restore data for application tables, and reset their `id` sequences.
3. Apply embedded identity migrations with `saz migrate identity` or `identity.Migrate(ctx, database)` before calling `identity.SetupIdentitySystem`.
4. Remove `security.csrf_secret_key`, `GOSAZ_SECURITY_CSRF_SECRET_KEY`, and CSRF token helpers. `server.NewServer` uses Go's `net/http.CrossOriginProtection`; list allowed cross-origin browser origins in `security.csrf_trusted_origins`.
5. Remove any viewset references to the XML or YAML renderers or the XML parser, which were removed.
6. Update sign-up validation if needed: `identity.HashPassword` and `identity.HashPasswordWithCost` now reject passwords over 72 bytes with `identity.ErrPasswordTooLong`.

## Upgrading from `v0.1.x` to `v0.2.0`

1. Upgrade Go to `1.26.10` or newer.
2. Remove `server.stores` from configuration. Framework state always lives in the database: pass `server.WithDatabase(database)` to `server.NewServer` and run `saz migrate up`.
3. Update production defaults: `app.debug` now defaults to `false`, `/info` is disabled unless `server.info_endpoint: true`, and `server.trusted_proxies` must list your reverse proxy so `RealIP` and admin login lockout resolve client IPs.
4. Regenerate each app package so models embed `<Model>Generated` and generated viewsets enable `RejectUnknownRequestFields`.
5. Remove `//go:embed static templates` from `cmd/server/main.go` if present from a `v0.1.x` scaffold.
6. Replace non-function SQL expression defaults in `schema.Default(...)` with `schema.DBDefault(...)`, and construct structs with `manager.New()` or `orm.ApplyDefaults` if code relied on Go-side defaults filling zero values.

## See also

- [Changelog](./changelog.md)
- [Support contract](./status.md)
- [Migrations](./migrations.md)
