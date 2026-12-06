package orm

import (
	"context"
	"database/sql/driver"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type upperText string

func (v upperText) Value() (driver.Value, error) {
	if v == "" {
		return nil, nil
	}
	return strings.ToUpper(string(v)), nil
}

func (v *upperText) Scan(src any) error {
	switch value := src.(type) {
	case string:
		*v = upperText(strings.ToUpper(value))
	case []byte:
		*v = upperText(strings.ToUpper(string(value)))
	case nil:
		*v = ""
	default:
		return fmt.Errorf("cannot scan %T into upperText", src)
	}
	return nil
}

type typedFieldSQLiteModel struct {
	schema.BaseSchema
	ID   int64      `db:"id"`
	Code upperText  `db:"code"`
	Note *upperText `db:"note"`
}

func (typedFieldSQLiteModel) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.TypedField[upperText]("code", "citext", schema.SQLiteType("TEXT"), schema.Required()),
		schema.TypedField[upperText]("note", "citext", schema.SQLiteType("TEXT"), schema.Optional()),
	}
}

func (typedFieldSQLiteModel) Meta() schema.Meta {
	return schema.Meta{TableName: "typed_field_records"}
}

func TestManagerTypedFieldSQLiteRoundTrip(t *testing.T) {
	database, err := db.NewDB(filepath.Join(t.TempDir(), "typed-fields.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })
	_, err = database.Exec(`CREATE TABLE typed_field_records (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		code TEXT NOT NULL,
		note TEXT NULL
	)`)
	require.NoError(t, err)

	manager, err := NewManagerWithDB[typedFieldSQLiteModel]("typed_field_records", database)
	require.NoError(t, err)
	ctx := context.Background()
	note := upperText("first note")
	record := &typedFieldSQLiteModel{Code: upperText("mixed case"), Note: &note}
	require.NoError(t, manager.Create(ctx, record))

	loaded, err := manager.Get(ctx, record.ID)
	require.NoError(t, err)
	assert.Equal(t, upperText("MIXED CASE"), loaded.Code)
	require.NotNil(t, loaded.Note)
	assert.Equal(t, upperText("FIRST NOTE"), *loaded.Note)

	loaded.Code = upperText("updated")
	updatedNote := upperText("second note")
	loaded.Note = &updatedNote
	require.NoError(t, manager.Update(ctx, loaded))

	updated, err := manager.Get(ctx, record.ID)
	require.NoError(t, err)
	assert.Equal(t, upperText("UPDATED"), updated.Code)
	require.NotNil(t, updated.Note)
	assert.Equal(t, upperText("SECOND NOTE"), *updated.Note)

	nilValue := upperText("")
	nullRecord := &typedFieldSQLiteModel{Code: upperText("present"), Note: &nilValue}
	require.NoError(t, manager.Create(ctx, nullRecord))
	var stored any
	require.NoError(t, database.QueryRow(`SELECT note FROM typed_field_records WHERE id = ?`, nullRecord.ID).Scan(&stored))
	assert.Nil(t, stored)

	loadedNull, err := manager.Get(ctx, nullRecord.ID)
	require.NoError(t, err)
	assert.Nil(t, loadedNull.Note)
}
