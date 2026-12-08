# Gosaz contributor CI checklist

Run the checks that match every area you changed. Every command below comes from `.github/workflows/` and `CONTRIBUTING.md`.

## Versions in CI

- Go: `1.26.11` (minimum in `go.mod`) and `1.27.4` in `unit-tests`; other Go jobs run on `1.27.4`.
- PostgreSQL: `postgres:15` for integration, CLI E2E, release evidence, install smoke, and ecommerce sample; `postgres:16` for admin browser E2E.
- Node.js: `26.8.1` across all frontend and docs workflows (`admin/ui/web` requires Node 22.12.0+; `docs-site` requires Node 20.0+).
- Linters: `golangci-lint` `v2.13.2` (`.golangci.yml`), `staticcheck`, `govulncheck`.

## Core Go (repository root)

```bash
gofmt -l .
go build ./...
CGO_ENABLED=0 go build ./...
go vet ./...
go test -race ./...
golangci-lint run --timeout=5m
govulncheck ./...
```

## Documentation, skills, and CLI reference

```bash
go run ./internal/tools/doclinks -root .
go run ./internal/tools/capcheck
go test ./internal/tools/clidocs/
go run ./internal/tools/skillcheck -root .
bash docs-site/scripts/check-style.sh
go test ./codegen/ -run TestPublished
(cd tests && go test ./docsamples/...)
(cd docs-site && npm ci && npm run build)
```

## Integration and CLI E2E (`tests/` module)

Requires PostgreSQL 15 on `127.0.0.1:5432` (default user `postgres`, password `123`, or set `GOSAZ_TEST_DATABASE_URL`):

```bash
cd tests
go mod download
POSTGRES_HOST=127.0.0.1 POSTGRES_PORT=5432 POSTGRES_USER=postgres POSTGRES_PASSWORD=123 \
  go test -timeout 15m ./integration/...
```

CLI E2E tests require a `saz` binary built from the current checkout on `PATH`:

```bash
go build -o /tmp/saz ./cmd/saz
PATH="/tmp:$PATH" RUN_POSTGRES_TESTS=1 \
  POSTGRES_HOST=127.0.0.1 POSTGRES_PORT=5432 POSTGRES_USER=postgres POSTGRES_PASSWORD=123 \
  go test -C tests ./e2e/cli/...
```

## Release evidence parity

Run as a non-root user against a scratch PostgreSQL 15 database (tests truncate tables):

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

## Admin UI (`admin/ui/web/`)

```bash
cd admin/ui/web
npm ci
npm run build
npm run lint
npm run test -- --run
```

Playwright browser tests live in `tests/e2e/admin/` and run against PostgreSQL 16 in `.github/workflows/admin-e2e.yml`.

## Example app (`examples/ecommerce/`)

```bash
cd examples/ecommerce
go test ./...
```

## CI workflow map

- `.github/workflows/test.yml`: unit tests, integration tests, lint, build, frontend (`admin/ui/dist` cleanliness), CLI E2E, release-evidence shards, `release-gate`
- `.github/workflows/admin-e2e.yml`: Playwright admin browser E2E against PostgreSQL 16
- `.github/workflows/docs-links.yml`: `internal/tools/doclinks` validation
- `.github/workflows/deploy-docs.yml`: Docusaurus build and GitHub Pages deploy
- `.github/workflows/ecommerce-sample.yml`: `examples/ecommerce` build, tests, and full-stack smoke
- `.github/workflows/install-smoke.yml`: public `go install` smoke verification on `v*` tags
- `.github/workflows/pr-security-check.yml`: `gofmt`, `staticcheck`, `govulncheck`, Semgrep, TruffleHog, dependency review, npm audit
- `.github/workflows/security.yml`: scheduled Trivy, OSV, Snyk, gosec
- `.github/workflows/codeql.yml`: CodeQL static analysis
