package migrations

import (
	"bytes"
	"database/sql"
	"go/format"
	"os"
	"path/filepath"
	"testing"

	"github.com/gosaz-dev/gosaz/cli/core"
	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/require"
)

func TestSharedLedgerFlagsPresentOnAllCommands(t *testing.T) {
	commands := []struct {
		name string
		cmd  core.Command
	}{
		{"up", NewUpCommand()},
		{"to", NewToCommand()},
		{"rollback", NewRollbackCommand()},
		{"status", NewStatusCommand()},
		{"recover", NewRecoverCommand()},
		{"baseline", NewBaselineCommand()},
	}
	expectedFlags := []string{"path", "schema", "direct-dsn", "lock-wait", "ddl-lock-timeout", "statement-timeout", "app-cmd"}
	for _, entry := range commands {
		def := entry.cmd.Definition()
		for _, flag := range expectedFlags {
			require.NotNilf(t, def.Flags().Lookup(flag), "%s missing --%s", entry.name, flag)
		}
	}
}

func TestMakeMigrationsGoAndVersionNumbering(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "migrations")
	out, err := runMigrateCommand(t, NewMakeMigrationsCommand().Definition(), "--path", dir, "--empty", "initial")
	require.NoError(t, err, out)
	require.FileExists(t, filepath.Join(dir, "000001_initial.sql"))

	out, err = runMigrateCommand(t, NewMakeMigrationsCommand().Definition(), "--path", dir, "--go", "--with-down", "backfill_users")
	require.NoError(t, err, out)
	require.FileExists(t, filepath.Join(dir, "registry.go"))
	require.FileExists(t, filepath.Join(dir, "000002_backfill_users.go"))

	goSrc, err := os.ReadFile(filepath.Join(dir, "000002_backfill_users.go"))
	require.NoError(t, err)
	formatted, err := format.Source(goSrc)
	require.NoError(t, err)
	require.Equal(t, goSrc, formatted, "generated Go migration must be gofmt-clean")
	registrySrc, err := os.ReadFile(filepath.Join(dir, "registry.go"))
	require.NoError(t, err)
	formatted, err = format.Source(registrySrc)
	require.NoError(t, err)
	require.Equal(t, registrySrc, formatted, "generated registry must be gofmt-clean")
	require.Contains(t, string(goSrc), "NewGoMigration(2, \"backfill_users\"")
	require.Contains(t, string(goSrc), "WithGoDown(")

	out, err = runMigrateCommand(t, NewMakeMigrationsCommand().Definition(), "--path", dir, "--empty", "next_sql")
	require.NoError(t, err, out)
	require.FileExists(t, filepath.Join(dir, "000003_next_sql.sql"))
}

func TestDelegationRefusesMissingHandshake(t *testing.T) {
	projectDir := t.TempDir()
	migDir := filepath.Join(projectDir, "migrations")
	cmdDir := filepath.Join(projectDir, "cmd", "server")
	require.NoError(t, os.MkdirAll(migDir, 0755))
	require.NoError(t, os.MkdirAll(cmdDir, 0755))

	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "go.mod"), []byte("module example.com/nohook\n\ngo 1.26.11\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(cmdDir, "main.go"), []byte("package main\nfunc main() {}\n"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(migDir, "000001_data.go"), []byte("package migrations\n"), 0600))

	cwd, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(projectDir))
	t.Cleanup(func() { _ = os.Chdir(cwd) })

	_, err = runMigrateCommand(t, NewUpCommand().Definition())
	require.ErrorContains(t, err, "did not respond to the migrate protocol handshake")
	require.ErrorContains(t, err, "appcli.Handle")
}

func TestDelegationEndToEndWithGoRun(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", "..", ".."))
	require.NoError(t, err)

	projectDir := t.TempDir()
	migDir := filepath.Join(projectDir, "migrations")
	cmdDir := filepath.Join(projectDir, "cmd", "server")
	require.NoError(t, os.MkdirAll(migDir, 0755))
	require.NoError(t, os.MkdirAll(cmdDir, 0755))

	dbPath := filepath.Join(projectDir, "app.db")
	goMod := "module example.com/e2ego\n\ngo 1.26.11\n\nrequire github.com/gosaz-dev/gosaz v0.0.0\n\nreplace github.com/gosaz-dev/gosaz => " + repoRoot + "\n"
	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "go.mod"), []byte(goMod), 0600))

	// Reuse the repo's go.sum for faster offline module resolution if present.
	if sumBytes, readErr := os.ReadFile(filepath.Join(repoRoot, "go.sum")); readErr == nil {
		_ = os.WriteFile(filepath.Join(projectDir, "go.sum"), sumBytes, 0600)
	}

	mainGo := `package main

import (
	"log"
	"os"

	"example.com/e2ego/migrations"
	"github.com/gosaz-dev/gosaz/config"
	"github.com/gosaz-dev/gosaz/db/migrate/appcli"
)

func main() {
	cfg := config.NewConfig()
	handled, err := appcli.Handle(cfg, migrations.Source(), os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}
	if handled {
		return
	}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(cmdDir, "main.go"), []byte(mainGo), 0600))

	registryGo := `package migrations

import (
	"embed"

	"github.com/gosaz-dev/gosaz/db/migrate/runner"
)

//go:embed *
var sqlFiles embed.FS

var goMigrations []runner.Migration

func Register(m runner.Migration) {
	goMigrations = append(goMigrations, m)
}

func Source() runner.Source {
	return runner.CompositeSource(runner.FSSource(sqlFiles, "."), runner.SliceSource(goMigrations))
}
`
	require.NoError(t, os.WriteFile(filepath.Join(migDir, "registry.go"), []byte(registryGo), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(migDir, "000001_create_items.sql"), []byte("CREATE TABLE items (id INTEGER PRIMARY KEY, name TEXT NOT NULL);\n-- gosaz:down\nDROP TABLE items;\n"), 0600))

	goMig := `package migrations

import (
	"context"

	"github.com/gosaz-dev/gosaz/db/migrate/runner"
)

func init() {
	Register(runner.NewGoMigration(2, "seed_items",
		func(ctx context.Context, tx runner.DBTX) error {
			_, err := tx.ExecContext(ctx, "INSERT INTO items (id, name) VALUES (1, 'delegated')")
			return err
		},
		runner.WithGoDown(func(ctx context.Context, tx runner.DBTX) error {
			_, err := tx.ExecContext(ctx, "DELETE FROM items WHERE id = 1")
			return err
		}),
	))
}
`
	require.NoError(t, os.WriteFile(filepath.Join(migDir, "000002_seed_items.go"), []byte(goMig), 0600))

	t.Setenv("GOSAZ_DATABASE_DRIVER", "sqlite3")
	t.Setenv("GOSAZ_DATABASE_NAME", dbPath)
	t.Setenv("GOFLAGS", "-mod=mod")

	cwd, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(projectDir))
	t.Cleanup(func() { _ = os.Chdir(cwd) })

	runCobra := func(defCmd interface {
		SetOut(*bytes.Buffer)
	}, args ...string) {
	}
	_ = runCobra

	for _, args := range [][]string{
		{"up"},
		{"status"},
		{"rollback", "--steps", "1"},
	} {
		var cmdDef = NewUpCommand().Definition()
		if args[0] == "status" {
			cmdDef = NewStatusCommand().Definition()
		} else if args[0] == "rollback" {
			cmdDef = NewRollbackCommand().Definition()
		}
		var out, errOut bytes.Buffer
		cmdDef.SetOut(&out)
		cmdDef.SetErr(&errOut)
		cmdDef.SetArgs(args[1:])
		require.NoError(t, cmdDef.Execute(), "args=%v out=%s err=%s", args, out.String(), errOut.String())
	}

	raw, err := sql.Open("sqlite3", dbPath)
	require.NoError(t, err)
	defer raw.Close()
	var count int
	require.NoError(t, raw.QueryRow("SELECT count(*) FROM items").Scan(&count))
	require.Zero(t, count)
}
