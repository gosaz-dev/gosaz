---
title: Field and schema reference
description: Lookup reference for every field constructor, field option, and Meta setting in github.com/gosaz-dev/gosaz/schema, with generated Go types and SQL column types.
---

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
| `JSONField` | `[]byte` | `JSONB` | `TEXT` | `required` |
| `BytesField` | `[]byte` | `BYTEA` | `BLOB` | `required` |
| `TypedField[T, PT](name, sqlType, opts...)` | `T` if `Required()`, else `*T` | `sqlType` (or `DBType`) | `SQLiteType` if set, else `TEXT` | none (no `validate` tag emitted) |

For `TimeField`, `DateTimeField`, and `DateField`, an explicit `Optional()` generates a `*time.Time` field: SQL `NULL` reads as `nil` and serializes as JSON `null`, and the REST API treats an empty string as `NULL`. A later `Required()` in the same option list restores `time.Time`.

Notes on specific types:

- `DecimalField` maps to SQL `NUMERIC(p,s)` (using `MaxDigits` and `DecimalPlaces`, defaulting to `10` and `2`), while its generated Go field is `float64`. Go arithmetic on that field uses IEEE-754 floating point, not fixed-point decimal arithmetic.
- `Primary()` combined with `AutoIncrement()` emits `PRIMARY KEY GENERATED ALWAYS AS IDENTITY` on PostgreSQL and `INTEGER PRIMARY KEY AUTOINCREMENT` on SQLite (for both `Int64Field` and `Int32Field`).
- `Required()` does not add a `required` struct tag on `bool`, `int*`, or `float*` fields because `0` and `false` are valid scalar values.
- `TypedField[T, PT]` requires `T` to implement `driver.Valuer` and `*T` to implement `sql.Scanner`. It panics if `sqlType` is empty or whitespace.
- `schema.RegisterFieldType` and `schema.ListRegisteredFieldTypes` remain as deprecated compatibility APIs; use `TypedField` for custom column types.

## Field options

### Keys, defaults, and database storage

| Option | Effect | Dialect and migration notes |
|---|---|---|
| `Primary()` | Marks the field as primary key and sets `Required: true`. | Emits `PRIMARY KEY`. |
| `AutoIncrement()` | Marks an integer primary key as auto-incrementing. | PostgreSQL: `GENERATED ALWAYS AS IDENTITY`. SQLite (with `Primary()`): `INTEGER PRIMARY KEY AUTOINCREMENT`. |
| `Default(value)` | Sets a Go default value (or zero-arg callable) and a SQL `DEFAULT` clause. | Literals are formatted per dialect (`TRUE`/`FALSE` on PostgreSQL, `1`/`0` on SQLite). Recognized SQL function names are written unquoted (see below). |
| `DBDefault(expr)` | Sets a raw SQL `DEFAULT` expression emitted verbatim. | Takes precedence over `AutoNowAdd`, `AutoNow`, and `Default` in DDL. |
| `DBColumn(name)` | Overrides the SQL column name. | `makemigrations` rejects changing `DBColumn` on an existing column. |
| `DBType(sqlType)` | Overrides the SQL column type. | Applied on PostgreSQL, and on SQLite unless `SQLiteType` is set or the field is a `TypedField`. |
| `SQLiteType(sqlType)` | Overrides the SQLite column type independently of `DBType`. | Used on SQLite only. |
| `DBIndex()` | Creates a non-unique B-tree index on the column. | Included in `makemigrations` index detection. |
| `Unique()` | Adds a uniqueness constraint. | `CREATE TABLE` emits inline `UNIQUE`. SQLite `ADD COLUMN` emits a separate `CREATE UNIQUE INDEX`. |
| `GeneratedColumn(expr, stored)` | Declares a SQL generated column (`GENERATED ALWAYS AS (expr)`). | PostgreSQL always emits `STORED`. SQLite emits `STORED` when `stored` is `true`, otherwise `VIRTUAL`. Suppresses `DEFAULT` and `AutoNowAdd` `NOT NULL`. |
| `DBComment(text)` | Sets a column comment. | PostgreSQL emits `COMMENT ON COLUMN ...` (and `IS NULL` when removed). Ignored on SQLite. |
| `DBCollation(name)` | Stores collation metadata on `schema.Field`. | Parsed by codegen, but migration DDL does not emit `COLLATE`. |
| `DBTablespace(name)` | Stores tablespace metadata on `schema.Field`. | Parsed by codegen, but migration DDL does not emit `TABLESPACE`. |

### Recognized database function defaults

When `Default(str)` is passed one of these case-insensitive strings, `orm.ApplyDefaults`, `Manager.New`, the REST API, and the admin leave the Go field at its zero value and `Create` omits the column so the database evaluates the function:

`now()`, `CURRENT_TIMESTAMP`, `CURRENT_DATE`, `CURRENT_TIME`, `uuid_generate_v4()`, `gen_random_uuid()`, `random()`

Use `DBDefault(expr)` for any other SQL expression.

### Validation and constraints

| Option | Effect | Notes |
|---|---|---|
| `Required()` | Emits `NOT NULL` in DDL and enforces presence in validation. | Does not emit `validate:"required"` on `bool`, `int*`, or `float*`. |
| `Optional()` | Sets `Required: false` (column is nullable). | On `TypedField`, non-required fields generate as `*T`. On built-in fields, `Optional()` does not generate a pointer type. |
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
| `Validators(v...)` | Attaches runtime `schema.Validator` values. | Cannot be evaluated by static AST codegen (`saz generate` emits a warning; `--strict` fails). |
| `UniqueForDate(field)` | Stores date-scoped uniqueness metadata. | Runtime metadata; no DDL generated. |
| `UniqueForMonth(field)` | Stores month-scoped uniqueness metadata. | Runtime metadata; no DDL generated. |
| `UniqueForYear(field)` | Stores year-scoped uniqueness metadata. | Runtime metadata; no DDL generated. |

### Timestamps

| Option | DDL behavior | ORM write behavior |
|---|---|---|
| `AutoNowAdd()` | Emits `DEFAULT now()` (PostgreSQL) or `DEFAULT CURRENT_TIMESTAMP` (SQLite), and implies `NOT NULL` unless `DBDefault` is set or the field is a primary key. | `Create` omits zero values so the database sets the timestamp. Non-zero values are written as given. |
| `AutoNow()` | Emits `DEFAULT now()` (PostgreSQL) or `DEFAULT CURRENT_TIMESTAMP` (SQLite). | `Create` omits zero values. `Update` sets the field to `time.Now().UTC()` on the struct (for `time.Time`, `*time.Time`, or `string` fields) before writing. `UpdateFields` adds `AutoNow` columns when omitted from the update map. `QuerySet.Update` does not touch `AutoNow`. |

### Visibility and presentation

| Option | Default | Effect |
|---|---|---|
| `Editable(bool)` | `true` | Generated ViewSets add non-editable fields to `ReadOnlyRequestFields` (ignored on create/update requests). Admin forms treat them as read-only. |
| `Serialize(bool)` | `true` | Generated ViewSets add non-serializable fields to `ExcludeResponseFields` (omitted from API JSON responses). Does not change direct `encoding/json` marshaling on the struct. |
| `WriteOnly()` | `Serialize: false` | Shorthand for `Serialize(false)`. |
| `OperationOnly()` | `false` | Blocks generic REST API create/update requests that include this field (or any of its JSON, DB, or Go aliases), reserving changes for explicit operations. |
| `VerboseName(name)` | `""` | Human-readable label for admin UI and metadata. |
| `HelpText(text)` | `""` | Descriptive hint for admin UI and metadata. |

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
| `DefaultRelatedName`, `DefaultManager`, `BaseManager`, `GetLatestBy`, `DBTablespace`, `Permissions`, `Proxy`, `Abstract`, `Managed`, `SelectOnSave`, `Swappable`, `RequiredDBFeatures`, `RequiredDBVendor`, `TableOptions` | various | `Proxy`, `Abstract`, `Managed` are parsed; the rest are not read by codegen/migrations | Metadata (`DefaultMeta()` sets `Managed: true`) |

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
