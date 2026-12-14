# Contributing to Gosaz

This guide covers local development setup, the CI gate commands, coding conventions and how pull requests are reviewed.

## Prerequisites

- Go 1.26.11 or newer (`go.mod` requires `1.26.11`; CI runs unit tests on `1.26.11` and `1.27.5`, and the remaining Go jobs on `1.27.5`).
- PostgreSQL 15 for integration, CLI E2E and release-evidence tests (`postgres:15` in `.github/workflows/test.yml`). Admin browser E2E uses PostgreSQL 16 (`.github/workflows/admin-e2e.yml`).
- Node.js 26.8.1 for the admin UI and docs site (CI uses `26.8.1`). Admin UI dependencies require Node 22.12.0 or newer; the docs site requires Node 20.0 or newer.

## Repository layout

The repository has two Go modules: the root module (`github.com/gosaz-dev/gosaz`) and `tests/`. Running `go test ./...` at the root does not test `tests/`.

- Core Go packages at the root: `admin/`, `api/`, `audit/`, `cli/`, `cmd/saz/`, `codegen/`, `config/`, `db/`, `errors/`, `filter/`, `identity/`, `log/`, `netutil/`, `operation/`, `orm/`, `registry/`, `schema/`, `server/`, `stores/`, `utils/`, `validate/`
- `admin/ui/web/`: React and TypeScript source for the admin UI, built into `admin/ui/dist/`
- `docs/`: Architecture, release, review and docs-style guides
- `docs-site/`: Docusaurus user documentation
- `examples/admin-extension/`: Admin UI extension example (the standalone ecommerce reference app lives at [`gosaz-dev/ecommerce-example`](https://github.com/gosaz-dev/ecommerce-example))
- `skills/` and `.agents/skills/gosaz/`: Agent skills
- `tests/`: Cross-module integration, CLI E2E, Playwright admin E2E and docsample tests

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for the package map, request flow and extension contracts.

## Local setup and gate commands

Run the commands that match the areas you touched before opening a pull request. Every command below comes from `.github/workflows/`.

### Root Go module

```bash
go mod download
go build ./...
CGO_ENABLED=0 go build ./...
go test -race ./...
golangci-lint run --timeout=5m
govulncheck ./...
```

CI pins `golangci-lint` `v2.13.2`.

### Integration and CLI E2E tests (`tests/` module)

With PostgreSQL 15 listening on `127.0.0.1:5432` (default user `postgres`, password `123`, or override with `GOSAZ_TEST_DATABASE_URL`):

```bash
cd tests
go mod download
POSTGRES_HOST=127.0.0.1 POSTGRES_PORT=5432 POSTGRES_USER=postgres POSTGRES_PASSWORD=123 \
  go test -timeout 15m ./integration/...
```

CLI end-to-end tests build `saz` from the working tree; set `GOSAZ_TEST_SAZ_BIN` to test another binary.

```bash
RUN_POSTGRES_TESTS=1 \
  POSTGRES_HOST=127.0.0.1 POSTGRES_PORT=5432 POSTGRES_USER=postgres POSTGRES_PASSWORD=123 \
  go test -C tests ./e2e/cli/...
```

### Release evidence gate

`.github/workflows/test.yml` splits the release evidence across 3 shards for the root module (`release-evidence-root`) and 2 shards for `tests/` (`release-evidence-tests`), running packages serially (`-p 1`) against a dedicated `postgres:15` database with `GOSAZ_REQUIRE_DB=1` so missing DB infrastructure fails instead of skipping.

To run the same checks locally against a scratch database (tests truncate tables):

```bash
go run ./internal/tools/capcheck
go build -o /tmp/testreport ./internal/tools/testreport

set -o pipefail
GOSAZ_REQUIRE_DB=1 \
GOSAZ_TEST_DATABASE_URL='postgres://USER:PASS@127.0.0.1:5432/SCRATCH_DB?sslmode=disable' \
  go test -count=1 -p 1 -json ./... | /tmp/testreport --out /tmp/gosaz-report.txt \
  --require-no-skip '^github.com/.*/(identity|internal/testutils)'

(cd tests && \
  GOSAZ_REQUIRE_DB=1 \
  GOSAZ_TEST_DATABASE_URL='postgres://USER:PASS@127.0.0.1:5432/SCRATCH_DB?sslmode=disable' \
  go test -count=1 -p 1 -json ./... | /tmp/testreport --out /tmp/tests-report.txt \
  --require-no-skip '^github.com/gosaz-dev/gosaz/tests/(integration|pkg_migrations|e2e)')
```

### Admin UI (`admin/ui/web`)

```bash
cd admin/ui/web
npm ci
npm run build
npm run lint
npm run test -- --run
```

`npm test` launches Vitest in watch mode; pass `-- --run` for a single run. Whenever you change files in `admin/ui/web/`, rebuild and commit the updated `admin/ui/dist/` bundle. The `frontend` job in `.github/workflows/test.yml` fails if `git status --porcelain admin/ui/dist` is non-empty after `npm run build`.

For admin UI visual conventions, read [docs/design/admin-ui-system.md](docs/design/admin-ui-system.md).

### Ecommerce reference app

The standalone ecommerce reference application lives in [gosaz-dev/ecommerce-example](https://github.com/gosaz-dev/ecommerce-example). Admin browser E2E tests in `.github/workflows/admin-e2e.yml` run against the self-contained fixture server under `tests/e2e/admin/fixture/`.

### Documentation

Read [docs/DOCS-STYLE.md](docs/DOCS-STYLE.md) before writing or editing documentation. Run these checks after changing Markdown files:

```bash
go run ./internal/tools/doclinks -root .
go run ./internal/tools/skillcheck -root .
go test ./internal/tools/clidocs/
bash docs-site/scripts/check-style.sh
cd docs-site && npm ci && npm run build
```

When you change Go code samples embedded in `README.md` or `docs-site/docs/`, also run:

```bash
go test ./codegen/ -run TestPublished
(cd tests && go test ./docsamples/...)
```

`docs-site/package.json` pins overrides for `tinypool` (`^2.2.0`) and `postcss-selector-parser` (`^7.1.7`) under both npm and pnpm to avoid vulnerable transitive versions under Docusaurus `3.10.2`. Do not run `npm audit fix --force` in `docs-site/`: it downgrades Docusaurus without resolving the remaining dev-only `braces` advisory.

## Coding conventions

- Format Go code with `gofmt` and handle every error explicitly.
- Take `context.Context` as the first parameter on I/O and database methods. Pure constructors and query builders (such as `config.NewConfig`, `server.NewRouter`, `Manager.Filter`) omit it.
- Keep `QuerySet` query-building methods pure: each chaining call clones the receiver (`SetDB` mutates the receiver in place).
- Use functional builders for schema definitions (`schema.StringField("name", schema.Required())`).
- Do not hand-edit `gen.go` files written by `saz generate`. `saz generate --api` writes an editable `api.go` only when one does not already exist; existing `api.go` files are preserved on regeneration.
- For database tests in `tests/`, use the shared helpers in `tests/testhelpers/` or `tests/infra/database/` with `t.Cleanup()` teardown.
- Use TypeScript strict mode in `admin/ui/web/` and avoid `any`.

## Pull requests and review

1. Create a branch from `master` with focused commits (conventional prefixes such as `feat(orm):`, `fix(admin):`, `docs:`, `test:`).
2. Update tests for behavior changes and add a regression test for bug fixes.
3. Update user docs in `docs-site/docs/` when public behavior, CLI flags or configuration keys change. Update `docs-site/docs/status.md` when a capability changes support tier.
4. Keep PR descriptions factual: what changed, why, and the exact verification commands you ran. Call out user-visible and breaking changes there.
5. Don't edit `CHANGELOG.md` or `docs-site/docs/upgrading.md`. The maintainer writes the changelog, upgrade notes and release notes by hand when cutting a release (see [docs/RELEASING.md](docs/RELEASING.md)).

Reviews follow [docs/REVIEWING.md](docs/REVIEWING.md), which traces affected flows end to end and separates implementation from acceptance review.

CI workflows use path filters (for example `.github/workflows/test.yml`, `.github/workflows/pr-security-check.yml`, `.github/workflows/admin-e2e.yml`), so only the jobs matching your changed paths run automatically on a PR.

## Reporting issues and security

- Search existing [GitHub Issues](https://github.com/gosaz-dev/gosaz/issues) before opening a new one, and include your Go version, Gosaz version, database driver and reproduction steps.
- Do not open public issues for security vulnerabilities. Follow [SECURITY.md](SECURITY.md).

## License

Contributions are licensed under the [MIT License](LICENSE).
