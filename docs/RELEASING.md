# Releasing Gosaz

This guide covers how a Gosaz release is cut, which CI workflows and evidence it requires, and how a broken release is retracted. The user-facing stability and compatibility rules live in the [support status](https://gosaz-dev.github.io/gosaz/docs/status).

## Versions and tags

- The repository is one Go module (`github.com/gosaz-dev/gosaz`) at the root. A release is an annotated tag `vMAJOR.MINOR.PATCH` (`git tag -a`) on a `master` commit, with no path prefix. `tests/` and `examples/ecommerce/` are separate modules with local `replace` directives and are never tagged.
- Never move, delete or reuse a pushed tag. The Go module proxy and `sum.golang.org` record its contents on first fetch.
- `v1.0.0` and `v1.0.1` are retracted in `go.mod` and cannot be reused, so the first real v1 release must be numbered above `v1.0.1` (for example `v1.1.0`). Untagged commits on `master` derive pseudo-versions from the highest tag (`v1.0.2-0.<date>-<hash>`), while `@latest` resolves to the newest non-retracted `v0.x` release.
- On `v0.x`, breaking changes require a new minor version; fixes go in a patch version.

## Release checklist

Prepare steps 1 through 6 in a release pull request so the tag lands on a reviewed commit.

1. Version constant: update `fallbackVersion` in `cli/core/version.go` to the new tag. Binaries installed via `go install ...@vX.Y.Z` read the version from build info; `fallbackVersion` applies to local `go build` binaries without module metadata. In the same pull request, set `metadata.version` in every `skills/*/SKILL.md` and `.agents/skills/gosaz/SKILL.md` to the new version; `go run ./internal/tools/skillcheck -root .` fails until they match.
2. Changelog: the maintainer writes the `## [X.Y.Z] - YYYY-MM-DD` section of the root `CHANGELOG.md` by hand. Feature and fix PRs don't edit `CHANGELOG.md`, so the release PR is the only place it changes. Build the list from `git log --oneline vPREVIOUS..HEAD` and group entries under Breaking, Added, Fixed and Known issues.
3. Upgrade instructions: if the release has any breaking change, the maintainer writes the upgrade steps in `CHANGELOG.md` and `docs-site/docs/upgrading.md` in the release PR.
4. Support status: if a capability changed tier or a supported Go or PostgreSQL version changed, update `docs-site/docs/status.md` in the same pull request.
5. Retractions: if the release withdraws an earlier version, add it to the `retract` block in `go.mod`.
6. Evidence and review: verify the CI workflows below, run the upgrade rehearsal for minor and major releases, and get an independent acceptance review per [REVIEWING.md](REVIEWING.md).
7. Tag the merged commit:

```bash
git fetch origin
git tag -a vX.Y.Z -m "Gosaz vX.Y.Z" <merge-commit>
git push origin vX.Y.Z
```

8. Verify the published module: pushing a `v*` tag triggers `.github/workflows/install-smoke.yml`, which resolves the tag on `https://proxy.golang.org`, installs `saz`, checks `saz version`, scaffolds and builds a project (`go mod tidy`, `go build ./...`, `go vet ./...`, `CGO_ENABLED=0`), runs migrations against PostgreSQL 15, verifies `/health/live`, `/health/ready`, `/health` and `/admin/`, and checks graceful shutdown on `SIGTERM`. Wait for that workflow to pass. You can also verify resolution directly:

```bash
GOPROXY=https://proxy.golang.org go list -m github.com/gosaz-dev/gosaz@vX.Y.Z
```

9. GitHub release: create the GitHub release for `vX.Y.Z` with release notes the maintainer writes by hand (the version's `CHANGELOG.md` section is a starting point), and link the release-gate and install-smoke workflow runs.

## Release evidence

`.github/workflows/test.yml` collects release evidence in two sharded matrix jobs against `postgres:15` with `GOSAZ_REQUIRE_DB=1`:

- `release-evidence-root`: 3 shards (`0`, `1`, `2`). Shard 0 runs `go run ./internal/tools/capcheck` to verify capability test references in `docs-site/docs/status.md`. Each shard runs its slice of root packages serially (`-p 1`) through `internal/tools/testreport` with `--require-no-skip '^github.com/.*/(identity|internal/testutils)'` and uploads `release-test-reports-root-<shard>`.
- `release-evidence-tests`: 2 shards (`0`, `1`). Each shard runs its slice of `tests/` packages serially (`-p 1`) through `testreport` with `--require-no-skip '^github.com/gosaz-dev/gosaz/tests/(integration|pkg_migrations|e2e)'` and uploads `release-test-reports-tests-<shard>`.
- `release-gate`: requires both `release-evidence-root` and `release-evidence-tests` to succeed.

`test.yml` runs on pushes and PRs that match Go, template, `admin/ui/**` or workflow paths. For a release commit that touches only Markdown, trigger the Tests workflow with `workflow_dispatch`. The workflow also provides a `no_db` dispatch input that points at an unreachable database to confirm the gate fails when PostgreSQL is missing.

Record in the release pull request:

| Evidence | Source |
| --- | --- |
| Commit SHA and workflow run URLs | Tests workflow run on the release commit |
| Pass, fail and skip totals from all shard reports | `release-test-reports-root-{0,1,2}` and `release-test-reports-tests-{0,1}` artifacts |
| Unit tests (Go 1.26.11 and 1.27.4), lint, build, frontend, CLI E2E, `govulncheck` | Jobs in `.github/workflows/test.yml` |
| Ecommerce build, unit and full-stack smoke tests | `.github/workflows/ecommerce-sample.yml` (example evidence, not framework evidence) |
| Admin browser journeys on PostgreSQL 16 | `.github/workflows/admin-e2e.yml` |
| CodeQL analysis | `.github/workflows/codeql.yml` |
| Upgrade rehearsal output | Local rehearsal below |
| Proxy install smoke run | `.github/workflows/install-smoke.yml` after tagging |

List every skipped test with its reason; unexplained skips block the release.

To run the release evidence commands locally against a scratch PostgreSQL database, follow the commands in [CONTRIBUTING.md](../CONTRIBUTING.md#release-evidence-gate).

## Upgrade rehearsal

Before tagging a minor or major release, rehearse upgrading a project created with the previous release against a PostgreSQL database with existing rows.

1. Create and populate a project with the previous release:

```bash
go install github.com/gosaz-dev/gosaz/cmd/saz@vPREVIOUS
saz new rehearsal --template simple --database postgres --docker=false
cd rehearsal
saz add app blog --example
saz generate --models ./app/blog --output ./app/blog
go mod tidy && go build ./...
saz makemigrations initial --auto --models ./app/blog
saz migrate up
```

Insert rows into the table and record the counts.

2. Snapshot the database and generated code:

```bash
pg_dump -Fc -f before.dump "$GOSAZ_DATABASE_NAME"
saz migrate status
cp -r app/blog /tmp/generated-before
```

3. Upgrade to the candidate (for an untagged local checkout, build `saz` from that checkout and use `go mod edit -replace github.com/gosaz-dev/gosaz=/path/to/checkout` instead of `go get`):

```bash
go install github.com/gosaz-dev/gosaz/cmd/saz@<candidate>
go get github.com/gosaz-dev/gosaz@<candidate> && go mod tidy
saz generate --models ./app/blog --output ./app/blog
diff -r /tmp/generated-before app/blog
go build ./... && go vet ./...
saz migrate recover --verify
saz makemigrations upgrade --auto --models ./app/blog
saz migrate up
saz migrate status
```

Every difference in `diff -r /tmp/generated-before app/blog` must be documented in `CHANGELOG.md`.

4. Start the upgraded server, verify row counts and basic create, update and delete operations, and restore `before.dump` into a clean database to confirm a restored backup runs under the candidate. Record the versions, commands and outcomes in the release PR.

## Retracting a release

When a published version is broken or unsafe:

1. Leave the tag in place.
2. Fix forward in a new patch release and add the bad version to the `retract` block in `go.mod` with a one-line reason:

```go
retract (
	vX.Y.Z // Reason for retraction.
)
```

Go reads retractions from the latest published version's `go.mod`, so the retraction takes effect once the fix release is tagged.
3. Add a Known issues note to the retracted version's section in `CHANGELOG.md` naming the fixing release.
4. After tagging the fix, verify proxy resolution:

```bash
go list -m -json -retracted github.com/gosaz-dev/gosaz@vX.Y.Z
go list -m github.com/gosaz-dev/gosaz@latest
```

5. For security vulnerabilities, follow [SECURITY.md](../SECURITY.md) before publishing details.
