# Gosaz contributor workflows

Step-by-step checklists for the six recurring contributor tasks in this repository. Every path is relative to the repository root.

## Adding a field type

1. Define the `FieldType` constant and `String()` case in `schema/field.go`.
2. Add the functional constructor (for example `schema.<Type>Field(name, opts...)`) in `schema/fields_functional.go` and unit tests in `schema/fields_test.go`.
3. Update static AST parsing in `codegen/ast_fields.go` and typed field code generation in `codegen/typed_field.go`. Add parser and generator tests in `codegen/ast_fields_test.go` and `codegen/generator_test.go`.
4. Add PostgreSQL and SQLite DDL mappings in `db/migrate/sql/postgres.go` and `db/migrate/sql/sqlite.go`, plus tests in `db/migrate/sql/field_type_mapping_test.go`.
5. Document the field type and SQL mapping in `docs-site/docs/reference/fields.md` and note any support-tier limits in `docs-site/docs/status.md`.
6. Run `go test -race ./schema/... ./codegen/... ./db/migrate/...` and `go run ./internal/tools/doclinks -root .`.

## Adding a CLI command

1. Create the Cobra command constructor in the matching package under `cli/commands/` (`admin/`, `core/`, `development/`, `generation/`, `migrations/`, `project/`, or `server/`).
2. Register standalone commands with `registry.RegisterCommand` or command groups with `registry.RegisterGroup` in `cli/commands/registry.go`.
3. Add unit tests for flag parsing and error handling in `cli/`.
4. Regenerate the CLI reference page and verify it is up to date:

```bash
go run ./internal/tools/clidocs
go test ./internal/tools/clidocs/
```

5. Add an end-to-end test in `tests/e2e/cli/` and run it (the helper builds `saz` from the working tree; set `GOSAZ_TEST_SAZ_BIN` to test another binary; see [ci-checklist.md](ci-checklist.md)).

## Adding an admin feature

1. Read `docs/design/admin-ui-system.md` before changing visual components or tokens.
2. Implement Go registry or REST changes under `admin/core/` and `admin/api/rest/`. Add Go tests in `admin/` covering authorization, per-object permissions, and error mapping.
3. Implement React and TypeScript UI changes in `admin/ui/web/` using strict TypeScript (avoid `any`).
4. Build, lint, and test the UI, which regenerates `admin/ui/dist/`:

```bash
cd admin/ui/web
npm run build
npm run lint
npm run test -- --run
```

5. Include the regenerated `admin/ui/dist/` files in your working tree so `.github/workflows/test.yml` (`frontend` job) sees a clean `git status --porcelain admin/ui/dist` after build.
6. For end-to-end browser flows, add or update Playwright tests in `tests/e2e/admin/`, and update the route-by-scenario matrix in `tests/e2e/admin/COVERAGE.md` when you add a route or close a coverage gap.

## Adding a framework migration

Framework SQL migrations live in three streams:

- `stores/migrations/{postgres,sqlite3}/`
- `identity/migrations/{postgres,sqlite3}/`
- `audit/migrations/{postgres,sqlite3}/`

1. Add a new sequentially numbered `<NNNNNN>_<name>.sql` file in both `postgres/` and `sqlite3/` for the affected stream.
2. Include a `-- gosaz:down` section for rollback, and use `-- gosaz:txmode none` only when PostgreSQL DDL cannot run inside a transaction.
3. Verify the embedded `migrations.go` file picks up the new SQL file and add or update migration tests in the owning package (`audit/migrations/migrations_test.go`, `stores/`, or `identity/`).
4. Run both SQLite and PostgreSQL 15 tests with `GOSAZ_REQUIRE_DB=1` to confirm apply, checksum verification, and rollback.

## Adding a docs page with a docsamples test

1. Read `docs/DOCS-STYLE.md` before writing prose.
2. Create the page under `docs-site/docs/` with YAML frontmatter containing `title` (sentence case) and `description` (one factual sentence; it feeds `llms.txt` and meta tags). Omit `sidebar_position`.
3. Register the page ID in `docs-site/sidebars.js`.
4. For Go API or runtime snippets, add an anchored extraction test in `tests/docsamples/docsamples_test.go`. For model definition and codegen snippets, add a case in `codegen/docs_code_samples_test.go`.
5. Run all documentation gates:

```bash
bash docs-site/scripts/check-style.sh
go run ./internal/tools/doclinks -root .
go test ./codegen/ -run TestPublished
(cd tests && go test ./docsamples/...)
(cd docs-site && npm run build)
```

## Cutting a release

Follow `docs/RELEASING.md` for the full release procedure. Summary of required repo updates in the release PR:

1. Update `fallbackVersion` in `cli/core/version.go` to `vX.Y.Z`.
2. Update `metadata.version` to `"X.Y.Z"` in `.agents/skills/gosaz/SKILL.md` and every `skills/*/SKILL.md`, then verify with `go run ./internal/tools/skillcheck -root .`.
3. The maintainer writes the `## [X.Y.Z] - YYYY-MM-DD` section of `CHANGELOG.md`, the upgrade steps in `docs-site/docs/upgrading.md` for breaking changes, and the GitHub release notes by hand. Feature and fix PRs never edit these files.
4. Update `docs-site/docs/status.md` if support tiers or platform versions changed.
5. Run `go run ./internal/tools/capcheck`, collect release-evidence shards on PostgreSQL 15 with `GOSAZ_REQUIRE_DB=1`, and run the upgrade rehearsal for minor or major releases.
6. After merge, tag the commit (`git tag -a vX.Y.Z -m "Gosaz vX.Y.Z" <merge-commit>`) only with explicit authorization, then verify `.github/workflows/install-smoke.yml`.
