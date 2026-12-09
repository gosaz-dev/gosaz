package migrations

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/db/migrate/runner"
	"github.com/gosaz-dev/gosaz/db/migrate/sqlfile"
	"github.com/spf13/cobra"
)

// SourceOptions configures whether a command reads migrations from disk or an embedded source.
type SourceOptions struct {
	Source   runner.Source
	Embedded bool
}

func addLedgerFlags(cmd *cobra.Command, embedded bool) {
	cmd.Flags().String("path", "./migrations", "Path to migrations directory")
	core.MustMarkDirFlags(cmd, "path")
	cmd.Flags().String("schema", "", "PostgreSQL schema for migration ledger and advisory lock (default current_schema(), or public)")
	cmd.Flags().String("direct-dsn", "", "Use a direct PostgreSQL connection for migration streams")
	cmd.Flags().Duration("lock-wait", 0, "Advisory lock wait timeout across all streams (default 15m)")
	cmd.Flags().Duration("ddl-lock-timeout", 0, "PostgreSQL SET LOCAL lock_timeout per migration")
	cmd.Flags().Duration("statement-timeout", 0, "PostgreSQL statement timeout per migration (default connection setting)")
	if !embedded {
		cmd.Flags().String("app-cmd", "", "Go package path for delegating Go migrations (default ./cmd/server)")
	}
}

func validateLedgerFlags(ctx *core.Context, cmd *cobra.Command, embedded bool) error {
	if embedded && cmd.Flags().Changed("path") {
		return fmt.Errorf("--path cannot be used with embedded application migrations")
	}
	directDSN, _ := cmd.Flags().GetString("direct-dsn")
	driver := ctx.Config.GetDriver()
	if directDSN != "" && driver != "postgres" && driver != "postgresql" {
		return fmt.Errorf("--direct-dsn requires PostgreSQL")
	}
	lockWait, _ := cmd.Flags().GetDuration("lock-wait")
	ddlLockTimeout, _ := cmd.Flags().GetDuration("ddl-lock-timeout")
	statementTimeout, _ := cmd.Flags().GetDuration("statement-timeout")
	if lockWait < 0 || ddlLockTimeout < 0 || statementTimeout < 0 {
		return fmt.Errorf("migration timeouts cannot be negative")
	}
	return nil
}

func runnerConfigFromFlags(cmd *cobra.Command, driver string, allowOutOfOrder bool) runner.Config {
	schema, _ := cmd.Flags().GetString("schema")
	lockWait, _ := cmd.Flags().GetDuration("lock-wait")
	ddlLockTimeout, _ := cmd.Flags().GetDuration("ddl-lock-timeout")
	statementTimeout, _ := cmd.Flags().GetDuration("statement-timeout")
	return runner.Config{
		Driver:           driver,
		Schema:           schema,
		LockWait:         lockWait,
		DDLLockTimeout:   ddlLockTimeout,
		StatementTimeout: statementTimeout,
		AllowOutOfOrder:  allowOutOfOrder,
	}
}

func openLedgerDB(ctx *core.Context, cmd *cobra.Command, dryRun bool) (*db.DB, error) {
	directDSN, _ := cmd.Flags().GetString("direct-dsn")
	if directDSN != "" {
		database, err := db.NewDBWithDriver("postgres", directDSN)
		if err != nil {
			// A parse or connection error could contain DSN credentials.
			return nil, fmt.Errorf("failed to connect using --direct-dsn")
		}
		return database, nil
	}
	driver := ctx.Config.GetDriver()
	if dryRun && (driver == "sqlite3" || driver == "sqlite") {
		name := ctx.Config.GetString("database.name", "gosaz")
		if name == ":memory:" {
			return db.NewDBWithDriver(driver, name)
		}
		var dsn *url.URL
		var err error
		if strings.HasPrefix(name, "file:") {
			dsn, err = url.Parse(name)
		} else {
			var path string
			path, err = filepath.Abs(name)
			dsn = &url.URL{Scheme: "file", Path: path}
		}
		if err != nil {
			return nil, err
		}
		query := dsn.Query()
		query.Set("mode", "ro")
		dsn.RawQuery = query.Encode()
		return db.NewDBWithDriver(driver, dsn.String())
	}
	return db.NewDBFromConfig(ctx.Config)
}

func resolveSource(cmd *cobra.Command, opts SourceOptions) (runner.Source, error) {
	if opts.Embedded {
		if opts.Source == nil {
			return runner.SliceSource(nil), nil
		}
		return opts.Source, nil
	}
	migrations, err := loadMigrations(migrationPath(cmd))
	if err != nil {
		return nil, err
	}
	return runner.SliceSource(migrations), nil
}

func migrationPath(cmd *cobra.Command) string {
	path, _ := cmd.Flags().GetString("path")
	if path == "" {
		return "./migrations"
	}
	return path
}

func commandContext(cmd *cobra.Command) context.Context {
	if ctx := cmd.Context(); ctx != nil {
		return ctx
	}
	return context.Background()
}

func openCatalog(dir string) (*os.Root, error) {
	root, err := os.OpenRoot(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	return root, err
}

func loadCatalog(dir string) ([]sqlfile.ParsedFile, error) {
	root, err := openCatalog(dir)
	if err != nil || root == nil {
		return nil, err
	}
	defer root.Close()
	return sqlfile.ParseCatalog(root.FS(), ".")
}

func loadMigrations(dir string) ([]runner.Migration, error) {
	root, err := openCatalog(dir)
	if err != nil || root == nil {
		return nil, err
	}
	defer root.Close()
	return runner.FSSource(root.FS(), ".").Load()
}

func nextMigrationVersion(dir string) (uint64, error) {
	root, err := openCatalog(dir)
	if err != nil {
		return 0, err
	}
	if root == nil {
		return 1, nil
	}
	defer root.Close()
	next, err := sqlfile.NextVersion(root.FS(), ".")
	if err != nil {
		return 0, err
	}
	if next > math.MaxInt64 {
		return 0, fmt.Errorf("migration version overflow")
	}
	return next, nil
}

func newAppRunner(database *db.DB, cmd *cobra.Command, src runner.Source) (*runner.Runner, error) {
	cfg := runnerConfigFromFlags(cmd, database.Driver, true)
	return runner.New(database.DB, cfg, src)
}

func printLedgerRecord(out io.Writer, record runner.AppliedRecord) {
	fmt.Fprintf(out, "  [%06d] %s  applied_seq=%d  status=%s  direction=%s  statements=%d/%d\n",
		record.Version, record.Name, record.AppliedSeq, record.Status, record.Direction,
		record.AppliedStatements, record.TotalStatements)
	if record.ErrorMessage != "" {
		fmt.Fprintf(out, "    Error: %s\n", record.ErrorMessage)
	}
}

func validateMigrationName(name string) error {
	if name == "" || strings.ContainsAny(name, "/\\<>:\"|?*\x00") || strings.HasSuffix(name, ".up") || strings.HasSuffix(name, ".down") {
		return fmt.Errorf("invalid migration name %q", name)
	}
	return nil
}

func createMigrationFile(dir, name, upSQL, downSQL string) (string, error) {
	if err := validateMigrationName(name); err != nil {
		return "", err
	}
	next, err := nextMigrationVersion(dir)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0750); err != nil {
		return "", err
	}
	path := filepath.Join(dir, fmt.Sprintf("%06d_%s.sql", next, name))
	// #nosec G304 -- name is validated above to contain no path separators or wildcards.
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", err
	}
	_, writeErr := f.WriteString(sqlfile.RenderFile(upSQL, downSQL, sqlfile.TxModeFile))
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		return "", errors.Join(writeErr, closeErr, os.Remove(path))
	}
	return path, nil
}

func printRecoveryCommands(out io.Writer, dir string, version uint64) {
	fmt.Fprintf(out, "    If changes are present: saz migrate recover --path %s --version %d --mark-applied\n", dir, version)
	fmt.Fprintf(out, "    If changes are absent:  saz migrate recover --path %s --version %d --delete-failed\n", dir, version)
}
