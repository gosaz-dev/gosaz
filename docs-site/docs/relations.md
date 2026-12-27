---
title: Go ORM foreign keys and relations
sidebar_label: Relations
description: Declare foreign key, one-to-one, and many-to-many relations in Go models with referential actions, join tables, codegen, and SQL migrations.
keywords: [go orm relations, go foreign key, go many to many, postgresql foreign key go, gosaz relations]
---

# Relations

Models declare relationships in `Relations() []schema.Relation` using `schema.ForeignKeyField`, `schema.OneToOneField`, and `schema.ManyToManyField`. Each relation links models for migration DDL and ORM metadata.

## Foreign keys

A foreign key requires two declarations on the model: a field in `Fields()` that holds the column, typed like the target's primary key (`Int64Field` for the default `int64` id), and a matching `ForeignKeyField` in `Relations()` with the same name:

```go title="app/catalog/models.go"
func (Product) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.Int64Field("category_id", schema.Required()),
		schema.Int64Field("brand_id", schema.Optional()),
		schema.StringField("name", schema.Required(), schema.MaxLength(200)),
	}
}

func (Product) Relations() []schema.Relation {
	return []schema.Relation{
		schema.ForeignKeyField("category_id", "Category",
			schema.OnDelete(schema.CascadePROTECT),
			schema.RelatedName("products"),
		),
		schema.ForeignKeyField("brand_id", "Brand",
			schema.OnDelete(schema.CascadeSET_NULL),
			schema.OnUpdate(schema.CascadeCASCADE),
			schema.RelatedName("products"),
		),
	}
}
```

If `Fields()` does not contain a column matching `rel.Name`, `saz generate` and `saz makemigrations` stop with an error that names the model and relation and tells you which field to add. Every generated foreign key references the `id` column on the target table.

### Target resolution

During migration generation, Gosaz resolves the target argument (`"Category"`, `"Brand"`) in this order:

1. Case-insensitive match against a scanned model's Go type name or `TableName`.
2. Built-in identity tables (`User` -> `users`, `Group` -> `groups`, `Permission` -> `permissions`, `UserSession` -> `user_sessions`, `EmailVerificationToken` -> `email_verification_tokens`, `PasswordResetToken` -> `password_reset_tokens`, with or without an `identity.` prefix).

If a foreign key or one-to-one target cannot be resolved, `saz makemigrations` returns an error.

## One-to-one relations

Declare a one-to-one relation the same way as a foreign key, using `schema.OneToOneField` in `Relations()` and a matching column in `Fields()`. A missing column is the same error:

```go
func (CustomerProfile) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.Int64Field("user_id", schema.Required(), schema.Unique()),
		schema.StringField("phone", schema.MaxLength(32), schema.Optional()),
	}
}

func (CustomerProfile) Relations() []schema.Relation {
	return []schema.Relation{
		schema.OneToOneField("user_id", "User",
			schema.OnDelete(schema.CascadeCASCADE),
			schema.RelatedName("profile"),
		),
	}
}
```

`OneToOneField` does not automatically add a `UNIQUE` constraint to the column in DDL. Add `schema.Unique()` on the `Int64Field` in `Fields()` to enforce one-to-one cardinality in the database.

## Many-to-many relations

Declare a many-to-many relation in `Relations()` with `schema.ManyToManyField`. You do not add a column for it in `Fields()`:

```go
func (Product) Relations() []schema.Relation {
	return []schema.Relation{
		schema.ManyToManyField("tags", "Tag",
			schema.RelatedName("products"),
		),
	}
}
```

When you run `saz makemigrations`, Gosaz synthesizes a join table when both conditions hold:

- The target model (`Tag`) is present in the scanned model definitions. If the target model is not in the scanned set, many-to-many synthesis skips the relation without returning an error.
- No scanned model already uses the join table's physical table name.

By default, the synthesized table is named `<source_table>_<snake_case_relation_name>` (for example, `products_tags`). Override the name with `schema.Through("product_tags")`. The synthesized table contains:

- `id`: auto-increment primary key.
- `<source_model>_id` and `<target_model>_id` (or `from_<col>` and `to_<col>` for self-referential relations): required `int64` columns with foreign keys (`ON DELETE CASCADE`) to both tables.
- A unique index on `(source_col, target_col)` and a non-unique index on `(target_col)`.

To store extra columns on the join table (such as `sort_order` or `created_at`), define a regular Go model whose `Meta().TableName` matches the join table name. That physical table name suppresses automatic synthesis and your model owns the table.

## Referential actions (`OnDelete` and `OnUpdate`)

Set `schema.OnDelete(...)` and `schema.OnUpdate(...)` using `schema.CascadeType` constants. When omitted, both default to `NO ACTION`.

| Constant | SQL emitted | Behavior |
|---|---|---|
| `schema.CascadeCASCADE` | `CASCADE` | Deletes or updates referencing rows automatically. |
| `schema.CascadeSET_NULL` | `SET NULL` | Sets the FK column to `NULL`. Pair with `schema.Optional()` on the column. |
| `schema.CascadePROTECT` | `RESTRICT` | Blocks deleting or updating the referenced row while references exist. |
| `schema.CascadeSET_DEFAULT` | `SET DEFAULT` | Sets the FK column to its SQL `DEFAULT`. |
| `schema.CascadeDO_NOTHING` | `NO ACTION` | Emits `NO ACTION`; the database still enforces the foreign key constraint. |

On PostgreSQL, `saz makemigrations` emits named `ALTER TABLE ... ADD CONSTRAINT fk_<table>_<column> FOREIGN KEY (...) REFERENCES <target> (id) ON DELETE ... ON UPDATE ...` statements. On SQLite, foreign key clauses are emitted inline in `CREATE TABLE`.

## Relation options and reverse access

Code generation and migrations extract these relation options from `Relations()`:

- `schema.OnDelete(cascade)`: sets the `ON DELETE` referential action.
- `schema.OnUpdate(cascade)`: sets the `ON UPDATE` referential action.
- `schema.RelatedName(name)`: records the reverse relation name in ORM schema metadata (`orm.ModelSchema.GetRelation` matches by relation name, relation name without `_id`, target model name, or `RelatedName`).
- `schema.Through(table)`: sets the join table name for `ManyToManyField`.

Additional options exist on `schema.Relation` as runtime metadata (`RelatedQueryName`, `DBConstraint`, `ConstraintName`, `Deferrable`, `Match`, `ParentLink`, `Symmetrical`, `LimitChoicesTo`, `Swappable`). The AST parser does not emit them into `gen.go` or DDL, and the ORM relation lookup does not consume `RelatedQueryName`.

At query time:

- `SelectRelated("category_id")` builds a `LEFT OUTER JOIN` for a direct single-valued relation on the model. It does not traverse nested paths, and scanning related fields requires a matching destination field on the Go struct.
- `PrefetchRelated(...)` batch-loads forward foreign keys and many-to-many relations. Reverse foreign-key collection prefetching is not implemented.

## What `saz generate` produces

For each model, `saz generate` writes a `Relations() []schema.Relation` method on `<Model>Generated` in `gen.go` containing the parsed `ForeignKeyField`, `OneToOneField`, and `ManyToManyField` definitions (with `OnDelete`, `OnUpdate`, `RelatedName`, and `Through`).

`saz generate` does not add related-object pointer fields (such as `Category *Category`) or slice fields (such as `Tags []Tag`) to `<Model>Generated`. Generated struct fields correspond strictly to `Fields()`.

## Next

- [Code generation](./codegen.md) for what `saz generate` writes to `gen.go` and `api.go`.
- [Querying](./querying.md) for `SelectRelated`, `PrefetchRelated`, and relation filters.
- [Migrations](./migrations.md) for generating and applying foreign key and join-table DDL.
