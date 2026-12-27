---
title: Go REST API renderers and parsers
sidebar_label: Renderers and parsers
description: Negotiate JSON and custom response formats and request body parsers in Go REST APIs using built-in renderers, parsers, and Accept rules.
keywords: [go content negotiation, go rest renderers, go request parsers, gosaz api]
---

# Renderers and parsers

`BaseViewSet` uses `api.ContentNegotiator` to pick a response renderer from `github.com/gosaz-dev/gosaz/api/renderers` and a request body parser from `github.com/gosaz-dev/gosaz/api/parsers` for each request.

## Defaults and configuration

If you never call a setup helper, `BaseViewSet` defaults to JSON only (`renderers.NewJSONRenderer()` and `parsers.NewJSONParser()`). Two package helpers register broader defaults:

- `api.Initialize()` and `api.SetupDefaultAPI()`: JSON and HTML renderers; JSON and Form parsers.
- `api.SetupCompleteAPI()`: JSON, HTML, and CSV renderers; JSON, Form, and MultiPart parsers.

Override defaults globally or per viewset:

```go
package catalog

import (
	"github.com/gosaz-dev/gosaz/api"
	"github.com/gosaz-dev/gosaz/api/parsers"
	"github.com/gosaz-dev/gosaz/api/renderers"
)

func configureFormats(vs *api.BaseViewSet) {
	api.SetDefaultRenderers(
		renderers.NewJSONRenderer(),
		renderers.NewCSVRenderer(),
	)
	api.SetDefaultParsers(
		parsers.NewJSONParser(),
		parsers.NewFormParser(),
	)

	// Override on a single viewset.
	vs.Renderers = []renderers.Renderer{renderers.NewJSONRenderer()}
	vs.Parsers = []parsers.Parser{parsers.NewJSONParser(), parsers.NewMultiPartParser()}
}
```

Leaving `vs.Renderers` or `vs.Parsers` as `nil` inherits the global defaults (or JSON if none are set). Setting a non-nil empty slice disables all renderers or parsers on that viewset, causing `406` or `415` responses.

## Content negotiation

### Selecting a renderer (`?format=` and `Accept`)

`ContentNegotiator.SelectRenderer` chooses a renderer in this order:

1. Check the `?format=` query parameter first (matched case-insensitively against `renderer.Format()`, such as `?format=csv`). If `?format=` is present and no configured renderer matches, selection fails immediately without checking `Accept`.
2. If `?format=` is absent and the `Accept` header is empty, select the first configured renderer (`Renderers[0]`).
3. Otherwise parse `Accept` media ranges, quality weights (`q` between `0` and `1`), and specificity (`type/subtype` beats `type/*`, which beats `*/*`). Ranges with `q=0` exclude that media type. Ties break by higher `q`, then higher specificity, then registration order.

When no renderer matches, `BaseViewSet` answers `406 Not Acceptable` (`NOT_ACCEPTABLE`).

### Selecting a parser (`Content-Type`)

`ContentNegotiator.SelectParser` reads all `Content-Type` header values, strips parameters such as `; charset=utf-8`, and compares lowercase media types:

1. If `Content-Type` is absent, select the `application/json` parser if configured, otherwise `Parsers[0]`.
2. If multiple `Content-Type` headers disagree on the media type, selection fails.
3. Otherwise select the first configured parser whose `MediaType()` matches.

When no parser matches, `BaseViewSet` answers `415 Unsupported Media Type` (`UNSUPPORTED_MEDIA_TYPE`).

## Built-in renderers

| Renderer | Constructor | `MediaType()` | `Format()` |
|---|---|---|---|
| `JSONRenderer` | `renderers.NewJSONRenderer()` | `application/json` | `json` |
| `HTMLRenderer` | `renderers.NewHTMLRenderer()` | `text/html` | `html` |
| `CSVRenderer` | `renderers.NewCSVRenderer()` | `text/csv` | `csv` |

### `HTMLRenderer`

Renders data through a built-in `html/template` that prints `<pre>{{.}}</pre>`. Replace `r.Template` with your own `*template.Template` to customize the output.

### `CSVRenderer`

Expects a slice or array of structs or string-keyed maps. Before calling `CSVRenderer`, `BaseViewSet` unwraps `*api.PaginatedResponse` to its `Results` slice and wraps a single struct or map in a one-element slice.

- Struct columns use `json` struct tags: `json:"name"` renames a column, `json:"-"` omits it, and `omitempty` keeps the column. Exported fields without a `json` tag use the Go field name.
- Map columns are sorted alphabetically by key.
- Formula neutralization: headers and text cells starting with `=`, `+`, `-`, `@`, `\t`, or `\r` receive a leading single quote (`'`) via `internal/csvsafe.Cell`. Numeric Go values keep their numeric representation.

## Built-in parsers

| Parser | Constructor | `MediaType()` |
|---|---|---|
| `JSONParser` | `parsers.NewJSONParser()` | `application/json` |
| `FormParser` | `parsers.NewFormParser()` | `application/x-www-form-urlencoded` |
| `MultiPartParser` | `parsers.NewMultiPartParser()` | `multipart/form-data` |

Request bodies parsed by `BaseViewSet` are capped at `api.MaxRequestBodySize` (1 MiB); larger bodies return `413 Request Entity Too Large`.

### `JSONParser`

Decodes JSON into the target value. Inside `BaseViewSet`, JSON bodies are decoded with `UseNumber()` so integer precision is preserved; invalid JSON returns `400 Bad Request`.

### `FormParser`

Reads the body and parses it with `url.ParseQuery` into `*map[string]interface{}` (single values become `string`, repeated keys become `[]string`). `BaseViewSet` coerces boolean fields that match the model schema.

### `MultiPartParser`

Parses `multipart/form-data` with `MaxMemory` defaulting to 32 MiB and calls `form.RemoveAll()` after populating `*map[string]interface{}` with field values and `*multipart.FileHeader` entries. It resolves the multipart boundary from `Boundary`, `ContentType`, a reader implementing `ContentType() string` (supplied automatically by `BaseViewSet`), or the stream's leading boundary line.

When `FormParser`, `MultiPartParser`, or a custom parser returns an error in `BaseViewSet`, the viewset returns `400` via `exceptions.NewParseError` (`code: "INVALID_JSON"`, `title: "Parse Error"`).

## Custom renderers and parsers

Implement `renderers.Renderer` or `parsers.Parser`:

```go
type Renderer interface {
	Render(data interface{}) ([]byte, error)
	MediaType() string
	Format() string
	RenderToWriter(w io.Writer, data interface{}) error
}

type Parser interface {
	Parse(r io.Reader, v interface{}) error
	MediaType() string
}
```

## See also

- [Errors](./errors.md)
- [Versioning](./versioning.md)
- [ViewSets](./viewsets.md)
