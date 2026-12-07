package migrations

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gosaz-dev/gosaz/cli/commands/generation"
	"github.com/gosaz-dev/gosaz/cli/core"
)

func captureMigrationOutput(t *testing.T, run func() error) (string, error) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	runErr := run()
	w.Close()
	os.Stdout = old
	var out bytes.Buffer
	_, err = out.ReadFrom(r)
	r.Close()
	if err != nil {
		t.Fatal(err)
	}
	return out.String(), runErr
}
func createMigrationCommand(t *testing.T, path string, flags []string, name string) (string, error) {
	t.Helper()
	c := NewMakeMigrationsCommand()
	def := c.Definition()
	if err := def.ParseFlags(append([]string{"--path", path}, flags...)); err != nil {
		t.Fatal(err)
	}
	var direct bytes.Buffer
	def.SetOut(&direct)
	stdout, err := captureMigrationOutput(t, func() error {
		return c.Execute(&core.Context{Cmd: def, Config: migrationConfig(filepath.Join(t.TempDir(), "app.db"))}, []string{name})
	})
	return direct.String() + stdout, err
}

// makemigrations writes an empty file to the chosen directory.
func TestMakeMigrationsWritesEmptyFileToChosenDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "chosen")
	_, err := createMigrationCommand(t, dir, []string{"--empty"}, "blank")
	if err != nil {
		t.Fatal(err)
	}
	assertEmptyMigration(t, dir)
}

func assertEmptyMigration(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "000001_blank.sql" {
		t.Fatalf("unexpected migration files: %v", entries)
	}
	data, err := os.ReadFile(filepath.Join(dir, entries[0].Name()))
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != 0 {
		t.Fatalf("migration has content: %q", data)
	}
}

// --auto reads the selected models and generates their table SQL.
func TestMakeMigrationsAutoGeneratesSQLFromChosenModels(t *testing.T) {
	root := t.TempDir()
	models := filepath.Join(root, "custom_models")
	migrations := filepath.Join(root, "chosen")
	if err := os.Mkdir(models, 0700); err != nil {
		t.Fatal(err)
	}
	source := `package models
import "github.com/gosaz-dev/gosaz/schema"
type Widget struct { schema.BaseSchema; ID int64 }
func (Widget) Fields() []schema.Field { return []schema.Field{schema.Int64Field("id",schema.Primary(),schema.AutoIncrement()),schema.StringField("name")} }
func (Widget) Meta() schema.Meta { return schema.Meta{TableName:"widgets"} }
`
	if err := os.WriteFile(filepath.Join(models, "models.go"), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	_, err := createMigrationCommand(t, migrations, []string{"--models", models, "--auto"}, "initial")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(migrations, "000001_initial.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ToLower(string(data)), "create table if not exists widgets") {
		t.Fatalf("generated SQL: %q", data)
	}
}

func TestGenerateThenMakeMigrationsWithConstDefault(t *testing.T) {
	root := t.TempDir()
	models := filepath.Join(root, "models")
	migrations := filepath.Join(root, "migrations")
	if err := os.Mkdir(models, 0o700); err != nil {
		t.Fatal(err)
	}
	source := `package models
import "github.com/gosaz-dev/gosaz/schema"
const PriorityNormal = 2
type Task struct { TaskGenerated }
func (Task) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.Int64Field("priority", schema.Default(PriorityNormal)),
	}
}
func (Task) Meta() schema.Meta { return schema.Meta{TableName: "tasks"} }
`
	if err := os.WriteFile(filepath.Join(models, "models.go"), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	generate := generation.NewGenerateCommand()
	def := generate.Definition()
	if err := def.ParseFlags([]string{"--models", models, "--strict"}); err != nil {
		t.Fatal(err)
	}
	if err := generate.Execute(&core.Context{Cmd: def}, nil); err != nil {
		t.Fatal(err)
	}
	_, err := createMigrationCommand(t, migrations, []string{"--models", models, "--auto"}, "initial")
	if err != nil {
		t.Fatal(err)
	}
	sql, err := os.ReadFile(filepath.Join(migrations, "000001_initial.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(sql), `"priority" INTEGER DEFAULT 2`) {
		t.Fatalf("generated SQL: %s", sql)
	}
}

// lint reports issues from the selected migration directory.
func TestLintChecksFilesInChosenMigrationDirectory(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "000001_bad.sql"), []byte("CREATE TABLE widgets (id INT);"), 0600); err != nil {
		t.Fatal(err)
	}
	c := NewLintCommand()
	def := c.Definition()
	if err := def.ParseFlags([]string{"--path", dir}); err != nil {
		t.Fatal(err)
	}
	output, err := captureMigrationOutput(t, func() error { return c.Execute(&core.Context{Cmd: def}, nil) })
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output, "000001_bad.sql") || !strings.Contains(output, "Summary:") {
		t.Fatalf("lint output: %s", output)
	}
}

// verbose lint includes SQL parse errors from the selected files.
func TestLintVerboseIncludesParseErrors(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "000001_bad.sql"), []byte("CREATE TABLE widgets ("), 0600); err != nil {
		t.Fatal(err)
	}
	c := NewLintCommand()
	def := c.Definition()
	if err := def.ParseFlags([]string{"--path", dir, "--verbose"}); err != nil {
		t.Fatal(err)
	}
	output, _ := captureMigrationOutput(t, func() error { return c.Execute(&core.Context{Cmd: def}, nil) })
	if !strings.Contains(output, "Parse warnings") {
		t.Fatalf("verbose parse output: %s", output)
	}
}
