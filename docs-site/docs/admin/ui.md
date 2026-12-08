---
title: Admin UI, dashboard, and plugins
description: How the React admin SPA works, its views, shortcuts, theming, server-driven dashboard, plugins, and embedding model.
---

# Admin UI, dashboard, and plugins

The Gosaz admin frontend (`admin/ui/web`, package name `admin-ui`) is a React 19, TypeScript, and TanStack Router single-page application that talks to the Go admin REST API. Its default title is `"Gosaz Admin"`, configured via `site.Title`.

## Views and navigation

- Application shell: the sidebar lists pinned models, model groups with record counts, a model search box, and links to Dashboard, Activity (`/activity`), Schema Explorer (`/registry?model=<name>`), and registered plugins or extension pages. The top bar holds breadcrumbs, the command palette trigger, density toggle, theme customizer, and user menu.
- Dashboard (`/`): shows up to four top-model record-count tiles, a total records tile, a Recent Activity panel, and a filterable Models panel. Any layout configured with `core.SetDashboard` renders below those panels through `<SDUIRoot />`.
- List page (`/$model`): displays saved-view tabs, active filter chips, sortable columns, a slide-over record inspector synchronized with `?open=<id>`, and a bottom bulk-action bar when rows are selected.
- Record page (`/$model/create`, `/$model/$id`, `/$model/$id/view`): pairs a section outline (tracking form sections, inline relations, raw JSON, and history) with modified-field markers and a sticky save bar (`RecordSaveBar`). Create mode shows `Cancel` and `Create <Model>`; edit mode shows `Discard` and `Save` once fields are dirty.
- Activity (`/activity`) and Schema Explorer (`/registry?model=<name>`): Activity groups audit-log entries by day with model filtering and pagination; Schema Explorer inspects a model's fields, relations, fieldsets, permissions, actions, and API endpoints.

### Keyboard shortcuts

| Shortcut | Scope | Action |
| :--- | :--- | :--- |
| `Ctrl+K` / `⌘+K` | Global | Open the quick-search command palette. |
| `/` | Global (outside inputs) | Focus search (or open the command palette). |
| `Ctrl+H` / `⌘+H` | Global | Navigate to the Dashboard. |
| `Ctrl+Shift+N` / `⌘+Shift+N` | Inside admin | Navigate to the create route for the current path. |
| `Ctrl+S` / `⌘+S` | Record page | Save the active form (skipped when a modal dialog is open). |
| `?` | Global (outside inputs) | Toggle the keyboard shortcuts help dialog. |
| `Esc` | Global / List page | Close dialogs, command palette, or inspector; clear row selection on the list page. |
| `j` / `k` / `x` / `Enter` | List page | Move row focus down/up, toggle row selection, or open the record inspector. |

## Theming and density

The UI includes client-side appearance controls persisted in `localStorage`:

- Mode: `light`, `dark`, or `system` (`Auto`).
- Primary color presets (`admin/ui/web/src/lib/themes.ts`): `ember` (default), `iris`, `default` (Blue), `violet`, `green`, `red`, and `orange`.
- Corner radius: `0`, `0.3`, `0.5`, `0.625`, `0.75`, or `1.0` rem.
- Density: `comfortable` or `compact`.

There is no Go-side `SiteConfig` struct for logos, favicons, or theme overrides. In Go, you configure `site.Title` and `admin.UIConfig`.

## Server-driven dashboard

`core.SetDashboard` sets a global `core.DashboardConfig` (`Title` and a `components.Component` tree in `Layout`). On startup, `admin/core` installs `core.DefaultDashboard()`, which renders a single `"Welcome"` card containing `"Welcome to Gosaz Admin"`.

```go
package main

import (
	"github.com/gosaz-dev/gosaz/admin/components"
	"github.com/gosaz-dev/gosaz/admin/core"
)

func SetupDashboard() {
	points := []map[string]any{
		{"name": "Mon", "orders": 4},
		{"name": "Tue", "orders": 7},
	}
	core.SetDashboard(core.DashboardConfig{
		Title: "Sales",
		Layout: components.Grid(12).WithChildren(
			components.Stats("Orders", "11", "+3").WithColSpan(4),
			components.Chart("Orders by day", "line", points).WithColSpan(8),
		),
	})
}
```

The frontend `defaultRegistry` (`admin/ui/web/src/components/sdui/DynamicRenderer.tsx`) renders `page`, `card`, `grid`, `text`, `button`, `stats`, `chart` (lazy-loaded Recharts `line`, `bar`, or `area` charts), and `container`, plus any custom widget type registered by a UI extension via `api.registerWidget`.

`components.TypeTable` and `components.TypeForm` exist as constants in `admin/components/base.go`, but the frontend `defaultRegistry` does not register renderers for them. Dashboard configuration is global; per-model widget pinning and `Site.AddWidget` do not exist.

## Server-driven plugin pages

Implement `admin.Plugin` (`core.Plugin`) and register it with `site.RegisterPlugin(ctx, plugin)` to add server-driven pages and sidebar links built from `admin/components`:

```go
type ReportsPlugin struct {
	core.BasePlugin
}

func (*ReportsPlugin) ID() string   { return "reports" }
func (*ReportsPlugin) Name() string { return "Reports" }
func (*ReportsPlugin) GetPages() map[string]components.Component {
	return map[string]components.Component{
		"overview": components.Page("Reports").WithChildren(
			components.Text("Daily sales summary"),
		),
	}
}
func (*ReportsPlugin) GetMenuItems() []core.MenuItem {
	return []core.MenuItem{
		{Label: "Reports", Path: "/plugins/reports/pages/overview"},
	}
}
```

`core.Plugin` requires five methods: `ID() string`, `Name() string`, `Init(ctx context.Context, site interface{}) error`, `GetPages() map[string]components.Component`, and `GetMenuItems() []core.MenuItem`. Embed `core.BasePlugin` for default no-op implementations. Duplicate plugin IDs return an error from `RegisterPlugin`. Plugin pages are fetched through `GET /api/plugins/{plugin}/pages/{page}`.

`site.RegisterPlugin` is outside Admin browser E2E coverage (see [Support contract](../status.md)). It is separate from `registry.RegisterPlugin`, which rejects `AdminPlugin` and `APIPlugin` registrations with `NotImplemented`.

## Build, embedding, and UI sources

`admin/ui/web` compiles into `admin/ui/dist` with `npm run build` (`tsc -b && vite build`). The Go package `admin/ui` embeds `dist/*` by default (`//go:build !noadminui`), and embeds `stub/*` when compiled with `-tags noadminui`.

`admin.UIConfig` controls how `Site.Handler()` serves UI assets:

| Field | Type | Default (`DefaultUIConfig`) | Effect |
| :--- | :--- | :--- | :--- |
| `Source` | `admin.UISource` | `admin.UISourceEmbedded` | Selects embedded (`EmbedFS`), static (`StaticDir`), or external UI. |
| `StaticDir` | `string` | `""` | Local directory used when `Source == UISourceStatic`. |
| `EmbedFS` | `fs.FS` | `ui.GetFS()` | Embedded filesystem used when `Source == UISourceEmbedded`. |
| `Prefix` | `string` | `""` | Public mount path (for example `"/admin"`). |

Notes:

- `Source`: `UISourceEmbedded` serves `EmbedFS`; `UISourceStatic` serves `StaticDir` from disk. `UISourceExternal` exists as a constant, but `Site.Handler()` mounts no UI handler when it is selected (use it when a separate server such as Vite serves the frontend).
- `Prefix`: `Site.Handler()` rewrites `"/admin/"` asset references in `index.html` and injects `<meta name="gosaz-admin-prefix" content="...">`.

## Next

- [Admin UI extensions](./extensions.md) for custom React widgets, pages, field editors, and action forms
- [Admin overview](./overview.md) for mounting, login, and CORS
- [Admin model configuration](./models.md) for `UIOverrides` and form layout
