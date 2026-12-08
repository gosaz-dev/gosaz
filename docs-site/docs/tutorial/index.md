---
title: Build a catalog app
description: Create a PostgreSQL-backed Gosaz project with Category and Product models, a REST API, and the admin UI.
---

# Build a catalog app

This four-part tutorial builds a small product catalog (`Category` and `Product`) from a fresh `saz new` scaffold to a running REST API and admin site.

## Prerequisites

- Go `1.26.11` or newer and the `saz` CLI installed. See [Installation](../installation.md) if `saz version` is not yet working.
- A running PostgreSQL 15 server with a database you can connect to (for example `shop_db`; PostgreSQL 16 is Partially tested, see [Support contract](../status.md)).

## Create the project

Scaffold a project using the simple template and PostgreSQL:

```bash
saz new shop --template simple --database postgres --docker=false
cd shop
```

`saz new` prints the created directory, template, and database, writes `go.mod` pinned to your CLI's Gosaz version without a `go.sum`, and generates local development secrets into `.env` (already ignored by `.gitignore`).

## Configure the database

Update the `database` block in `config/config.yaml` to match your local PostgreSQL instance:

```yaml title="config/config.yaml"
database:
  driver: postgres
  host: localhost
  port: 5432
  user: postgres
  password: postgres
  name: shop_db
  sslmode: disable
```

You can also override any setting with `GOSAZ_DATABASE_*` environment variables (for example `GOSAZ_DATABASE_NAME=shop_db`).

Create the database if it does not exist yet:

```bash
createdb shop_db
```

## Tutorial steps

1. [Models, migrations, and queries](./models.md): define `Category` and `Product`, run `saz generate`, create and apply migrations, and query with the generated manager.
2. [REST API](./api.md): generate viewsets and serializers with `saz generate --api`, wire routes into `cmd/server/main.go`, and call the endpoints with `curl`.
3. [Admin interface](./admin.md): register both models with `admin.Register`, configure login credentials, and sign in at `/admin/`.

## Next

- [Models, migrations, and queries](./models.md)
- [Project layout](../project-layout.md)
