---
sidebar_position: 1
title: Go admin panel overview
sidebar_label: Admin Console Overview
description: Register models and mount the Gosaz admin site.
image: /social-card.png
---

# Admin Console Overview

Gosaz serves an admin UI and API from an `admin.Site`. The UI includes model pages, a dashboard, and server-driven plugin pages.

The frontend uses React 19 and TanStack Router. Its theme controls switch between light and dark modes. Press Ctrl+K to open the global search palette; press `?` outside a text field for keyboard shortcut help. The default dashboard shows model and record summaries. A configured server-driven dashboard can render Recharts charts; see [dashboard configuration](/docs/admin/ui/).

## Set up a site

```go
package main

import (
    "github.com/go-chi/chi/v5"
    "github.com/gosaz-dev/gosaz/admin"
    "myapp/models"
)

func SetupAdmin(r chi.Router) error {
    site := admin.NewSite("commerce")
    site.Title = "Gosaz Commerce Admin"
    ui := admin.DefaultUIConfig()
    ui.Prefix = "/admin"
    site.WithUIConfig(ui)

    _, err := admin.RegisterWithSite(site, &admin.Config[models.Product]{
        ListDisplay: []admin.Field{admin.Computed("name")},
        SearchFields: []admin.Field{admin.Computed("name")},
    })
    if err != nil { return err }

    r.Mount("/admin", site.Handler())
    return nil
}
```

`admin.Register(&admin.Config[T]{...})` registers on `admin.DefaultSite`. Use
`RegisterWithSite` for a separate site. The site adopts the ORM default when
initializing its database stores. Use `site.SetDB(database)` to choose a
different database for the site and its registered models.

## Permissions

Autocomplete and global search apply `HasViewPermission` to each suggested object. Objects denied by the callback do not appear in suggestions. CSV exports also omit denied objects and escape formula-like text cells before download.

Permission callbacks receive a context, the registered admin, a user value, and (except for add and module permissions) the object. The user is an `interface{}` value; check its type before using application-specific roles.

```go
HasViewPermission: func(ctx context.Context, modelAdmin *admin.Admin[models.Product], user interface{}, obj *models.Product) bool {
    return user != nil && obj != nil
},
HasAddPermission: func(ctx context.Context, modelAdmin *admin.Admin[models.Product], user interface{}) bool {
    return user != nil
},
```

## Embedded UI and build tags

Gosaz ships the compiled React admin bundle in `admin/ui/dist` and embeds it into your Go binary by default, so downstream module users get the full admin UI without a Node.js toolchain or extra build flags.

To omit the embedded frontend for smaller binaries (for example, API-only deployments or servers using an external/static UI source), compile with `-tags noadminui`:

```bash
go build -tags noadminui ./cmd/server
```

When built with `-tags noadminui`, `/admin/` serves a minimal placeholder page instead of the React bundle.

### Rebuilding the UI bundle (contributors)

When modifying files under `admin/ui/web/`, rebuild the committed bundle and include the updated `admin/ui/dist/` directory in your commit:

```bash
cd admin/ui/web && npm ci && npm run build
```

CI verifies that `admin/ui/dist/` matches a fresh frontend build.

See [model configuration](/docs/admin/config/), [actions](/docs/admin/actions/), [filters](/docs/admin/filters/), and [plugin pages](/docs/admin/ui/).
