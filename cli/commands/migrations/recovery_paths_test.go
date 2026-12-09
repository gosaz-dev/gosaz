package migrations

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRecoverUsesChosenDirectoryAndVersion(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(t.TempDir(), "app.db")
	writeTableMigration(t, dir, "000001", "first")
	writeTableMigration(t, dir, "000002", "second")
	raw := openTestLedger(t, dir, dbPath)
	simulateFailedVersion(t, raw, 1)
	simulateFailedVersion(t, raw, 2)

	out, err := runMigrateCommand(t, NewRecoverCommand().Definition(), "--path", dir, "--mark-applied", "--version", "1")
	require.NoError(t, err, out)
	require.Contains(t, out, "Migration 1 marked applied")
	for version, want := range map[int]string{1: "applied", 2: "failed"} {
		var status string
		require.NoError(t, raw.QueryRow("SELECT status FROM gosaz_migrations WHERE version=?", version).Scan(&status))
		require.Equal(t, want, status)
	}
	out, err = runMigrateCommand(t, NewRecoverCommand().Definition(), "--path", dir)
	require.NoError(t, err, out)
	require.Contains(t, out, "--version 2 --delete-failed")
	require.Contains(t, out, dir)
	require.NotContains(t, out, "--version 1")
}

func TestMakeMigrationsVerboseHelpDescribesSQLOption(t *testing.T) {
	flag := NewMakeMigrationsCommand().Definition().Flags().Lookup("verbose")
	require.NotNil(t, flag)
	require.Contains(t, flag.Usage, "SQL")
}
