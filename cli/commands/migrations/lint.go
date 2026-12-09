package migrations

import (
	"fmt"
	"path/filepath"

	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/gosaz-dev/gosaz/db/migrate/state"
	"github.com/gosaz-dev/gosaz/db/migrate/verify"
	"github.com/spf13/cobra"
)

// LintCommand creates the migration lint command
type LintCommand struct{}

// NewLintCommand creates a new instance of LintCommand
func NewLintCommand() *LintCommand {
	return &LintCommand{}
}

// Definition returns the cobra command definition
func (c *LintCommand) Definition() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "lint",
		Short: "Lint migration files",
		Long:  "Check migration files for common issues and best practices",
	}
	cmd.Flags().String("path", "./migrations", "Path to migrations directory")
	cmd.Flags().Bool("verbose", false, "Enable verbose output including parse errors")
	core.MustMarkDirFlags(cmd, "path")
	return cmd
}

// Execute runs the command logic
func (c *LintCommand) Execute(ctx *core.Context, args []string) error {
	dir := migrationPath(ctx.Cmd)
	verbose, _ := ctx.Cmd.Flags().GetBool("verbose")

	results, err := verify.NewLinter().LintMigrationsDir(dir)
	if verbose {
		loader := state.NewFileStateLoaderWithOptions(dir, state.LoaderOptions{Verbose: true})
		_, _ = loader.Load()
		printParseDiagnostics(ctx.Cmd, loader)
	}
	if err != nil {
		return fmt.Errorf("failed to lint migrations: %w", err)
	}

	out := ctx.Cmd.OutOrStdout()
	// Group results by level
	errors := []verify.LintResult{}
	warnings := []verify.LintResult{}
	infos := []verify.LintResult{}

	for _, result := range results {
		switch result.Level {
		case "error":
			errors = append(errors, result)
		case "warning":
			warnings = append(warnings, result)
		case "info":
			infos = append(infos, result)
		}
	}

	// Print results
	if len(errors) > 0 {
		fmt.Fprintln(out, "Errors:")
		for _, result := range errors {
			fmt.Fprintf(out, "  %s: %s\n", filepath.Base(result.File), result.Message)
		}
		fmt.Fprintln(out)
	}

	if len(warnings) > 0 {
		fmt.Fprintln(out, "Warnings:")
		for _, result := range warnings {
			fmt.Fprintf(out, "  %s: %s\n", filepath.Base(result.File), result.Message)
		}
		fmt.Fprintln(out)
	}

	if len(infos) > 0 {
		fmt.Fprintln(out, "Info:")
		for _, result := range infos {
			fmt.Fprintf(out, "  %s: %s\n", filepath.Base(result.File), result.Message)
		}
		fmt.Fprintln(out)
	}

	if len(results) == 0 {
		fmt.Fprintln(out, "✓ No issues found")
	} else {
		fmt.Fprintf(out, "Summary: %d errors, %d warnings, %d info messages\n",
			len(errors), len(warnings), len(infos))

		if len(errors) > 0 {
			return fmt.Errorf("linting found %d error(s)", len(errors))
		}
	}

	return nil
}

func printParseDiagnostics(cmd *cobra.Command, loader state.StateManager) {
	fileLoader, ok := loader.(*state.FileStateLoader)
	if !ok {
		return
	}
	printParseErrorDiagnostics(cmd, fileLoader.GetParseErrors())
}

func printParseErrorDiagnostics(cmd *cobra.Command, diagnostics []*state.ParseErrorInfo) {
	if len(diagnostics) == 0 {
		return
	}
	out := cmd.OutOrStdout()
	fmt.Fprintln(out, "Parse warnings:")
	for _, diagnostic := range diagnostics {
		fmt.Fprintf(out, "  %s", diagnostic.File)
		if diagnostic.Line > 0 {
			fmt.Fprintf(out, ":%d", diagnostic.Line)
		}
		fmt.Fprintf(out, ": %s\n", diagnostic.Message)
	}
}
