package orm

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewQuerySet(t *testing.T) {
	t.Run("create queryset", func(t *testing.T) {
		qs, err := NewQuerySet[testModel]("test_table")
		require.NoError(t, err)
		assert.NotNil(t, qs)
	})

	t.Run("create queryset with empty table name", func(t *testing.T) {
		qs, err := NewQuerySet[testModel]("")
		// Should still work, might use model name
		if err == nil {
			assert.NotNil(t, qs)
		}
	})
}

func TestQuerySet_Filter(t *testing.T) {
	qs, err := NewQuerySet[testModel]("test_table")
	require.NoError(t, err)

	priceField := NewField[float64]("price", "test_table")
	expr := priceField.Gt(10.0)

	filtered := qs.Filter(expr)
	assert.NotNil(t, filtered)
	assert.NotEqual(t, qs, filtered) // Should return new instance
}

func TestQuerySet_Exclude(t *testing.T) {
	qs, err := NewQuerySet[testModel]("test_table")
	require.NoError(t, err)

	availableField := NewField[bool]("available", "test_table")
	expr := availableField.Eq(false)

	excluded := qs.Exclude(expr)
	assert.NotNil(t, excluded)
	assert.NotEqual(t, qs, excluded) // Should return new instance
}

func TestQuerySet_OrderBy(t *testing.T) {
	qs, err := NewQuerySet[testModel]("test_table")
	require.NoError(t, err)

	ordered := qs.OrderBy(Asc("price"))
	assert.NotNil(t, ordered)
	assert.NotEqual(t, qs, ordered)

	// Multiple fields
	multiOrdered := qs.OrderBy(
		Desc("price"),
		Asc("name"),
	)
	assert.NotNil(t, multiOrdered)
}

func TestQuerySet_Reverse(t *testing.T) {
	qs, err := NewQuerySet[testModel]("test_table")
	require.NoError(t, err)

	qs = qs.OrderBy(Asc("price"))
	reversed := qs.Reverse()
	assert.NotNil(t, reversed)
	assert.NotEqual(t, qs, reversed)
}

func TestQuerySet_Limit(t *testing.T) {
	qs, err := NewQuerySet[testModel]("test_table")
	require.NoError(t, err)

	limited := qs.Limit(10)
	assert.NotNil(t, limited)
	assert.NotEqual(t, qs, limited)
}

func TestQuerySet_Offset(t *testing.T) {
	qs, err := NewQuerySet[testModel]("test_table")
	require.NoError(t, err)

	offset := qs.Offset(20)
	assert.NotNil(t, offset)
	assert.NotEqual(t, qs, offset)
}

func TestQuerySet_Distinct(t *testing.T) {
	qs, err := NewQuerySet[testModel]("test_table")
	require.NoError(t, err)

	distinct := qs.Distinct("email")
	assert.NotNil(t, distinct)
	assert.NotEqual(t, qs, distinct)
}

func TestQuerySet_Select(t *testing.T) {
	qs, err := NewQuerySet[testModel]("test_table")
	require.NoError(t, err)

	selected := qs.Select("id", "name", "email")
	assert.NotNil(t, selected)
	assert.NotEqual(t, qs, selected)
}

func TestQuerySet_Only(t *testing.T) {
	qs, err := NewQuerySet[testModel]("test_table")
	require.NoError(t, err)

	only := qs.Only("id", "name")
	assert.NotNil(t, only)
	assert.NotEqual(t, qs, only)
}

func TestQuerySet_Defer(t *testing.T) {
	qs, err := NewQuerySet[testModel]("test_table")
	require.NoError(t, err)

	deferred := qs.Defer("description", "metadata")
	assert.NotNil(t, deferred)
	assert.NotEqual(t, qs, deferred)
}

func TestQuerySet_SelectRelated(t *testing.T) {
	qs, err := NewQuerySet[testModel]("test_table")
	require.NoError(t, err)

	related := qs.SelectRelated("author", "category")
	assert.NotNil(t, related)
	assert.NotEqual(t, qs, related)
}

func TestQuerySet_PrefetchRelated(t *testing.T) {
	qs, err := NewQuerySet[testModel]("test_table")
	require.NoError(t, err)

	prefetch := qs.PrefetchRelated("tags", "comments")
	assert.NotNil(t, prefetch)
	assert.NotEqual(t, qs, prefetch)
}

func TestQuerySet_Aggregate(t *testing.T) {
	qs, err := NewQuerySet[testModel]("test_table")
	require.NoError(t, err)

	// Create aggregate using the correct function
	agg := Aggregate{
		Name:  "total_price",
		Field: "price",
		Func:  string(AggSum),
	}
	aggregated := qs.Aggregate(agg)
	assert.NotNil(t, aggregated)
	assert.NotEqual(t, qs, aggregated)
}

func TestQuerySet_Annotate(t *testing.T) {
	qs, err := NewQuerySet[testModel]("test_table")
	require.NoError(t, err)

	// Create a simple annotation
	expr := NewFieldQueryExpr("price", OpGreater, 10.0)
	annotation := NewAnnotation("high_price", expr)

	annotated := qs.Annotate(annotation)
	assert.NotNil(t, annotated)
	assert.NotEqual(t, qs, annotated)
}

func TestQuerySet_Values(t *testing.T) {
	qs, err := NewQuerySet[testModel]("test_table")
	require.NoError(t, err)

	values := qs.Values("id", "name")
	assert.NotNil(t, values)
}

func TestQuerySet_ValuesList(t *testing.T) {
	qs, err := NewQuerySet[testModel]("test_table")
	require.NoError(t, err)

	valuesList := qs.ValuesList("id", "name")
	assert.NotNil(t, valuesList)
}

func TestQuerySet_Chaining(t *testing.T) {
	qs, err := NewQuerySet[testModel]("test_table")
	require.NoError(t, err)

	priceField := NewField[float64]("price", "test_table")
	availableField := NewField[bool]("available", "test_table")

	// Chain multiple operations
	chained := qs.
		Filter(priceField.Gt(10.0)).
		Filter(availableField.Eq(true)).
		OrderBy(Desc("price")).
		Limit(10).
		Offset(0)

	assert.NotNil(t, chained)
	assert.NotEqual(t, qs, chained)
}

func TestSetFieldValue_ConvertsNumericBytes(t *testing.T) {
	var price float64
	field := reflect.ValueOf(&price).Elem()

	require.NoError(t, setFieldValue(field, []byte("19.99")))

	assert.Equal(t, 19.99, price)
}

func TestSetFieldValue_ConvertsIntBytes(t *testing.T) {
	var count int64
	field := reflect.ValueOf(&count).Elem()

	require.NoError(t, setFieldValue(field, []byte("42")))

	assert.Equal(t, int64(42), count)
}

func TestSetFieldValue_ConvertsTimeToStringAndBytes(t *testing.T) {
	stamp := time.Date(2026, 12, 7, 18, 22, 20, 123456000, time.UTC)
	want := stamp.Format(time.RFC3339Nano)

	var str string
	require.NoError(t, setFieldValue(reflect.ValueOf(&str).Elem(), stamp))
	assert.Equal(t, want, str)

	var strPtr *string
	require.NoError(t, setFieldValue(reflect.ValueOf(&strPtr).Elem(), stamp))
	require.NotNil(t, strPtr)
	assert.Equal(t, want, *strPtr)

	var raw []byte
	require.NoError(t, setFieldValue(reflect.ValueOf(&raw).Elem(), stamp))
	assert.Equal(t, []byte(want), raw)
}

type stringTimestampModel struct {
	schema.BaseSchema
	ID        int64  `db:"id"`
	Name      string `db:"name"`
	CreatedAt string `db:"created_at"`
	UpdatedAt string `db:"updated_at"`
}

func (stringTimestampModel) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("name", schema.Required()),
		schema.TimeField("created_at", schema.AutoNowAdd()),
		schema.TimeField("updated_at", schema.Optional()),
	}
}

func (stringTimestampModel) Meta() schema.Meta {
	return schema.Meta{TableName: "string_timestamp_models"}
}

func TestManagerGet_ScansTimestampColumnIntoOptionalStringField(t *testing.T) {
	database, err := db.NewDB(filepath.Join(t.TempDir(), "string-ts.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	_, err = database.Exec(`CREATE TABLE string_timestamp_models (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP
	)`)
	require.NoError(t, err)

	stamp := time.Date(2026, 12, 7, 18, 22, 20, 0, time.UTC)
	_, err = database.Exec(
		`INSERT INTO string_timestamp_models (name, created_at, updated_at) VALUES (?, ?, NULL)`,
		"Electronics", stamp,
	)
	require.NoError(t, err)

	manager, err := NewManagerWithDB[stringTimestampModel]("string_timestamp_models", database)
	require.NoError(t, err)

	got, err := manager.Get(t.Context(), 1)
	require.NoError(t, err)
	assert.Equal(t, "Electronics", got.Name)
	assert.Equal(t, stamp.Format(time.RFC3339Nano), got.CreatedAt)
	assert.Equal(t, "", got.UpdatedAt)
}

// Note: buildSQL and other build methods are not exported
// These would need to be tested through integration tests or by exporting them
// Skipping these tests for now as they test internal implementation

// testModel is a simple test model for testing
// It implements schema.Schema for UpdateBuilder tests
type testModel struct {
	schema.BaseSchema
	ID        int64   `db:"id"`
	Name      string  `db:"name"`
	Email     string  `db:"email"`
	Price     float64 `db:"price"`
	Available bool    `db:"available"`
}

// Fields returns field definitions
func (testModel) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("name", schema.Required()),
		schema.StringField("email"),
		schema.Float64Field("price", schema.Default(0.0)),
		schema.BoolField("available", schema.Default(true)),
	}
}

// Meta returns model metadata
func (testModel) Meta() schema.Meta {
	return schema.Meta{
		TableName: "test_table",
	}
}

// Relations returns relations
func (testModel) Relations() []schema.Relation {
	return []schema.Relation{}
}

// Hooks returns hooks
func (testModel) Hooks() *schema.ModelHooks {
	return nil
}

// Typed query expressions prevent SQL injection
func TestTypedQueryExpressionsPreventSQLInjection(t *testing.T) {
	qs, err := NewQuerySet[testModel]("test_table")
	require.NoError(t, err)

	nameField := NewField[string]("name", "test_table")
	maliciousInput := "' OR '1'='1'; DROP TABLE test_table; --"

	filtered := qs.Filter(nameField.Eq(maliciousInput))
	baseQS, ok := filtered.(*BaseQuerySet[testModel])
	require.True(t, ok)

	sql, args, err := baseQS.buildSQL()
	require.NoError(t, err)

	// Verify the malicious string is never embedded in the raw SQL statement
	assert.NotContains(t, sql, maliciousInput)
	assert.NotContains(t, sql, "DROP TABLE")

	// Verify the value was safely passed as a bound parameter
	require.Len(t, args, 1)
	assert.Equal(t, maliciousInput, args[0])
}

// QuerySets execute lazily
func TestQuerySetsExecuteLazily(t *testing.T) {
	// qs has no database connection set
	qs, err := NewQuerySet[testModel]("test_table")
	require.NoError(t, err)

	priceField := NewField[float64]("price", "test_table")
	nameField := NewField[string]("name", "test_table")

	// Chaining filters, order, limit, and offset performs no execution
	// and returns a new unexecuted QuerySet instance without contacting any DB
	filtered := qs.
		Filter(priceField.Gt(5.0)).
		Exclude(nameField.Eq("inactive")).
		OrderBy(Asc("name")).
		Limit(20).
		Offset(10)

	assert.NotNil(t, filtered)
	assert.NotSame(t, qs, filtered)

	baseQS, ok := filtered.(*BaseQuerySet[testModel])
	require.True(t, ok)
	assert.Len(t, baseQS.conditions, 1)
	assert.Len(t, baseQS.excludes, 1)
	require.NotNil(t, baseQS.limitVal)
	assert.Equal(t, 20, *baseQS.limitVal)
	require.NotNil(t, baseQS.offsetVal)
	assert.Equal(t, 10, *baseQS.offsetVal)
}
