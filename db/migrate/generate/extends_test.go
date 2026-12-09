package generate_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	codegen "github.com/gosaz-dev/gosaz/codegen"
	"github.com/gosaz-dev/gosaz/db/migrate/core"
	"github.com/gosaz-dev/gosaz/db/migrate/generate"
	"github.com/gosaz-dev/gosaz/db/migrate/sqlfile"
	"github.com/gosaz-dev/gosaz/schema"
)

func TestExtendsIdentityUserMigrations(t *testing.T) {
	for _, driver := range []core.Driver{core.DriverPostgreSQL, core.DriverSQLite} {
		t.Run(string(driver), func(t *testing.T) {
			dir := t.TempDir()
			modelsDir := filepath.Join(dir, "models")
			migrationsDir := filepath.Join(dir, "migrations")
			require.NoError(t, os.MkdirAll(modelsDir, 0o700))

			modelFile := filepath.Join(modelsDir, "models.go")
			writeModels := func(src string) {
				require.NoError(t, os.WriteFile(modelFile, []byte(src), 0o600))
			}

			runGenerate := func(name string) []string {
				before, err := filepath.Glob(filepath.Join(migrationsDir, "*.sql"))
				require.NoError(t, err)
				beforeSet := make(map[string]bool, len(before))
				for _, f := range before {
					beforeSet[f] = true
				}
				gen, err := generate.NewMigrationGeneratorForDriver(modelsDir, migrationsDir, driver)
				require.NoError(t, err)
				require.NoError(t, gen.GenerateMigrations(name))
				after, err := filepath.Glob(filepath.Join(migrationsDir, "*.sql"))
				require.NoError(t, err)
				var added []string
				for _, f := range after {
					if !beforeSet[f] {
						added = append(added, f)
					}
				}
				return added
			}

			// 1. Initial extending model with nullable phone field.
			writeModels(`package models

import "github.com/gosaz-dev/gosaz/schema"

type User struct{ schema.BaseSchema }

func (User) Fields() []schema.Field {
	return []schema.Field{
		schema.StringField("phone", schema.Optional()),
	}
}

func (User) Meta() schema.Meta {
	return schema.Meta{Extends: schema.ExtendsIdentityUser}
}
`)
			added := runGenerate("add_user_phone")
			require.Len(t, added, 1)
			raw, err := os.ReadFile(added[0])
			require.NoError(t, err)
			mig, err := sqlfile.ParseFile(filepath.Base(added[0]), string(raw))
			require.NoError(t, err)
			upper := strings.ToUpper(mig.UpSQL)
			assert.Contains(t, upper, "ALTER TABLE")
			assert.Contains(t, mig.UpSQL, "users")
			assert.Contains(t, upper, "ADD COLUMN")
			assert.Contains(t, mig.UpSQL, "phone")
			assert.NotContains(t, upper, "CREATE TABLE")

			// 2. Second run with no changes writes no new migration.
			assert.Empty(t, runGenerate("unchanged"))

			// 3. Adding a second nullable field writes only that ADD COLUMN.
			writeModels(`package models

import "github.com/gosaz-dev/gosaz/schema"

type User struct{ schema.BaseSchema }

func (User) Fields() []schema.Field {
	return []schema.Field{
		schema.StringField("phone", schema.Optional()),
		schema.StringField("company", schema.Optional()),
	}
}

func (User) Meta() schema.Meta {
	return schema.Meta{Extends: schema.ExtendsIdentityUser}
}
`)
			added = runGenerate("add_user_company")
			require.Len(t, added, 1)
			raw, err = os.ReadFile(added[0])
			require.NoError(t, err)
			mig, err = sqlfile.ParseFile(filepath.Base(added[0]), string(raw))
			require.NoError(t, err)
			upper = strings.ToUpper(mig.UpSQL)
			assert.Contains(t, upper, "ALTER TABLE")
			assert.Contains(t, mig.UpSQL, "users")
			assert.Contains(t, upper, "ADD COLUMN")
			assert.Contains(t, mig.UpSQL, "company")
			assert.NotContains(t, mig.UpSQL, "phone")
			assert.NotContains(t, upper, "CREATE TABLE")

			// 4. Removing the extending model emits DROP COLUMN, never DROP TABLE.
			writeModels(`package models

import "github.com/gosaz-dev/gosaz/schema"

type Note struct{ schema.BaseSchema }

func (Note) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("title", schema.Required()),
	}
}

func (Note) Meta() schema.Meta {
	return schema.Meta{TableName: "notes"}
}
`)
			added = runGenerate("remove_user_extras")
			require.Len(t, added, 1)
			raw, err = os.ReadFile(added[0])
			require.NoError(t, err)
			mig, err = sqlfile.ParseFile(filepath.Base(added[0]), string(raw))
			require.NoError(t, err)
			upper = strings.ToUpper(mig.UpSQL)
			assert.Contains(t, upper, "DROP COLUMN")
			assert.Contains(t, mig.UpSQL, "phone")
			assert.Contains(t, mig.UpSQL, "company")
			assert.NotContains(t, upper, "DROP TABLE")
		})
	}
}

func TestDetectorExtendsNewAndRemoved(t *testing.T) {
	detector := generate.NewDetectorForDriver(core.DriverPostgreSQL)

	orgModel := &codegen.ModelDefinition{
		Name: "Org",
		Meta: codegen.MetaDefinition{TableName: "orgs"},
		Fields: []codegen.FieldDefinition{
			{Name: "id", Type: "Int64Field", GoType: "int64", PrimaryKey: true, AutoIncrement: true, Required: true},
		},
	}
	userModel := &codegen.ModelDefinition{
		Name: "AppUser",
		Meta: codegen.MetaDefinition{
			Extends: schema.ExtendsIdentityUser,
			Indexes: []codegen.IndexDefinition{
				{Name: "idx_users_phone", Fields: []string{"phone"}},
			},
		},
		Fields: []codegen.FieldDefinition{
			{Name: "phone", Type: "StringField", GoType: "string"},
			{Name: "org_id", Type: "Int64Field", GoType: "int64"},
		},
		Relations: []codegen.RelationDefinition{
			{Name: "org_id", Type: "ForeignKeyField", To: "Org", Options: map[string]interface{}{"on_delete": "SET_NULL"}},
		},
	}

	// New extending model: AddColumn in field order, AddIndex, AddForeignKey, no CreateTable for users.
	changes, err := detector.DetectChanges([]*codegen.ModelDefinition{orgModel, userModel}, nil)
	require.NoError(t, err)

	var userAddedCols []string
	var hasUserIdx, hasUserFK bool
	for _, ch := range changes {
		switch c := ch.(type) {
		case *core.CreateTable:
			assert.NotEqual(t, "users", c.TableName(), "extending model must never emit CreateTable")
		case *core.AddColumn:
			if c.Table == "users" {
				userAddedCols = append(userAddedCols, c.Column.Name)
			}
		case *core.AddIndex:
			if c.Table == "users" && c.Index.Name == "idx_users_phone" {
				hasUserIdx = true
			}
		case *core.AddForeignKey:
			if c.Table == "users" && c.Relation.Name == "org_id" {
				hasUserFK = true
			}
		}
	}
	assert.Equal(t, []string{"phone", "org_id"}, userAddedCols)
	assert.True(t, hasUserIdx, "expected AddIndex for extending model")
	assert.True(t, hasUserFK, "expected AddForeignKey for extending model")

	// Removed extending model: DropColumn for each previous field, no DropTable for users.
	changes, err = detector.DetectChanges([]*codegen.ModelDefinition{orgModel}, []*codegen.ModelDefinition{orgModel, userModel})
	require.NoError(t, err)

	var droppedCols []string
	for _, ch := range changes {
		switch c := ch.(type) {
		case *core.DropTable:
			assert.NotEqual(t, "users", c.Table, "extending model must never emit DropTable")
		case *core.DropColumn:
			if c.Table == "users" {
				require.NotNil(t, c.Column, "DropColumn must retain previous column definition")
				droppedCols = append(droppedCols, c.ColumnName)
			}
		}
	}
	assert.ElementsMatch(t, []string{"phone", "org_id"}, droppedCols)
}
