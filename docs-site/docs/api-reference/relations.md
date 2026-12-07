---
sidebar_position: 5
description: API Reference for model relationships, through models, and cascade options.
---

# Relations API Reference

The `github.com/gosaz-dev/gosaz/schema` package provides expressive constructors for declaring relational links between models.

---

## Relation Types

Gosaz supports three relational cardinality patterns:

### 1. `schema.ForeignKeyField` (Many-to-One)

Declares a foreign key from an existing column to the target model's primary key.
Declare the column with the same name in `Fields()` and use the target key's
type. Both `saz generate` and `saz makemigrations --auto` report an error
when the column is missing.

```go
func (Post) Fields() []schema.Field {
    return []schema.Field{
        schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
        schema.Int64Field("author_id", schema.Required()),
    }
}

func (Post) Relations() []schema.Relation {
    return []schema.Relation{
        schema.ForeignKeyField("author_id", "User", schema.OnDelete(schema.CascadeCASCADE),
            schema.RelatedName("posts"), schema.RelatedQueryName("post")),
    }
}
```

### 2. `schema.OneToOneField` (One-to-One)

Declares a one-to-one relation in model metadata. Declare the column in
`Fields()`, for example with `schema.Int64Field("profile_id", schema.Unique())`
for an integer key. Use `schema.Unique()` or a unique constraint in `Meta()`
to enforce 1:1 cardinality in the database.

```go
schema.OneToOneField("profile_id", "UserProfile", schema.OnDelete(schema.CascadeCASCADE),
    schema.RelatedName("user"))
```

### 3. `schema.ManyToManyField` (Many-to-Many)

Establishes an M:N association across an intermediary through table:

```go
schema.ManyToManyField("tags", "Tag", schema.Through("post_tags"),
    schema.RelatedName("posts"))
```

`ManyToManyField` needs no column in the source model's `Fields()`.
`makemigrations` synthesizes the `post_tags` join table automatically (with
foreign keys and composite unique index) unless you define an explicit `post_tags`
model.

---

## Cascade Deletion Behaviors

The `CascadeType` parameter defines what happens to dependent rows when a referenced record is deleted:

| Cascade Type | Behavior | Best Use Case |
| :--- | :--- | :--- |
| `schema.CascadeCASCADE` | Recursively deletes dependent rows. | Child line items, sub-components, order items. |
| `schema.CascadePROTECT` | Blocks deletion and raises an integrity error if dependents exist. | Orders referencing a customer, invoices referencing a company. |
| `schema.CascadeSET_NULL` | Sets the foreign key column to `NULL`. Requires nullable field. | Optional associations like assigning a support ticket to an agent. |
| `schema.CascadeSET_DEFAULT` | Sets the foreign key column to its SQL default value. | Reassigning orphaned content to a default system account. |
| `schema.CascadeDO_NOTHING` | Takes no database action. | Advanced databases with custom database-level trigger scripts. |

---

## Relation Options

- `RelatedName(name string)`: Stores the reverse relation name in schema metadata; it does not generate a Go accessor such as `user.Posts`.
- `RelatedQueryName(name string)`: Sets the query lookup name for reverse filters.
- `Through(tableName string)`: Specifies the junction table for `ManyToMany` relationships.
- `DBConstraint(bool)`: Stores the requested constraint setting in relation metadata. Migration generation currently does not honor `false`; it still emits the foreign key constraint. Do not use this option to disable database enforcement.

