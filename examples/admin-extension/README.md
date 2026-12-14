# Admin extension example

Minimal example of a Gosaz Admin UI extension embedded in a Go binary and registered with `admin.Site.RegisterExtension`.

## What this example shows

- `main.go`: embeds `web/dist/*` with `//go:embed`, creates an `admin.Extension` named `"analytics"` targeting `admin.ExtensionAPIVersion` (`1`), registers it on `admin.DefaultSite`, and serves `site.Handler()` on `:8080` under `/admin/`.
- `web/src/index.tsx`: exports a default function that receives `GosazAdminAPI`, reads `api.react` and `api.ui` (`Card`, `CardHeader`, `CardTitle`, `CardContent`, `Button`), registers the `analytics-summary` widget with `api.registerWidget`, and registers the `/ext/analytics/analytics` page with `api.registerPage`.
- `web/vite.config.ts`: builds `src/index.tsx` as an ES module (`dist/index.js`) with `react` and `react-dom` externalized so the extension uses the host admin's React 19 instance.

`main.go` does not attach a database or configure login credentials; it demonstrates extension registration and asset serving under `/admin/ext/analytics/`. For a full database-backed admin setup, see [gosaz-dev/ecommerce-example](https://github.com/gosaz-dev/ecommerce-example).

## Run the example

A pre-built `web/dist/index.js` is checked in. From the repository root:

```bash
go run ./examples/admin-extension
```

Or from this directory:

```bash
go run .
```

The server listens on `http://localhost:8080/admin/` and serves the extension bundle at `http://localhost:8080/admin/ext/analytics/index.js`.

## Rebuild the frontend bundle

If you edit `web/src/index.tsx`, install dependencies and rebuild `web/dist/index.js` before running Go:

```bash
cd web
npm install
npm run build
```

## See also

- [Admin UI extensions](../../docs-site/docs/admin/extensions.md)
- [Admin overview](../../docs-site/docs/admin/overview.md)
