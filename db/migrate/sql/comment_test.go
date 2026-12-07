package sql

import (
	"strings"
	"testing"

	generator "github.com/gosaz-dev/gosaz/codegen"
	"github.com/gosaz-dev/gosaz/db/migrate/core"
	"github.com/stretchr/testify/require"
)

func strPtr(s string) *string { return &s }

func TestPostgreSQLBuilderComments(t *testing.T) {
	builder := NewPostgreSQLBuilder()
	tricky := `O'Reilly's "notes"; DROP TABLE x`

	cases := []struct {
		name     string
		changes  []core.Change
		wantUp   string
		wantDown string
		wantErr  string
	}{
		{
			name: "add table comment",
			changes: []core.Change{
				&core.SetTableComment{Table: "articles", Comment: strPtr("Published articles")},
			},
			wantUp:   `COMMENT ON TABLE "articles" IS 'Published articles';`,
			wantDown: `COMMENT ON TABLE "articles" IS NULL;`,
		},
		{
			name: "change table comment",
			changes: []core.Change{
				&core.SetTableComment{Table: "articles", Comment: strPtr("New"), OldComment: strPtr("Old")},
			},
			wantUp:   `COMMENT ON TABLE "articles" IS 'New';`,
			wantDown: `COMMENT ON TABLE "articles" IS 'Old';`,
		},
		{
			name: "remove table comment",
			changes: []core.Change{
				&core.SetTableComment{Table: "articles", Comment: nil, OldComment: strPtr("Old")},
			},
			wantUp:   `COMMENT ON TABLE "articles" IS NULL;`,
			wantDown: `COMMENT ON TABLE "articles" IS 'Old';`,
		},
		{
			name: "explicit empty string vs nil comment",
			changes: []core.Change{
				&core.SetTableComment{Table: "articles", Comment: strPtr(""), OldComment: nil},
			},
			wantUp:   `COMMENT ON TABLE "articles" IS '';`,
			wantDown: `COMMENT ON TABLE "articles" IS NULL;`,
		},
		{
			name: "table comment with quotes and semicolon",
			changes: []core.Change{
				&core.SetTableComment{Table: "articles", Comment: strPtr(tricky)},
			},
			wantUp:   `COMMENT ON TABLE "articles" IS 'O''Reilly''s "notes"; DROP TABLE x';`,
			wantDown: `COMMENT ON TABLE "articles" IS NULL;`,
		},
		{
			name: "table identifier containing double quote",
			changes: []core.Change{
				&core.SetTableComment{Table: `my"table`, Comment: strPtr("ok")},
			},
			wantUp:   `COMMENT ON TABLE "my""table" IS 'ok';`,
			wantDown: `COMMENT ON TABLE "my""table" IS NULL;`,
		},
		{
			name: "add column comment",
			changes: []core.Change{
				&core.SetColumnComment{Table: "articles", Column: "title", Comment: strPtr("Headline")},
			},
			wantUp:   `COMMENT ON COLUMN "articles"."title" IS 'Headline';`,
			wantDown: `COMMENT ON COLUMN "articles"."title" IS NULL;`,
		},
		{
			name: "change column comment",
			changes: []core.Change{
				&core.SetColumnComment{Table: "articles", Column: "title", Comment: strPtr("New"), OldComment: strPtr("Old")},
			},
			wantUp:   `COMMENT ON COLUMN "articles"."title" IS 'New';`,
			wantDown: `COMMENT ON COLUMN "articles"."title" IS 'Old';`,
		},
		{
			name: "remove column comment",
			changes: []core.Change{
				&core.SetColumnComment{Table: "articles", Column: "title", Comment: nil, OldComment: strPtr(tricky)},
			},
			wantUp:   `COMMENT ON COLUMN "articles"."title" IS NULL;`,
			wantDown: `COMMENT ON COLUMN "articles"."title" IS 'O''Reilly''s "notes"; DROP TABLE x';`,
		},
		{
			name: "column identifier containing double quote",
			changes: []core.Change{
				&core.SetColumnComment{Table: `my"table`, Column: `my"col`, Comment: strPtr("ok")},
			},
			wantUp:   `COMMENT ON COLUMN "my""table"."my""col" IS 'ok';`,
			wantDown: `COMMENT ON COLUMN "my""table"."my""col" IS NULL;`,
		},
		{
			name: "rejects NUL byte in table comment",
			changes: []core.Change{
				&core.SetTableComment{Table: "articles", Comment: strPtr("bad\x00comment")},
			},
			wantErr: "NUL byte",
		},
		{
			name: "rejects NUL byte in column comment",
			changes: []core.Change{
				&core.SetColumnComment{Table: "articles", Column: "title", Comment: strPtr("bad\x00comment")},
			},
			wantErr: "NUL byte",
		},
		{
			name: "rejects empty table name",
			changes: []core.Change{
				&core.SetTableComment{Table: "", Comment: strPtr("ok")},
			},
			wantErr: "empty table name",
		},
		{
			name: "rejects empty column name",
			changes: []core.Change{
				&core.SetColumnComment{Table: "articles", Column: "", Comment: strPtr("ok")},
			},
			wantErr: "empty column name",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			upSQL, err := builder.BuildUpSQL(tc.changes)
			if tc.wantErr != "" {
				require.ErrorContains(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.wantUp, upSQL)

			downSQL, err := builder.BuildDownSQL(tc.changes)
			require.NoError(t, err)
			require.Equal(t, tc.wantDown, downSQL)
		})
	}
}

func TestPostgreSQLBuilderCommentOrdering(t *testing.T) {
	builder := NewPostgreSQLBuilder()
	changes := []core.Change{
		&core.AddIndex{Table: "articles", Index: generator.IndexDefinition{Name: "idx_articles_title", Fields: []string{"title"}}},
		&core.SetColumnComment{Table: "articles", Column: "title", Comment: strPtr("Headline")},
		&core.SetTableComment{Table: "articles", Comment: strPtr("Articles table")},
		&core.CreateTable{
			Table: &generator.ModelDefinition{
				Name: "Article",
				Meta: generator.MetaDefinition{TableName: "articles"},
				Fields: []generator.FieldDefinition{
					{Name: "id", Type: "Int64Field", PrimaryKey: true, AutoIncrement: true, Required: true},
					{Name: "title", Type: "StringField", Required: true},
				},
			},
		},
	}

	upSQL, err := builder.BuildUpSQL(changes)
	require.NoError(t, err)

	createIdx := strings.Index(upSQL, "CREATE TABLE IF NOT EXISTS articles")
	colCommentIdx := strings.Index(upSQL, `COMMENT ON COLUMN "articles"."title" IS 'Headline';`)
	tblCommentIdx := strings.Index(upSQL, `COMMENT ON TABLE "articles" IS 'Articles table';`)
	indexIdx := strings.Index(upSQL, "CREATE INDEX IF NOT EXISTS idx_articles_title")
	require.Greater(t, colCommentIdx, createIdx, "column comment must follow CREATE TABLE:\n%s", upSQL)
	require.Greater(t, tblCommentIdx, createIdx, "table comment must follow CREATE TABLE:\n%s", upSQL)
	require.Greater(t, indexIdx, colCommentIdx, "indexes follow comments:\n%s", upSQL)

	downSQL, err := builder.BuildDownSQL(changes)
	require.NoError(t, err)
	dropIndexIdx := strings.Index(downSQL, "DROP INDEX IF EXISTS idx_articles_title;")
	clearCommentIdx := strings.Index(downSQL, `COMMENT ON TABLE "articles" IS NULL;`)
	dropTableIdx := strings.Index(downSQL, "DROP TABLE IF EXISTS articles CASCADE;")
	require.Less(t, dropIndexIdx, clearCommentIdx)
	require.Less(t, clearCommentIdx, dropTableIdx)
}

func TestSQLiteBuilderIgnoresComments(t *testing.T) {
	builder := NewSQLiteBuilder()
	changes := []core.Change{
		&core.SetTableComment{Table: "articles", Comment: strPtr("Articles")},
		&core.SetColumnComment{Table: "articles", Column: "title", Comment: strPtr("Headline")},
	}

	upSQL, err := builder.BuildUpSQL(changes)
	require.NoError(t, err)
	require.Empty(t, upSQL)

	downSQL, err := builder.BuildDownSQL(changes)
	require.NoError(t, err)
	require.Empty(t, downSQL)
}
