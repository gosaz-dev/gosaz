---
title: Database Settings
description: Database driver, connection details, SSL mode, and connection pool settings.
image: /social-card.png
---

# Database Settings

`DatabaseSettings` (`config/settings.go`) configures `db.NewDBFromConfig(cfg)`.

## Keys & Defaults

| Key | Env Override | Default | Description |
|---|---|---|---|
| `database.driver` | `GOSAZ_DATABASE_DRIVER` | `"postgres"` | `"postgres"` (supported) or `"sqlite"` / `"sqlite3"` (partially tested) |
| `database.host` | `GOSAZ_DATABASE_HOST` | `"localhost"` | PostgreSQL host |
| `database.port` | `GOSAZ_DATABASE_PORT` | `5432` | PostgreSQL port |
| `database.user` | `GOSAZ_DATABASE_USER` | `"postgres"` | Database user |
| `database.password` | `GOSAZ_DATABASE_PASSWORD` | `""` | Database password (prefer env var or `.pgpass`) |
| `database.name` | `GOSAZ_DATABASE_NAME` | `"gosaz"` | Database name (or file path for SQLite) |
| `database.sslmode` | `GOSAZ_DATABASE_SSLMODE` | `"disable"` | PostgreSQL SSL mode (`require` or `verify-full` over network) |
| `database.max_open_conns` | `GOSAZ_DATABASE_MAX_OPEN_CONNS` | `25` | Max open pool connections (`>= 2` for Postgres migrations) |
| `database.max_idle_conns` | `GOSAZ_DATABASE_MAX_IDLE_CONNS` | `10` | Max idle pool connections |
| `database.conn_max_lifetime` | `GOSAZ_DATABASE_CONN_MAX_LIFETIME` | `5m` | Max connection lifetime |
| `database.conn_max_idle_time` | `GOSAZ_DATABASE_CONN_MAX_IDLE_TIME` | `2m` | Max idle connection time |

Gosaz does not read a `DATABASE_URL` environment variable; set `GOSAZ_DATABASE_*` keys instead.

```yaml
database:
  driver: postgres
  host: localhost
  port: 5432
  name: myapp_db
  user: myapp
  sslmode: require
  max_open_conns: 25
  max_idle_conns: 10
```

## SQLite Foreign Keys

SQLite connections opened through `db.NewDB`, `db.NewDBWithDriver`, and `db.NewDBFromConfig` enforce foreign keys (`PRAGMA foreign_keys = ON`) on every pooled connection by default via the `_foreign_keys=1` DSN parameter. Present-but-empty `_foreign_keys=` or `_fk=` parameters are replaced with `1`, and leading-query DSNs starting with `?` are normalized to `file:?...`. To opt out explicitly, set a non-empty false value such as `_foreign_keys=0` (or `_fk=0`, `off`, `false`, `no`) in the SQLite DSN.
