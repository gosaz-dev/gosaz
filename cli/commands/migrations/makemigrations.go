package migrations

import (
	"errors"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/gosaz-dev/gosaz/cli/core"
	migratecore "github.com/gosaz-dev/gosaz/db/migrate/core"
	"github.com/gosaz-dev/gosaz/db/migrate/generate"
	"github.com/gosaz-dev/gosaz/db/migrate/parse"
	"github.com/gosaz-dev/gosaz/db/migrate/sqlfile"
	"github.com/spf13/cobra"
)

// MakeMigrationsCommand creates the makemigrations command
type MakeMigrationsCommand struct{}

// NewMakeMigrationsCommand creates a new instance of MakeMigrationsCommand
func NewMakeMigrationsCommand() *MakeMigrationsCommand {
	return &MakeMigrationsCommand{}
}

// Definition returns the cobra command definition
func (c *MakeMigrationsCommand) Definition() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "makemigrations [name]",
		Short: "Create a new migration file",
		Long:  "Detect model changes and create a sequential migration file (for example, 000001_initial.sql). Pass a name to override the default, --empty for a blank SQL file, or --go for a Go data migration.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := core.NewContext()
			ctx.Cmd = cmd
			return c.Execute(ctx, args)
		},
	}
	cmd.Flags().String("path", "./migrations", "Path to migrations directory")
	cmd.Flags().String("models", "", "Directory containing the apps' models (default: apps.dir from config, else ./app)")
	cmd.Flags().Bool("with-down", false, "Include a rollback section or Go down callback")
	cmd.Flags().Bool("auto", false, "Generate SQL from models automatically")
	_ = cmd.Flags().MarkHidden("auto")
	cmd.Flags().StringSlice("rename", nil, "Treat a column change as a rename (table.old:new); repeat for multiple columns")
	cmd.Flags().Bool("no-rename", false, "Keep add/drop SQL for probable column renames")
	cmd.Flags().Bool("empty", false, "Create an empty SQL migration file")
	cmd.Flags().Bool("go", false, "Create a Go data migration skeleton")
	cmd.Flags().Bool("verbose", false, "Print the SQL of each generated migration")
	core.MustMarkDirFlags(cmd, "path", "models")
	cmd.MarkFlagsMutuallyExclusive("empty", "go")
	cmd.MarkFlagsMutuallyExclusive("rename", "no-rename")
	return cmd
}

// Execute runs the command logic.
func (c *MakeMigrationsCommand) Execute(ctx *core.Context, args []string) error {
	cmd := ctx.Cmd
	if err := cmd.ValidateFlagGroups(); err != nil {
		return err
	}
	dir := migrationPath(cmd)
	out := cmd.OutOrStdout()
	withDown, _ := cmd.Flags().GetBool("with-down")
	emptyMig, _ := cmd.Flags().GetBool("empty")
	goMig, _ := cmd.Flags().GetBool("go")
	renames, _ := cmd.Flags().GetStringSlice("rename")
	noRename, _ := cmd.Flags().GetBool("no-rename")
	verbose, _ := cmd.Flags().GetBool("verbose")

	before, err := loadCatalog(dir)
	if err != nil {
		return err
	}

	var name string
	if len(args) > 0 {
		name = args[0]
	}

	if emptyMig || goMig {
		if name == "" {
			return fmt.Errorf("migration name required with --empty/--go: saz makemigrations <name> --empty")
		}
		if goMig {
			regPath, migPath, err := createGoMigrationFile(dir, name, withDown)
			if err != nil {
				return fmt.Errorf("failed to create Go migration: %w", err)
			}
			if regPath != "" {
				fmt.Fprintf(out, "✓ Created migration registry %s\n", regPath)
			}
			fmt.Fprintf(out, "✓ Created Go migration file %s\n", migPath)
			return nil
		}
		var downSQL string
		if withDown {
			downSQL = "-- Add your rollback SQL here"
		}
		path, err := createMigrationFile(dir, name, "", downSQL)
		if err != nil {
			return fmt.Errorf("failed to create migration file: %w", err)
		}
		fmt.Fprintf(out, "✓ Created migration file %s\n", path)
		return nil
	}

	if name == "" {
		if len(before) == 0 {
			name = "initial"
		} else {
			name = "auto_" + time.Now().UTC().Format("20060102_1504")
		}
	}

	models := core.ModelsDir(ctx)
	if _, err := os.Stat(models); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("models directory %q not found: create an app with 'saz add app <name>', or pass --models <dir> / set apps.dir in config.yaml", models)
		}
		return fmt.Errorf("check models directory %q: %w", models, err)
	}
	driver := ""
	if ctx.Config != nil {
		driver = ctx.Config.GetDriver()
	}
	gen, err := generate.NewMigrationGeneratorForDriver(models, dir, migratecore.Driver(driver))
	if err != nil {
		return fmt.Errorf("failed to create migration generator: %w", err)
	}
	if err := gen.GenerateMigrationsWithOptions(name, generate.GenerateOptions{
		WithDown: withDown,
		Renames:  renames,
		NoRename: noRename,
	}); err != nil {
		return fmt.Errorf("failed to generate migrations: %w", err)
	}
	return printGeneratedMigrations(ctx, dir, before, verbose)
}

func goPackageName(dir string) string {
	base := filepath.Base(filepath.Clean(dir))
	var b strings.Builder
	for i, r := range strings.ToLower(base) {
		if unicode.IsLetter(r) || (i > 0 && unicode.IsDigit(r)) || r == '_' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "migrations"
	}
	return b.String()
}

func goMigrationIdent(name string) string {
	var b strings.Builder
	upperNext := true
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if upperNext {
				b.WriteRune(unicode.ToUpper(r))
				upperNext = false
			} else {
				b.WriteRune(r)
			}
		} else {
			upperNext = true
		}
	}
	if b.Len() == 0 {
		return "Migration"
	}
	return b.String()
}

func createGoMigrationFile(dir, name string, withDown bool) (registryPath string, migrationPath string, err error) {
	if err := validateMigrationName(name); err != nil {
		return "", "", err
	}
	next, err := nextMigrationVersion(dir)
	if err != nil {
		return "", "", err
	}
	if err := os.MkdirAll(dir, 0750); err != nil {
		return "", "", err
	}

	pkg := goPackageName(dir)
	regFile := filepath.Join(dir, "registry.go")
	if _, statErr := os.Stat(regFile); os.IsNotExist(statErr) {
		regContent := fmt.Sprintf(`package %s

import (
	"embed"

	"github.com/gosaz-dev/gosaz/db/migrate/runner"
)

//go:embed *
var sqlFiles embed.FS

var goMigrations []runner.Migration

// Register adds a Go data migration to the package catalog.
func Register(m runner.Migration) {
	goMigrations = append(goMigrations, m)
}

// Source returns the combined SQL and Go migration catalog.
func Source() runner.Source {
	return runner.CompositeSource(runner.FSSource(sqlFiles, "."), runner.SliceSource(goMigrations))
}
`, pkg)
		formattedReg, err := format.Source([]byte(regContent))
		if err != nil {
			return "", "", fmt.Errorf("failed to format registry.go: %w", err)
		}
		// #nosec G304 -- regFile is under the validated migrations directory.
		if err := os.WriteFile(regFile, formattedReg, 0600); err != nil {
			return "", "", err
		}
		registryPath = regFile
	}

	ident := fmt.Sprintf("%06d%s", next, goMigrationIdent(name))
	upFn := "up" + ident
	downFn := "down" + ident
	var body strings.Builder
	fmt.Fprintf(&body, "package %s\n\nimport (\n\t\"context\"\n\n\t\"github.com/gosaz-dev/gosaz/db/migrate/runner\"\n)\n\nfunc init() {\n", pkg)
	if withDown {
		fmt.Fprintf(&body, "\tRegister(runner.NewGoMigration(%d, %q, %s, runner.WithGoDown(%s)))\n", next, name, upFn, downFn)
	} else {
		fmt.Fprintf(&body, "\tRegister(runner.NewGoMigration(%d, %q, %s))\n", next, name, upFn)
	}
	fmt.Fprintf(&body, "}\n\nfunc %s(ctx context.Context, db runner.DBTX) error {\n\t// Data-only migration: keep schema DDL in .sql files.\n\treturn nil\n}\n", upFn)
	if withDown {
		fmt.Fprintf(&body, "\nfunc %s(ctx context.Context, db runner.DBTX) error {\n\treturn nil\n}\n", downFn)
	}

	formattedMig, err := format.Source([]byte(body.String()))
	if err != nil {
		return registryPath, "", fmt.Errorf("failed to format migration %s: %w", name, err)
	}

	migFile := filepath.Join(dir, fmt.Sprintf("%06d_%s.go", next, name))
	// #nosec G304 -- name is validated above to contain no path separators or wildcards.
	f, err := os.OpenFile(migFile, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return registryPath, "", err
	}
	_, writeErr := f.Write(formattedMig)
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		return registryPath, "", errors.Join(writeErr, closeErr, os.Remove(migFile))
	}
	return registryPath, migFile, nil
}

func printGeneratedMigrations(ctx *core.Context, dir string, before []sqlfile.ParsedFile, verbose bool) error {
	after, err := loadCatalog(dir)
	if err != nil {
		return err
	}
	seen := make(map[string]bool, len(before))
	for _, file := range before {
		seen[file.Filename] = true
	}

	out := ctx.Cmd.OutOrStdout()
	wrote := false
	for _, file := range after {
		if seen[file.Filename] {
			continue
		}
		wrote = true
		fmt.Fprintf(out, "✓ Generated migration file %s\n", filepath.Join(dir, file.Filename))
		if verbose && strings.TrimSpace(file.UpSQL) != "" {
			for _, line := range strings.Split(strings.TrimRight(file.UpSQL, "\n"), "\n") {
				fmt.Fprintf(out, "  %s\n", line)
			}
		}
		operations, err := parse.DestructiveOperations(file.UpSQL)
		if err != nil {
			return fmt.Errorf("inspect generated migration %s: %w", file.Filename, err)
		}
		for _, operation := range operations {
			fmt.Fprintf(out, "Warning: %s contains destructive operation %s\n", file.Filename, operation)
		}
	}
	if !wrote {
		fmt.Fprintln(out, "No changes detected; no migration written")
	}
	return nil
}
