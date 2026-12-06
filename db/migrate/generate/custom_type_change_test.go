package generate

import (
	"testing"

	generator "github.com/gosaz-dev/gosaz/codegen"
	"github.com/gosaz-dev/gosaz/db/migrate/core"
	"github.com/gosaz-dev/gosaz/db/migrate/parse"
	"github.com/gosaz-dev/gosaz/db/migrate/sql"
	"github.com/stretchr/testify/require"
)

func TestDetectorRequiresHandwrittenCastForCustomTypeChange(t *testing.T) {
	previous := renameModel("posts", generator.FieldDefinition{
		Name: "body",
		Type: "String",
		Options: map[string]interface{}{
			core.SQLTypeOption: "CITEXT",
		},
	})
	current := renameModel("posts", generator.FieldDefinition{Name: "body", Type: "TextField"})

	_, err := (&Detector{driver: core.DriverPostgreSQL}).DetectChangesWithOptions(current, previous, GenerateOptions{})
	require.EqualError(t, err, "custom column type change posts.body: CITEXT -> TEXT needs a handwritten USING cast; write it in a SQL migration (saz makemigrations <name> --empty) and re-run")
}

func TestDetectorAllowsBuiltInTypeChange(t *testing.T) {
	previous := renameModel("posts", generator.FieldDefinition{Name: "body", Type: "StringField"})
	current := renameModel("posts", generator.FieldDefinition{Name: "body", Type: "Int64Field"})

	changes, err := (&Detector{driver: core.DriverPostgreSQL}).DetectChangesWithOptions(current, previous, GenerateOptions{})
	require.NoError(t, err)
	require.Len(t, changes, 1)
	require.IsType(t, &core.ModifyColumn{}, changes[0])
}

func TestDetectorRequiresHandwrittenCastWhenModelSideIsTypedField(t *testing.T) {
	previous := renameModel("posts", generator.FieldDefinition{Name: "body", Type: "TextField"})
	current := renameModel("posts", generator.FieldDefinition{
		Name: "body",
		Type: "TypedField",
		Options: map[string]interface{}{
			"db_type": "citext",
		},
	})

	_, err := (&Detector{driver: core.DriverPostgreSQL}).DetectChangesWithOptions(current, previous, GenerateOptions{})
	require.ErrorContains(t, err, "custom column type change posts.body: TEXT -> CITEXT")
}

func TestDetectChangesRejectsCustomTypeChangeOnEveryPath(t *testing.T) {
	previous := renameModel("posts", generator.FieldDefinition{
		Name: "body", Type: "String", Options: map[string]interface{}{core.SQLTypeOption: "CITEXT"},
	})
	current := renameModel("posts", generator.FieldDefinition{Name: "body", Type: "TextField"})

	// DetectChanges backs saz showmigrations previews, not only makemigrations.
	_, err := NewDetectorForDriver(core.DriverPostgreSQL).DetectChanges(current, previous)
	require.ErrorContains(t, err, "custom column type change posts.body: CITEXT -> TEXT")
}

func TestDetectorTreatsReplayedCustomSQLTypeAsCustom(t *testing.T) {
	// A column replayed from SQL has no TypedField marker, only its SQL type.
	previous := renameModel("posts", generator.FieldDefinition{
		Name: "body", Type: "String", Options: map[string]interface{}{core.SQLTypeOption: "TEXT"},
	})
	current := renameModel("posts", generator.FieldDefinition{
		Name: "body", Type: "String", Options: map[string]interface{}{core.SQLTypeOption: "public.short_code"},
	})

	_, err := NewDetectorForDriver(core.DriverPostgreSQL).DetectChanges(current, previous)
	require.ErrorContains(t, err, "custom column type change posts.body")
}

func TestDetectorComparesSQLiteTypesWithoutPostgreSQLAliases(t *testing.T) {
	previous := renameModel("posts", generator.FieldDefinition{
		Name: "body", Type: "String", Options: map[string]interface{}{core.SQLTypeOption: "int"},
	})
	current := renameModel("posts", generator.FieldDefinition{
		Name: "body", Type: "String", Options: map[string]interface{}{core.SQLTypeOption: "integer"},
	})

	changes, err := NewDetectorForDriver(core.DriverSQLite).DetectChanges(current, previous)
	require.NoError(t, err)
	require.Len(t, changes, 1, "SQLite INT and INTEGER have different rowid semantics")
}

func TestCanonicalColumnDoesNotMutateFieldOptions(t *testing.T) {
	options := map[string]interface{}{core.DBTypeOption: "int8", core.SQLTypeOption: "int4"}
	field := generator.FieldDefinition{Name: "n", Type: "TypedField", Options: options}

	got := canonicalColumn(core.DriverPostgreSQL, field)
	require.Equal(t, "BIGINT", got.Options[core.DBTypeOption])
	require.Equal(t, "INTEGER", got.Options[core.SQLTypeOption])
	require.Equal(t, "int8", options[core.DBTypeOption])
	require.Equal(t, "int4", options[core.SQLTypeOption])
}

// TestEveryBuiltInFieldTypeIsABuiltInSQLType keeps builtInSQLTypes in step with
// the column builders: a built-in field type must never need a USING cast.
func TestEveryBuiltInFieldTypeIsABuiltInSQLType(t *testing.T) {
	fieldTypes := []string{
		"Int64", "Int32", "Int", "String", "Text", "Bool", "Time", "Date", "DateTime",
		"Email", "URL", "UUID", "JSON", "Bytes", "Float64", "Float32", "Float", "Decimal",
		"ForeignKey", "OneToOne",
	}
	for _, driver := range []core.Driver{core.DriverPostgreSQL, core.DriverSQLite} {
		for _, fieldType := range fieldTypes {
			sqlType := sql.FieldSQLType(driver, generator.FieldDefinition{Name: "f", Type: fieldType + "Field"})
			require.Truef(t, parse.IsBuiltInSQLType(sqlType), "%s %s -> %s is not a built-in SQL type", driver, fieldType, sqlType)
		}
	}
}
