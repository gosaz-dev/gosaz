# AGENTS.md

Gosaz (`github.com/gosaz-dev/gosaz`, `v0.7.0`, Go `1.26.11+`) is a pre-1.0, schema-first Go web framework with AST code generation, a typed ORM, SQL migrations, a DRF-style REST API, identity management, and an embedded React admin panel. This file is the source of truth for agents and humans working on the Gosaz repository itself.

## Repository map

The repo contains two Go modules: the root module (`github.com/gosaz-dev/gosaz`) and `tests/`. Running `go test ./...` at the root does not test `tests/`.

- Core Go packages: `admin/`, `api/`, `audit/`, `cli/`, `cmd/saz/`, `codegen/`, `config/`, `db/`, `errors/`, `filter/`, `identity/`, `internal/`, `log/`, `netutil/`, `operation/`, `orm/`, `registry/`, `schema/`, `server/`, `stores/`, `utils/`, `validate/`
- `tests/`: cross-module integration, CLI E2E, Playwright admin E2E, and doc sample tests
- `examples/admin-extension/`: admin UI extension example; `docs/design/`: design specs (the full ecommerce reference app lives in [`gosaz-dev/ecommerce-example`](https://github.com/gosaz-dev/ecommerce-example))
- `docs/`: `ARCHITECTURE.md`, `DOCS-STYLE.md`, `README.md`, `RELEASING.md`, `REVIEWING.md`, and `design/` (`design/admin-ui-system.md`)
- `docs-site/`: Docusaurus user docs (`docs-site/docs/status.md` is the canonical support contract)
- `skills/`: public user skills; `.agents/skills/gosaz/`: contributor skill; `.github/workflows/`: CI

## Build, test, and doc gates

Run the gates that match every area you touch:

- Root Go tests and vet: `go test -race ./...` and `go vet ./...`
- Cross-module tests: `cd tests && go test ./...` (PostgreSQL 15 required for `integration/` and `e2e/cli/`; set `GOSAZ_REQUIRE_DB=1` to fail instead of skipping)
- Doc links: `go run ./internal/tools/doclinks -root .`
- Support matrix check: `go run ./internal/tools/capcheck`
- CLI reference staleness: `go test ./internal/tools/clidocs/`
- Docs style and site build: `bash docs-site/scripts/check-style.sh` and `cd docs-site && npm run build`
- Admin UI: `cd admin/ui/web && npm run build && npm run lint && npm run test -- --run` (commit updated `admin/ui/dist/` when `admin/ui/web/` changes)

## Framework rules

- Primary keys: `saz generate --api` requires a single `int64` auto-increment primary key named `id`; `orm.Manager` accepts any single integer primary key column name (`Manager.Get` takes `int64`) and rejects non-integer keys.
- Schema DSL: use functional builders (`schema.StringField("name", schema.Required())`), not fluent `.Build()` chains. Models embed `<Model>Generated`.
- Hook order: `BeforeCreate` or `BeforeUpdate` -> `BeforeSave` -> `Clean` -> SQL -> `AfterCreate` or `AfterUpdate` -> `AfterSave` (enforced by `orm/hook_order_contract_test.go`).
- Fail loudly, never guess: when the generator, migrator, CLI, ORM, or runtime meets input it cannot resolve unambiguously (a relation without its column, a default it cannot evaluate, an unsupported type, missing configuration), return an explicit error. Never silently skip, drop, stringify, or invent a fallback. The error names the exact location (model, field, `file:line` where known) and the concrete fix, for example `Task.list_id: ForeignKeyField "list_id" has no column; add schema.Int64Field("list_id") to Fields()`. Add a test that asserts the error.
- Database binding: generated managers and admin sites use the process-wide ORM default database (`orm.SetDefaultDB`, set by `server.WithDatabase`). Don't add per-manager `SetDB` calls in examples or scaffolds.
- Generated files: `saz generate` overwrites `gen.go`; `saz generate --api` writes `api.go` once and preserves existing `api.go` files.

## What agents must do

- Read the source before claiming an API, flag, default, or behavior exists.
- Run the build, test, and doc gates for every touched area and report the exact results.
- Write a failing regression test first for reproducible bugs.
- Update user docs in the same change when public behavior changes.
- Don't edit `CHANGELOG.md` or `docs-site/docs/upgrading.md` in feature or fix PRs. The maintainer writes the changelog, upgrade notes and GitHub release notes by hand when cutting a release; describe user-visible and breaking changes in the PR description instead.
- Keep `docs-site/docs/status.md` honest whenever a capability's support tier or tested platform changes.
- File a GitHub issue for any framework bug or unimplemented gap discovered while working.

## What agents must not do

- Run state-changing git commands (`git add`, `git commit`, `git push`, `git reset`, `git clean`, branch creation) without explicit user authorization in this conversation.
- Claim a feature the code does not implement, or document stubs as working.
- Hand-edit generated `gen.go` files.
- Add Go or npm dependencies without asking first.
- Read, print, or commit `.env*`, key files, or credential stores.
- Mention AI, agent names, model names, or `Co-Authored-By` trailers in commit messages or pull requests.

## Code review rules

- Trace affected runtime flows from entry point through authorization, validation, business operation, persistence, response, and UI. Trace schema generation and migrations separately.
- Check auth, domain, and transaction invariants against [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).
- Check compatibility across API, CLI, migration state, and supported drivers.
- Check naming, ownership, necessity, and duplication before adding code.
- Cite evidence: tests run, files and lines observed, and gaps left uncovered.
- Follow [docs/REVIEWING.md](docs/REVIEWING.md) and [docs/README.md](docs/README.md); read [docs/design/admin-ui-system.md](docs/design/admin-ui-system.md) before changing `admin/ui/web/`.

## Skills

User skills (for building end-user Gosaz apps):

- `skills/gosaz`: CLI workflow, scaffolding, configuration, and subsystem routing
- `skills/gosaz-data`: schema DSL, codegen, ORM, relations, transactions, filters, and migrations
- `skills/gosaz-api`: REST router, ViewSets, serializers, auth, permissions, throttling, errors, and OpenAPI
- `skills/gosaz-admin`: admin site, model config, actions, permissions, stores, and UI extensions
- `skills/gosaz-server`: server, middleware, identity, health checks, operations, audit log, and deployment

Contributor skill (for this repository): `.agents/skills/gosaz`.

Skill structure rules (checked by `go run ./internal/tools/skillcheck -root .`):

- Each skill directory contains `SKILL.md` (under 500 lines), `agents/openai.yaml` (top-level `interface:` block), and `eval_queries.json` (positive and negative trigger cases).
- `SKILL.md` frontmatter requires `name` (matching the directory name), third-person `description` with `Do NOT use for ...`, `license`, `compatibility`, `metadata.author`, and `metadata.version` equal to the release version in `cli/core/version.go`.
