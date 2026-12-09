package migrations

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/spf13/cobra"
)

func executeMigration(t *testing.T, command interface {
	Definition() *cobra.Command
	Execute(*core.Context, []string) error
}, dbPath string, flags []string, args ...string) error {
	t.Helper()
	def := command.Definition()
	if err := def.ParseFlags(flags); err != nil {
		t.Fatal(err)
	}
	return command.Execute(&core.Context{Cmd: def, Config: migrationConfig(dbPath)}, args)
}

// migrate exposes the migration management commands.
func TestMigrateGroupsMigrationCommands(t *testing.T) {
	group := NewMigrateGroup()
	if group.Definition().Use != "migrate" {
		t.Fatal("wrong group name")
	}
	names := map[string]bool{}
	for _, c := range group.Commands() {
		names[strings.Fields(c.Definition().Use)[0]] = true
	}
	for _, name := range []string{"up", "rollback", "lint", "makemigrations", "recover", "baseline"} {
		if !names[name] {
			t.Fatalf("missing %s", name)
		}
	}
	for _, removed := range []string{"fake", "force", "squash"} {
		if names[removed] {
			t.Fatalf("removed command %s still registered", removed)
		}
	}
}

// rollback reverts the newest applied migration and retains older tables.
func TestRollbackRevertsNewestAppliedMigration(t *testing.T) {
	root := t.TempDir()
	migrations := filepath.Join(root, "migrations")
	if err := os.Mkdir(migrations, 0700); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(root, "app.db")
	writeTableMigration(t, migrations, "000001", "first")
	writeTableMigration(t, migrations, "000002", "second")
	if err := executeMigration(t, NewUpCommand(), dbPath, []string{"--path", migrations}); err != nil {
		t.Fatal(err)
	}
	if err := executeMigration(t, NewRollbackCommand(), dbPath, []string{"--path", migrations}); err != nil {
		t.Fatal(err)
	}
	if !sqliteTableExists(t, dbPath, "first") || sqliteTableExists(t, dbPath, "second") {
		t.Fatal("rollback did not retain first and remove second")
	}
}
