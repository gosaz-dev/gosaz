---
title: Versioning
description: Extract API versions from URL paths, query parameters, or headers and read them in viewset handlers.
---

# Versioning

Versioning resolves an API version string from each incoming request before authentication, permissions, and throttling run. Package `github.com/gosaz-dev/gosaz/api/versioning` provides three schemes: URL path, query parameter, and header.

## Configure a versioning scheme

Attach a scheme to one viewset via `vs.Versioning`, or set a global default on `*api.Settings`:

```go
package catalog

import (
	"github.com/gosaz-dev/gosaz/api"
	"github.com/gosaz-dev/gosaz/api/versioning"
)

func configureVersioning(vs *api.BaseViewSet) {
	// Global default for viewsets whose Versioning field is nil.
	settings := api.DefaultSettings()
	settings.DefaultVersioning = versioning.NewURLPathVersioning()
	api.SetSettings(settings)

	// Override on one viewset.
	vs.Versioning = versioning.NewHeaderVersioning()
}
```

When `vs.Versioning` is `nil`, `BaseViewSet` falls back to `api.GetDefaultVersioning()`. If neither is set, versioning is skipped and `api.RequestVersion(r)` returns `""`.

## Built-in schemes

| Scheme | Constructor | Config field (default) | Example input -> resolved version |
|---|---|---|---|
| `URLPathVersioning` | `versioning.NewURLPathVersioning()` | `VersionPrefix` (`"v"`) | `/api/v2/products/` -> `"2"` |
| `QueryParameterVersioning` | `versioning.NewQueryParameterVersioning()` | `VersionParam` (`"version"`) | `/api/products/?version=2` -> `"2"` |
| `HeaderVersioning` | `versioning.NewHeaderVersioning()` | `VersionHeader` (`"Accept"`) | `Accept: application/json; version=2` -> `"2"` |

### `URLPathVersioning`

Splits `r.URL.Path` on `/` and returns the remainder of the first segment starting with `VersionPrefix` (default `"v"`). Because it scans every path segment, avoid route segments before the version segment that start with the same prefix (for example `/vendors/` with the default `"v"` prefix).

### `QueryParameterVersioning`

Reads `r.URL.Query().Get(VersionParam)` (default `"version"`). An empty `VersionParam` falls back to `"version"`.

### `HeaderVersioning`

Joins all values of `VersionHeader` (default `"Accept"`), splits on `,` and `;`, and returns the first non-empty `version=<value>` parameter.

### Trying multiple schemes

`versioning.VersioningList` runs a slice of schemes in order and returns the first non-empty version:

```go
schemes := versioning.VersioningList{
	versioning.NewHeaderVersioning(),
	versioning.NewQueryParameterVersioning(),
}
version, _ := schemes.DetermineVersion(r)
```

`VersioningList` implements `DetermineVersion(*http.Request) (string, error)` but does not implement `Reverse`, so wrap it in a custom type if you want to assign a multi-scheme list to `vs.Versioning`.

## Read the version in a handler

`BaseViewSet` resolves the version at the start of `List`, `Retrieve`, `Create`, `Update`, `PartialUpdate`, and `Destroy`, then stores it in the request context. Read it with `api.RequestVersion(r)`:

```go
func handleProductList(w http.ResponseWriter, r *http.Request) {
	switch api.RequestVersion(r) {
	case "2":
		// v2 behavior
	default:
		// v1 or unversioned behavior
	}
}
```

If a scheme's `DetermineVersion(r)` returns a non-nil error, `BaseViewSet` aborts the request with `404 Not Found` (`"invalid version"`). The three built-in schemes return `("", nil)` when no version is found rather than an error.

## Limits

- `Reverse(name, version, args...)` on `URLPathVersioning`, `QueryParameterVersioning`, and `HeaderVersioning` is a stub that returns `""`.
- `api/versioning` does not validate version allowlists or emit `Deprecation` or `Sunset` headers. To reject unknown versions with `404`, implement a custom `versioning.Version` whose `DetermineVersion` returns an error for unsupported values.

## See also

- [Renderers and parsers](./renderers-parsers.md)
- [ViewSets](./viewsets.md)
- [OpenAPI](./openapi.md)
