package migrations

import (
	"fmt"

	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/spf13/cobra"
)

// ForceCommand directs operators to explicit recovery.
type ForceCommand struct{}

func NewForceCommand() *ForceCommand { return &ForceCommand{} }

func (c *ForceCommand) Definition() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "force <version>",
		Short: "Use recover to resolve an incomplete migration",
		Args:  cobra.ExactArgs(1),
	}
	cmd.Flags().String("path", "./migrations", "Path to migrations directory")
	core.MustMarkDirFlags(cmd, "path")
	return cmd
}

func (c *ForceCommand) Execute(ctx *core.Context, args []string) error {
	return fmt.Errorf("force is unavailable with gosaz_migrations. Inspect 'saz migrate recover' and choose --mark-applied or --delete-failed with --version")
}
