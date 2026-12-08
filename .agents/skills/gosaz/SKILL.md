---
name: gosaz
description: Contributor workflows, CI verification commands, and repository pitfalls for developing the Gosaz framework itself (core Go packages, codegen, migrations, CLI, admin React UI, docs, and releases). Use when modifying Gosaz internals, tests, admin UI, docs, or release files inside this repository. Do NOT use for building end-user applications with Gosaz; use skills/gosaz, skills/gosaz-data, skills/gosaz-api, skills/gosaz-admin, or skills/gosaz-server instead.
license: MIT
compatibility: Go 1.26.11+, PostgreSQL 15-16, Node 26.8.1
metadata:
  author: gosaz-dev
  version: "0.5.0"
---

# Gosaz contributor workflows

Read `AGENTS.md` first for the repository map, gate commands, framework invariants, review rules, and Git authorization boundaries. This skill covers the step-by-step workflows and pitfalls specific to changing Gosaz internals.

## Workflows at a glance

Pick the workflow that matches your change, then follow the full checklist in [references/workflows.md](references/workflows.md):

1. Adding a field type: update `schema/` (`field.go`, `fields_functional.go`), `codegen/` (`ast_fields.go`, `typed_field.go`), `db/migrate/sql/` (`postgres.go`, `sqlite.go`, `field_type_mapping_test.go`), and `docs-site/docs/reference/fields.md`.
2. Adding a CLI command: implement under `cli/commands/<group>/`, register in `cli/commands/registry.go`, regenerate CLI reference docs with `go run ./internal/tools/clidocs`, verify `go test ./internal/tools/clidocs/`, and add CLI E2E coverage in `tests/e2e/cli/`.
3. Adding an admin feature: update `admin/core/` or `admin/api/rest/` for Go behavior and `admin/ui/web/` for UI (follow `docs/design/admin-ui-system.md`), rebuild `admin/ui/dist/` with `npm run build`, and add Playwright coverage in `tests/e2e/admin/`.
4. Adding a framework migration: add paired SQL files under `stores/migrations/`, `identity/migrations/`, or `audit/migrations/` in both `postgres/` and `sqlite3/` subdirectories with `-- gosaz:down` sections, and test against PostgreSQL 15 and SQLite.
5. Adding a docs page with a docsamples test: create the Markdown page under `docs-site/docs/` with `title` and `description` frontmatter, register it in `docs-site/sidebars.js`, add an anchored extract case in `tests/docsamples/docsamples_test.go` (or `codegen/docs_code_samples_test.go` for generated model samples), and run the style, link, sample, and site-build checks.
6. Cutting a release: update `fallbackVersion` in `cli/core/version.go`, bump `metadata.version` across all skills, have the maintainer write the `CHANGELOG.md` section, upgrade notes and release notes, verify release evidence and upgrade rehearsal per `docs/RELEASING.md`, and tag the merged commit.

## Pitfalls that break CI or mislead users

- Three Go modules: `go test ./...` at the repo root skips `tests/` and `examples/ecommerce/`. Run the module-local test commands when your change affects integration, CLI E2E, doc samples, or the ecommerce example.
- Stale `admin/ui/dist/`: the `frontend` job in `.github/workflows/test.yml` runs `npm run build` in `admin/ui/web/` and fails if `git status --porcelain admin/ui/dist` is non-empty. Rebuild and include `admin/ui/dist/` whenever `admin/ui/web/` changes.
- Vitest watch mode: `npm test` in `admin/ui/web/` stays open in watch mode. Always pass `npm run test -- --run`.
- Stale CLI docs: editing Cobra command names, flags, or help text without running `go run ./internal/tools/clidocs` fails `go test ./internal/tools/clidocs/`.
- `docs-site/package.json` overrides: do not run `npm audit fix --force` in `docs-site/`. It downgrades Docusaurus without fixing the remaining dev-only advisory.
- Missing DB skips: without `GOSAZ_REQUIRE_DB=1`, PostgreSQL tests can skip silently. Set `GOSAZ_REQUIRE_DB=1` when verifying database behavior.

## Known unimplemented or stubbed APIs

Do not document these as working or rely on them in new tests until the linked GitHub issues are fixed:

- `#609`: `server.RateLimit`, `server.Metrics`, and `server.ConditionalGet` are no-ops.
- `#610`: identity `LockoutConfig`, `RateLimitConfig`, `SessionTimeout`, and `PasswordPolicy.MaxAge`/`HistoryCount` are not enforced.
- `#611`: `api.ViewSetConfig` ignores `ListFields`, `DetailFields`, `Searchable`, and `Ordering`.
- `#612`: API versioning `Reverse()` returns `""`.
- `#613`: `api/errors.RedisStore` is a stub.
- `#615`: `admin.Config.SaveModel` runs on create only, not on update.
- `#617`: `admin.UISourceExternal` mounts nothing.
- `#618`: `server.uploads_path` and `server.uploads_url` are ignored by `server.NewServer`; `server.static_files_url` now sets the static mount prefix.

## References

- [Contributor workflows](references/workflows.md): detailed checklists for field types, CLI commands, admin features, framework migrations, doc pages, and releases.
- [CI checklist and workflows](references/ci-checklist.md): exact CI commands, versions, environment variables, and workflow map.
