# AGENTS

Portable repo map (relative paths only):

- repository root — Go module `github.com/gosaz-dev/gosaz` (`go 1.26.11+`): `admin/`, `api/`, `cli/`, `cmd/saz/`, `codegen/`, `config/`, `db/`, `errors/`, `filter/`, `identity/`, `internal/`, `log/`, `netutil/`, `orm/`, `registry/`, `schema/`, `server/`, `stores/`, `utils/`, `validate/`
- `tests/` — cross-module integration, CLI E2E, doc samples, and Playwright admin E2E; `examples/` — reference applications (`examples/ecommerce/`)
- `docs/` — `DESIGN.md`, `PRD.md`, `ROADMAP.md`, `TECH-DEBT.md`, `BUGS.md`, `REVIEWING.md`, `RELEASING.md`, `DOCUMENTATION-POLICY.md`, `design/admin-ui-system.md`
- `docs-site/` — user documentation website (Docusaurus); `.github/workflows/` — CI
- `skills/` — public Agent Skills (`agentskills.io` standard); `.agents/skills/gosaz/` — repo contributor conventions skill

## Available Skills

- `gosaz-cli`: `skills/gosaz-cli/SKILL.md`
- `gosaz-models`: `skills/gosaz-models/SKILL.md`
- `gosaz-orm`: `skills/gosaz-orm/SKILL.md`
- `gosaz-migrations-schema`: `skills/gosaz-migrations-schema/SKILL.md`
- `gosaz-admin`: `skills/gosaz-admin/SKILL.md`
- `gosaz-api`: `skills/gosaz-api/SKILL.md`
- `gosaz-identity`: `skills/gosaz-identity/SKILL.md`
- `gosaz-server`: `skills/gosaz-server/SKILL.md`
- `gosaz-contributor`: `skills/gosaz-contributor/SKILL.md`
- `gosaz`: `.agents/skills/gosaz/SKILL.md`

## Structure Rules

- Each public skill must live in its own directory under `skills/`.
- Each skill directory must include a `SKILL.md` with YAML frontmatter (`name` matching the directory name, third-person trigger-rich `description` including negative `Do NOT use for ...` triggers, `license`, `compatibility`, `metadata`).
- Place pure-Markdown supporting docs under `references/` within the skill directory (no Docusaurus frontmatter or MDX syntax).
- Include `agents/openai.yaml` (using the top-level `interface:` block) and `eval_queries.json` (positive and negative trigger eval cases).
- Keep `SKILL.md` concise (< 500 lines) and task-trigger focused.

## Engineering & Verification Guardrails

- **Toolchain & DB**: Go `1.26.11+`; PostgreSQL 15 is the primary CI-gated database (`GOSAZ_REQUIRE_DB=1`). SQLite is partially tested (SQLite migration apply is experimental). See `docs-site/docs/status.md` as the canonical support contract.
- **Primary Keys**: Only `int64` auto-increment primary keys named `id` are supported by `orm.Manager` and `saz generate --api`.
- **Schema DSL**: Use functional builders (`schema.StringField("name", schema.Required())`), not fluent `.Build()` chains. Embed `<Model>Generated` in model structs.
- **Hook Order**: `BeforeCreate`/`BeforeUpdate` -> `BeforeSave` -> `Clean` -> SQL -> `AfterCreate`/`AfterSave` (`orm/hook_order_contract_test.go`).
- **Fail loudly, never guess**: When code (generator, migrator, CLI, ORM, runtime) meets input it cannot resolve unambiguously — a relation without its column, a default it cannot evaluate, an unsupported type, missing configuration — return an explicit error. Never silently skip it, drop it, stringify it, or invent a fallback. The error names the exact location (model, field, file:line where known) and tells the user the concrete fix (e.g. `Task.list_id: ForeignKeyField "list_id" has no column; add schema.Int64Field("list_id") to Fields()`). Add a test that asserts the error. Silent "best effort" handling of this kind is a bug (see #602, #603).
- **Verification**:
  - Root Go tests: `go test -race ./...`
  - Doc links: `go run ./internal/tools/doclinks -root .`
  - Docs site: `cd docs-site && npm run build`
  - Admin UI: `cd admin/ui/web && npm run build && npm run lint && npm run test -- --run`
  - Example app: `cd examples/ecommerce && go test ./...`

## Collaboration

- Shared workspace: preserve others' edits; own only what your task assigns.
- State-changing Git operations (`git add`, `git commit`, `git push`, `git reset`, `git clean`, branch creation) require current explicit user authorization; read-only inspection is permitted. Never assume standing approval.

## Code Review Rules

- Trace affected runtime flows from entry point through authorization, validation, business operation, persistence, response, and UI. Trace schema generation and migrations separately.
- Check auth, domain, and transaction invariants against `docs/DESIGN.md`.
- Check compatibility: API, CLI, migration state, supported drivers.
- Check naming, ownership, necessity, and duplication before adding code.
- Cite evidence: tests run, files/lines observed, and gaps left uncovered.
- Use [the full review passes](docs/REVIEWING.md) and [documentation index](docs/README.md).
- For admin UI changes, read [the visual system](docs/design/admin-ui-system.md).
