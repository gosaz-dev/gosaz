package migrations

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/stretchr/testify/require"
)

func runMakeMigrations(t *testing.T, flags []string, args []string) (string, error) {
	t.Helper()
	cmd := NewMakeMigrationsCommand().Definition()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	if err := cmd.ParseFlags(flags); err != nil {
		return out.String(), err
	}
	if cmd.Args != nil {
		if err := cmd.Args(cmd, args); err != nil {
			return out.String(), err
		}
	}
	err := NewMakeMigrationsCommand().Execute(&core.Context{
		Cmd:    cmd,
		Config: migrationConfig(filepath.Join(t.TempDir(), "app.db")),
	}, args)
	return out.String(), err
}

func TestMakeMigrationsDefaultNoNameInitial(t *testing.T) {
	root := t.TempDir()
	modelsDir := filepath.Join(root, "app", "blog")
	migDir := filepath.Join(root, "migrations")
	require.NoError(t, os.MkdirAll(modelsDir, 0o700))

	source := `package blog
import "github.com/gosaz-dev/gosaz/schema"
type Post struct { schema.BaseSchema; ID int64 }
func (Post) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("title"),
	}
}
func (Post) Meta() schema.Meta { return schema.Meta{TableName: "posts"} }
`
	require.NoError(t, os.WriteFile(filepath.Join(modelsDir, "models.go"), []byte(source), 0o600))

	out, err := runMakeMigrations(t, []string{"--path", migDir, "--models", filepath.Join(root, "app")}, nil)
	require.NoError(t, err, out)
	require.FileExists(t, filepath.Join(migDir, "000001_initial.sql"))
	data, err := os.ReadFile(filepath.Join(migDir, "000001_initial.sql"))
	require.NoError(t, err)
	require.Contains(t, strings.ToLower(string(data)), "create table if not exists posts")
}

func TestMakeMigrationsDefaultNoNameSubsequentUsesAutoPrefix(t *testing.T) {
	root := t.TempDir()
	modelsDir := filepath.Join(root, "app", "blog")
	migDir := filepath.Join(root, "migrations")
	require.NoError(t, os.MkdirAll(modelsDir, 0o700))

	v1 := `package blog
import "github.com/gosaz-dev/gosaz/schema"
type Post struct { schema.BaseSchema; ID int64 }
func (Post) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("title"),
	}
}
func (Post) Meta() schema.Meta { return schema.Meta{TableName: "posts"} }
`
	require.NoError(t, os.WriteFile(filepath.Join(modelsDir, "models.go"), []byte(v1), 0o600))

	out, err := runMakeMigrations(t, []string{"--path", migDir, "--models", filepath.Join(root, "app")}, nil)
	require.NoError(t, err, out)
	require.FileExists(t, filepath.Join(migDir, "000001_initial.sql"))

	v2 := `package blog
import "github.com/gosaz-dev/gosaz/schema"
type Post struct { schema.BaseSchema; ID int64 }
func (Post) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("title"),
		schema.TextField("body", schema.Optional()),
	}
}
func (Post) Meta() schema.Meta { return schema.Meta{TableName: "posts"} }
`
	require.NoError(t, os.WriteFile(filepath.Join(modelsDir, "models.go"), []byte(v2), 0o600))

	out, err = runMakeMigrations(t, []string{"--path", migDir, "--models", filepath.Join(root, "app")}, nil)
	require.NoError(t, err, out)

	entries, err := os.ReadDir(migDir)
	require.NoError(t, err)
	require.Len(t, entries, 2)
	require.Contains(t, entries[1].Name(), "000002_auto_")
	require.True(t, strings.HasSuffix(entries[1].Name(), ".sql"))
}

func TestMakeMigrationsEmptyWithoutNameReturnsError(t *testing.T) {
	migDir := filepath.Join(t.TempDir(), "migrations")
	_, err := runMakeMigrations(t, []string{"--path", migDir, "--empty"}, nil)
	require.Error(t, err)
	require.ErrorContains(t, err, "migration name required with --empty/--go: saz makemigrations <name> --empty")
}

func TestMakeMigrationsGoWithoutNameReturnsError(t *testing.T) {
	migDir := filepath.Join(t.TempDir(), "migrations")
	_, err := runMakeMigrations(t, []string{"--path", migDir, "--go"}, nil)
	require.Error(t, err)
	require.ErrorContains(t, err, "migration name required with --empty/--go: saz makemigrations <name> --empty")
}

func TestMakeMigrationsMissingModelsDirSuggestsAddApp(t *testing.T) {
	root := t.TempDir()
	migDir := filepath.Join(root, "migrations")
	missingDir := filepath.Join(root, "does-not-exist")

	_, err := runMakeMigrations(t, []string{"--path", migDir, "--models", missingDir}, nil)
	require.Error(t, err)
	require.ErrorContains(t, err, "saz add app")
}

func TestMakeMigrationsVerbosePrintsGeneratedSQL(t *testing.T) {
	root := t.TempDir()
	modelsDir := filepath.Join(root, "models")
	migDir := filepath.Join(root, "migrations")
	require.NoError(t, os.MkdirAll(modelsDir, 0o700))

	source := `package models
import "github.com/gosaz-dev/gosaz/schema"
type Widget struct { schema.BaseSchema; ID int64 }
func (Widget) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("name"),
	}
}
func (Widget) Meta() schema.Meta { return schema.Meta{TableName: "widgets"} }
`
	require.NoError(t, os.WriteFile(filepath.Join(modelsDir, "models.go"), []byte(source), 0o600))

	out, err := runMakeMigrations(t, []string{"--path", migDir, "--models", modelsDir, "--verbose"}, nil)
	require.NoError(t, err, out)
	require.Contains(t, out, "✓ Generated migration file")
	require.Contains(t, out, "CREATE TABLE")
}
