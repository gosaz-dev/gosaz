package core

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/orm"
	"github.com/gosaz-dev/gosaz/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type adminJSONProduct struct {
	schema.BaseSchema
	ID         int64       `db:"id" json:"id"`
	Name       string      `db:"name" json:"name"`
	Specs      schema.JSON `db:"specs" json:"specs"`
	Attributes schema.JSON `db:"attributes" json:"attributes"`
}

func (adminJSONProduct) Meta() schema.Meta { return schema.Meta{TableName: "admin_json_products"} }

func (adminJSONProduct) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("name", schema.Required()),
		schema.JSONField("specs", schema.Required()),
		schema.JSONField("attributes", schema.Optional(), schema.Default("{}")),
	}
}

type adminLegacyBytesJSONProduct struct {
	schema.BaseSchema
	ID         int64  `db:"id" json:"id"`
	Name       string `db:"name" json:"name"`
	Attributes []byte `db:"attributes" json:"attributes"`
}

func (adminLegacyBytesJSONProduct) Meta() schema.Meta {
	return schema.Meta{TableName: "admin_legacy_json_products"}
}

func (adminLegacyBytesJSONProduct) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("name", schema.Required()),
		schema.JSONField("attributes", schema.Optional()),
	}
}

func TestAdminCreateAndUpdateJSONField_SchemaJSON(t *testing.T) {
	database, err := db.NewDB(filepath.Join(t.TempDir(), "admin_json.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	_, err = database.Exec(`CREATE TABLE admin_json_products (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		specs TEXT NOT NULL,
		attributes TEXT DEFAULT '{}'
	)`)
	require.NoError(t, err)

	manager, err := orm.NewManagerWithDB[adminJSONProduct]("admin_json_products", database)
	require.NoError(t, err)
	admin, err := NewAdmin[adminJSONProduct](adminJSONProduct{}, manager, &Config[adminJSONProduct]{
		HistoryManager: NewMemoryHistoryManager(),
	})
	require.NoError(t, err)
	ctx := context.Background()

	// Create with empty JSON object {} on Required JSONField and structured object on optional field.
	created, err := admin.CreateObject(ctx, map[string]interface{}{
		"name":       "Desk",
		"specs":      map[string]interface{}{},
		"attributes": map[string]interface{}{"warranty": "2 years", "tags": []interface{}{"office"}},
	})
	require.NoError(t, err)
	product := created.(*adminJSONProduct)
	assert.JSONEq(t, `{}`, product.Specs.String())
	assert.JSONEq(t, `{"warranty":"2 years","tags":["office"]}`, product.Attributes.String())

	// Update without SaveModel (UpdateFields path) with structured JSON.
	updated, err := admin.UpdateObject(ctx, product.ID, map[string]interface{}{
		"attributes": map[string]interface{}{"warranty": "3 years"},
	})
	require.NoError(t, err)
	assert.JSONEq(t, `{"warranty":"3 years"}`, updated.(*adminJSONProduct).Attributes.String())

	// History change diff stores structured JSON objects, not base64 strings.
	history, err := admin.GetHistory(ctx, strconv.FormatInt(product.ID, 10))
	require.NoError(t, err)
	require.NotEmpty(t, history)
	var diff map[string]map[string]interface{}
	require.NoError(t, json.Unmarshal([]byte(history[0].ChangeStats), &diff))
	assert.Equal(t, map[string]interface{}{"warranty": "2 years", "tags": []interface{}{"office"}}, diff["attributes"]["old"])
	assert.Equal(t, map[string]interface{}{"warranty": "3 years"}, diff["attributes"]["new"])

	// Update via SaveModel path also decodes structured JSON cleanly.
	saveModelCalled := false
	adminWithHook, err := NewAdmin[adminJSONProduct](adminJSONProduct{}, manager, &Config[adminJSONProduct]{
		SaveModel: func(ctx context.Context, a *Admin[adminJSONProduct], instance *adminJSONProduct, isNew bool) error {
			saveModelCalled = true
			return a.manager.Update(ctx, instance)
		},
	})
	require.NoError(t, err)
	updatedHook, err := adminWithHook.UpdateObject(ctx, product.ID, map[string]interface{}{
		"specs": []interface{}{"v1", "v2"},
	})
	require.NoError(t, err)
	assert.True(t, saveModelCalled)
	assert.JSONEq(t, `["v1","v2"]`, updatedHook.(*adminJSONProduct).Specs.String())

	// Clearing an optional JSONField with nil writes SQL NULL.
	cleared, err := admin.UpdateObject(ctx, product.ID, map[string]interface{}{"attributes": nil})
	require.NoError(t, err)
	assert.Nil(t, cleared.(*adminJSONProduct).Attributes)
}

func TestAdminCreateAndUpdateJSONField_LegacyBytes(t *testing.T) {
	database, err := db.NewDB(filepath.Join(t.TempDir(), "admin_legacy_json.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	_, err = database.Exec(`CREATE TABLE admin_legacy_json_products (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		attributes TEXT
	)`)
	require.NoError(t, err)

	manager, err := orm.NewManagerWithDB[adminLegacyBytesJSONProduct]("admin_legacy_json_products", database)
	require.NoError(t, err)
	admin, err := NewAdmin[adminLegacyBytesJSONProduct](adminLegacyBytesJSONProduct{}, manager, &Config[adminLegacyBytesJSONProduct]{
		HistoryManager: NewMemoryHistoryManager(),
	})
	require.NoError(t, err)
	ctx := context.Background()

	created, err := admin.CreateObject(ctx, map[string]interface{}{
		"name":       "Legacy",
		"attributes": map[string]interface{}{"color": "blue"},
	})
	require.NoError(t, err)
	item := created.(*adminLegacyBytesJSONProduct)
	assert.JSONEq(t, `{"color":"blue"}`, string(item.Attributes))

	updated, err := admin.UpdateObject(ctx, item.ID, map[string]interface{}{
		"attributes": map[string]interface{}{"color": "green"},
	})
	require.NoError(t, err)
	assert.JSONEq(t, `{"color":"green"}`, string(updated.(*adminLegacyBytesJSONProduct).Attributes))

	history, err := admin.GetHistory(ctx, strconv.FormatInt(item.ID, 10))
	require.NoError(t, err)
	require.NotEmpty(t, history)
	var diff map[string]map[string]interface{}
	require.NoError(t, json.Unmarshal([]byte(history[0].ChangeStats), &diff))
	assert.Equal(t, map[string]interface{}{"color": "blue"}, diff["attributes"]["old"])
	assert.Equal(t, map[string]interface{}{"color": "green"}, diff["attributes"]["new"])
}

func TestBuildFieldsMetadata_JSONDefaultEmitsRawJSON(t *testing.T) {
	fields, err := buildFieldsMetadata(adminJSONProduct{})
	require.NoError(t, err)

	byName := make(map[string]FieldMetadata, len(fields))
	for _, f := range fields {
		byName[f.Name] = f
	}

	raw, err := json.Marshal(byName["attributes"])
	require.NoError(t, err)
	var decoded map[string]interface{}
	require.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, map[string]interface{}{}, decoded["default_value"])
}
