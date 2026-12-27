---
title: Go schema field and Meta API reference
sidebar_label: Field and schema reference
description: Reference for every field constructor, option, and Meta setting in gosaz/schema, with generated Go types and PostgreSQL or SQLite SQL columns.
keywords: [gosaz schema fields, go orm field types, postgresql column types go, schema meta go]
---

# Field and schema reference

This reference lists the public model-declaration API in `github.com/gosaz-dev/gosaz/schema`, the Go types that `saz generate` emits, and the SQL column types that `saz makemigrations` generates for PostgreSQL and SQLite.

## Schema interface

Models that use code generation and migrations implement `schema.Schema`:

```go
type Schema interface {
	Fields() []Field
	Relations() []Relation
	Meta() Meta
	Hooks() *ModelHooks
}
```

Embed `schema.BaseSchema` to supply default implementations when you omit methods:

- `Fields()` returns `[]Field{}` (empty, non-nil).
- `Relations()` returns `[]Relation{}` (empty, non-nil).
- `Meta()` returns `Meta{}`.
- `Hooks()` returns `nil`.

When you embed `<Model>Generated` from `gen.go`, it already embeds `schema.BaseSchema` and supplies generated struct fields plus `Fields()`, `Relations()`, and `Meta()` methods. Plain Go structs without `schema.Schema` still work with `orm.Manager[T]`, which derives metadata from struct tags.

## Field constructors

Every built-in constructor takes `(name string, opts ...schema.FieldOpt)` and returns `schema.Field` with `Editable: true` and `Serialize: true`. `FloatField` is an alias for `Float64Field`.

| Constructor | Generated Go type | PostgreSQL SQL type | SQLite SQL type | Generated `validate` tag |
|---|---|---|---|---|
| `Int64Field` | `int64` | `BIGINT` | `INTEGER` | none (see note on `Required`) |
| `Int32Field` | `int32` | `INTEGER` | `INTEGER` | none (see note on `Required`) |
| `StringField` | `string` | `VARCHAR(n)` if `MaxLength(n)` > 0, else `TEXT` | `VARCHAR(n)` if `MaxLength(n)` > 0, else `TEXT` | `required`, `min`, `max`, `oneof` |
| `TextField` | `string` | `TEXT` | `TEXT` | `required`, `min`, `max`, `oneof` |
| `EmailField` | `string` | `VARCHAR(n)` if `MaxLength(n)` > 0, else `TEXT` | `VARCHAR(n)` if `MaxLength(n)` > 0, else `TEXT` | `email` (prefixed with `omitempty` when optional or `Blank()`) |
| `URLField` | `string` | `VARCHAR(n)` if `MaxLength(n)` > 0, else `TEXT` | `VARCHAR(n)` if `MaxLength(n)` > 0, else `TEXT` | `url` (prefixed with `omitempty` when optional or `Blank()`) |
| `UUIDField` | `string` | `UUID` | `CHAR(36)` | `uuid` (prefixed with `omitempty` when optional or `Blank()`) |
| `BoolField` | `bool` | `BOOLEAN` | `INTEGER` | none (see note on `Required`) |
| `Float64Field` / `FloatField` | `float64` | `DOUBLE PRECISION` | `REAL` | `gte`, `lte` |
| `Float32Field` | `float32` | `REAL` | `REAL` | `gte`, `lte` |
| `DecimalField` | `float64` | `NUMERIC(p,s)` (default `NUMERIC(10,2)`) | `NUMERIC(p,s)` (default `NUMERIC(10,2)`) | `decimal_max_digits`, `decimal_places`, `gte`, `lte` |
| `TimeField` | `time.Time`; `*time.Time` with `Optional()` | `TIMESTAMP WITH TIME ZONE` | `TIMESTAMP` | `required` (omitted for DB function defaults) |
| `DateTimeField` | `time.Time`; `*time.Time` with `Optional()` | `TIMESTAMP WITH TIME ZONE` | `TIMESTAMP` | `required` (omitted for DB function defaults) |
| `DateField` | `time.Time`; `*time.Time` with `Optional()` | `DATE` | `DATE` | `required` (omitted for DB function defaults) |
| `JSONField` | `schema.JSON` | `JSONB` | `TEXT` | `required` |
| `BytesField` | `[]byte` | `BYTEA` | `BLOB` | `required` |
| `TypedField[T, PT](name, sqlType, opts...)` | `T` if `Required()`, else `*T` | `sqlType` (or `DBType`) | `SQLiteType` if set, else `TEXT` | none (no `validate` tag emitted) |

For `TimeField`, `DateTimeField`, and `DateField`, an explicit `Optional()` generates a `*time.Time` field: SQL `NULL` reads as `nil` and serializes as JSON `null`, and the REST API treats an empty string as `NULL`. A later `Required()` in the same option list restores `time.Time`.

Notes on specific types:

- `DecimalField` maps to SQL `NUMERIC(p,s)` (using `MaxDigits` and `DecimalPlaces`, defaulting to `10` and `2`), while its generated Go field is `float64`. Go arithmetic on that field uses IEEE-754 floating point, not fixed-point decimal arithmetic.
- `Primary()` combined with `AutoIncrement()` emits `PRIMARY KEY GENERATED ALWAYS AS IDENTITY` on PostgreSQL and `INTEGER PRIMARY KEY AUTOINCREMENT` on SQLite (for both `Int64Field` and `Int32Field`).
- `Required()` does not add a `required` struct tag on `bool`, `int*`, or `float*` fields because `0` and `false` are valid scalar values.
- `JSONField` generates `schema.JSON`, a `[]byte`-backed type implementing `json.Marshaler`, `json.Unmarshaler`, `sql.Scanner`, and `driver.Valuer`. It marshals directly as structured JSON (or `null` when empty) instead of base64, and scans/writes cleanly on both PostgreSQL `JSONB` and SQLite `TEXT` columns.
- `TypedField[T, PT]` requires `T` to implement `driver.Valuer` and `*T` to implement `sql.Scanner`. It panics if `sqlType` is empty or whitespace.
- `schema.RegisterFieldType` and `schema.ListRegisteredFieldTypes` remain as deprecated compatibility APIs; use `TypedField` for custom column types.

## Field options

### Keys, defaults, and database storage

| Option | Effect | Dialect and migration notes |
|---|---|---|
| `Primary()` | Marks the field as primary key (`Required: true`). | Emits `PRIMARY KEY`. |
| `AutoIncrement()` | Marks an integer primary key as auto-incrementing. | PG: `GENERATED ALWAYS AS IDENTITY`; SQLite: `AUTOINCREMENT`. |
| `Default(value)` | Sets a Go default (or callable) and SQL `DEFAULT`. | Formats literals per dialect; see SQL function note below. |
| `DBDefault(expr)` | Sets a raw SQL `DEFAULT` expression verbatim. | Overrides `AutoNowAdd`, `AutoNow`, and `Default` in DDL. |
| `DBColumn(name)` | Overrides the SQL column name. | `makemigrations` rejects changing it on existing columns. |
| `DBType(sqlType)` | Overrides the SQL column type. | Applied on PG, and on SQLite unless overridden. |
| `SQLiteType(sqlType)` | Overrides the SQLite column type. | Used on SQLite only, independent of `DBType`. |
| `DBIndex()` | Creates a non-unique B-tree index on the column. | Included in `makemigrations` index detection. |
| `Unique()` | Adds a uniqueness constraint. | Inline `UNIQUE` on `CREATE TABLE`; see SQLite note. |
| `GeneratedColumn(expr, stored)` | Declares `GENERATED ALWAYS AS (expr)`. | PG always `STORED`; SQLite `STORED`/`VIRTUAL`; see note. |
| `DBComment(text)` | Sets a column comment. | PG emits `COMMENT ON COLUMN`; ignored on SQLite. |
| `DBCollation(name)` | Stores collation metadata on `schema.Field`. | Parsed by codegen; DDL does not emit `COLLATE`. |
| `DBTablespace(name)` | Stores tablespace metadata on `schema.Field`. | Parsed by codegen; DDL does not emit `TABLESPACE`. |

Notes:

- `AutoIncrement()` with `Primary()` emits `INTEGER PRIMARY KEY AUTOINCREMENT` on SQLite.
- `Default(value)` accepts a value or zero-arg callable. Literals format per dialect (`TRUE`/`FALSE` on PostgreSQL, `1`/`0` on SQLite); recognized SQL function names are written unquoted (see below).
- `DBType(sqlType)` applies on SQLite unless `SQLiteType` is set or the field is a `TypedField`.
- `Unique()` on SQLite `ADD COLUMN` emits a separate `CREATE UNIQUE INDEX`.
- `GeneratedColumn(expr, stored)` emits `STORED` on SQLite when `stored` is `true`, otherwise `VIRTUAL`, and suppresses `DEFAULT` and `AutoNowAdd` `NOT NULL`.
- `DBComment(text)` emits `COMMENT ON COLUMN ... IS NULL` on PostgreSQL when removed.

### Recognized database function defaults

When `Default(str)` is passed one of these case-insensitive strings, `orm.ApplyDefaults`, `Manager.New`, the REST API, and the admin leave the Go field at its zero value and `Create` omits the column so the database evaluates the function:

`now()`, `CURRENT_TIMESTAMP`, `CURRENT_DATE`, `CURRENT_TIME`, `uuid_generate_v4()`, `gen_random_uuid()`, `random()`

Use `DBDefault(expr)` for any other SQL expression.

### Validation and constraints

| Option | Effect | Notes |
|---|---|---|
| `Required()` | Emits `NOT NULL` in DDL and enforces presence in validation. | Does not emit `validate:"required"` on `bool`, `int*`, or `float*`. |
| `Optional()` | Sets `Required: false` (column is nullable). | Generates `*T` on `TypedField`; non-pointer on built-ins. |
| `Blank()` | Permits empty string values in validation. | Adds `omitempty` before format validators (`email`, `url`, `uuid`). |
| `MinLength(n)` | Minimum string length (`validate:"min=n"`). | Enforced by validator. |
| `MaxLength(n)` | Maximum string length (`validate:"max=n"`). | Also sets `VARCHAR(n)` for `StringField`, `EmailField`, and `URLField`. |
| `MinValue(v)` | Minimum numeric value (`validate:"gte=v"`). | Accepts `float64`. |
| `MaxValue(v)` | Maximum numeric value (`validate:"lte=v"`). | Accepts `float64`. |
| `MaxDigits(n)` | Maximum total digits for `DecimalField`. | Sets `NUMERIC(n, ...)` precision and `decimal_max_digits=n`. |
| `DecimalPlaces(n)` | Decimal places for `DecimalField`. | Sets `NUMERIC(..., n)` scale and `decimal_places=n`. |
| `ChoicesOpts(choices...)` | Restricts values to explicit `schema.Choice` values (`schema.NewChoice(value, label)`). | Emits `oneof=...` in `validate` tag. |
| `ChoicesFromPairsOpts(pairs...)` | Builds choices from `"value", "Label"` pairs (or values only if odd count). | Emits `oneof=...` in `validate` tag. |
| `ValidationTag(tag)` | Replaces the generated `validate` struct tag verbatim. | Overrides all auto-derived tag rules for that field. |
| `ErrorMessages(map[string]string)` | Stores custom error messages keyed by validation rule name. | Emitted into generated `Fields()` when passed as a string map literal. |
| `Validators(v...)` | Attaches runtime `schema.Validator` values. | Not evaluated by static AST codegen (warns; `--strict` fails). |
| `UniqueForDate(field)` | Stores date-scoped uniqueness metadata. | Runtime metadata; no DDL generated. |
| `UniqueForMonth(field)` | Stores month-scoped uniqueness metadata. | Runtime metadata; no DDL generated. |
| `UniqueForYear(field)` | Stores year-scoped uniqueness metadata. | Runtime metadata; no DDL generated. |

### Timestamps

- `AutoNowAdd()`: emits `DEFAULT now()` (PostgreSQL) or `DEFAULT CURRENT_TIMESTAMP` (SQLite), and implies `NOT NULL` unless `DBDefault` is set or the field is a primary key. `Create` omits zero values so the database sets the timestamp; non-zero values are written as given.
- `AutoNow()`: emits `DEFAULT now()` (PostgreSQL) or `DEFAULT CURRENT_TIMESTAMP` (SQLite). `Create` omits zero values. `Update` sets the field to `time.Now().UTC()` on the struct (for `time.Time`, `*time.Time`, or `string` fields) before writing. `UpdateFields` adds `AutoNow` columns when omitted from the update map. `QuerySet.Update` does not touch `AutoNow`.

### Visibility and presentation

| Option | Default | Effect |
|---|---|---|
| `Editable(bool)` | `true` | Non-editable fields are read-only in ViewSets and admin forms. |
| `Serialize(bool)` | `true` | Non-serializable fields are omitted from API JSON responses. |
| `WriteOnly()` | `Serialize: false` | Shorthand for `Serialize(false)`. |
| `OperationOnly()` | `false` | Blocks generic REST create/update writes; requires operations. |
| `VerboseName(name)` | `""` | Human-readable label for admin UI and metadata. |
| `HelpText(text)` | `""` | Descriptive hint for admin UI and metadata. |

Notes:

- `Editable(false)`: generated ViewSets add the field to `ReadOnlyRequestFields` (ignored on create/update requests), and admin forms treat it as read-only.
- `Serialize(false)`: generated ViewSets add the field to `ExcludeResponseFields` (omitted from API JSON responses). Does not change direct `encoding/json` marshaling on the struct.
- `OperationOnly()`: blocks generic REST API create/update requests that include the field (or any of its JSON, DB, or Go aliases), reserving changes for explicit operations.

## `schema.Meta` reference

`schema.Meta` configures table-level behavior. Only fields extracted by the AST parser affect `saz generate` and `saz makemigrations`.

| Field | Type | Used by codegen / migrations | Used at runtime |
|---|---|---|---|
| `TableName` | `string` | Yes (`gen.go` table name and DDL) | Yes |
| `OrderBy` | `[]string` | Parsed by AST | Yes (default `QuerySet` ordering; prefix `-` for descending) |
| `Indexes` | `[]schema.Index` | Yes (literal `Index{...}`, `IndexOn`, `UniqueIndexOn`) | Yes |
| `Constraints` | `[]schema.Constraint` | Yes (literal `Constraint{...}` only) | Yes |
| `UniqueTogether` | `[][]string` | Yes (emits unique indexes) | Yes |
| `TableComment` | `string` | Yes (PostgreSQL `COMMENT ON TABLE`; ignored on SQLite) | Metadata |
| `OperationOnlyFields` | `[]string` | No | Yes (generic API write blocking, same as field-level `OperationOnly()`) |
| `VerboseName` / `VerboseNamePlural` | `string` | Parsed by AST | Admin UI labels |
| `AppLabel` | `string` | Parsed by AST | Admin grouping |
| Other metadata fields (see below) | various | Only `Proxy`, `Abstract`, `Managed` are parsed | Metadata (`DefaultMeta()` sets `Managed: true`) |

Other `schema.Meta` fields not read by codegen or migrations (except `Proxy`, `Abstract`, and `Managed`, which are parsed): `DefaultRelatedName`, `DefaultManager`, `BaseManager`, `GetLatestBy`, `DBTablespace`, `Permissions`, `Proxy`, `Abstract`, `Managed`, `SelectOnSave`, `Swappable`, `RequiredDBFeatures`, `RequiredDBVendor`, and `TableOptions`.

### Helper constructors

- `schema.IndexOn(name, fields...)` and `schema.UniqueIndexOn(name, fields...)`: build B-tree `schema.Index` values. Recognized by static codegen and `makemigrations` when all arguments are string literals.
- `schema.GINIndex(name, fields...)` and `schema.GiSTIndex(name, fields...)`: build PostgreSQL GIN/GiST `schema.Index` values at runtime. Not recognized by the migration AST extractor; declare PostgreSQL-specific index SQL in a manual migration if needed.
- `schema.Check(name, condition)` and `schema.UniqueOn(name, fields...)`: build `schema.Constraint` values at runtime. Not recognized by the migration AST extractor; use composite literals (`schema.Constraint{Name: ..., Type: schema.ConstraintTypeCheck, Condition: ...}`) for `makemigrations`.
- `schema.BuildMeta(opts...)` with `WithTableName`, `WithOrderBy`, `WithIndexes`, `WithConstraints`, `WithUniqueTogether`: runtime functional builder for `schema.Meta`. The AST parser expects a `schema.Meta{...}` composite literal in `Meta()`.

## See also

- [Define models](../models.md) for usage examples, defaults, validation, and primary key rules.
- [Relations](../relations.md) for foreign keys, one-to-one, and many-to-many declarations.
- [Code generation](../codegen.md) for how `saz generate` turns schemas into `gen.go` and `api.go`.
- [Support contract](../status.md) for PostgreSQL and SQLite support levels.
