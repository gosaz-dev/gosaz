package rest

import (
	"database/sql/driver"
	"encoding/json"
	"testing"

	"github.com/gosaz-dev/gosaz/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type responseCents struct{ cents int64 }

func (c responseCents) Value() (driver.Value, error) { return c.cents, nil }
func (c *responseCents) Scan(any) error              { return nil }

type responsePricedItem struct {
	schema.BaseSchema
	ID    int64         `db:"id" json:"id"`
	Price responseCents `db:"price" json:"price"`
}

func (responsePricedItem) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.TypedField[responseCents]("price", "integer", schema.Required()),
	}
}

func TestAdminResponseEncodesCustomFieldsThroughCodec(t *testing.T) {
	safe, err := redactAdminObject(&responsePricedItem{ID: 1, Price: responseCents{cents: 250}}, nil)
	require.NoError(t, err)
	encoded, err := json.Marshal(safe)
	require.NoError(t, err)
	assert.JSONEq(t, `{"id":1,"price":250}`, string(encoded))
}
