package generate_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/gosaz-dev/gosaz/db/migrate/generate"
	"github.com/gosaz-dev/gosaz/db/migrate/state"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNewMigrationGeneratorBackwardsCompatibility ensures the original 5-arg signature still works
func TestNewMigrationGeneratorBackwardsCompatibility(t *testing.T) {
	// This should compile and work with the original 5-argument signature
	_, err := generate.NewMigrationGenerator(
		"models",     // modelsDir
		"migrations", // migrationsDir
		nil,          // detector
		nil,          // sqlBuilder
		nil,          // stateManager
	)
	if err != nil {
		t.Fatalf("NewMigrationGenerator with 5 args failed: %v", err)
	}
}

// TestNewMigrationGeneratorUsesDefaultDriver ensures the backwards compatible function uses the default driver
func TestNewMigrationGeneratorUsesDefaultDriver(t *testing.T) {
	gen, err := generate.NewMigrationGenerator(
		"models",     // modelsDir
		"migrations", // migrationsDir
		nil,          // detector
		nil,          // sqlBuilder
		nil,          // stateManager
	)
	if err != nil {
		t.Fatalf("NewMigrationGenerator failed: %v", err)
	}
	if gen == nil {
		t.Fatalf("NewMigrationGenerator returned nil")
	}
	// We can't easily test the driver value without mocking config, but we can ensure it's not nil
	// The driver field is unexported, so we can't access it directly in tests
	// We'll rely on the fact that the function doesn't return an error to indicate it worked
}

// TestNewMigrationGeneratorWithDriverIsAvailable ensures the new driver-aware function exists
func TestNewMigrationGeneratorWithDriverIsAvailable(t *testing.T) {
	_, err := generate.NewMigrationGeneratorWithDriver(
		"models",     // modelsDir
		"migrations", // migrationsDir
		"postgres",   // driver
		nil,          // detector
		nil,          // sqlBuilder
		nil,          // stateManager
	)
	if err != nil {
		t.Fatalf("NewMigrationGeneratorWithDriver failed: %v", err)
	}
}

// Migrations inspect model AST for diffs
func TestMigrationsInspectModelASTForDiffs(t *testing.T) {
	tmpDir := t.TempDir()
	modelsDir := filepath.Join(tmpDir, "models")
	migrationsDir := filepath.Join(tmpDir, "migrations")
	require.NoError(t, os.MkdirAll(modelsDir, 0755))
	require.NoError(t, os.MkdirAll(migrationsDir, 0755))

	modelSrc := `package models

import "github.com/gosaz-dev/gosaz/schema"

type Note struct {
	schema.BaseSchema
	ID int64
}

func (Note) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("title"),
	}
}

func (Note) Meta() schema.Meta {
	return schema.Meta{TableName: "notes"}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(modelsDir, "note.go"), []byte(modelSrc), 0644))

	gen, err := generate.NewMigrationGeneratorForDriver(modelsDir, migrationsDir, "sqlite")
	require.NoError(t, err)

	err = gen.GenerateMigrations("create_notes")
	require.NoError(t, err)

	entries, err := os.ReadDir(migrationsDir)
	require.NoError(t, err)
	require.NotEmpty(t, entries)

	var foundUpSQL bool
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".sql") {
			foundUpSQL = true
			content, readErr := os.ReadFile(filepath.Join(migrationsDir, entry.Name()))
			require.NoError(t, readErr)
			assert.NotContains(t, string(content), "-- gosaz:down")
			assert.Contains(t, string(content), "CREATE TABLE")
			assert.NotContains(t, string(content), "-- gosaz:down")
			assert.Contains(t, string(content), "notes")
		}
	}
	assert.True(t, foundUpSQL, "expected .sql migration file generated from model AST diff")
}

func TestGenerateMigrationsCreatesMigrationsDirWithRestrictedPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not preserve Unix directory permissions")
	}

	tmpDir := t.TempDir()
	modelsDir := filepath.Join(tmpDir, "models")
	migrationsDir := filepath.Join(tmpDir, "migrations")
	require.NoError(t, os.MkdirAll(modelsDir, 0755))

	modelSrc := `package models

import "github.com/gosaz-dev/gosaz/schema"

type Note struct {
	schema.BaseSchema
	ID int64
}

func (Note) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("title"),
	}
}

func (Note) Meta() schema.Meta {
	return schema.Meta{TableName: "notes"}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(modelsDir, "note.go"), []byte(modelSrc), 0644))

	gen, err := generate.NewMigrationGeneratorForDriver(modelsDir, migrationsDir, "sqlite")
	require.NoError(t, err)
	require.NoError(t, gen.GenerateMigrations("create_notes"))

	info, err := os.Stat(migrationsDir)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0750), info.Mode().Perm())
}

func TestMigrationGeneratorPlanDoesNotWriteFiles(t *testing.T) {
	const modelSrc = `package models

import "github.com/gosaz-dev/gosaz/schema"

type Note struct {
	schema.BaseSchema
	ID int64
}

func (Note) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("title", schema.Required()),
	}
}

func (Note) Meta() schema.Meta {
	return schema.Meta{TableName: "notes"}
}
`

	tmpDir := t.TempDir()
	modelsDir := filepath.Join(tmpDir, "models")
	migrationsDir := filepath.Join(tmpDir, "migrations")
	require.NoError(t, os.MkdirAll(modelsDir, 0700))

	// Empty models dir -> NoModels=true, no error, no files created.
	gen, err := generate.NewMigrationGeneratorForDriverWithOptions(modelsDir, migrationsDir, "sqlite", state.LoaderOptions{Verbose: true})
	require.NoError(t, err)
	plan, err := gen.Plan(generate.GenerateOptions{WithDown: true})
	require.NoError(t, err)
	require.True(t, plan.NoModels)
	require.False(t, plan.HasChanges())
	_, statErr := os.Stat(migrationsDir)
	require.ErrorIs(t, statErr, os.ErrNotExist)

	// With model present -> returns changes, up/down SQL, without writing files.
	require.NoError(t, os.WriteFile(filepath.Join(modelsDir, "note.go"), []byte(modelSrc), 0600))
	gen, err = generate.NewMigrationGeneratorForDriverWithOptions(modelsDir, migrationsDir, "sqlite", state.LoaderOptions{Verbose: true})
	require.NoError(t, err)
	plan, err = gen.Plan(generate.GenerateOptions{WithDown: true})
	require.NoError(t, err)
	require.False(t, plan.NoModels)
	require.True(t, plan.HasChanges())
	require.NotEmpty(t, plan.Changes)
	require.Contains(t, plan.UpSQL, "CREATE TABLE")
	require.Contains(t, plan.DownSQL, "DROP TABLE")
	_, statErr = os.Stat(migrationsDir)
	require.ErrorIs(t, statErr, os.ErrNotExist)

	// After GenerateMigrations writes the file, Plan reports no changes.
	require.NoError(t, gen.GenerateMigrations("create_notes"))
	genAfter, err := generate.NewMigrationGeneratorForDriver(modelsDir, migrationsDir, "sqlite")
	require.NoError(t, err)
	planAfter, err := genAfter.Plan(generate.GenerateOptions{WithDown: true})
	require.NoError(t, err)
	require.False(t, planAfter.NoModels)
	require.False(t, planAfter.HasChanges())
}
