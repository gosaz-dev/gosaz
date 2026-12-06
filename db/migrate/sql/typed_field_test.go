package sql

import (
	"testing"

	generator "github.com/gosaz-dev/gosaz/codegen"
	"github.com/gosaz-dev/gosaz/db/migrate/core"
	"github.com/stretchr/testify/require"
)

func TestTypedFieldColumnDefinitionUsesDialectType(t *testing.T) {
	tests := []struct {
		name    string
		builder *baseBuilder
		options map[string]interface{}
		want    string
	}{
		{
			name:    "postgres uses db type",
			builder: &baseBuilder{isPostgres: true},
			options: map[string]interface{}{"db_type": "vector(1536)"},
			want:    `"embedding" vector(1536)`,
		},
		{
			name:    "sqlite override wins",
			builder: &baseBuilder{isSQLite: true},
			options: map[string]interface{}{"db_type": "vector(1536)", "sqlite_type": "BLOB"},
			want:    `"embedding" BLOB`,
		},
		{
			name:    "sqlite defaults to text",
			builder: &baseBuilder{isSQLite: true},
			options: map[string]interface{}{"db_type": "vector(1536)"},
			want:    `"embedding" TEXT`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.builder.BuildColumnDefinition(generator.FieldDefinition{
				Name:    "embedding",
				Type:    "TypedField",
				Options: tt.options,
			})
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestPostgresModifyColumnSkipsTypeChangeForEquivalentSpelling(t *testing.T) {
	statement, err := NewPostgreSQLBuilder().(*PostgreSQLBuilder).BuildModifyColumn(&core.ModifyColumn{
		Table:     "posts",
		OldColumn: generator.FieldDefinition{Name: "body", Type: "String", Options: map[string]interface{}{core.SQLTypeOption: "CITEXT"}},
		NewColumn: generator.FieldDefinition{Name: "body", Type: "TypedField", Required: true, Options: map[string]interface{}{core.DBTypeOption: "citext"}},
	})
	require.NoError(t, err)
	require.NotContains(t, statement, " TYPE ")
	require.Contains(t, statement, "SET NOT NULL")
}
