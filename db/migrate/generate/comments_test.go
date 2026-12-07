package generate_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	generator "github.com/gosaz-dev/gosaz/codegen"
	"github.com/gosaz-dev/gosaz/db/migrate/core"
	"github.com/gosaz-dev/gosaz/db/migrate/generate"
	"github.com/gosaz-dev/gosaz/db/migrate/sqlfile"
	"github.com/stretchr/testify/require"
)

func strPtr(s string) *string { return &s }

func articleModel(tableComment, titleComment string, extraFields ...generator.FieldDefinition) []*generator.ModelDefinition {
	titleOpts := map[string]interface{}{}
	if titleComment != "" {
		titleOpts[core.DBCommentOption] = titleComment
	}
	fields := []generator.FieldDefinition{
		{Name: "id", Type: "Int64Field", GoType: "int64", PrimaryKey: true, AutoIncrement: true, Required: true},
		{Name: "title", Type: "StringField", GoType: "string", Required: true, Options: titleOpts},
	}
	fields = append(fields, extraFields...)
	return []*generator.ModelDefinition{
		{
			Name: "Article",
			Meta: generator.MetaDefinition{
				TableName:    "articles",
				TableComment: tableComment,
			},
			Fields: fields,
		},
	}
}

func TestDetectorCommentChanges(t *testing.T) {
	tricky := `O'Reilly's "notes"; DROP TABLE x`

	cases := []struct {
		name     string
		driver   core.Driver
		current  []*generator.ModelDefinition
		previous []*generator.ModelDefinition
		want     []core.Change
	}{
		{
			name:     "pg new table with table and column comments",
			driver:   core.DriverPostgreSQL,
			current:  articleModel(tricky, "Public headline"),
			previous: nil,
			want: []core.Change{
				&core.CreateTable{Table: articleModel(tricky, "Public headline")[0]},
				&core.SetTableComment{Table: "articles", Comment: strPtr(tricky)},
				&core.SetColumnComment{Table: "articles", Column: "title", Comment: strPtr("Public headline")},
			},
		},
		{
			name:     "sqlite new table emits no comment changes",
			driver:   core.DriverSQLite,
			current:  articleModel(tricky, "Public headline"),
			previous: nil,
			want: []core.Change{
				&core.CreateTable{Table: articleModel(tricky, "Public headline")[0]},
			},
		},
		{
			name:     "pg add table comment on existing table",
			driver:   core.DriverPostgreSQL,
			current:  articleModel("Articles table", ""),
			previous: articleModel("", ""),
			want: []core.Change{
				&core.SetTableComment{Table: "articles", Comment: strPtr("Articles table"), OldComment: nil},
			},
		},
		{
			name:     "pg change table comment on existing table",
			driver:   core.DriverPostgreSQL,
			current:  articleModel("New table doc", ""),
			previous: articleModel("Old table doc", ""),
			want: []core.Change{
				&core.SetTableComment{Table: "articles", Comment: strPtr("New table doc"), OldComment: strPtr("Old table doc")},
			},
		},
		{
			name:     "pg remove table comment on existing table",
			driver:   core.DriverPostgreSQL,
			current:  articleModel("", ""),
			previous: articleModel("Old table doc", ""),
			want: []core.Change{
				&core.SetTableComment{Table: "articles", Comment: nil, OldComment: strPtr("Old table doc")},
			},
		},
		{
			name:     "pg add column comment on existing column does not emit ModifyColumn",
			driver:   core.DriverPostgreSQL,
			current:  articleModel("", "Public headline"),
			previous: articleModel("", ""),
			want: []core.Change{
				&core.SetColumnComment{Table: "articles", Column: "title", Comment: strPtr("Public headline"), OldComment: nil},
			},
		},
		{
			name:     "pg change column comment on existing column",
			driver:   core.DriverPostgreSQL,
			current:  articleModel("", "Updated headline"),
			previous: articleModel("", "Public headline"),
			want: []core.Change{
				&core.SetColumnComment{Table: "articles", Column: "title", Comment: strPtr("Updated headline"), OldComment: strPtr("Public headline")},
			},
		},
		{
			name:     "pg remove column comment on existing column",
			driver:   core.DriverPostgreSQL,
			current:  articleModel("", ""),
			previous: articleModel("", "Public headline"),
			want: []core.Change{
				&core.SetColumnComment{Table: "articles", Column: "title", Comment: nil, OldComment: strPtr("Public headline")},
			},
		},
		{
			name:   "pg add column with comment emits AddColumn and SetColumnComment",
			driver: core.DriverPostgreSQL,
			current: articleModel("", "", generator.FieldDefinition{
				Name:    "summary",
				Type:    "StringField",
				GoType:  "string",
				Options: map[string]interface{}{core.DBCommentOption: "Short summary"},
			}),
			previous: articleModel("", ""),
			want: []core.Change{
				&core.AddColumn{
					Table: "articles",
					Column: generator.FieldDefinition{
						Name:    "summary",
						Type:    "StringField",
						GoType:  "string",
						Options: map[string]interface{}{core.DBCommentOption: "Short summary"},
					},
				},
				&core.SetColumnComment{Table: "articles", Column: "summary", Comment: strPtr("Short summary")},
			},
		},
		{
			name:   "sqlite add column with comment emits only AddColumn",
			driver: core.DriverSQLite,
			current: articleModel("", "", generator.FieldDefinition{
				Name:    "summary",
				Type:    "StringField",
				GoType:  "string",
				Options: map[string]interface{}{core.DBCommentOption: "Short summary"},
			}),
			previous: articleModel("", ""),
			want: []core.Change{
				&core.AddColumn{
					Table: "articles",
					Column: generator.FieldDefinition{
						Name:    "summary",
						Type:    "StringField",
						GoType:  "string",
						Options: map[string]interface{}{core.DBCommentOption: "Short summary"},
					},
				},
			},
		},
		{
			name:     "sqlite reports no changes for table and column comment differences",
			driver:   core.DriverSQLite,
			current:  articleModel("New table doc", "New col doc"),
			previous: articleModel("Old table doc", "Old col doc"),
			want:     nil,
		},
		{
			name:     "pg no changes when comments are unchanged",
			driver:   core.DriverPostgreSQL,
			current:  articleModel(tricky, "Public headline"),
			previous: articleModel(tricky, "Public headline"),
			want:     nil,
		},
		{
			name:   "pg new table with db_column uses physical column name for comment",
			driver: core.DriverPostgreSQL,
			current: []*generator.ModelDefinition{
				{
					Name: "Article",
					Meta: generator.MetaDefinition{TableName: "articles"},
					Fields: []generator.FieldDefinition{
						{Name: "id", Type: "Int64Field", PrimaryKey: true, AutoIncrement: true, Required: true},
						{
							Name: "title",
							Type: "StringField",
							Options: map[string]interface{}{
								"db_column":          "article_title",
								core.DBCommentOption: "Public headline",
							},
						},
					},
				},
			},
			previous: nil,
			want: []core.Change{
				&core.CreateTable{
					Table: &generator.ModelDefinition{
						Name: "Article",
						Meta: generator.MetaDefinition{TableName: "articles"},
						Fields: []generator.FieldDefinition{
							{Name: "id", Type: "Int64Field", PrimaryKey: true, AutoIncrement: true, Required: true},
							{
								Name: "title",
								Type: "StringField",
								Options: map[string]interface{}{
									"db_column":          "article_title",
									core.DBCommentOption: "Public headline",
								},
							},
						},
					},
				},
				&core.SetColumnComment{Table: "articles", Column: "article_title", Comment: strPtr("Public headline")},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changes, err := generate.NewDetectorForDriver(tc.driver).DetectChanges(tc.current, tc.previous)
			require.NoError(t, err)
			require.Equal(t, tc.want, changes)
		})
	}
}

func TestDetectorRenameColumnWithCommentChange(t *testing.T) {
	prev := []*generator.ModelDefinition{
		{
			Name: "Article",
			Meta: generator.MetaDefinition{TableName: "articles"},
			Fields: []generator.FieldDefinition{
				{Name: "id", Type: "Int64Field", PrimaryKey: true, AutoIncrement: true, Required: true},
				{Name: "old_title", Type: "StringField", Required: true, Options: map[string]interface{}{core.DBCommentOption: "Old"}},
			},
		},
	}
	curr := []*generator.ModelDefinition{
		{
			Name: "Article",
			Meta: generator.MetaDefinition{TableName: "articles"},
			Fields: []generator.FieldDefinition{
				{Name: "id", Type: "Int64Field", PrimaryKey: true, AutoIncrement: true, Required: true},
				{Name: "new_title", Type: "StringField", Required: true, Options: map[string]interface{}{core.DBCommentOption: "New"}},
			},
		},
	}

	det := generate.NewDetectorForDriver(core.DriverPostgreSQL).(*generate.Detector)
	changes, err := det.DetectChangesWithOptions(curr, prev, generate.GenerateOptions{
		Renames: []string{"articles.old_title:new_title"},
	})
	require.NoError(t, err)
	require.Equal(t, []core.Change{
		&core.RenameColumn{Table: "articles", OldName: "old_title", NewName: "new_title"},
		&core.SetColumnComment{Table: "articles", Column: "new_title", Comment: strPtr("New"), OldComment: strPtr("Old")},
	}, changes)
}

func TestPostgreSQLCommentsRoundTrip(t *testing.T) {
	modelsDir := t.TempDir()
	migDir := t.TempDir()
	modelFile := filepath.Join(modelsDir, "article.go")

	v1 := "package models\n\n" +
		"import \"github.com/gosaz-dev/gosaz/schema\"\n\n" +
		"type Article struct {\n\tschema.BaseSchema\n}\n\n" +
		"func (Article) Fields() []schema.Field {\n" +
		"\treturn []schema.Field{\n" +
		"\t\tschema.Int64Field(\"id\", schema.Primary(), schema.AutoIncrement()),\n" +
		"\t\tschema.StringField(\"title\", schema.Required(), schema.DBComment(\"O'Reilly's \\\"notes\\\"; DROP TABLE x\")),\n" +
		"\t\tschema.StringField(\"slug\", schema.Required()),\n" +
		"\t}\n" +
		"}\n\n" +
		"func (Article) Meta() schema.Meta {\n" +
		"\treturn schema.Meta{\n" +
		"\t\tTableName:    \"articles\",\n" +
		"\t\tTableComment: \"O'Reilly's \\\"notes\\\"; DROP TABLE x\",\n" +
		"\t}\n" +
		"}\n"
	require.NoError(t, os.WriteFile(modelFile, []byte(v1), 0o600))

	gen1, err := generate.NewMigrationGeneratorForDriver(modelsDir, migDir, core.DriverPostgreSQL)
	require.NoError(t, err)
	require.NoError(t, gen1.GenerateMigrationsWithOptions("init", generate.GenerateOptions{WithDown: true}))

	mig1Path := filepath.Join(migDir, "000001_init.sql")
	mig1Raw, err := os.ReadFile(mig1Path)
	require.NoError(t, err)
	mig1, err := sqlfile.ParseFile("000001_init.sql", string(mig1Raw))
	require.NoError(t, err)

	require.Contains(t, mig1.UpSQL, `COMMENT ON TABLE "articles" IS 'O''Reilly''s "notes"; DROP TABLE x';`)
	require.Contains(t, mig1.UpSQL, `COMMENT ON COLUMN "articles"."title" IS 'O''Reilly''s "notes"; DROP TABLE x';`)
	require.Contains(t, mig1.DownSQL, `COMMENT ON TABLE "articles" IS NULL;`)
	require.Contains(t, mig1.DownSQL, `COMMENT ON COLUMN "articles"."title" IS NULL;`)

	// Ensure the quoted DROP TABLE inside the comment is not misclassified as destructive.
	destructive, err := sqlfile.DestructiveOperations(mig1.UpSQL)
	require.NoError(t, err)
	require.Empty(t, destructive)

	// Re-running makemigrations with a fresh generator (rebuilding state from disk) must report NO changes.
	gen1Reload, err := generate.NewMigrationGeneratorForDriver(modelsDir, migDir, core.DriverPostgreSQL)
	require.NoError(t, err)
	planNoop, err := gen1Reload.Plan(generate.GenerateOptions{WithDown: true})
	require.NoError(t, err)
	require.False(t, planNoop.HasChanges(), "expected no changes on round-trip, got:\n%s", planNoop.UpSQL)
	require.Empty(t, planNoop.Changes)

	// v2: change TableComment, remove title DBComment, add slug DBComment, add summary column with DBComment.
	v2 := "package models\n\n" +
		"import \"github.com/gosaz-dev/gosaz/schema\"\n\n" +
		"type Article struct {\n\tschema.BaseSchema\n}\n\n" +
		"func (Article) Fields() []schema.Field {\n" +
		"\treturn []schema.Field{\n" +
		"\t\tschema.Int64Field(\"id\", schema.Primary(), schema.AutoIncrement()),\n" +
		"\t\tschema.StringField(\"title\", schema.Required()),\n" +
		"\t\tschema.StringField(\"slug\", schema.Required(), schema.DBComment(\"URL slug\")),\n" +
		"\t\tschema.StringField(\"summary\", schema.DBComment(\"Short summary\")),\n" +
		"\t}\n" +
		"}\n\n" +
		"func (Article) Meta() schema.Meta {\n" +
		"\treturn schema.Meta{\n" +
		"\t\tTableName:    \"articles\",\n" +
		"\t\tTableComment: \"Updated articles table\",\n" +
		"\t}\n" +
		"}\n"
	require.NoError(t, os.WriteFile(modelFile, []byte(v2), 0o600))

	gen2, err := generate.NewMigrationGeneratorForDriver(modelsDir, migDir, core.DriverPostgreSQL)
	require.NoError(t, err)
	require.NoError(t, gen2.GenerateMigrationsWithOptions("update_comments", generate.GenerateOptions{WithDown: true}))

	mig2Path := filepath.Join(migDir, "000002_update_comments.sql")
	mig2Raw, err := os.ReadFile(mig2Path)
	require.NoError(t, err)
	mig2, err := sqlfile.ParseFile("000002_update_comments.sql", string(mig2Raw))
	require.NoError(t, err)

	require.Contains(t, mig2.UpSQL, `ALTER TABLE articles ADD COLUMN "summary" TEXT;`)
	require.Contains(t, mig2.UpSQL, `COMMENT ON COLUMN "articles"."summary" IS 'Short summary';`)
	require.Contains(t, mig2.UpSQL, `COMMENT ON COLUMN "articles"."slug" IS 'URL slug';`)
	require.Contains(t, mig2.UpSQL, `COMMENT ON COLUMN "articles"."title" IS NULL;`)
	require.Contains(t, mig2.UpSQL, `COMMENT ON TABLE "articles" IS 'Updated articles table';`)

	require.Contains(t, mig2.DownSQL, `COMMENT ON TABLE "articles" IS 'O''Reilly''s "notes"; DROP TABLE x';`)
	require.Contains(t, mig2.DownSQL, `COMMENT ON COLUMN "articles"."title" IS 'O''Reilly''s "notes"; DROP TABLE x';`)
	require.Contains(t, mig2.DownSQL, `COMMENT ON COLUMN "articles"."slug" IS NULL;`)
	require.Contains(t, mig2.DownSQL, `COMMENT ON COLUMN "articles"."summary" IS NULL;`)

	// Fresh generator replaying both migrations must report NO changes.
	gen2Reload, err := generate.NewMigrationGeneratorForDriver(modelsDir, migDir, core.DriverPostgreSQL)
	require.NoError(t, err)
	planNoop2, err := gen2Reload.Plan(generate.GenerateOptions{WithDown: true})
	require.NoError(t, err)
	require.False(t, planNoop2.HasChanges(), "expected no changes after second migration, got:\n%s", planNoop2.UpSQL)
	require.Empty(t, planNoop2.Changes)

	// v3: remove TableComment completely.
	v3 := strings.Replace(v2, "\t\tTableComment: \"Updated articles table\",\n", "", 1)
	require.NoError(t, os.WriteFile(modelFile, []byte(v3), 0o600))

	gen3, err := generate.NewMigrationGeneratorForDriver(modelsDir, migDir, core.DriverPostgreSQL)
	require.NoError(t, err)
	require.NoError(t, gen3.GenerateMigrationsWithOptions("drop_table_comment", generate.GenerateOptions{WithDown: true}))

	mig3Raw, err := os.ReadFile(filepath.Join(migDir, "000003_drop_table_comment.sql"))
	require.NoError(t, err)
	mig3, err := sqlfile.ParseFile("000003_drop_table_comment.sql", string(mig3Raw))
	require.NoError(t, err)
	require.Equal(t, `COMMENT ON TABLE "articles" IS NULL;`, strings.TrimSpace(mig3.UpSQL))
	require.Equal(t, `COMMENT ON TABLE "articles" IS 'Updated articles table';`, strings.TrimSpace(mig3.DownSQL))

	// Fresh generator replaying all three migrations must report NO changes.
	gen3Reload, err := generate.NewMigrationGeneratorForDriver(modelsDir, migDir, core.DriverPostgreSQL)
	require.NoError(t, err)
	planNoop3, err := gen3Reload.Plan(generate.GenerateOptions{WithDown: true})
	require.NoError(t, err)
	require.False(t, planNoop3.HasChanges(), "expected no changes after third migration, got:\n%s", planNoop3.UpSQL)
}

func TestSQLiteCommentsIgnoredRoundTrip(t *testing.T) {
	modelsDir := t.TempDir()
	migDir := t.TempDir()
	modelFile := filepath.Join(modelsDir, "article.go")

	v1 := `package models

import "github.com/gosaz-dev/gosaz/schema"

type Article struct {
	schema.BaseSchema
}

func (Article) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("title", schema.Required(), schema.DBComment("Public headline")),
	}
}

func (Article) Meta() schema.Meta {
	return schema.Meta{
		TableName:    "articles",
		TableComment: "Published articles",
	}
}
`
	require.NoError(t, os.WriteFile(modelFile, []byte(v1), 0o600))

	gen1, err := generate.NewMigrationGeneratorForDriver(modelsDir, migDir, core.DriverSQLite)
	require.NoError(t, err)
	require.NoError(t, gen1.GenerateMigrationsWithOptions("init", generate.GenerateOptions{WithDown: true}))

	mig1Raw, err := os.ReadFile(filepath.Join(migDir, "000001_init.sql"))
	require.NoError(t, err)
	require.NotContains(t, string(mig1Raw), "COMMENT ON")

	// Fresh generator on same model reports no changes.
	gen2, err := generate.NewMigrationGeneratorForDriver(modelsDir, migDir, core.DriverSQLite)
	require.NoError(t, err)
	plan, err := gen2.Plan(generate.GenerateOptions{})
	require.NoError(t, err)
	require.False(t, plan.HasChanges())

	// Modifying only table and column comments on SQLite produces no changes.
	v2 := strings.Replace(v1, "Public headline", "Updated headline", 1)
	v2 = strings.Replace(v2, "Published articles", "Updated articles", 1)
	require.NoError(t, os.WriteFile(modelFile, []byte(v2), 0o600))

	gen3, err := generate.NewMigrationGeneratorForDriver(modelsDir, migDir, core.DriverSQLite)
	require.NoError(t, err)
	planAfterCommentEdit, err := gen3.Plan(generate.GenerateOptions{})
	require.NoError(t, err)
	require.False(t, planAfterCommentEdit.HasChanges())
	require.Empty(t, planAfterCommentEdit.Changes)
}
