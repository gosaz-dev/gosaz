package migrations

import (
	"fmt"

	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/db/migrate/runner"
	"github.com/spf13/cobra"
)

// BaselineCommand verifies the checksums in the application migration ledger.
type BaselineCommand struct {
	sourceOpts SourceOptions
}

func NewBaselineCommand() *BaselineCommand { return &BaselineCommand{} }

func NewBaselineCommandWithSource(opts SourceOptions) *BaselineCommand {
	return &BaselineCommand{sourceOpts: opts}
}

func (c *BaselineCommand) Definition() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "baseline",
		Short: "Verify recorded migration up checksums",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := core.NewContext()
			ctx.Cmd = cmd
			return c.Execute(ctx, args)
		},
	}
	addLedgerFlags(cmd, c.sourceOpts.Embedded)
	return cmd
}

func (c *BaselineCommand) Execute(ctx *core.Context, args []string) error {
	cmd := ctx.Cmd
	if err := validateLedgerFlags(ctx, cmd, c.sourceOpts.Embedded); err != nil {
		return err
	}
	if delegated, err := maybeDelegateToApp(ctx, cmd, c.sourceOpts, args); err != nil || delegated {
		return err
	}
	src, err := resolveSource(cmd, c.sourceOpts)
	if err != nil {
		return err
	}
	database, err := openLedgerDB(ctx, cmd, false)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer database.Close()
	return verifyLedger(ctx, database, cmd, src)
}

func verifyLedger(ctx *core.Context, database *db.DB, cmd *cobra.Command, src runner.Source) error {
	app, err := newAppRunner(database, cmd, src)
	if err != nil {
		return err
	}
	plan, err := app.Plan(commandContext(ctx.Cmd))
	if err != nil {
		return fmt.Errorf("migration ledger verification failed: %w", err)
	}
	fmt.Fprintf(ctx.Cmd.OutOrStdout(), "Verified %d applied migration up checksum(s).\n", len(plan.Applied))
	return nil
}
