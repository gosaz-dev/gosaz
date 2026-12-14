package catalog

import "github.com/gosaz-dev/gosaz/schema"

// Category is a local model fixture for database migration integration tests.
type Category struct {
	schema.BaseSchema
}

func (Category) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.Int64Field("parent_id", schema.Optional()),
		schema.StringField("name", schema.Required(), schema.MaxLength(120)),
		schema.StringField("slug", schema.Required(), schema.MaxLength(140), schema.Unique()),
		schema.TextField("description", schema.Optional()),
		schema.Int32Field("sort_order", schema.Required(), schema.Default(0)),
		schema.BoolField("is_active", schema.Required(), schema.Default(true)),
		schema.DateTimeField("created_at", schema.AutoNowAdd()),
		schema.DateTimeField("updated_at", schema.AutoNow()),
	}
}

func (Category) Meta() schema.Meta {
	return schema.Meta{
		TableName: "categories",
		Indexes: []schema.Index{
			{Name: "idx_categories_parent", Fields: []string{"parent_id"}},
		},
	}
}

func (Category) Relations() []schema.Relation {
	return []schema.Relation{
		schema.ForeignKeyField("parent_id", "Category", schema.OnDelete(schema.CascadeSET_NULL), schema.RelatedName("children")),
	}
}
