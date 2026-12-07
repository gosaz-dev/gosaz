package parse

import (
	"testing"

	"github.com/gosaz-dev/gosaz/db/migrate/core"
	"github.com/stretchr/testify/require"
)

func TestParseAlterTableReplaysEveryAlterColumnAction(t *testing.T) {
	changes, err := NewSQLParser().ParseUpSQL(`ALTER TABLE posts ALTER COLUMN "Body" TYPE varchar(20), ALTER COLUMN body SET NOT NULL, ALTER COLUMN n SET DEFAULT 0;`)
	require.NoError(t, err)
	require.Len(t, changes, 3)

	typeChange := changes[0].(*core.AlterColumn)
	require.Equal(t, "Body", typeChange.Column)
	require.NotNil(t, typeChange.NewType)
	require.Equal(t, "VARCHAR(20)", typeChange.NewType.Options[core.SQLTypeOption])

	notNull := changes[1].(*core.AlterColumn)
	require.Equal(t, "body", notNull.Column)
	require.NotNil(t, notNull.NotNull)
	require.True(t, *notNull.NotNull)

	setDefault := changes[2].(*core.AlterColumn)
	require.True(t, setDefault.SetDefault)
}

func TestParseAlterTableRejectsMixedAlterColumnActions(t *testing.T) {
	sql := `ALTER TABLE posts ALTER COLUMN body TYPE text, ADD COLUMN n integer;`
	_, err := NewDDLParser().ParseStatement(&Statement{Text: sql})
	require.ErrorContains(t, err, "mixes ALTER COLUMN with other actions")

	// Replay sees an unparseable statement, which the state loader rejects.
	changes, err := NewSQLParser().ParseUpSQL(sql)
	require.NoError(t, err)
	require.Len(t, changes, 1)
	require.IsType(t, &core.UnknownChange{}, changes[0])
}

func TestParseAlterColumnTypeStopsAtCollateAndUsing(t *testing.T) {
	changes, err := NewSQLParser().ParseUpSQL(`ALTER TABLE posts ALTER COLUMN body SET DATA TYPE text COLLATE "C" USING body::text;`)
	require.NoError(t, err)
	require.Len(t, changes, 1)
	require.Equal(t, "TEXT", changes[0].(*core.AlterColumn).NewType.Options[core.SQLTypeOption])
}

func TestAlterColumnTypeChangesListsEveryTypeAction(t *testing.T) {
	got := AlterColumnTypeChanges(`ALTER TABLE ONLY posts ALTER a TYPE int USING a::int, ALTER COLUMN "B" TYPE public.short_code`)
	require.Equal(t, []AlterColumnTypeChange{
		{Table: "posts", Column: "a", Type: "int", HasUsing: true},
		{Table: "posts", Column: "B", Type: "public.short_code"},
	}, got)
}

func TestParseStatementAddColumnIgnoresSurroundingWhitespace(t *testing.T) {
	changes, err := NewDDLParser().ParseStatement(&Statement{Text: "\n  ALTER TABLE items ADD COLUMN sku TEXT  \n"})
	require.NoError(t, err)
	require.Len(t, changes, 1)

	add, ok := changes[0].(*core.AddColumn)
	require.True(t, ok, "want *core.AddColumn, got %T", changes[0])
	require.Equal(t, "items", add.Table)
	require.Equal(t, "sku", add.Column.Name)
}
