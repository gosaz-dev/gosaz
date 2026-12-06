package core

import (
	"context"
	"database/sql/driver"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/orm"
	"github.com/gosaz-dev/gosaz/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// adminCents has only unexported state, so generic struct decoding cannot
// fill it: it must go through its Valuer/Scanner codec.
type adminCents struct{ cents int64 }

func (c adminCents) Value() (driver.Value, error) { return c.cents, nil }

func (c *adminCents) Scan(src any) error {
	value, ok := src.(int64)
	if !ok {
		return fmt.Errorf("adminCents: expected int64, got %T", src)
	}
	c.cents = value
	return nil
}

type adminPricedItem struct {
	schema.BaseSchema
	ID    int64      `db:"id" json:"id"`
	Name  string     `db:"name" json:"name"`
	Price adminCents `db:"price" json:"price"`
}

func (adminPricedItem) Meta() schema.Meta { return schema.Meta{TableName: "admin_priced_items"} }

func (adminPricedItem) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("name", schema.Required()),
		schema.TypedField[adminCents]("price", "integer", schema.Required()),
	}
}

func TestAdminCreateAndUpdateDecodeCustomFieldsThroughCodec(t *testing.T) {
	database, err := db.NewDB(filepath.Join(t.TempDir(), "admin_custom.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })
	_, err = database.Exec(`CREATE TABLE admin_priced_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, price INTEGER NOT NULL)`)
	require.NoError(t, err)
	manager, err := orm.NewManagerWithDB[adminPricedItem]("admin_priced_items", database)
	require.NoError(t, err)
	admin, err := NewAdmin[adminPricedItem](adminPricedItem{}, manager, &Config[adminPricedItem]{})
	require.NoError(t, err)
	ctx := context.Background()

	created, err := admin.CreateObject(ctx, map[string]interface{}{"name": "pen", "price": float64(250)})
	require.NoError(t, err)
	item := created.(*adminPricedItem)
	stored, err := manager.Get(ctx, item.ID)
	require.NoError(t, err)
	assert.Equal(t, adminCents{cents: 250}, stored.Price)

	updated, err := admin.UpdateObject(ctx, item.ID, map[string]interface{}{"price": float64(300)})
	require.NoError(t, err)
	assert.Equal(t, adminCents{cents: 300}, updated.(*adminPricedItem).Price)
}
