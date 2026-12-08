package core

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/orm"
	"github.com/gosaz-dev/gosaz/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type decodeSchemaTestItem struct {
	schema.BaseSchema
	ID           int64     `db:"id" json:"id"`
	Secret       string    `db:"secret" json:"-"`
	PrivateValue string    `db:"private_value" json:"credential"`
	FirstName    string    `db:"first_name"`
	ScheduledAt  time.Time `db:"scheduled_at" json:"scheduled_at"`
	Notes        string    `db:"notes" json:"notes"`
}

func (decodeSchemaTestItem) Meta() schema.Meta {
	return schema.Meta{TableName: "decode_schema_test_items"}
}

func (decodeSchemaTestItem) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("secret"),
		schema.StringField("private_value"),
		schema.StringField("first_name"),
		schema.DateTimeField("scheduled_at"),
		schema.StringField("notes"),
	}
}

func setupDecodeSchemaDB(t *testing.T, cfg *Config[decodeSchemaTestItem]) (*Admin[decodeSchemaTestItem], *orm.Manager[decodeSchemaTestItem]) {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "decode_schema.sqlite")
	database, err := db.NewDB(dbPath)
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	_, err = database.Exec(`
		CREATE TABLE decode_schema_test_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			secret TEXT,
			private_value TEXT,
			first_name TEXT,
			scheduled_at DATETIME,
			notes TEXT
		);
	`)
	require.NoError(t, err)

	manager, err := orm.NewManagerWithDB[decodeSchemaTestItem]("decode_schema_test_items", database)
	require.NoError(t, err)

	adm, err := NewAdmin[decodeSchemaTestItem](decodeSchemaTestItem{}, manager, cfg)
	require.NoError(t, err)

	return adm, manager
}

func TestCreateObjectDecodesFieldsBySchemaName(t *testing.T) {
	ctx := context.Background()

	var (
		calls   int
		gotNew  bool
		gotCopy decodeSchemaTestItem
	)

	cfg := &Config[decodeSchemaTestItem]{
		SaveModel: func(ctx context.Context, adm *Admin[decodeSchemaTestItem], instance *decodeSchemaTestItem, isNew bool) error {
			calls++
			gotNew = isNew
			gotCopy = *instance
			return adm.Manager().Create(ctx, instance)
		},
	}

	adm, manager := setupDecodeSchemaDB(t, cfg)
	expectedTime := time.Date(2026, 5, 1, 14, 30, 0, 0, time.UTC)

	createdAny, err := adm.CreateObject(ctx, map[string]interface{}{
		"secret":        "top-secret",
		"private_value": "cred-123",
		"first_name":    "Ada",
		"scheduled_at":  "2026-05-01T14:30:00Z",
		"notes":         "initial note",
	})
	require.NoError(t, err)

	assert.Equal(t, 1, calls)
	assert.True(t, gotNew)
	assert.Equal(t, "top-secret", gotCopy.Secret)
	assert.Equal(t, "cred-123", gotCopy.PrivateValue)
	assert.Equal(t, "Ada", gotCopy.FirstName)
	assert.True(t, expectedTime.Equal(gotCopy.ScheduledAt), "expected %v, got %v", expectedTime, gotCopy.ScheduledAt)
	assert.Equal(t, "initial note", gotCopy.Notes)

	created, ok := createdAny.(*decodeSchemaTestItem)
	require.True(t, ok)

	stored, err := manager.Get(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, "top-secret", stored.Secret)
	assert.Equal(t, "cred-123", stored.PrivateValue)
	assert.Equal(t, "Ada", stored.FirstName)
	assert.True(t, expectedTime.Equal(stored.ScheduledAt), "expected %v, got %v", expectedTime, stored.ScheduledAt)
	assert.Equal(t, "initial note", stored.Notes)
}

func TestUpdateObjectWithSaveModelDecodesFieldsBySchemaName(t *testing.T) {
	ctx := context.Background()

	var (
		calls   int
		gotNew  bool
		gotCopy decodeSchemaTestItem
	)

	cfg := &Config[decodeSchemaTestItem]{
		SaveModel: func(ctx context.Context, adm *Admin[decodeSchemaTestItem], instance *decodeSchemaTestItem, isNew bool) error {
			calls++
			gotNew = isNew
			gotCopy = *instance
			return adm.Manager().Update(ctx, instance)
		},
	}

	adm, manager := setupDecodeSchemaDB(t, cfg)

	initial := &decodeSchemaTestItem{
		Secret:       "old-secret",
		PrivateValue: "old-cred",
		FirstName:    "Alan",
		ScheduledAt:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		Notes:        "existing note",
	}
	require.NoError(t, manager.Create(ctx, initial))

	expectedTime := time.Date(2026, 6, 15, 9, 0, 0, 0, time.UTC)

	updatedAny, err := adm.UpdateObject(ctx, initial.ID, map[string]interface{}{
		"secret":        "rotated-secret",
		"private_value": "cred-456",
		"first_name":    "Grace",
		"scheduled_at":  "2026-06-15T09:00:00Z",
		"notes":         nil,
	})
	require.NoError(t, err)

	assert.Equal(t, 1, calls)
	assert.False(t, gotNew)
	assert.Equal(t, "rotated-secret", gotCopy.Secret)
	assert.Equal(t, "cred-456", gotCopy.PrivateValue)
	assert.Equal(t, "Grace", gotCopy.FirstName)
	assert.True(t, expectedTime.Equal(gotCopy.ScheduledAt), "expected %v, got %v", expectedTime, gotCopy.ScheduledAt)
	assert.Equal(t, "", gotCopy.Notes, "explicit nil must clear existing field value")

	updated, ok := updatedAny.(*decodeSchemaTestItem)
	require.True(t, ok)
	assert.Equal(t, "rotated-secret", updated.Secret)
	assert.Equal(t, "cred-456", updated.PrivateValue)
	assert.Equal(t, "Grace", updated.FirstName)
	assert.True(t, expectedTime.Equal(updated.ScheduledAt), "expected %v, got %v", expectedTime, updated.ScheduledAt)
	assert.Equal(t, "", updated.Notes)

	stored, err := manager.Get(ctx, initial.ID)
	require.NoError(t, err)
	assert.Equal(t, "rotated-secret", stored.Secret)
	assert.Equal(t, "cred-456", stored.PrivateValue)
	assert.Equal(t, "Grace", stored.FirstName)
	assert.True(t, expectedTime.Equal(stored.ScheduledAt), "expected %v, got %v", expectedTime, stored.ScheduledAt)
	assert.Equal(t, "", stored.Notes)
}

func TestCreateObjectWithoutSaveModelDecodesFieldsBySchemaName(t *testing.T) {
	ctx := context.Background()
	adm, manager := setupDecodeSchemaDB(t, nil)
	expectedTime := time.Date(2026, 7, 4, 12, 0, 0, 0, time.UTC)

	createdAny, err := adm.CreateObject(ctx, map[string]interface{}{
		"secret":        "direct-secret",
		"private_value": "cred-789",
		"first_name":    "Linus",
		"scheduled_at":  "2026-07-04T12:00:00Z",
		"notes":         "direct note",
	})
	require.NoError(t, err)

	created, ok := createdAny.(*decodeSchemaTestItem)
	require.True(t, ok)

	stored, err := manager.Get(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, "direct-secret", stored.Secret)
	assert.Equal(t, "cred-789", stored.PrivateValue)
	assert.Equal(t, "Linus", stored.FirstName)
	assert.True(t, expectedTime.Equal(stored.ScheduledAt), "expected %v, got %v", expectedTime, stored.ScheduledAt)
	assert.Equal(t, "direct note", stored.Notes)
}

type decodeSchemaMissingFieldItem struct {
	schema.BaseSchema
	ID int64 `db:"id" json:"id"`
}

func (decodeSchemaMissingFieldItem) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("ghost_field"),
	}
}

func TestDecodeSchemaFieldsErrorsAndNilSchemaFallback(t *testing.T) {
	adm, err := NewAdmin[decodeSchemaMissingFieldItem](decodeSchemaMissingFieldItem{}, nil, nil)
	require.NoError(t, err)

	var missing decodeSchemaMissingFieldItem
	err = adm.decodeSchemaFields(map[string]interface{}{"ghost_field": "x"}, &missing)
	require.Error(t, err)
	assert.Contains(t, err.Error(), `admin: field "ghost_field" has no matching struct field`)

	err = adm.decodeSchemaFields(map[string]interface{}{"unknown_key": "x"}, &missing)
	require.Error(t, err)
	assert.Contains(t, err.Error(), `admin: field "unknown_key" has no matching struct field`)

	// Nil schema keeps legacy decodeData behavior.
	type plainModel struct {
		Name string `json:"name"`
	}
	plainAdmin := &Admin[plainModel]{}
	var plain plainModel
	require.NoError(t, plainAdmin.decodeSchemaFields(map[string]interface{}{"name": "fallback"}, &plain))
	assert.Equal(t, "fallback", plain.Name)
}
