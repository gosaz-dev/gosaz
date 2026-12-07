---
title: Go ORM code generation
sidebar_label: Code Generation
description: How saz generate parses Go ASTs to emit typed models, managers, fields, and REST APIs.
image: /social-card.png
---

# Code Generation

`saz generate` parses your model `.go` files using Go's AST (`codegen/ast_parser.go`) and writes deterministic, type-safe Go code without runtime reflection.

## Running `saz generate`

```bash
# Default: scans ./app (if present) or ./models, writes to ./models
saz generate

# Recommended for `saz new` apps: pass both --models and --output
`saz generate --models ./app/blog --output ./app/blog

# Generate editable REST ViewSets, serializers, and routes (api.go) if missing
saz generate --models ./app/blog --output ./app/blog --api

# Fail immediately on unsupported schema expressions
`saz generate --models ./app/blog --output ./app/blog --strict
```

## What Gets Generated

### `gen.go`
- **`<Model>Generated`**: Struct embedding `schema.BaseSchema` with all schema fields and `json`, `db`, and `validate` tags. Embed this in your model struct.
- **`Validate()`**: Generated validation method on your model.
- **`<Model>Objects`** is a package-level `*orm.Manager[Model]` for `Meta().TableName` (or the snake_case plural of the model name). It uses the process-wide ORM default database. Use `WithDB(database)` for a copy bound to a test database, replica, or tenant database. Use `SetDB(database)` to override the binding on the shared manager.
- **`<Model>Fields` & `<Model>FieldsInstance`**: Typed `orm.Field[T]` accessors for compile-time-checked queries.

### `api.go` (with `--api`)
- Generated editable REST serializers, `ViewSet` wiring (with `RejectUnknownRequestFields: true`), and route registration helpers. Created only when `api.go` does not already exist; existing `api.go` files are never overwritten so you can edit them directly.

## Rules & Caveats

- **Same-file requirement**: The AST parser inspects each `.go` file independently. `Fields()`, `Meta()`, `Relations()`, and `Hooks()` must live in the same file as the model struct.
- **`--api` primary key requirement**: When creating `api.go`, `saz generate --api` refuses any model whose primary key is not a single auto-increment `int64` named `id`, plus a writable `int64` ID (declared `ID`/`Id`, embedded `<Model>Generated`, or `GetID`/`SetID` on the model itself). Once `api.go` exists, `--api` skips it and leaves it untouched.
- **Never hand-edit `gen.go`**: Changes to `gen.go` are overwritten on the next `saz generate` run. Always regenerate after model edits or Gosaz upgrades. `api.go` is user-editable and is skipped once created.
- **`saz auth` + `--api`**: `saz auth` scaffolds `app/auth/api.go`; subsequent `saz generate --api` runs preserve existing `api.go` files untouched.
