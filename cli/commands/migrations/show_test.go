package migrations

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/gosaz-dev/gosaz/config"
	migratecore "github.com/gosaz-dev/gosaz/db/migrate/core"
	"github.com/gosaz-dev/gosaz/db/migrate/generate"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

func driverMigrationConfig(driver, dbPath string) *config.Config {
	cfg := &config.Config{Viper: viper.New()}
	cfg.Set("database.driver", driver)
	if dbPath != "" {
		cfg.Set("database.name", dbPath)
	}
	return cfg
}

func runShowCommand(t *testing.T, driver, modelsDir, migrationsDir string, extraFlags ...string) (string, error) {
	t.Helper()
	cmd := NewShowCommand().Definition()
	flags := append([]string{"--models", modelsDir, "--path", migrationsDir}, extraFlags...)
	require.NoError(t, cmd.ParseFlags(flags))
	var out bytes.Buffer
	cmd.SetOut(&out)
	err := NewShowCommand().Execute(&core.Context{
		Cmd:    cmd,
		Config: driverMigrationConfig(driver, filepath.Join(t.TempDir(), "app.db")),
	}, nil)
	return out.String(), err
}

func runMakeMigrationsAuto(t *testing.T, driver, modelsDir, migrationsDir, name string) (string, error) {
	t.Helper()
	cmd := NewMakeMigrationsCommand().Definition()
	require.NoError(t, cmd.ParseFlags([]string{"--models", modelsDir, "--path", migrationsDir, "--auto"}))
	var out bytes.Buffer
	cmd.SetOut(&out)
	err := NewMakeMigrationsCommand().Execute(&core.Context{
		Cmd:    cmd,
		Config: driverMigrationConfig(driver, filepath.Join(t.TempDir(), "app.db")),
	}, []string{name})
	return out.String(), err
}

func TestMigrationRelationColumns(t *testing.T) {
	const source = `package models
import "github.com/gosaz-dev/gosaz/schema"
type List struct { schema.BaseSchema }
func (List) Fields() []schema.Field { return []schema.Field{TARGET} }
func (List) Meta() schema.Meta { return schema.Meta{TableName: "lists"} }
type Task struct { schema.BaseSchema }
func (Task) Fields() []schema.Field {
	return []schema.Field{schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()), COLUMN}
}
func (Task) Relations() []schema.Relation {
	return []schema.Relation{schema.RELATION("list_id", "List")}
}
`
	for _, tc := range []struct {
		name, relation, field, target, wantError string
	}{
		{"missing foreign key", "ForeignKeyField", "", "Int64Field", `Task.list_id: ForeignKeyField "list_id" has no column; add schema.Int64Field("list_id") to Fields()`},
		{"missing one-to-one", "OneToOneField", "", "Int64Field", `Task.list_id: OneToOneField "list_id" has no column; add schema.Int64Field("list_id") to Fields()`},
		{"missing UUID foreign key", "ForeignKeyField", "", "UUIDField", `add schema.UUIDField("list_id") to Fields()`},
		{"wrong type for integer", "ForeignKeyField", "UUIDField", "Int64Field", `Task.list_id: ForeignKeyField "list_id" uses schema.UUIDField`},
		{"wrong type for UUID", "OneToOneField", "Int64Field", "UUIDField", `Task.list_id: OneToOneField "list_id" uses schema.Int64Field`},
		{"valid foreign key", "ForeignKeyField", "Int64Field", "Int64Field", ""},
		{"valid one-to-one with UUID", "OneToOneField", "UUIDField", "UUIDField", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			modelsDir := filepath.Join(root, "models")
			migrationsDir := filepath.Join(root, "migrations")
			require.NoError(t, os.Mkdir(modelsDir, 0700))
			var column string
			if tc.field != "" {
				column = "schema." + tc.field + `("list_id"),`
			}
			models := strings.NewReplacer(
				"COLUMN", column,
				"TARGET", "schema."+tc.target+`("id", schema.Primary())`,
				"RELATION", tc.relation,
			).Replace(source)
			require.NoError(t, os.WriteFile(filepath.Join(modelsDir, "models.go"), []byte(models), 0600))

			gen, err := generate.NewMigrationGeneratorForDriver(modelsDir, migrationsDir, migratecore.Driver("postgres"))
			require.NoError(t, err)
			plan, planErr := gen.Plan(generate.GenerateOptions{})
			_, makeErr := runMakeMigrationsAuto(t, "postgres", modelsDir, migrationsDir, "initial")
			if tc.wantError != "" {
				require.ErrorContains(t, planErr, tc.wantError)
				require.ErrorContains(t, makeErr, tc.wantError)
				_, err := runShowCommand(t, "postgres", modelsDir, migrationsDir)
				require.ErrorContains(t, err, tc.wantError)
				require.NoFileExists(t, filepath.Join(migrationsDir, "000001_initial.sql"))
				return
			}
			require.NoError(t, planErr)
			require.True(t, plan.HasChanges())
			require.NoError(t, makeErr)
			sql, err := os.ReadFile(filepath.Join(migrationsDir, "000001_initial.sql"))
			require.NoError(t, err)
			require.Contains(t, string(sql), `FOREIGN KEY ("list_id") REFERENCES lists (id)`)
		})
	}
}

func TestMigrateShowInSyncMatchesMakeMigrations(t *testing.T) {
	const modelSource = `package models

import "github.com/gosaz-dev/gosaz/schema"

type Article struct {
	schema.BaseSchema
	ID int64
}

func (Article) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("title", schema.Required(), schema.MaxLength(120)),
		schema.TextField("body", schema.Optional()),
		schema.BoolField("published", schema.Default(false)),
		schema.DateTimeField("created_at", schema.Required()),
	}
}

func (Article) Meta() schema.Meta {
	return schema.Meta{TableName: "articles"}
}
`

	for _, driver := range []string{"postgres", "sqlite3"} {
		t.Run(driver, func(t *testing.T) {
			root := t.TempDir()
			modelsDir := filepath.Join(root, "models")
			migDir := filepath.Join(root, "migrations")
			require.NoError(t, os.MkdirAll(modelsDir, 0700))
			require.NoError(t, os.WriteFile(filepath.Join(modelsDir, "models.go"), []byte(modelSource), 0600))

			out, err := runMakeMigrationsAuto(t, driver, modelsDir, migDir, "init")
			require.NoError(t, err, out)
			require.Contains(t, out, "000001_init.sql")

			// Verify makemigrations itself sees no changes.
			out, err = runMakeMigrationsAuto(t, driver, modelsDir, migDir, "probe")
			require.NoError(t, err, out)
			require.Contains(t, out, "No changes detected")

			// Verify migrate show reports no changes (plain and --sql).
			showOut, err := runShowCommand(t, driver, modelsDir, migDir)
			require.NoError(t, err, showOut)
			require.Contains(t, showOut, "No changes detected")
			require.NotContains(t, showOut, "Changes detected:")

			showSQLOut, err := runShowCommand(t, driver, modelsDir, migDir, "--sql")
			require.NoError(t, err, showSQLOut)
			require.Contains(t, showSQLOut, "No changes detected")
		})
	}
}

func TestMigrateShowRejectsParserDiagnostics(t *testing.T) {
	const unsupportedSource = `package models

import "github.com/gosaz-dev/gosaz/schema"

type Note struct {
	schema.BaseSchema
	ID int64
}

func (Note) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("title", customHelperOption()),
	}
}

func (Note) Meta() schema.Meta {
	return schema.Meta{TableName: "notes"}
}
`
	root := t.TempDir()
	modelsDir := filepath.Join(root, "models")
	migDir := filepath.Join(root, "migrations")
	require.NoError(t, os.MkdirAll(modelsDir, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(modelsDir, "models.go"), []byte(unsupportedSource), 0600))

	_, err := runShowCommand(t, "postgres", modelsDir, migDir)
	require.Error(t, err)
	require.True(t, strings.Contains(err.Error(), "unsupported model expressions"), "got: %v", err)
}

func TestMigrateShowPreviewsPendingChanges(t *testing.T) {
	const v1 = `package models

import "github.com/gosaz-dev/gosaz/schema"

type Item struct {
	schema.BaseSchema
	ID int64
}

func (Item) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("name", schema.Required(), schema.MaxLength(100)),
	}
}

func (Item) Meta() schema.Meta {
	return schema.Meta{TableName: "items"}
}
`
	const v2 = `package models

import "github.com/gosaz-dev/gosaz/schema"

type Item struct {
	schema.BaseSchema
	ID int64
}

func (Item) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("name", schema.Required(), schema.MaxLength(100)),
		schema.StringField("sku", schema.Optional(), schema.MaxLength(50)),
	}
}

func (Item) Meta() schema.Meta {
	return schema.Meta{TableName: "items"}
}
`
	for _, driver := range []string{"postgres", "sqlite3"} {
		t.Run(driver, func(t *testing.T) {
			root := t.TempDir()
			modelsDir := filepath.Join(root, "models")
			migDir := filepath.Join(root, "migrations")
			require.NoError(t, os.MkdirAll(modelsDir, 0700))
			require.NoError(t, os.WriteFile(filepath.Join(modelsDir, "models.go"), []byte(v1), 0600))

			_, err := runMakeMigrationsAuto(t, driver, modelsDir, migDir, "init")
			require.NoError(t, err)

			require.NoError(t, os.WriteFile(filepath.Join(modelsDir, "models.go"), []byte(v2), 0600))

			out, err := runShowCommand(t, driver, modelsDir, migDir)
			require.NoError(t, err, out)
			require.Contains(t, out, "Changes detected:")
			require.Contains(t, out, "ALTER TABLE")
			require.Contains(t, out, "sku")
		})
	}
}

func TestMigrationPlanHasChangesIgnoresWhitespaceOnlySQL(t *testing.T) {
	emptyPlan := &generate.MigrationPlan{
		Changes: []migratecore.Change{&migratecore.ModifyColumn{Table: "orders"}},
		UpSQL:   "   \n\t  ",
	}
	require.False(t, emptyPlan.HasChanges())
}
