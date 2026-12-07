package parse

import (
	"testing"

	"github.com/gosaz-dev/gosaz/db/migrate/core"
	"github.com/stretchr/testify/require"
)

func strPtr(s string) *string { return &s }

func TestClassifyCommentStatements(t *testing.T) {
	c := NewClassifier()
	cases := []struct {
		stmt string
		want StatementKind
	}{
		{`COMMENT ON TABLE "articles" IS 'Published';`, StmtComment},
		{`COMMENT ON COLUMN "articles"."title" IS 'Headline';`, StmtComment},
		{`comment on table public.articles is null;`, StmtComment},
		{"-- leading\nCOMMENT\n  ON COLUMN \"public\".\"articles\".\"title\" IS 'x';", StmtComment},
		{`COMMENT ON TYPE order_status IS 'state';`, StmtNonDDL},
		{`COMMENT ON DOMAIN short_code IS 'code';`, StmtNonDDL},
		{`COMMENT ON EXTENSION citext IS 'case-insensitive text';`, StmtNonDDL},
		{`COMMENT ON INDEX idx_articles_title IS 'not tracked';`, StmtUnknown},
	}

	for _, tc := range cases {
		if got := c.Classify(tc.stmt); got != tc.want {
			t.Errorf("Classify(%q) = %v, want %v", tc.stmt, got, tc.want)
		}
	}
}

func TestParseCommentStatements(t *testing.T) {
	tricky := `O'Reilly's "notes"; DROP TABLE x`

	cases := []struct {
		name string
		sql  string
		want core.Change
	}{
		{
			name: "quoted table comment",
			sql:  `COMMENT ON TABLE "articles" IS 'Published articles';`,
			want: &core.SetTableComment{Table: "articles", Comment: strPtr("Published articles")},
		},
		{
			name: "unquoted table comment",
			sql:  `comment on table articles is 'Simple';`,
			want: &core.SetTableComment{Table: "articles", Comment: strPtr("Simple")},
		},
		{
			name: "schema-qualified table comment",
			sql:  `COMMENT ON TABLE "public"."articles" IS 'In public schema';`,
			want: &core.SetTableComment{Table: "articles", Comment: strPtr("In public schema")},
		},
		{
			name: "table comment with escaped quotes and semicolon",
			sql:  `COMMENT ON TABLE "articles" IS 'O''Reilly''s "notes"; DROP TABLE x';`,
			want: &core.SetTableComment{Table: "articles", Comment: strPtr(tricky)},
		},
		{
			name: "table comment with escaped double quote in identifier",
			sql:  `COMMENT ON TABLE "my""table" IS 'ok';`,
			want: &core.SetTableComment{Table: `my"table`, Comment: strPtr("ok")},
		},
		{
			name: "table comment removed with NULL",
			sql:  `COMMENT ON TABLE "articles" IS NULL;`,
			want: &core.SetTableComment{Table: "articles", Comment: nil},
		},
		{
			name: "table comment explicit empty string",
			sql:  `COMMENT ON TABLE "articles" IS '';`,
			want: &core.SetTableComment{Table: "articles", Comment: strPtr("")},
		},
		{
			name: "quoted column comment",
			sql:  `COMMENT ON COLUMN "articles"."title" IS 'Public headline';`,
			want: &core.SetColumnComment{Table: "articles", Column: "title", Comment: strPtr("Public headline")},
		},
		{
			name: "unquoted schema-qualified column comment",
			sql:  `COMMENT ON COLUMN public.articles.title IS 'Headline';`,
			want: &core.SetColumnComment{Table: "articles", Column: "title", Comment: strPtr("Headline")},
		},
		{
			name: "quoted schema-qualified column comment",
			sql:  `COMMENT ON COLUMN "public"."articles"."title" IS 'O''Reilly''s "notes"; DROP TABLE x';`,
			want: &core.SetColumnComment{Table: "articles", Column: "title", Comment: strPtr(tricky)},
		},
		{
			name: "column comment removed with NULL",
			sql:  `COMMENT ON COLUMN "articles"."title" IS NULL;`,
			want: &core.SetColumnComment{Table: "articles", Column: "title", Comment: nil},
		},
		{
			name: "escape string literal",
			sql:  `COMMENT ON COLUMN "articles"."title" IS E'line1\nline2\'s\\end';`,
			want: &core.SetColumnComment{Table: "articles", Column: "title", Comment: strPtr("line1\nline2's\\end")},
		},
		{
			name: "dollar-quoted string literal",
			sql:  `COMMENT ON TABLE "articles" IS $doc$O'Reilly's "notes"; DROP TABLE x$doc$;`,
			want: &core.SetTableComment{Table: "articles", Comment: strPtr(tricky)},
		},
		{
			name: "multiline with SQL comments",
			sql:  "-- comment header\nCOMMENT ON /* inline */ TABLE \"articles\"\nIS 'Multi-line';",
			want: &core.SetTableComment{Table: "articles", Comment: strPtr("Multi-line")},
		},
		{
			name: "malformed table comment with non-string value becomes UnknownChange",
			sql:  `COMMENT ON TABLE "articles" IS 123;`,
			want: &core.UnknownChange{SQL: `COMMENT ON TABLE "articles" IS 123`},
		},
		{
			name: "malformed column comment missing column name becomes UnknownChange",
			sql:  `COMMENT ON COLUMN "articles" IS 'missing col';`,
			want: &core.UnknownChange{SQL: `COMMENT ON COLUMN "articles" IS 'missing col'`},
		},
		{
			name: "malformed table comment with three-part identifier becomes UnknownChange",
			sql:  `COMMENT ON TABLE a.b.c IS 'too many parts';`,
			want: &core.UnknownChange{SQL: `COMMENT ON TABLE a.b.c IS 'too many parts'`},
		},
	}

	parser := NewSQLParser()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changes, err := parser.ParseUpSQL(tc.sql)
			require.NoError(t, err)
			require.Len(t, changes, 1)
			require.Equal(t, tc.want, changes[0])
		})
	}
}
