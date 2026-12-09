package generate_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	codegen "github.com/gosaz-dev/gosaz/codegen"
	"github.com/gosaz-dev/gosaz/db/migrate/core"
	"github.com/gosaz-dev/gosaz/db/migrate/generate"
)

const (
	authModelSrc = `package auth

import "github.com/gosaz-dev/gosaz/schema"

type User struct {
	schema.BaseSchema
	ID int64
}

func (User) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("email", schema.Required()),
	}
}

func (User) Meta() schema.Meta {
	return schema.Meta{TableName: "users"}
}
`

	authModelImplicitTableSrc = `package auth

import "github.com/gosaz-dev/gosaz/schema"

type UserAccount struct {
	schema.BaseSchema
	ID int64
}

func (UserAccount) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("email", schema.Required()),
	}
}
`

	blogModelSrc = `package blog

import "github.com/gosaz-dev/gosaz/schema"

type Example struct {
	schema.BaseSchema
	ID int64
}

func (Example) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("title", schema.Required()),
	}
}

func (Example) Meta() schema.Meta {
	return schema.Meta{TableName: "examples"}
}
`

	blogModelUpdatedSrc = `package blog

import "github.com/gosaz-dev/gosaz/schema"

type Example struct {
	schema.BaseSchema
	ID int64
}

func (Example) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("title", schema.Required()),
		schema.StringField("slug", schema.Optional()),
	}
}

func (Example) Meta() schema.Meta {
	return schema.Meta{TableName: "examples"}
}
`

	shopDuplicateModelSrc = `package shop

import "github.com/gosaz-dev/gosaz/schema"

type Example struct {
	schema.BaseSchema
	ID int64
}

func (Example) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("name", schema.Required()),
	}
}

func (Example) Meta() schema.Meta {
	return schema.Meta{TableName: "examples"}
}
`

	initialDualTableSQL = `-- gosaz:up
CREATE TABLE users (
	id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
	email TEXT NOT NULL
);

CREATE TABLE examples (
	id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
	title TEXT NOT NULL
);
`

	initialImplicitTableSQL = `-- gosaz:up
CREATE TABLE "User_Accounts" (
	id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
	email TEXT NOT NULL
);

CREATE TABLE examples (
	id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
	title TEXT NOT NULL
);
`
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
}

func TestPlanSubsetModels(t *testing.T) {
	tests := []struct {
		name            string
		setup           func(t *testing.T, root string) (modelsDir, migrationsDir string)
		wantErrContains []string
		wantDropTables  []string
		wantSQLContains []string
		wantSQLAbsent   []string
	}{
		{
			name: "subset scan keeps out-of-scope table unchanged",
			setup: func(t *testing.T, root string) (string, string) {
				writeTestFile(t, filepath.Join(root, "go.mod"), "module example.com/testapp\n\ngo 1.26\n")
				writeTestFile(t, filepath.Join(root, "app", "auth", "models.go"), authModelSrc)
				writeTestFile(t, filepath.Join(root, "app", "blog", "models.go"), blogModelUpdatedSrc)
				migrationsDir := filepath.Join(root, "migrations")
				writeTestFile(t, filepath.Join(migrationsDir, "000001_initial.sql"), initialDualTableSQL)
				return filepath.Join(root, "app", "blog"), migrationsDir
			},
			wantDropTables:  nil,
			wantSQLContains: []string{"ALTER TABLE", "examples", "slug"},
			wantSQLAbsent:   []string{"users", "DROP TABLE"},
		},
		{
			name: "subset scan matches out-of-scope model with implicit table name",
			setup: func(t *testing.T, root string) (string, string) {
				writeTestFile(t, filepath.Join(root, "go.mod"), "module example.com/testapp\n\ngo 1.26\n")
				writeTestFile(t, filepath.Join(root, "app", "auth", "models.go"), authModelImplicitTableSrc)
				writeTestFile(t, filepath.Join(root, "app", "blog", "models.go"), blogModelSrc)
				migrationsDir := filepath.Join(root, "migrations")
				writeTestFile(t, filepath.Join(migrationsDir, "000001_initial.sql"), initialImplicitTableSQL)
				return filepath.Join(root, "app", "blog"), migrationsDir
			},
			wantDropTables: nil,
			wantSQLAbsent:  []string{"user_accounts", "DROP TABLE"},
		},
		{
			name: "subset scan still drops table when model is deleted from project",
			setup: func(t *testing.T, root string) (string, string) {
				writeTestFile(t, filepath.Join(root, "go.mod"), "module example.com/testapp\n\ngo 1.26\n")
				writeTestFile(t, filepath.Join(root, "app", "blog", "models.go"), blogModelSrc)
				migrationsDir := filepath.Join(root, "migrations")
				writeTestFile(t, filepath.Join(migrationsDir, "000001_initial.sql"), initialDualTableSQL)
				return filepath.Join(root, "app", "blog"), migrationsDir
			},
			wantDropTables:  []string{"users"},
			wantSQLContains: []string{"DROP TABLE", "users"},
		},
		{
			name: "subset scan fails loudly when project root cannot be scanned",
			setup: func(t *testing.T, root string) (string, string) {
				writeTestFile(t, filepath.Join(root, "go.mod"), "module example.com/testapp\n\ngo 1.26\n")
				writeTestFile(t, filepath.Join(root, "app", "auth", "models.go"), "package auth\nthis is invalid go syntax {\n")
				writeTestFile(t, filepath.Join(root, "app", "blog", "models.go"), blogModelSrc)
				migrationsDir := filepath.Join(root, "migrations")
				writeTestFile(t, filepath.Join(migrationsDir, "000001_initial.sql"), initialDualTableSQL)
				return filepath.Join(root, "app", "blog"), migrationsDir
			},
			wantErrContains: []string{"users"},
		},
		{
			name: "duplicate table names fail validation",
			setup: func(t *testing.T, root string) (string, string) {
				writeTestFile(t, filepath.Join(root, "go.mod"), "module example.com/testapp\n\ngo 1.26\n")
				writeTestFile(t, filepath.Join(root, "app", "blog", "models.go"), blogModelSrc)
				writeTestFile(t, filepath.Join(root, "app", "shop", "models.go"), shopDuplicateModelSrc)
				migrationsDir := filepath.Join(root, "migrations")
				require.NoError(t, os.MkdirAll(migrationsDir, 0o755))
				return filepath.Join(root, "app"), migrationsDir
			},
			wantErrContains: []string{`models blog.Example and shop.Example both map to table "examples"`},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			modelsDir, migrationsDir := tc.setup(t, root)

			gen, err := generate.NewMigrationGeneratorForDriver(modelsDir, migrationsDir, core.DriverPostgreSQL)
			require.NoError(t, err)

			plan, err := gen.Plan(generate.GenerateOptions{})
			if len(tc.wantErrContains) > 0 {
				require.Error(t, err)
				for _, substr := range tc.wantErrContains {
					assert.Contains(t, err.Error(), substr)
				}
				return
			}

			require.NoError(t, err)
			var dropped []string
			for _, ch := range plan.Changes {
				if dt, ok := ch.(*core.DropTable); ok {
					dropped = append(dropped, dt.Table)
				}
			}
			assert.Equal(t, tc.wantDropTables, dropped)
			for _, substr := range tc.wantSQLContains {
				assert.Contains(t, plan.UpSQL, substr)
			}
			for _, substr := range tc.wantSQLAbsent {
				assert.NotContains(t, plan.UpSQL, substr)
			}
		})
	}
}

func TestParseDirectorySkipsNonSourceTrees(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "app", "blog", "models.go"), blogModelSrc)
	writeTestFile(t, filepath.Join(root, "vendor", "dep", "models.go"), authModelSrc)
	writeTestFile(t, filepath.Join(root, ".hidden", "models.go"), shopDuplicateModelSrc)
	writeTestFile(t, filepath.Join(root, "node_modules", "pkg", "models.go"), authModelImplicitTableSrc)
	writeTestFile(t, filepath.Join(root, "testdata", "models.go"), authModelSrc)

	defs, err := codegen.NewASTParser().ParseDirectory(root)
	require.NoError(t, err)
	require.Len(t, defs, 1)
	assert.Equal(t, "Example", defs[0].Name)
	assert.Equal(t, "blog", defs[0].Package)

	// Passing "." as the root directory must still descend into it.
	t.Chdir(root)
	defsDot, err := codegen.NewASTParser().ParseDirectory(".")
	require.NoError(t, err)
	require.Len(t, defsDot, 1)
	assert.Equal(t, "Example", defsDot[0].Name)
}
