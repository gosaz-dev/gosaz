package orm

import (
	"testing"
	"time"

	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/schema"
	"github.com/stretchr/testify/require"
)

func openMemoryQuerySetDB(t *testing.T, sql string) *db.DB {
	t.Helper()
	database, err := db.NewDBWithDriver("sqlite3", ":memory:")
	require.NoError(t, err)
	database.SetMaxOpenConns(1)
	t.Cleanup(func() { require.NoError(t, database.Close()) })
	_, err = database.ExecContext(t.Context(), sql)
	require.NoError(t, err)
	return database
}

func TestQuerySetOffsetWithoutLimit(t *testing.T) {
	qs, err := NewQuerySet[testModel]("test_table")
	require.NoError(t, err)

	t.Run("PostgreSQL SQL", func(t *testing.T) {
		sql, _, err := qs.OrderBy("id").Offset(1).(*BaseQuerySet[testModel]).buildSQL()
		require.NoError(t, err)
		require.Equal(t, `SELECT * FROM "test_table" ORDER BY "id" ASC OFFSET 1`, sql)
	})
	database := openMemoryQuerySetDB(t, `
		CREATE TABLE test_table (id INTEGER PRIMARY KEY, name TEXT, email TEXT, price REAL, available BOOLEAN);
		INSERT INTO test_table VALUES (1, 'a', '', 0, TRUE), (2, 'b', '', 0, TRUE), (3, 'c', '', 0, TRUE);
	`)
	offset := qs.SetDB(database).OrderBy("id").Offset(1)

	t.Run("SQLite queryset", func(t *testing.T) {
		sql, _, err := offset.(*BaseQuerySet[testModel]).buildSQL()
		require.NoError(t, err)
		require.Equal(t, `SELECT * FROM "test_table" ORDER BY "id" ASC LIMIT -1 OFFSET 1`, sql)
		rows, err := offset.All(t.Context())
		require.NoError(t, err)
		require.Len(t, rows, 2)
		require.Equal(t, int64(2), rows[0].ID)
		require.Equal(t, int64(3), rows[1].ID)
	})
	t.Run("SQLite queryset with explicit limit", func(t *testing.T) {
		rows, err := offset.Limit(1).All(t.Context())
		require.NoError(t, err)
		require.Len(t, rows, 1)
		require.Equal(t, int64(2), rows[0].ID)
	})
	t.Run("SQLite projection", func(t *testing.T) {
		type projection struct {
			ID int64 `db:"id"`
		}
		rows, err := Project[testModel, projection](offset).All(t.Context())
		require.NoError(t, err)
		require.Equal(t, []*projection{{ID: 2}, {ID: 3}}, rows)
	})
}

func TestValuesSelectionResolvesNames(t *testing.T) {
	database := openMemoryQuerySetDB(t, `
		CREATE TABLE test_table (id INTEGER PRIMARY KEY);
		INSERT INTO test_table VALUES (1), (2), (3);
	`)
	base, err := NewQuerySet[testModel]("test_table")
	require.NoError(t, err)
	id := NewField[int64]("id", "test_table")
	qs := base.SetDB(database).Filter(id.Gt(1)).OrderBy("id").
		Annotate(NewExpressionAnnotation("big", id.Gt(2)))

	t.Run("Values annotation", func(t *testing.T) {
		rows, err := qs.Values(id, "big").All(t.Context())
		require.NoError(t, err)
		require.Equal(t, []map[string]any{
			{"id": int64(2), "big": int64(0)},
			{"id": int64(3), "big": int64(1)},
		}, rows)
	})
	t.Run("ValuesList annotation and field in requested order", func(t *testing.T) {
		rows, err := qs.ValuesList("big", id).All(t.Context())
		require.NoError(t, err)
		require.Equal(t, [][]any{{int64(0), int64(2)}, {int64(1), int64(3)}}, rows)
	})
	t.Run("Flat annotation", func(t *testing.T) {
		rows, err := qs.ValuesList("big").Flat(t.Context())
		require.NoError(t, err)
		require.Equal(t, []any{int64(0), int64(1)}, rows)
	})
	t.Run("implicit annotations are appended", func(t *testing.T) {
		row, err := qs.ValuesList(id).First(t.Context())
		require.NoError(t, err)
		require.Equal(t, []any{int64(2), int64(0)}, row)
	})

	for _, name := range []string{"missing_field", "missing_relation__id"} {
		t.Run(name, func(t *testing.T) {
			_, err := qs.Values("id", name).All(t.Context())
			require.ErrorContains(t, err, "invalid values field")
			require.ErrorContains(t, err, name)
			_, err = qs.ValuesList("id", name).All(t.Context())
			require.ErrorContains(t, err, "invalid values field")
			require.ErrorContains(t, err, name)
		})
	}
}

type lookupKindsModel struct{ schema.BaseSchema }

func (lookupKindsModel) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary()),
		schema.TextField("body"),
		schema.EmailField("email"),
		schema.URLField("website"),
		schema.UUIDField("uuid"),
		schema.JSONField("payload"),
		schema.DateField("day"),
		schema.DateTimeField("created_at"),
		schema.TimeField("start_time"),
	}
}

func TestQuerySetLookupsUseGeneratedFieldTypes(t *testing.T) {
	const table = "lookup_kind_records"
	database := openMemoryQuerySetDB(t, `
		CREATE TABLE lookup_kind_records (
			id INTEGER PRIMARY KEY, body TEXT, email TEXT, website TEXT, uuid TEXT,
			payload TEXT, day DATE, created_at DATETIME, start_time TIME
		);
		INSERT INTO lookup_kind_records VALUES
			(1, 'hello world', 'a@example.com', 'https://example.com', 'e59534fc-9fc9-4c7a-b406-46df3ab68a5f',
			 '{}', '2026-01-02', '2026-01-02 12:00:00', '12:00:00'),
			(2, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL);
	`)
	qs, err := NewQuerySet[lookupKindsModel](table)
	require.NoError(t, err)
	qs = qs.SetDB(database)

	cases := []struct {
		name string
		expr Expression
	}{
		{"Text", NewField[string]("body", table).Contains("world")},
		{"Email", NewField[string]("email", table).Eq("a@example.com")},
		{"URL", NewField[string]("website", table).Eq("https://example.com")},
		{"UUID", NewField[string]("uuid", table).Eq("e59534fc-9fc9-4c7a-b406-46df3ab68a5f")},
		{"JSON", NewField[schema.JSON]("payload", table).Eq(schema.JSON("{}"))},
		{"Date", NewField[time.Time]("day", table).IsNotNull()},
		{"DateTime", NewField[time.Time]("created_at", table).Lt(time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC))},
		{"Time", NewField[time.Time]("start_time", table).IsNotNull()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			count, err := qs.Filter(tc.expr).Count(t.Context())
			require.NoError(t, err)
			require.Equal(t, int64(1), count)
		})
	}
}

func TestValuesSelectionResolvesRelatedPaths(t *testing.T) {
	database := openMemoryQuerySetDB(t, `
		CREATE TABLE companies (id INTEGER PRIMARY KEY, name TEXT);
		CREATE TABLE customers (id INTEGER PRIMARY KEY, company_id INTEGER);
		INSERT INTO companies VALUES (2, 'Acme');
		INSERT INTO customers VALUES (1, 2);
	`)
	_, err := GetModelSchema[TestCompany]()
	require.NoError(t, err)
	qs, err := NewQuerySet[TestCustomer]("customers")
	require.NoError(t, err)
	qs = qs.SetDB(database).OrderBy("id")

	rows, err := qs.Values("id", "company__id").All(t.Context())
	require.NoError(t, err)
	require.Equal(t, []map[string]any{{"id": int64(1), "company__id": int64(2)}}, rows)

	_, err = qs.ValuesList("company__missing_field").All(t.Context())
	require.ErrorContains(t, err, "company__missing_field")
}
