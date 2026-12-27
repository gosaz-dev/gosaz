---
title: Install the saz CLI and Go module
sidebar_label: Installation
description: Install the saz CLI and Go module, configure PostgreSQL 15 or SQLite, and build Go binaries with or without the embedded React admin UI.
keywords: [install gosaz, saz cli, go web framework setup, postgresql go setup, sqlite go]
---

# Installation

Install the `saz` CLI and set up a database before creating a Gosaz project. Gosaz is pre-1.0 (`v0.7.0`) and requires Go `1.26.11` or newer, as declared in `go.mod`.

## Prerequisites

- Go `1.26.11` or newer ([go.dev/dl](https://go.dev/dl/)). CI tests Go `1.26.11` and `1.27.5`.
- PostgreSQL 15 for the primary database path (Supported; PostgreSQL 16 is Partially tested; see [Support contract](./status.md)).
- A C compiler (`gcc` or `clang`) with cgo enabled if you use SQLite (`github.com/mattn/go-sqlite3`).

Check your Go version:

```bash
go version
```

## Install the `saz` CLI

Install `saz` from the Go module proxy:

```bash
go install github.com/gosaz-dev/gosaz/cmd/saz@latest
```

Confirm that the binary is on your `PATH`:

```bash
saz version
```

Expected output for a `v0.7.0` release build:

```text
Gosaz v0.7.0
```

`saz version` reads the module version from Go build metadata when installed from a release tag, and falls back to its embedded release string (`v0.7.0`) for local or dirty builds.

If your shell reports that `saz` is not found, add `$(go env GOPATH)/bin` (or `$(go env GOBIN)` if set) to your `PATH`:

```bash
export PATH="$PATH:$(go env GOPATH)/bin"
```

### Add Gosaz to an existing module

To import Gosaz packages in an existing Go project without running `saz new`:

```bash
go get github.com/gosaz-dev/gosaz@latest
```

## Database setup

Gosaz supports PostgreSQL and SQLite through `db.NewDBFromConfig` and `db.NewDBWithDriver`. Other SQL drivers are rejected. See [Support contract](./status.md) for the test tiers and limits of each backend.

### PostgreSQL

PostgreSQL 15 is the primary CI-tested database. PostgreSQL 16 is also exercised by the admin browser E2E suite.

Verify that a PostgreSQL server is reachable (checking `psql --version` only reports the local client):

```bash
pg_isready
psql -c "SELECT version();"
```

Create a database and role for local development:

```bash
createdb shop_db
psql -c "CREATE USER shop WITH PASSWORD 'shop_dev_password';"
psql -c "GRANT ALL PRIVILEGES ON DATABASE shop_db TO shop;"
```

To run PostgreSQL 15 in Docker instead:

```bash
docker run --name gosaz-postgres \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=shop_db \
  -p 5432:5432 \
  -d postgres:15
```

Gosaz reads connection fields from `config/config.yaml` or `GOSAZ_DATABASE_*` environment variables (`GOSAZ_DATABASE_HOST`, `GOSAZ_DATABASE_PORT`, `GOSAZ_DATABASE_USER`, `GOSAZ_DATABASE_PASSWORD`, `GOSAZ_DATABASE_NAME`, `GOSAZ_DATABASE_SSLMODE`). There is no `DATABASE_URL` setting.

```yaml title="config/config.yaml"
database:
  driver: postgres
  host: localhost
  port: 5432
  user: shop
  password: shop_dev_password
  name: shop_db
  sslmode: disable
```

### SQLite

:::warning
SQLite is partially tested, and applying generated migrations to SQLite is experimental. See [Support contract](./status.md) before choosing SQLite outside local development or tests.
:::

SQLite uses `github.com/mattn/go-sqlite3`, which requires cgo (`CGO_ENABLED=1`) and a local C compiler. Gosaz enables `PRAGMA foreign_keys = ON` on every pooled SQLite connection unless the DSN explicitly disables it (`_foreign_keys=0` or `_fk=0`).

SQLite migrations run inside a transaction only. Migrations marked with `-- gosaz:txmode none` are rejected on SQLite.

Configure SQLite in `config/config.yaml` by setting `database.driver` to `sqlite3` and `database.name` to the file path:

```yaml title="config/config.yaml"
database:
  driver: sqlite3
  name: ./gosaz.db
```

## Build with or without the admin UI

By default, Gosaz embeds the compiled React 19 admin frontend (`admin/ui/dist`) into your Go binary via `//go:embed`. Downstream projects do not need Node.js or npm to build or serve `/admin/`.

Build a normal binary with the embedded admin UI:

```bash
go build -o server ./cmd/server
```

For API-only deployments or smaller binaries, pass `-tags noadminui`:

```bash
go build -tags noadminui -o server ./cmd/server
```

With `-tags noadminui`, `admin/ui` embeds a minimal HTML placeholder (`admin/ui/stub/index.html`) instead of the React bundle. You can still serve a static admin frontend from disk by setting `UIConfig.Source = admin.UISourceStatic` and `UIConfig.StaticDir`, or disable the admin in `config/config.yaml` (`admin.enabled: false`).

## Verify the installation

Create a temporary project, fetch module checksums, and compile it:

```bash
saz new verifyapp --template simple --database postgres --docker=false
cd verifyapp
go mod tidy
go build ./...
go vet ./...
```

`saz new` writes `go.mod` pinned to the CLI's Gosaz version without a `go.sum`, so run `go mod tidy` before the first build. Delete the `verifyapp` directory after verifying.

## Next

- [Build your first app](./tutorial.md)
- [Project layout](./project-layout.md)
- [Configuration](./configuration.md)
- [Support contract](./status.md)
