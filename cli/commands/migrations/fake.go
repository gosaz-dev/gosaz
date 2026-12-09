package migrations

import (
	"fmt"

	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/spf13/cobra"
)

// FakeCommand reports that the native ledger requires migrations to be applied.
type FakeCommand struct{}

func NewFakeCommand() *FakeCommand { return &FakeCommand{} }

func (c *FakeCommand) Definition() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "fake [version]",
		Short: "Legacy command unavailable with the native ledger",
		Args:  cobra.MaximumNArgs(1),
	}
	cmd.Flags().String("path", "./migrations", "Path to migrations directory")
	cmd.Flags().Bool("fake-initial", false, "Unsupported with the native migration ledger")
	core.MustMarkDirFlags(cmd, "path")
	return cmd
}

func (c *FakeCommand) Execute(ctx *core.Context, args []string) error {
	return fmt.Errorf("fake is unavailable with gosaz_migrations. Apply migrations with 'saz migrate up' or inspect an incomplete version with 'saz migrate recover'")
}
