package orm

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func openTypedFieldTestDB(t *testing.T, ddl ...string) *db.DB {
	t.Helper()
	database, err := db.NewDB(filepath.Join(t.TempDir(), "typed-runtime.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })
	for _, statement := range ddl {
		_, err = database.Exec(statement)
		require.NoError(t, err)
	}
	return database
}

func TestOptionalTypedFieldFiltersAndUpdatesWithPointerValues(t *testing.T) {
	database := openTypedFieldTestDB(t, `CREATE TABLE typed_field_records (
		id INTEGER PRIMARY KEY AUTOINCREMENT, code TEXT NOT NULL, note TEXT NULL)`)
	manager, err := NewManagerWithDB[typedFieldSQLiteModel]("typed_field_records", database)
	require.NoError(t, err)
	ctx := context.Background()

	note := upperText("hello")
	record := &typedFieldSQLiteModel{Code: "a", Note: &note}
	require.NoError(t, manager.Create(ctx, record))
	require.NoError(t, manager.Create(ctx, &typedFieldSQLiteModel{Code: "b"}))

	fieldInfo := mustModelSchema[typedFieldSQLiteModel](t).GetField("note")
	require.NotNil(t, fieldInfo)
	assert.Equal(t, "*orm.upperText", fieldInfo.Type.String())

	noteField := NewField[*upperText]("note", "typed_field_records")
	count, err := manager.QuerySet().Filter(noteField.IsNull()).Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)

	builder, err := NewUpdateBuilderFromQuerySet(manager.QuerySet().Filter(NewField[int64]("id", "typed_field_records").Eq(record.ID)))
	require.NoError(t, err)
	updated := upperText("changed")
	_, err = builder.Set("note", &updated).Execute(ctx)
	require.NoError(t, err)
	loaded, err := manager.Get(ctx, record.ID)
	require.NoError(t, err)
	require.NotNil(t, loaded.Note)
	assert.Equal(t, upperText("CHANGED"), *loaded.Note)

	builder, err = NewUpdateBuilderFromQuerySet(manager.QuerySet().Filter(NewField[int64]("id", "typed_field_records").Eq(record.ID)))
	require.NoError(t, err)
	_, err = builder.Set("note", nil).Execute(ctx)
	require.NoError(t, err)
	loaded, err = manager.Get(ctx, record.ID)
	require.NoError(t, err)
	assert.Nil(t, loaded.Note)
}

// strictScanner rejects NULL. It is not a TypedField, so loading must use
// the ordinary optional-field path, which tolerates NULL.
type strictScanner string

func (s *strictScanner) Scan(src any) error {
	if src == nil {
		return errors.New("strictScanner cannot scan NULL")
	}
	*s = strictScanner(fmt.Sprint(src))
	return nil
}

type plainScannerModel struct {
	schema.BaseSchema
	ID  int64         `db:"id"`
	Tag strictScanner `db:"tag"`
}

func (plainScannerModel) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("tag"),
	}
}

func (plainScannerModel) Meta() schema.Meta { return schema.Meta{TableName: "plain_scanner_records"} }

func TestNonCustomScannerFieldKeepsOrdinaryNullHandling(t *testing.T) {
	database := openTypedFieldTestDB(t,
		`CREATE TABLE plain_scanner_records (id INTEGER PRIMARY KEY AUTOINCREMENT, tag TEXT NULL)`,
		`INSERT INTO plain_scanner_records (tag) VALUES (NULL)`)
	manager, err := NewManagerWithDB[plainScannerModel]("plain_scanner_records", database)
	require.NoError(t, err)

	loaded, err := manager.Get(context.Background(), 1)
	require.NoError(t, err)
	assert.Equal(t, strictScanner(""), loaded.Tag)
}

// nullAware records whether Scan saw NULL.
type nullAware struct {
	Null bool
	Text string
}

func (n nullAware) Value() (driver.Value, error) {
	if n.Null {
		return nil, nil
	}
	return n.Text, nil
}

func (n *nullAware) Scan(src any) error {
	*n = nullAware{Null: src == nil}
	if src != nil {
		n.Text = fmt.Sprint(src)
	}
	return nil
}

type typedRelatedAuthor struct {
	schema.BaseSchema
	ID    int64     `db:"id"`
	Badge nullAware `db:"badge"`
}

func (typedRelatedAuthor) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.TypedField[nullAware]("badge", "text", schema.Required()),
	}
}

func (typedRelatedAuthor) Meta() schema.Meta { return schema.Meta{TableName: "typed_related_authors"} }

type typedRelatedPost struct {
	schema.BaseSchema
	ID       int64               `db:"id"`
	AuthorID int64               `db:"author_id"`
	Author   *typedRelatedAuthor `db:"author"`
}

func (typedRelatedPost) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.Int64Field("author_id"),
	}
}

func (typedRelatedPost) Relations() []schema.Relation {
	return []schema.Relation{schema.ForeignKeyField("Author", "typedRelatedAuthor")}
}

func (typedRelatedPost) Meta() schema.Meta { return schema.Meta{TableName: "typed_related_posts"} }

func TestSelectRelatedScansNullCustomColumnLikeDirectLoad(t *testing.T) {
	database := openTypedFieldTestDB(t,
		`CREATE TABLE typed_related_authors (id INTEGER PRIMARY KEY AUTOINCREMENT, badge TEXT NULL)`,
		`CREATE TABLE typed_related_posts (id INTEGER PRIMARY KEY AUTOINCREMENT, author_id INTEGER NULL)`,
		`INSERT INTO typed_related_authors (badge) VALUES (NULL)`,
		`INSERT INTO typed_related_posts (author_id) VALUES (1)`)
	ctx := context.Background()
	authors, err := NewManagerWithDB[typedRelatedAuthor]("typed_related_authors", database)
	require.NoError(t, err)
	direct, err := authors.Get(ctx, 1)
	require.NoError(t, err)
	require.True(t, direct.Badge.Null, "direct load scans NULL into the custom type")

	posts, err := NewManagerWithDB[typedRelatedPost]("typed_related_posts", database)
	require.NoError(t, err)
	rows, err := posts.SelectRelated("Author").All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.NotNil(t, rows[0].Author)
	assert.True(t, rows[0].Author.Badge.Null, "related load must scan NULL the same way")
}

var countingValueCalls atomic.Int64

// countingValue counts Value() calls; nil marks a value that converts to NULL.
type countingValue struct{ Text *string }

func (c countingValue) Value() (driver.Value, error) {
	countingValueCalls.Add(1)
	if c.Text == nil {
		return nil, nil
	}
	return *c.Text, nil
}

func (c *countingValue) Scan(src any) error {
	if src == nil {
		c.Text = nil
		return nil
	}
	text := fmt.Sprint(src)
	c.Text = &text
	return nil
}

type countingValueModel struct {
	schema.BaseSchema
	ID    int64         `db:"id"`
	Label countingValue `db:"label"`
}

func (countingValueModel) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.TypedField[countingValue]("label", "text", schema.Required()),
	}
}

func (countingValueModel) Meta() schema.Meta { return schema.Meta{TableName: "counting_value_records"} }

func TestCreateConvertsCustomValueOnceAndWritesNullConversions(t *testing.T) {
	database := openTypedFieldTestDB(t, `CREATE TABLE counting_value_records (
		id INTEGER PRIMARY KEY AUTOINCREMENT, label TEXT NULL DEFAULT 'column default')`)
	manager, err := NewManagerWithDB[countingValueModel]("counting_value_records", database)
	require.NoError(t, err)
	ctx := context.Background()

	text := "written"
	countingValueCalls.Store(0)
	require.NoError(t, manager.Create(ctx, &countingValueModel{Label: countingValue{Text: &text}}))
	assert.Equal(t, int64(1), countingValueCalls.Load(), "Value() must run once per write")

	nullRecord := &countingValueModel{}
	require.NoError(t, manager.Create(ctx, nullRecord))
	var stored any
	require.NoError(t, database.QueryRow(`SELECT label FROM counting_value_records WHERE id = ?`, nullRecord.ID).Scan(&stored))
	assert.Nil(t, stored, "a value converting to NULL is written as NULL, not left to the column default")
}

func mustModelSchema[T any](t *testing.T) *ModelSchema {
	t.Helper()
	modelSchema, err := GetModelSchema[T]()
	require.NoError(t, err)
	return modelSchema
}
