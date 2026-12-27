---
title: Go admin UI extensions with ES modules
sidebar_label: Admin UI extensions
description: Register embedded ES-module UI extensions in Go and use window.GosazAdmin to add dashboard widgets, custom pages, field editors, and action forms.
keywords: [go admin ui extensions, custom admin widgets go, gosaz admin extensions]
---

# Admin UI extensions

Admin UI extensions let you add custom React widgets, pages, field editors, and action forms without forking `admin/ui/web`. You embed compiled ES modules into your Go binary via `fs.FS`, register them on `admin.Site`, and the admin SPA imports them at runtime from the same origin.

## Register an extension in Go

Define an `admin.Extension` and register it with `site.RegisterExtension` (or `admin.RegisterExtension` for `admin.DefaultSite`):

```go
package main

import (
	"embed"
	"fmt"
	"io/fs"

	"github.com/gosaz-dev/gosaz/admin"
)

//go:embed web/dist/*
var extensionAssets embed.FS

func RegisterAnalyticsExtension(site *admin.Site) error {
	distFS, err := fs.Sub(extensionAssets, "web/dist")
	if err != nil {
		return fmt.Errorf("create sub filesystem: %w", err)
	}

	return site.RegisterExtension(admin.Extension{
		Name:    "analytics",
		Assets:  distFS,
		Version: admin.ExtensionAPIVersion, // 1
	})
}
```

### Validation rules

`Extension.Validate()` runs during `RegisterExtension` and again inside `Site.Handler()` via `ValidateExtensions()` (if `ValidateExtensions()` fails when building the handler, `Site.Handler()` panics):

- `Name` must match `^[a-z0-9-]+$` and be unique per `admin.Site`.
- `Version` must equal `admin.ExtensionAPIVersion` (`1`).
- `Assets` must be non-nil and contain a regular file named `index.js` at its root (not a directory).

### Asset delivery

`Site.Handler()` mounts registered extensions under `<prefix>/ext/<name>/*` (and `/ext/<name>/*` for chi sub-mounts):

- Only `GET` and `HEAD` are allowed; other methods receive HTTP `405`.
- Responses include `X-Content-Type-Options: nosniff` and the admin `Content-Security-Policy` header (unless your app already set one):
  `default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'self'; form-action 'self'`.
- Paths are validated with `fs.ValidPath`, and directory paths return HTTP `404`.

## Client registration API

When a staff user loads the admin SPA, `GET /api/meta` includes an `extensions` array (`{ name, entry, version }`). The loader (`admin/ui/web/src/lib/extensions/loader.ts`) dynamically imports each `entry` URL and invokes either `export default function (api)` or a named `export function init(api)`, passing the frozen `window.GosazAdmin` object (`GosazAdminAPI`).

```tsx
export default function (api: GosazAdminAPI) {
  const React = api.react;
  const { Card, CardHeader, CardTitle, CardContent } = api.ui;

  function SalesWidget() {
    return (
      <Card>
        <CardHeader>
          <CardTitle>Sales</CardTitle>
        </CardHeader>
        <CardContent>Custom widget body</CardContent>
      </Card>
    );
  }

  api.registerWidget("sales-summary", SalesWidget);
  api.registerPage(
    {
      path: "sales",
      title: "Sales",
      nav: { label: "Sales", order: 10 },
    },
    SalesWidget
  );
}
```

### Interfaces

These TypeScript interfaces are defined in `admin/ui/web/src/lib/extensions/api.ts` and `admin/ui/web/src/lib/widgets.ts`:

```ts
export interface GosazAdminAPI {
  version: number; // 1
  registerWidget: (type: string, Component: React.ComponentType<WidgetProps>) => void;
  registerPage: (
    options: RegisterPageOptions,
    Component: React.ComponentType<any>
  ) => void;
  registerFieldEditor: (
    target: FieldEditorTarget,
    Component: React.ComponentType<any>
  ) => void;
  registerActionForm: (
    actionName: string,
    Component: React.ComponentType<ActionFormProps>
  ) => void;
  react: typeof React;
  ui: Record<string, any>;
}

export interface RegisterPageOptions {
  path: string;
  title: string;
  nav?: PageNavConfig | boolean;
  extension?: string;
}

export interface PageNavConfig {
  label?: string;
  icon?: string | React.ComponentType<any>;
  order?: number;
  group?: string;
}

export interface FieldEditorTarget {
  model: string;
  field: string;
}

export interface ActionFormProps {
  model: string;
  ids: Readonly<Array<string | number>>;
  pending: boolean;
  onSubmit: (params: Record<string, any>) => void;
}

export interface WidgetProps {
  data: any;
  config: {
    id: string;
    type: string;
    title: string;
    description?: string;
    size?: "sm" | "md" | "lg" | "full";
    params?: Record<string, any>;
  };
}
```

`api.ui` is a frozen object exposing the admin's UI primitives: `Button`, `Input`, `Label`, `Badge`, `StatusBadge`, `Card*`, `Table*`, `Tabs*`, `Dialog*`, `Select*`, `Checkbox`, `Switch`, `Textarea`, `PageHeader`, `EmptyState`, `Skeleton`, and `Tooltip*`.

## Building an extension without bundling React

Do not bundle a second copy of React into your extension. React 19 requires a single dispatcher per window; bundling React breaks hooks and context providers. Read React from `api.react` (or `window.GosazAdmin.react`) and mark `react` and `react-dom` external in your Vite library config:

```ts
import { defineConfig } from "vite";
import path from "path";

export default defineConfig({
  build: {
    outDir: "dist",
    emptyOutDir: true,
    lib: {
      entry: path.resolve(__dirname, "src/index.tsx"),
      name: "AnalyticsExtension",
      formats: ["es"],
      fileName: () => "index.js",
    },
    rollupOptions: {
      external: ["react", "react-dom"],
      output: {
        globals: {
          react: "GosazAdmin.react",
        },
      },
    },
  },
});
```

## Error isolation, security, and limits

- Error boundaries: `registerWidget`, `registerPage`, `registerFieldEditor`, and `registerActionForm` wrap each component in `ExtensionBoundary` so a render error in one extension component does not crash the rest of the admin.
- Boot failures: unsupported API versions, failed imports, and thrown initialization errors are caught and recorded by `loadExtensions` instead of halting startup.
- Security model: extensions execute in the same origin as the admin session and are trusted application code. Assets come only from Go `fs.FS` filesystems (remote script URLs are not supported). All data access still goes through the Go REST API and its server-side permission checks.
- Parameterized action forms: `registerActionForm` sends submitted `params` in `BulkActionRequest.params`, but the default `Admin[T].ExecuteAction` discards `params`. To use action parameters on the server, implement a custom `core.AdminInterface` or expose a typed operation.
- UI-only scope: extensions cannot register Go routes or database tables, and there is no hot-reload or iframe sandbox.

## Next

- [Admin UI, dashboard, and plugins](./ui.md) for server-driven plugins and dashboard components
- [Admin bulk actions, exports, and audit history](./actions.md) for bulk action handlers
- [Admin overview](./overview.md) for site setup and CSP/CORS details
