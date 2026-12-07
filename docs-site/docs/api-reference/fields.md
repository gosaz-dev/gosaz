---
sidebar_position: 4
description: API Reference for model fields, options, and constraints.
---

# Fields API Reference

The `github.com/gosaz-dev/gosaz/schema` package provides constructor functions and options for defining typed model fields.

---

## Field Types & Constructors

Fields use functional constructors. Pass option functions after the name, for example `schema.StringField("name", schema.Required(), schema.MaxLength(100))`.

### Numeric Fields
- `schema.Int64Field("id", ...)`: 64-bit integer (`BIGINT` on PostgreSQL, `INTEGER` on SQLite).
- `schema.Int32Field("age", ...)`: 32-bit integer (`INTEGER`).
- `schema.Float64Field("score", ...)`: Double precision float (`DOUBLE PRECISION` on PostgreSQL, `REAL` on SQLite; alias `schema.FloatField`).
- `schema.Float32Field("ratio", ...)`: Single precision float (`REAL`).
- `schema.DecimalField("amount", ...)`: Fixed-point decimal number (`NUMERIC(p,s)`, defaults to `NUMERIC(10,2)`); use `MaxDigits` and `DecimalPlaces` options for precision and scale.

### Text & String Fields
- `schema.StringField("name", ...)`: Variable length string (`VARCHAR(n)` with `MaxLength(n)`, otherwise `TEXT`).
- `schema.TextField("body", ...)`: Unbounded long text (`TEXT`).
- `schema.EmailField("email", ...)`: Email field type (`VARCHAR(n)` with `MaxLength(n)`, otherwise `TEXT`); schema-based validation checks email format.
- `schema.URLField("website", ...)`: URL field type (`VARCHAR(n)` with `MaxLength(n)`, otherwise `TEXT`); schema-based validation checks URL format.
- `schema.UUIDField("identifier", ...)`: Universally unique identifier (`UUID` on PostgreSQL, `CHAR(36)` on SQLite).

### Temporal Fields
- `schema.TimeField("seen_at", ...)`: a point in time, the same timestamp column as `DateTimeField` (`TIMESTAMP WITH TIME ZONE` on PostgreSQL, `TIMESTAMP` on SQLite).
- `schema.DateField("day", ...)`: Calendar date without time (`DATE`).
- `schema.DateTimeField("timestamp", ...)`: Full timestamp (`TIMESTAMP WITH TIME ZONE` on PostgreSQL, `TIMESTAMP` on SQLite).

### Boolean & Binary Fields
- `schema.BoolField("is_active", ...)`: Boolean flag (`BOOLEAN` on PostgreSQL, `INTEGER` on SQLite).
- `schema.JSONField("payload", ...)`: Structured JSON document (`JSONB` on PostgreSQL, `TEXT` on SQLite).
- `schema.BytesField("raw_data", ...)`: Binary payload (`BYTEA` on PostgreSQL, `BLOB` on SQLite).

---

## Field Configuration Options

### Database Layout & Constraints
- `Primary()`: Marks the field as the primary key.
- `AutoIncrement()`: Enables database sequence / auto-increment.
- `Required()`: Adds a `NOT NULL` constraint.
- `Unique()`: Adds a `UNIQUE` constraint and index.
- `DBDefault(expr)`: Sets a database-level default SQL expression (e.g. `DBDefault("NOW()")` or `DBDefault("'active'")`).
- `DBColumn(name)`: Explicit SQL column name override.
- `DBType(sqlType)`: Explicit SQL column type override.
- `DBIndex()`: Creates a database index (`idx_<table>_<column>`) during migration generation.
- `DBCollation(name)`: Specifies character collation.
- `DBComment(text)`: Adds a database comment to the column. `saz makemigrations` emits `COMMENT ON COLUMN` on PostgreSQL (and `IS NULL` when removed); ignored on SQLite.

### Generated Columns
- `GeneratedColumn(expression, isStored)`: Defines a computed database column.
  ```go
  // PostgreSQL STORED generated column
  schema.GeneratedColumn("price * (1 + tax_rate)", true)
  ```
  `saz makemigrations` emits `GENERATED ALWAYS AS (<expression>) STORED` DDL
  automatically on PostgreSQL (and `STORED` or `VIRTUAL` on SQLite depending on
  `isStored`); see the [models guide](/docs/models/#generated-columns).

### Validation Options
- `MaxLength(n int)`: Maximum string or array length.
- `MinLength(n int)`: Minimum string or array length.
- `MaxValue(v float64)`: Upper numerical bound.
- `MinValue(v float64)`: Lower numerical bound.
- `MaxDigits(n int)` / `DecimalPlaces(n int)`: Precision and scale for decimal numbers.
- `ChoicesOpts(choices ...Choice)`: Permitted enumerated choices.

### Temporal Helpers
- `AutoNowAdd()`: Sets timestamp automatically on record creation (like `created_at`).
- `AutoNow()`: Sets timestamp automatically on every record save (like `updated_at`).

### UI & Admin Visibility
- `VerboseName(label string)`: Human-friendly label displayed in the Admin UI.
- `HelpText(text string)`: Tooltip/help text displayed below input in the Admin UI.
- `Editable(bool)`: If `false`, disables field editing in the Admin UI and serializers.
- `Serialize(bool)`: If `false`, marks field as write-only (e.g. passwords).

