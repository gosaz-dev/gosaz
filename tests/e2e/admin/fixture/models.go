package main

import (
	"context"
	"strings"
	"time"

	"github.com/gosaz-dev/gosaz/schema"
)

// Category models a hierarchical catalog category for admin E2E tests.
type Category struct {
	CategoryGenerated
}

func (Category) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.Int64Field("parent_id", schema.Optional()),
		schema.StringField("name", schema.Required(), schema.MaxLength(120)),
		schema.StringField("slug", schema.Required(), schema.MaxLength(140), schema.Unique()),
		schema.TextField("description", schema.Optional()),
		schema.Int32Field("sort_order", schema.Required(), schema.Default(0)),
		schema.Int32Field("level", schema.Required(), schema.Default(0)),
		schema.BoolField("is_active", schema.Required(), schema.Default(true)),
		schema.DateTimeField("created_at", schema.AutoNowAdd()),
		schema.DateTimeField("updated_at", schema.AutoNow()),
	}
}

func (Category) Meta() schema.Meta {
	return schema.Meta{
		TableName:         "categories",
		VerboseName:       "Category",
		VerboseNamePlural: "Categories",
		OrderBy:           []string{"sort_order", "name"},
	}
}

func (Category) Relations() []schema.Relation {
	return []schema.Relation{
		schema.ForeignKeyField("parent_id", "Category", schema.OnDelete(schema.CascadeSET_NULL), schema.RelatedName("children")),
	}
}

func (Category) Hooks() *schema.ModelHooks {
	return schema.NewModelHooks().WithBeforeSave(func(_ context.Context, instance interface{}) error {
		c, ok := instance.(*Category)
		if !ok {
			return nil
		}
		now := time.Now().UTC()
		if c.CreatedAt.IsZero() {
			c.CreatedAt = now
		}
		c.UpdatedAt = now
		c.Slug = strings.ToLower(strings.TrimSpace(c.Slug))
		return nil
	})
}

// Product references Category with ON DELETE RESTRICT so bulk-delete FK protection is testable.
type Product struct {
	ProductGenerated
}

func (Product) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.Int64Field("category_id", schema.Required()),
		schema.StringField("name", schema.Required(), schema.MaxLength(200)),
		schema.StringField("slug", schema.Required(), schema.MaxLength(220), schema.Unique()),
		schema.StringField("sku", schema.Required(), schema.MaxLength(64), schema.Unique()),
		schema.DecimalField("price", schema.Required()),
		schema.Int32Field("stock_quantity", schema.Required(), schema.Default(0)),
		schema.BoolField("is_active", schema.Required(), schema.Default(true)),
		schema.DateTimeField("created_at", schema.AutoNowAdd()),
	}
}

func (Product) Meta() schema.Meta {
	return schema.Meta{
		TableName:         "products",
		VerboseName:       "Product",
		VerboseNamePlural: "Products",
		OrderBy:           []string{"-created_at"},
	}
}

func (Product) Relations() []schema.Relation {
	return []schema.Relation{
		schema.ForeignKeyField("category_id", "Category", schema.OnDelete(schema.CascadePROTECT), schema.RelatedName("products")),
	}
}

// Cart models an editable record that becomes immutable once status == "converted".
type Cart struct {
	CartGenerated
}

func (Cart) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("session_token", schema.Optional(), schema.MaxLength(128)),
		schema.StringField("status", schema.Required(), schema.MaxLength(24), schema.Default("active")),
		schema.DateTimeField("created_at", schema.AutoNowAdd()),
		schema.DateTimeField("updated_at", schema.AutoNow()),
	}
}

func (Cart) Meta() schema.Meta {
	return schema.Meta{
		TableName:         "carts",
		VerboseName:       "Cart",
		VerboseNamePlural: "Carts",
		OrderBy:           []string{"-id"},
	}
}

func (Cart) Relations() []schema.Relation { return nil }

// Payment models an immutable financial record whose admin config forbids deletion.
type Payment struct {
	PaymentGenerated
}

func (Payment) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("provider", schema.Required(), schema.MaxLength(40), schema.Default("demo_card")),
		schema.StringField("transaction_id", schema.Required(), schema.MaxLength(100), schema.Unique()),
		schema.DecimalField("amount", schema.Required()),
		schema.StringField("currency", schema.Required(), schema.MaxLength(8), schema.Default("USD")),
		schema.StringField("status", schema.Required(), schema.MaxLength(24), schema.Default("succeeded")),
		schema.DateTimeField("created_at", schema.AutoNowAdd()),
	}
}

func (Payment) Meta() schema.Meta {
	return schema.Meta{
		TableName:         "payments",
		VerboseName:       "Payment",
		VerboseNamePlural: "Payments",
		OrderBy:           []string{"-id"},
	}
}

func (Payment) Relations() []schema.Relation { return nil }
