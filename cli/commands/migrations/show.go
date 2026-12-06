package migrations

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/gosaz-dev/gosaz/codegen"
	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/db/migrate"
	"github.com/gosaz-dev/gosaz/db/migrate/runner"
	dbstate "github.com/gosaz-dev/gosaz/db/migrate/state"
	"github.com/spf13/cobra"
)

// ShowCommand creates the migration show command
type ShowCommand struct{}

// NewShowCommand creates a new instance of ShowCommand
func NewShowCommand() *ShowCommand {
	return &ShowCommand{}
}

// Definition returns the cobra command definition
func (c *ShowCommand) Definition() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "show [version]",
		Short: "Show migration plan or specific migration",
		Args:  cobra.MaximumNArgs(1),
		Long:  "Display the migration plan that would be generated, or show a specific migration file",
	}
	cmd.Flags().String("path", "./migrations", "Path to migrations directory")
	cmd.Flags().String("models", "./models", "Directory containing model definitions")
	cmd.Flags().Bool("sql", false, "Show raw SQL (for specific migration, shows both up and down)")
	cmd.Flags().Bool("verbose", false, "Enable verbose output including parse errors")
	return cmd
}

// Execute runs the command logic
func (c *ShowCommand) Execute(ctx *core.Context, args []string) error {
	out := ctx.Cmd.OutOrStdout()
	migrationsPath := migrationPath(ctx.Cmd)
	// Get models directory
	modelsDir, err := ctx.Cmd.Flags().GetString("models")
	if err != nil {
		return fmt.Errorf("failed to get models flag: %w", err)
	}
	if modelsDir == "" {
		modelsDir = "./models"
	}

	// Check if --sql flag is set
	showSQL, err := ctx.Cmd.Flags().GetBool("sql")
	if err != nil {
		return fmt.Errorf("failed to get sql flag: %w", err)
	}

	if len(args) > 0 {
		return showVersion(ctx, migrationsPath, args[0], showSQL)
	}

	// Otherwise, show what migration would be generated
	// Parse current models
	parser := generator.NewASTParser()
	currentDefs, err := parser.ParseDirectory(modelsDir)
	if err != nil {
		return fmt.Errorf("failed to parse models: %w", err)
	}

	if len(currentDefs) == 0 {
		fmt.Fprintln(out, "No model definitions found")
		return nil
	}

	// Get verbose flag
	verbose, _ := ctx.Cmd.Flags().GetBool("verbose")

	loader := dbstate.NewFileStateLoaderWithOptions(migrationsPath, dbstate.LoaderOptions{Verbose: verbose})
	state, err := loader.Load()
	if verbose {
		printParseDiagnostics(ctx.Cmd, loader)
	}
	if err != nil {
		return fmt.Errorf("failed to load state: %w", err)
	}

	// Convert state to model definitions
	previousDefs := state.ToModelDefinitions()

	// Detect changes as makemigrations would for the configured driver.
	driver := ctx.Config.GetDriver()
	changes, err := migrate.DetectChangesForDriver(driver, currentDefs, previousDefs)
	if err != nil {
		return fmt.Errorf("failed to detect changes: %w", err)
	}

	if len(changes) == 0 {
		fmt.Fprintln(out, "No changes detected - no migration would be generated")
		return nil
	}

	// Generate SQL preview
	sqlGen, err := migrate.NewSQLGenerator(driver)
	if err != nil {
		return fmt.Errorf("failed to create SQL generator: %w", err)
	}

	upSQL, err := sqlGen.GenerateUpSQL(changes)
	if err != nil {
		return fmt.Errorf("failed to generate SQL: %w", err)
	}

	if showSQL {
		downSQL, err := sqlGen.GenerateDownSQL(changes)
		if err != nil {
			return fmt.Errorf("failed to generate down SQL: %w", err)
		}
		fmt.Fprintln(out, "=== Up Migration SQL ===")
		fmt.Fprintln(out, upSQL)
		fmt.Fprintln(out, "\n=== Down Migration SQL ===")
		fmt.Fprintln(out, downSQL)
	} else {
		fmt.Fprintln(out, "Migration Plan Preview:")
		fmt.Fprintf(out, "  Changes detected: %d\n", len(changes))
		fmt.Fprintln(out, "\n  Up Migration SQL:")
		fmt.Fprintln(out, "  "+strings.ReplaceAll(upSQL, "\n", "\n  "))
		fmt.Fprintln(out, "\n  (Use --sql flag to see full SQL including down migration)")
	}

	return nil
}

func showVersion(ctx *core.Context, dir, value string, showSQL bool) error {
	version, err := strconv.ParseUint(value, 10, 64)
	if err != nil || version == 0 {
		return fmt.Errorf("invalid migration version %q", value)
	}
	files, err := loadCatalog(dir)
	if err != nil {
		return err
	}
	for _, file := range files {
		if file.Version != version {
			continue
		}
		out := ctx.Cmd.OutOrStdout()
		fmt.Fprintf(out, "Migration: %s (txmode=%s)\nUp checksum: %s\n", file.Filename, file.TxMode, file.UpChecksum)
		if err := showLedgerVersion(ctx, version); err != nil {
			return err
		}
		fmt.Fprintf(out, "\n=== Up Migration ===\n%s\n", file.UpSQL)
		if showSQL && file.HasDown {
			fmt.Fprintf(out, "\n=== Down Migration ===\n%s\n", file.DownSQL)
		} else if !file.HasDown {
			fmt.Fprintln(out, "Forward-only migration")
		}
		return nil
	}
	return fmt.Errorf("migration %s not found", value)
}

func showLedgerVersion(ctx *core.Context, version uint64) error {
	if ctx.Config == nil {
		return nil
	}
	out := ctx.Cmd.OutOrStdout()
	database, err := db.NewDBFromConfig(ctx.Config)
	if err != nil {
		fmt.Fprintln(out, "Ledger status unavailable (database connection failed).")
		return nil
	}
	defer database.Close()
	app, err := runner.New(database.DB, runner.Config{Driver: database.Driver}, runner.SliceSource(nil))
	if err != nil {
		return err
	}
	status, err := app.Status(commandContext(ctx.Cmd))
	if err != nil {
		return err
	}
	for _, record := range status.Applied {
		if record.Version == version {
			printLedgerRecord(out, record)
			return nil
		}
	}
	fmt.Fprintln(out, "Ledger status: pending")
	return nil
}
