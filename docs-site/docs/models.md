---
sidebar_position: 10
title: Go models and schema DSL
sidebar_label: Models & Schema DSL
description: Define type-safe models, fields, constraints, generated columns, relations, and lifecycle hooks.
image: /social-card.png
---

# Models & Schema DSL

Models are the cornerstone of a Gosaz application. By implementing the `schema.Schema` interface, you define fields, validation rules, database options, relations, and lifecycle hooks in pure Go.

From these schema definitions, Gosaz automatically generates:
- Strongly typed model structs
- Compile-time checked QuerySet expression trees (`orm.Q`)
- Deterministic database migrations
- Schema metadata that the Admin UI uses after a model is registered (model generation does not emit admin configuration; the older claim that it does is removed)
- REST API serializers and ViewSets (model generation does not emit OpenAPI paths or schemas)

---

## The Model Contract

Any model struct embeds its generated fields type and implements the following methods. This example uses functional constructors supported by Go and generation:

```go
package models

import (
    "context"
    "github.com/gosaz-dev/gosaz/schema"
)

type Product struct {
    ProductGenerated
}

func (Product) Fields() []schema.Field {
    return []schema.Field{
        schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
        schema.StringField("sku", schema.MaxLength(64), schema.Unique()),
        schema.StringField("name", schema.MaxLength(255), schema.Required()),
        schema.DecimalField("price", schema.MaxDigits(10), schema.DecimalPlaces(2), schema.Required()),
        schema.Float64Field("tax_rate", schema.DBDefault("0.10")),
        schema.BoolField("in_stock", schema.DBDefault("true")),
        schema.Int64Field("category_id", schema.Optional()),
        schema.TimeField("created_at", schema.AutoNowAdd()),
    }
}

func (Product) Relations() []schema.Relation {
    return []schema.Relation{
        schema.ForeignKeyField("category_id", "Category", schema.OnDelete(schema.CascadeSET_NULL), schema.RelatedName("products")),
    }
}

func (Product) Meta() schema.Meta {
    return schema.Meta{
        TableName: "store_products",
        OrderBy:   []string{"-created_at"},
    }
}

func (Product) Hooks() *schema.ModelHooks {
    return schema.NewModelHooks().
        WithBeforeSave(func(ctx context.Context, instance interface{}) error {
            // Run pre-save calculations or validations
            return nil
        })
}
```

---

## Functional Field Options

Use `schema.*Field(name, options...)` constructors. The builder-chain examples once shown here do not compile against the current `schema` package.

```go
schema.StringField("email",
    schema.MaxLength(255),
    schema.Required(),
    schema.Unique(),
    schema.DBIndex(),
)

schema.DecimalField("balance",
    schema.MaxDigits(12),
    schema.DecimalPlaces(2),
    schema.Required(),
    schema.MinValue(0.0),
)

schema.TimeField("created_at", schema.AutoNowAdd())
```

---

## Supported Field Types

Gosaz includes first-class support for all common relational and modern data types:

| Field Type | Go field | SQL Type (PostgreSQL / SQLite) | Constructor |
| :--- | :--- | :--- | :--- |
| `Int64` | `int64` | `BIGINT` / `INTEGER` | `schema.Int64Field(name, options...)` |
| `Int32` | `int32` | `INTEGER` | `schema.Int32Field(name, options...)` |
| `String` | `string` | `VARCHAR(n)` with `MaxLength(n)`, otherwise `TEXT` | `schema.StringField(name, options...)` |
| `Text` | `string` | `TEXT` | `schema.TextField(name, options...)` |
| `Bool` | `bool` | `BOOLEAN` / `INTEGER` | `schema.BoolField(name, options...)` |
| `Time` / `DateTime` | `time.Time`, `*time.Time` with `Optional()` | `TIMESTAMP WITH TIME ZONE` / `TIMESTAMP` | `schema.TimeField(name, options...)` / `schema.DateTimeField(name, options...)` |
| `Date` | `time.Time`, `*time.Time` with `Optional()` | `DATE` | `schema.DateField(name, options...)` |
| `Float64` | `float64` | `DOUBLE PRECISION` / `REAL` | `schema.Float64Field(name, options...)` / `schema.FloatField(name, options...)` |
| `Float32` | `float32` | `REAL` | `schema.Float32Field(name, options...)` |
| `Decimal` | `float64` | `NUMERIC(p,s)` (defaults to `NUMERIC(10,2)`) | `schema.DecimalField(name, options...)` |
| `Email` | `string` (validated email format) | `VARCHAR(n)` with `MaxLength(n)`, otherwise `TEXT` | `schema.EmailField(name, options...)` |
| `URL` | `string` (validated URL format) | `VARCHAR(n)` with `MaxLength(n)`, otherwise `TEXT` | `schema.URLField(name, options...)` |
| `UUID` | `string` | `UUID` / `CHAR(36)` | `schema.UUIDField(name, options...)` |
| `JSON` | `[]byte` | `JSONB` / `TEXT` | `schema.JSONField(name, options...)` |
| `Bytes` | `[]byte` | `BYTEA` / `BLOB` | `schema.BytesField(name, options...)` |

For these temporal types, `Optional()` generates a pointer so SQL NULL reads
as nil and serializes as JSON null. A later `Required()` restores `time.Time`.

---

## Custom column types (`TypedField`)

Use `schema.TypedField[T](name, sqlType, options...)` for a database-specific
column type while keeping a concrete Go type in generated models:

```go
import (
    "database/sql/driver"
    "fmt"
    "strings"
)

type ShortCode string

func (v ShortCode) Value() (driver.Value, error) {
    return strings.ToUpper(string(v)), nil
}

func (v *ShortCode) Scan(src any) error {
    switch value := src.(type) {
    case string:
        *v = ShortCode(value)
    case []byte:
        *v = ShortCode(value)
    case nil:
        *v = ""
    default:
        return fmt.Errorf("cannot scan %T into ShortCode", src)
    }
    return nil
}

schema.TypedField[ShortCode]("code", "short_code", schema.Required())
schema.TypedField[ShortCode]("backup_code", "public.short_code",
    schema.Optional(),
    schema.SQLiteType("TEXT"),
)
```

`T` must implement `database/sql/driver.Valuer`, and `*T` must implement
`database/sql.Scanner`. A required field generates as `T`; `schema.Optional()`
generates it as `*T`, so SQL `NULL` round-trips as `nil`. `sqlType` is emitted
verbatim for PostgreSQL. `schema.SQLiteType(typeName)` supplies the SQLite
storage type; without it, SQLite uses `TEXT` for a typed custom field.

Gosaz does not invent a `validate` struct tag for `TypedField`; add model-level
validation when the database type's rules must also be checked before SQL is
executed. API and admin handling is opaque text by default rather than a
database-type-specific editor or parser. Standard JSON encoding still honors a
custom type's `json.Marshaler` implementation.

`schema.RegisterFieldType` and its registry helpers are deprecated. They remain
available for compatibility, but code generation and migrations use
`schema.TypedField` for custom column types.

---

## Generated Columns

`schema.GeneratedColumn(expr, stored)` defines a SQL computed column. `saz makemigrations` automatically emits `GENERATED ALWAYS AS (<expr>) STORED` on PostgreSQL (or `STORED` / `VIRTUAL` on SQLite depending on `stored`):

```go
schema.DecimalField("price_with_tax",
    schema.GeneratedColumn("price * (1 + tax_rate)", true),
)
```

---

## Database Constraints & Options

Gosaz allows fine-grained control over database physical layout, indexes, defaults, and collations:

```go
schema.StringField("title",
    schema.Required(),
    schema.DBColumn("article_title"),      // Custom column name
    schema.DBDefault("'Untitled'"),        // Database-level SQL default expression
    schema.DBCollation("en_US.utf8"),       // Collation for collation-sensitive sorting
    schema.DBComment("Public headline"),   // Column comment (PostgreSQL COMMENT ON COLUMN; ignored on SQLite)
    schema.DBIndex(),                      // Creates idx_<table>_<column> in migrations
)
```

`DBComment` and `schema.Meta.TableComment` emit PostgreSQL `COMMENT ON COLUMN` and `COMMENT ON TABLE` statements during `saz makemigrations` (and `IS NULL` when removed), and are ignored on SQLite.

### Choices & Enums

`ChoicesOpts` attaches human-friendly values at runtime. `saz generate` and `makemigrations` accept `schema.NewChoice("value", "Label")` and `schema.Choice{Value: "...", Label: "..."}` arguments with string literals or constant expressions. Runtime values still emit a diagnostic.

```go
schema.StringField("status",
    schema.ChoicesOpts(
        schema.NewChoice("draft", "Draft Order"),
        schema.NewChoice("processing", "In Processing"),
        schema.NewChoice("shipped", "Shipped & In Transit"),
        schema.NewChoice("delivered", "Delivered"),
    ),
    schema.DBDefault("'draft'"),
)
```

### Defaults, zero values and timestamps

Gosaz follows Django: `Create` writes the value each field of the struct
holds, and a `Default` is applied when an instance is *constructed*, not when
it is inserted. A Go struct cannot tell an unset `bool` from `false`, so an
explicit `false`, `0` or `""` is stored as is, even when the field declares
`Default(true)`, `Default(5)` or `Default("draft")`.

To start from the declared defaults, build the instance with the manager and
then set your values:

```go
post, err := PostObjects.New() // applies every schema Default
post.Title = "Hello"
err = PostObjects.Create(ctx, post) // status is "draft", published is false
```

The REST API and the admin do the same: a key missing from a create request
gets the field's `Default`, and a key sent as `false`, `0` or `""` is
written. The admin create form also starts each field at its `Default`.

`Create` leaves a column out of the `INSERT`, so the database fills it, only
when:

| Column | Omitted when |
| :--- | :--- |
| Auto-increment primary key, generated column | always |
| `AutoNow` / `AutoNowAdd` timestamp | the Go value is zero (the column defaults to the current time) |
| Field with a `DBDefault` | the Go value is zero; use a pointer type such as `*bool` to store an explicit zero |
| Pointer, slice, map or interface | it is `nil` (`NULL`, or the column default) |
| Struct value such as `time.Time` | it is the zero value |
| Foreign key column | it is `0` or `""` (`NULL` instead of a reference to row 0) |
| Unique, optional field | it is the zero value (`NULL`, so two blank rows do not collide) |
| Optional field without a `Default` | it is the zero value (`NULL`, as the column is nullable and has no `DEFAULT`) |
| UUID, JSON, decimal, date or time field, or one with a non-text custom `DBType` | it is `""`, which is not a valid value for the column |

Apart from the first three rows, a required field is always written, even when zero.
So the explicit `false`, `0` or `""` that `Create` writes is the value of a
required field or of a field with a `Default`, where omitting it would let the
column default replace it. Use a pointer field such as `*string` to store an
explicit `""` in an optional field without a `Default`.

`BulkCreate` builds one `INSERT` for all rows, so every row must write the
same columns: rows where one has a value and another leaves the same optional
field at its zero value fail with "bulk insert requires consistent columns".
Give such fields a pointer type or a `Default`, or insert those rows
separately.

`AutoNow` fields are set to the current time on every `Update`, `Save` and
`UpdateFields`, both in the database and on the struct (`time.Time`,
`*time.Time` or `string` fields). `AutoNowAdd` fields are set once, by the
database, on insert; an update never clears them. Like Django's
`QuerySet.update()`, `QuerySet.Update` and `BulkUpdate` write only the
columns you name.

---

## Relationships & Cascade Behaviors

Declare each `ForeignKeyField` and `OneToOneField` column in `Fields()` with
the same name and the target primary key's type. For example, use
`schema.Int64Field("customer_id")` for an `int64` key or
`schema.UUIDField("customer_id")` for a UUID key. `saz generate` and
`saz makemigrations --auto` both report missing columns.

`ManyToManyField` needs no column in the source model. `makemigrations`
synthesizes its join table using `schema.Through(...)` when specified, or
`<source_table>_<rel_name>` otherwise. Declare a model for that table to
manage it explicitly.

```go
func (Order) Fields() []schema.Field {
    return []schema.Field{
        schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
        schema.Int64Field("customer_id", schema.Required()),
        schema.Int64Field("profile_id", schema.Unique()),
    }
}

func (Order) Relations() []schema.Relation {
    return []schema.Relation{
        // Many-to-One: Foreign Key with cascade protection
        schema.ForeignKeyField("customer_id", "Customer", schema.OnDelete(schema.CascadePROTECT), schema.RelatedName("orders")),

        // One-to-One: Profile linked to User with cascade deletion
        schema.OneToOneField("profile_id", "CustomerProfile", schema.OnDelete(schema.CascadeCASCADE), schema.RelatedName("customer")),

        // Many-to-Many: Order items linked via through table
        schema.ManyToManyField("tags", "Tag", schema.Through("order_tags"), schema.RelatedName("orders")),
    }
}
```

A relation target can be one of your app models or a framework model such as the identity `User` (table `users`); `makemigrations` resolves both. If a target cannot be resolved, `makemigrations` fails with a diagnostic naming the field and the target instead of silently omitting the constraint.

### Supported Cascade Actions
- `schema.CascadeCASCADE`: Automatically delete child rows when the referenced parent is deleted.
- `schema.CascadePROTECT`: Prevent deletion of the parent if any child row references it (raises integrity error).
- `schema.CascadeSET_NULL`: Set the foreign key column to `NULL` when the referenced parent is deleted.
- `schema.CascadeSET_DEFAULT`: Set the foreign key column to its SQL default value.
- `schema.CascadeDO_NOTHING`: Take no action at database level.

---

## Lifecycle Hooks

Execute business logic, audit recording, or validation during ORM lifecycle events:

```go
func (Order) Hooks() *schema.ModelHooks {
    return schema.NewModelHooks().
        WithBeforeCreate(func(ctx context.Context, instance interface{}) error {
            order := instance.(*Order)
            // Assign sequential invoice number
            return nil
        }).
        WithBeforeSave(func(ctx context.Context, instance interface{}) error {
            order := instance.(*Order)
            // Compute total amount
            order.Total = order.Subtotal + order.TaxAmount + order.ShippingAmount
            return nil
        }).
        WithAfterCreate(func(ctx context.Context, instance interface{}) error {
            // Trigger asynchronous transactional email
            return nil
        })
}
```

Available hooks:
- `BeforeCreate` / `AfterCreate`
- `BeforeUpdate` / `AfterUpdate`
- `BeforeSave` / `AfterSave`
- `BeforeDelete` / `AfterDelete`
- `Clean` (for model-level multi-field validation)

---

## Code Generation

After defining models, run:

```bash
saz generate
```

This compiles your schema into high-performance Go types with zero runtime reflection overhead in your query execution paths.

### What generation can read

Generation reads direct schema constructor calls in a returned slice, a `var` slice literal, an assignment, or an individual `append`. It cannot evaluate helper calls, values computed by functions, loops, conditional (`if` or `switch`) assembly, or appending computed slices. These constructs usually produce warnings, which `saz generate --strict` treats as errors. A runtime value passed to `Default` is an error in every mode.

### Supported schema DSL

Two fixture packages in the repository define the supported subset, and tests check both:

- [`codegen/testdata/dsl/supported/models.go`](https://github.com/gosaz-dev/gosaz/blob/master/codegen/testdata/dsl/supported/models.go)
  covers every form listed below. Generating it twice gives byte-identical `gen.go` and
  `api.go`, the generated package passes `go build` and `go vet`, and its
  `makemigrations` output is pinned column by column.
- [`codegen/testdata/dsl/unsupported/models.go`](https://github.com/gosaz-dev/gosaz/blob/master/codegen/testdata/dsl/unsupported/models.go)
  holds a helper call, a helper option, a loop, a conditional, a computed `append`, and a
  computed `Meta` value. Each one produces exactly one diagnostic at its own line.

Supported forms:

- **Fields:** `Int64Field`, `Int32Field`, `StringField`, `TextField`, `EmailField`,
  `URLField`, `UUIDField`, `BoolField`, `Float64Field`, `Float32Field`, `DecimalField`,
  `JSONField`, `BytesField`, `DateField`, `TimeField`, and `DateTimeField`. Each takes
  options such as `Primary`, `AutoIncrement`, `Required`, `Optional`, `Unique`,
  `Default`, `MaxLength`, `MinLength`, `MinValue`, `MaxValue`, `MaxDigits`,
  `DecimalPlaces`, `HelpText`, `VerboseName`, `AutoNow`, and `AutoNowAdd`.
  Scalar option arguments can use literals, constants in the model package,
  and constant expressions such as `Default(BasePriority + 1)`.
- **Relations:** `ForeignKeyField` and `OneToOneField` with `OnDelete(schema.Cascade...)`
  and `RelatedName`. Also declare the key column (for example `author_id`) in `Fields()`,
  or no foreign key is created.
- **Meta:** literal `TableName`, `TableComment` (PostgreSQL `COMMENT ON TABLE`; ignored on SQLite), `VerboseName`, `VerboseNamePlural`, `OrderBy`, `Indexes`
  as `schema.Index{...}` literals or `schema.IndexOn` / `schema.UniqueIndexOn` with
  literal name/field arguments, and `Constraints` as `schema.Constraint{...}` literals,
  either `CHECK` with a `Condition` or `UNIQUE` with `Fields`.
- **Hooks:** `schema.NewModelHooks().With...(...)`.

`makemigrations` automatically creates indexes for `DBIndex()`, unique indexes for
`UniqueTogether`, and join tables for `ManyToManyField` (unless an explicit
`Through` model is already defined). `MaxLength` controls
`VARCHAR(n)` for `StringField`, `EmailField`, and `URLField` columns. Literal `schema.ChoicesOpts(schema.NewChoice(...))` / `schema.Choice{...}` is supported; computed expressions inside `ChoicesOpts` and arbitrary metadata expressions
still produce diagnostics. Automatic migration generation refuses any reported
unsupported expression rather than diffing a partial schema.

Functional constructors map to their declared schema type. Existing databases created
with the older Go-type fallback need an explicit migration before relying on the new types.

### Strict mode

`saz generate --strict` parses the models before writing anything. If any expression
cannot be evaluated, it prints each one as `file:line:column: Model.Method: message`, exits
with an error, and leaves the existing `gen.go` untouched. Use `--strict` in CI so a model
that generation would silently misread fails the build.

### Regeneration and upgrades

- `gen.go` starts with `// Code generated by gosaz. DO NOT EDIT.` and is
  rewritten in full each time. Generation leaves every other file in the directory alone
  (including an existing `api.go`), so keep your own code in separate files.
- Gosaz refuses to replace an existing file without that generated header; rename or delete
  the file, or move handwritten code into a separate non-generated file.
- Identical models produce identical output, so a diff in a generated file comes from the
  models or from a Gosaz upgrade. After upgrading Gosaz, run `saz generate` and
  `saz makemigrations <name> --auto`, then review both diffs before you commit.
- Running `makemigrations` on unchanged models writes no migration. When an upgrade makes
  Gosaz emit DDL that an older release skipped, the first `makemigrations` afterwards adds
  it. For example, foreign keys declared with `ForeignKeyField` and table constraints were
  not emitted before, so that migration can fail on existing rows that violate them. Review
  and test it like any other migration (see [safe changes](/docs/migrations/#safe-schema-changes)).

### Generating a REST API

```bash
saz generate --api
```

With `--api`, generation also writes an editable `api.go` next to `gen.go` when `api.go` does not already exist. For each model it contains a serializer, a ViewSet, and a `Register<Model>Routes` function, plus `RegisterAPIRoutes` for the whole package. Existing `api.go` files are never overwritten, so you can customize them directly.

During server setup, register the routes. Generated managers use the default
database set by `server.NewServer` when you pass `server.WithDatabase(database)`.
In a standalone program, call `orm.SetDefaultDB(database)` at startup.

```go
import blog "myapp/app/blog"

blog.RegisterAPIRoutes(router) // serves /api/v1/posts/, /api/v1/categories/, ...
```

For tests, read replicas, or multi-tenant code, use an explicitly bound copy such as
`posts := blog.PostObjects.WithDB(database)`. Use `SetDB(database)` to
override the database for future operations on the shared manager.
`SetDB(nil)` clears the override, and `WithDB(nil)` creates a copy that uses
the default. Calling `WithTx(tx)` binds operations to that transaction.

Each model is served under `/api/v1/<kebab-case plural of the model name>/`. The collection
routes are registered with a trailing slash, so the list and create URL is `/api/v1/posts/`,
and the slashless `/api/v1/posts` returns 404. Detail routes are `/api/v1/posts/{id}`, without
a trailing slash. Use the exact forms above in clients.

:::warning Secure the generated endpoints before registering them
Generated ViewSets declare no authentication or permission classes, and
`api.DefaultSettings()` starts with both lists empty, which permits anonymous
requests. Registering them as-is exposes unauthenticated list, create, update, and
delete for every model. Call `api.SetDefaultAuthentication(...)` and
`api.SetDefaultPermissions(...)` at startup, or set `Authentication` and `Permissions`
on each ViewSet, before mounting the routes.
:::

Running without `--api` (or re-running `--api` after `api.go` already exists) leaves an existing `api.go` untouched, so it keeps compiling and keeps your edits.
Delete the file if you want to remove or regenerate the API scaffold from scratch.

Each model with API generation needs:

- exactly one primary key, named `id`, declared as an auto-increment `int64` field in `Fields()`;
- a writable `int64` ID: a declared `ID`/`Id` field, an embedded `<Model>Generated`, or
  `GetID`/`SetID` methods declared on or promoted into the model. Pointer-embedded helpers
  are not detected.

Generation stops with an error naming the model when either is missing.

Generated endpoints follow the schema:

- Fields marked `Serialize(false)` never appear in responses under any of their names (schema name, column, or JSON tag), and cannot be used to filter, order, or search.
- Non-editable fields are ignored in create and update bodies.
- A list request without `ordering` uses the model's `Meta().OrderBy`, or the primary key when
  none is set. Ordering fields that are hidden (`Serialize(false)`) are dropped, so a
  `Meta().OrderBy` built only from hidden fields falls back to the primary key.
- The request body must be a JSON object; `null` or any other value returns 400.
- `Time` and `DateTime` fields are returned as RFC 3339 timestamps (`2006-01-02T15:04:05Z07:00`) and `Date` fields as `2006-01-02`, the layouts requests accept.

When creating `api.go`, both files are rendered and staged before either is replaced, and the previous `gen.go` is
backed up first. If writing `api.go` fails, the generator restores `gen.go` on a
best-effort basis. A failure during that restore, or a crash between the two renames, can
still leave one file new and the other old; rerun the generator after such a failure.

---

## Next Steps

- **[Type-Safe ORM & QuerySet](/docs/orm/)**: Learn how to query, filter with `orm.Q`, and aggregate data.
- **[AST Migrations](/docs/migrations/)**: Automatically generate and apply schema migrations.
- **[Admin Console](/docs/admin/overview/)**: Expose your models with zero frontend code.
