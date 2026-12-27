---
title: Define Go models and schema DSL
sidebar_label: Define models
description: Declare Go models with Gosaz functional schema builders for fields, choices, defaults, nullability, Meta options, primary keys, and validation.
keywords: [go model schema, go orm models, gosaz schema dsl, go struct database schema]
---

# Define models

Gosaz models are Go structs that declare their fields, relations, table metadata, and hooks using `github.com/gosaz-dev/gosaz/schema`. After you write a model, `saz generate` parses the Go source AST and writes `gen.go` with struct fields, typed `orm.ModelField[M, V]` query accessors, a `Validate()` method, and a package-level `orm.Manager[T]`.

SQL migrations and REST scaffolding are separate commands: `saz makemigrations` generates SQL migrations, and `saz generate --api` scaffolds `api.go`.

## Minimal model

Embed `<Model>Generated` in your model struct (or `schema.BaseSchema` if you write the struct fields by hand). Because `<Model>Generated` embeds `schema.BaseSchema`, you only need to implement the `schema.Schema` methods you use:

```go
package catalog

import "github.com/gosaz-dev/gosaz/schema"

type Product struct {
	ProductGenerated
}

func (Product) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("sku", schema.Required(), schema.MaxLength(64), schema.Unique()),
		schema.StringField("name", schema.Required(), schema.MaxLength(200)),
		schema.DecimalField("price", schema.Required(), schema.MaxDigits(10), schema.DecimalPlaces(2)),
		schema.BoolField("is_active", schema.Default(true)),
		schema.TimeField("created_at", schema.AutoNowAdd()),
		schema.TimeField("updated_at", schema.AutoNow()),
	}
}

func (Product) Meta() schema.Meta {
	return schema.Meta{
		TableName: "products",
		OrderBy:   []string{"-created_at", "name"},
	}
}
```

Run `saz generate` to create `gen.go` in the same package. `gen.go` defines `ProductGenerated`, `ProductFields`, `ProductObjects`, and `(*Product).Validate()`.

### Choosing a database

Generated managers such as `ProductObjects` run on the process-wide default database. `server.NewServer(..., server.WithDatabase(database))` sets it; a program without a server calls `orm.SetDefaultDB(database)` once at startup. If no database is configured, the first query fails with an error naming the model and table and telling you to call `orm.SetDefaultDB` or bind the manager with `WithDB`.

To use a different database for some work, such as a test database, a read replica, or a tenant database, take a bound copy: `products := ProductObjects.WithDB(database)`. The shared `ProductObjects` keeps using the default. `ProductObjects.SetDB(database)` instead rebinds the shared manager for every caller, and `SetDB(nil)` returns it to the default. A manager from `WithTx(tx)` runs on that transaction, which takes precedence over both.

## Primary key rules

Declare an `int64` auto-increment primary key named `id`:

```go
schema.Int64Field("id", schema.Primary(), schema.AutoIncrement())
```

Two rules apply:

- `saz generate --api` enforces this exact shape: one `int64` primary key field named `id` with `AutoIncrement()`, plus a writable `int64` `ID`/`Id` field or `orm.ModelWithID` (`GetID() int64`, `SetID(int64)`).
- `orm.Manager[T]` lookup and mutation methods (`Get`, `Update`, `Delete`, `UpdateFields`) pass `int64` IDs. `Manager.Create` can write to other integer field kinds and custom integer primary key column names, but non-integer primary keys return `NotImplemented`.

Composite primary keys and UUID primary keys are not supported by `orm.Manager` or `saz generate --api`.

## Fields and custom types

Use the functional field constructors in `schema` (`Int64Field`, `StringField`, `TextField`, `EmailField`, `URLField`, `UUIDField`, `BoolField`, `Float64Field`, `DecimalField`, `TimeField`, `DateField`, `DateTimeField`, `JSONField`, `BytesField`). See [Field and schema reference](./reference/fields.md) for the complete constructor, Go type, and SQL type matrix.

### Choices

Constrain a string field to a fixed list of values with `ChoicesFromPairsOpts` (passing `"value", "Label"` pairs) or `ChoicesOpts` (passing `schema.NewChoice` values):

```go
schema.StringField("status",
	schema.Required(),
	schema.Default("draft"),
	schema.ChoicesFromPairsOpts(
		"draft", "Draft",
		"published", "Published",
		"archived", "Archived",
	),
)
```

Code generation emits a `oneof=draft published archived` validation tag. Choice values can be string literals, constants, or constant expressions; a runtime value (such as a function call) is reported as a diagnostic.

### Custom column types with `TypedField`

Use `schema.TypedField[T, PT]` when a column needs a custom Go type backed by `driver.Valuer` (on `T`) and `sql.Scanner` (on `*T`), such as a PostgreSQL `citext` or domain type:

```go
package catalog

import (
	"database/sql/driver"
	"fmt"

	"github.com/gosaz-dev/gosaz/schema"
)

type SKUCode string

func (s SKUCode) Value() (driver.Value, error) { return string(s), nil }
func (s *SKUCode) Scan(src any) error {
	switch v := src.(type) {
	case string:
		*s = SKUCode(v)
	case []byte:
		*s = SKUCode(v)
	default:
		return fmt.Errorf("unsupported SKUCode source %T", src)
	}
	return nil
}

type Item struct {
	ItemGenerated
}

func (Item) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.TypedField[SKUCode]("sku", "citext", schema.Required()),
		schema.TypedField[SKUCode]("legacy_sku", "citext", schema.SQLiteType("TEXT")),
	}
}
```

`TypedField` follows three rules:

- When `Required()` is set, `gen.go` emits a value field (`SKUCode`). When `Required()` is omitted (including when `Optional()` is passed or neither option is passed), `gen.go` emits a pointer field (`*SKUCode`) so `NULL` is distinct from the zero value.
- On SQLite, `TypedField` columns lower to `TEXT` unless you pass `schema.SQLiteType(...)`.
- In REST API and admin serialization, custom fields encode through Gosaz's custom-field codec, which emits native JSON booleans, numbers, strings, or `null` (and respects custom `json.Marshaler` implementations) while rejecting raw binary output.

## Defaults, nullability, and insert omission

Go structs cannot distinguish an unset zero value (`0`, `false`, `""`) from an explicit one. Gosaz follows a construction-time default rule: `Manager.Create` writes the values already on the struct rather than applying `schema.Default(...)` during `INSERT`.

To initialize a struct with its schema defaults in Go, call `Manager.New()` or `orm.ApplyDefaults(instance)`:

```go
product, err := ProductObjects.New()
if err != nil {
	return err
}
product.Sku = "DESK-01"
product.Name = "Standing Desk"
product.Price = 499.00
// product.IsActive is true from schema.Default(true); setting it to false persists false.
if err := ProductObjects.Create(ctx, product); err != nil {
	return err
}
```

`New()` and `orm.ApplyDefaults` evaluate compatible literals and zero-argument Go callables (such as `time.Now`) and skip recognized SQL function defaults; see [Field and schema reference](./reference/fields.md#field-options) for the full list.

Default application across entry points:

- REST API `Create` fills missing request keys with literal defaults and skips recognized database functions.
- Admin writes call `orm.ApplyDefaults`, which also evaluates zero-argument Go callables.
- Admin UI forms pre-populate writable fields that have non-null defaults.

### When `Create` omits a zero-valued column

`Create` omits a column from the `INSERT` statement (so PostgreSQL or SQLite applies its `DEFAULT` or stores `NULL`) when the field value is zero and any of the following holds:

- The field is a primary key, generated column, `AutoNow`, `AutoNowAdd`, has `DBDefault`, or has a recognized SQL-function `Default`.
- The field is a `TypedField` holding a nil pointer.
- The field is non-required and holds a nil pointer, slice, map, interface, or zero struct (such as a zero `time.Time`).
- The field is non-required and is a foreign-key or one-to-one column (writes `NULL` instead of referencing row `0`).
- The field is non-required and either `Unique()` or has no `Default`.
- The field is non-required, holds `""`, and its SQL column is not a text type (for example `UUID`, `JSON`, `Decimal`, date/time, or a non-text `DBType`).

Required fields (other than primary keys, `AutoNow`/`AutoNowAdd`, `DBDefault`, and recognized SQL-function defaults) are always included in the `INSERT`. Optional fields with a literal `Default` also write explicit `false`, `0`, or `""` values so the database `DEFAULT` clause does not overwrite them.

### Timestamps (`AutoNowAdd` and `AutoNow`)

`AutoNowAdd()` and `AutoNow()` set a SQL creation default (`now()` on PostgreSQL, `CURRENT_TIMESTAMP` on SQLite); `Manager.Update` and `Manager.UpdateFields` also refresh `AutoNow` columns while `QuerySet.Update` leaves them untouched. See [Field and schema reference](./reference/fields.md#field-options) for exact option rules.

## Visibility and write protection

Use `schema.Editable(false)`, `schema.Serialize(false)` / `schema.WriteOnly()`, and `schema.OperationOnly()` (or `Meta.OperationOnlyFields`) to control read-only, write-only, and operation-only fields in generated ViewSets and the admin UI. See [Field and schema reference](./reference/fields.md#field-options) for full semantics.

```go
func (Order) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("status", schema.Required(), schema.Default("pending"), schema.OperationOnly()),
		schema.StringField("internal_token", schema.WriteOnly()),
	}
}
```

## Table metadata (`Meta`)

Implement `Meta() schema.Meta` to configure table names, default ordering, indexes, constraints, and comments. When `TableName` is omitted, code generation uses `<snake_case_name>s` (for example, `Product` becomes `products`).

### Common Meta helpers

```go
// Specify custom table name, ordering, indexes, and constraints
func (Product) Meta() schema.Meta {
	return schema.Meta{
		TableName: "inventory_products",
		OrderBy:   []string{"-created_at", "name"},
		Indexes: []schema.Index{
			schema.IndexOn("idx_product_sku", "sku"),
			schema.UniqueIndexOn("idx_product_slug", "slug"),
			schema.GINIndex("idx_product_metadata", "metadata"), // runtime-only; write manual SQL for migrations
		},
		Constraints: []schema.Constraint{
			{Name: "chk_product_price", Type: schema.ConstraintTypeCheck, Condition: "price >= 0"},
		},
	}
}
```

`saz makemigrations` extracts literal `schema.Index`, `schema.IndexOn`, `schema.UniqueIndexOn`, `UniqueTogether`, and literal `schema.Constraint` entries; runtime-only helpers such as `schema.GINIndex`, `schema.GiSTIndex`, `schema.Check`, `schema.UniqueOn`, and `schema.BuildMeta` are ignored by the migration extractor. See [Field and schema reference](./reference/fields.md#schemameta-reference) for the complete `Meta` and helper table.

### Extending the built-in user

To add app-specific columns to the framework's built-in `users` table, set `Extends: schema.ExtendsIdentityUser` in `Meta()`:

```go
package auth

import "github.com/gosaz-dev/gosaz/schema"

type User struct {
	UserGenerated
}

func (User) Fields() []schema.Field {
	return []schema.Field{
		schema.StringField("phone", schema.Optional()),
	}
}

func (User) Meta() schema.Meta {
	return schema.Meta{Extends: schema.ExtendsIdentityUser}
}
```

`saz generate` embeds `identitymodels.User` in `UserGenerated` instead of `schema.BaseSchema` and binds the generated manager to the `users` table. Extending models must follow these rules:

- Only `schema.ExtendsIdentityUser` (`"identity.User"`) is supported, targeting table `users`. Leave `TableName` empty or set it to `"users"`.
- Extra fields must not reuse any base column name from `identity/models.User` (such as `id`, `username`, `email`, or `phone_number`).
- Every extra field must be nullable (omit `schema.Required()` or pass `schema.Optional()`) or declare a default (`schema.Default(...)`, `schema.DBDefault(...)`, `schema.AutoNow()`, or `schema.AutoNowAdd()`), because it is added to an existing table.
- Relations on an extending model are supported.

## Validation and `Clean`

Validation runs in two layers:

1. **Struct and schema constraints**: `saz generate` emits `func (m *Product) Validate() error`, which calls `validate.ValidateModel` on the struct tags. During `Manager.Create` and `Manager.Update`, the ORM runs `Validate()` and schema constraint checks (`MaxLength`, `MinValue`, `Choices`, and so on).
2. **Domain validation (`Clean`)**: Define `func (p *Product) Clean() error` on the model struct or register `WithClean(...)` in `Hooks()`. `Clean` does not run inside `Validate()`; it runs during ORM persistence and during REST API prevalidation. See [Model lifecycle and hooks](./lifecycle.md) for the exact execution order.

To run schema validation outside a manager write, use `github.com/gosaz-dev/gosaz/validate` (which declares `package validation`):

```go
validator := validation.FromSchema[Product](Product{})
if err := validator.Validate(&product); err != nil {
	return err
}
```

For custom rule chains on typed fields, build a validator with `validation.For[Product]()` and `validation.FieldFor(...)`.

## Next

- [Relations](./relations.md) to connect models with foreign keys, one-to-one, and many-to-many relations.
- [Code generation](./codegen.md) for `saz generate` flags, output files, and unsupported DSL diagnostics.
- [Model lifecycle and hooks](./lifecycle.md) for hook signatures and exact execution order.
- [Field and schema reference](./reference/fields.md) for the full list of field constructors and options.
