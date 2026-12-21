package orm

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type jsonFieldProduct struct {
	schema.BaseSchema
	ID         int64       `db:"id" json:"id"`
	Name       string      `db:"name" json:"name"`
	Specs      schema.JSON `db:"specs" json:"specs"`
	Attributes schema.JSON `db:"attributes" json:"attributes"`
	Extra      schema.JSON `db:"extra" json:"extra"`
}

func (jsonFieldProduct) Meta() schema.Meta {
	return schema.Meta{TableName: "json_field_products"}
}

func (jsonFieldProduct) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("name", schema.Required()),
		schema.JSONField("specs", schema.Required()),
		schema.JSONField("attributes", schema.Optional(), schema.Default("{}")),
		schema.JSONField("extra", schema.Optional()),
	}
}

func TestORM_SchemaJSONFieldRoundTrip(t *testing.T) {
	database, err := db.NewDB(filepath.Join(t.TempDir(), "json_field.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	_, err = database.Exec(`CREATE TABLE json_field_products (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		specs TEXT NOT NULL,
		attributes TEXT DEFAULT '{}',
		extra TEXT
	)`)
	require.NoError(t, err)

	mgr, err := NewManagerWithDB[jsonFieldProduct]("json_field_products", database)
	require.NoError(t, err)
	ctx := context.Background()

	// Manager.New applies string Default("{}") cleanly into schema.JSON.
	item, err := mgr.New()
	require.NoError(t, err)
	assert.Equal(t, schema.JSON("{}"), item.Attributes)
	assert.Nil(t, item.Extra)

	item.Name = "Laptop"
	item.Specs = schema.JSON(`{"ram_gb":32,"ports":["usb-c","hdmi"]}`)
	require.NoError(t, mgr.Create(ctx, item))
	require.Greater(t, item.ID, int64(0))

	// Get scans SQLite TEXT (including Required specs) and NULL into schema.JSON.
	loaded, err := mgr.Get(ctx, item.ID)
	require.NoError(t, err)
	assert.JSONEq(t, `{"ram_gb":32,"ports":["usb-c","hdmi"]}`, loaded.Specs.String())
	assert.JSONEq(t, `{}`, loaded.Attributes.String())
	assert.Nil(t, loaded.Extra)

	// Direct json.Marshal on the model emits raw JSON, not base64.
	encoded, err := json.Marshal(loaded)
	require.NoError(t, err)
	assert.Contains(t, string(encoded), `"specs":{"ram_gb":32,"ports":["usb-c","hdmi"]}`)
	assert.Contains(t, string(encoded), `"attributes":{}`)
	assert.Contains(t, string(encoded), `"extra":null`)

	// UpdateFields with schema.JSON stores valid TEXT and round-trips.
	require.NoError(t, mgr.UpdateFields(ctx, item.ID, UpdateMap{
		"attributes": schema.JSON(`{"warranty":"2 years"}`),
		"extra":      schema.JSON(`[1,2,3]`),
	}))

	updated, err := mgr.Get(ctx, item.ID)
	require.NoError(t, err)
	assert.JSONEq(t, `{"warranty":"2 years"}`, updated.Attributes.String())
	assert.JSONEq(t, `[1,2,3]`, updated.Extra.String())

	// Filtering with typed ModelField[T, schema.JSON] matches stored TEXT JSON.
	attrField := NewModelField[jsonFieldProduct, schema.JSON]("attributes", "json_field_products")
	qs, err := mgr.Filter(attrField.Eq(schema.JSON(`{"warranty":"2 years"}`)))
	require.NoError(t, err)
	count, err := qs.Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)

	// Clearing optional schema.JSON via nil stores SQL NULL.
	require.NoError(t, mgr.UpdateFields(ctx, item.ID, UpdateMap{"extra": nil}))
	cleared, err := mgr.Get(ctx, item.ID)
	require.NoError(t, err)
	assert.Nil(t, cleared.Extra)
}
