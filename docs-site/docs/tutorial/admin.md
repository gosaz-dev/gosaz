---
title: Admin interface
description: Register Category and Product with the embedded Gosaz admin site, configure admin login credentials, and sign in.
---

# Admin interface

The `saz new` scaffold already creates `admin.DefaultSite`, enables database-backed admin stores (`UseDatabaseStores`, which adopts the database passed to `server.NewServer`), and mounts `adminSite.Handler()` at `/admin`. Register your models and configure login credentials to manage `Category` and `Product` records in the browser.

## Register models with the admin

Create `app/catalog/admin.go` and register both models with `admin.Register`:

```go title="app/catalog/admin.go"
package catalog

import "github.com/gosaz-dev/gosaz/admin"

func RegisterAdmin() error {
	if _, err := admin.Register(&admin.Config[Category]{
		ListDisplay: []admin.Field{
			CategoryFieldsInstance.Name,
			CategoryFieldsInstance.Slug,
		},
		SearchFields: []admin.Field{
			CategoryFieldsInstance.Name,
			CategoryFieldsInstance.Slug,
		},
	}); err != nil {
		return err
	}

	if _, err := admin.Register(&admin.Config[Product]{
		ListDisplay: []admin.Field{
			ProductFieldsInstance.Sku,
			ProductFieldsInstance.Name,
			ProductFieldsInstance.Price,
			ProductFieldsInstance.IsActive,
		},
		ListFilter: []admin.Field{
			ProductFieldsInstance.IsActive,
		},
		SearchFields: []admin.Field{
			ProductFieldsInstance.Sku,
			ProductFieldsInstance.Name,
		},
	}); err != nil {
		return err
	}

	return nil
}
```

In `cmd/server/main.go`, call `catalog.RegisterAdmin()` before mounting `adminSite.Handler()`:

```go title="cmd/server/main.go (excerpt)"
if err := catalog.RegisterAdmin(); err != nil {
	stdlog.Fatal(err)
}
```

Registration order doesn't matter. `UseDatabaseStores` binds the site to the default database and gives every registered model database-backed change history, including models registered after it runs, once the framework store tables are migrated.

## Configure admin login

Admin login is disabled by default until you configure credentials. Without credentials or a custom authenticator, `POST /admin/api/login` returns HTTP `503` (`admin_login_disabled`).

For local development, add a username and password to `.env` (or export them in your shell):

```bash
export GOSAZ_ADMIN_USERNAME=admin
export GOSAZ_ADMIN_PASSWORD=change-me-local
```

When neither variable is set, no default password exists. Five failed login attempts within 15 minutes lock out that username or client IP for 15 minutes (HTTP `429`).

### Using database-backed superusers

`saz createsuperuser` creates a staff superuser in the `identity` tables:

```bash
saz migrate up --identity
saz createsuperuser
```

`saz new` does not wire an identity-backed `LoginAuthenticator` automatically. To sign in with users created by `saz createsuperuser` instead of environment credentials, register a `rest.LoginAuthenticator` with `adminSite.SetLoginAuthenticator(...)`. See [Admin overview](../admin/overview.md#login-and-authentication) and [Identity](../identity.md).

## Start the server and sign in

Run the server:

```bash
saz runserver
```

Open `http://localhost:8000/admin/` in a browser and sign in with `GOSAZ_ADMIN_USERNAME` and `GOSAZ_ADMIN_PASSWORD`. Both `Categories` and `Products` appear in the navigation sidebar, with list search, filtering, create/edit forms, and change history backed by PostgreSQL.

## Next

- [Admin overview](../admin/overview.md)
- [Admin models](../admin/models.md)
- [Admin actions and history](../admin/actions.md)
- [Deployment](../deployment.md)
