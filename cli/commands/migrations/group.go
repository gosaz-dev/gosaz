package migrations

import (
	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/spf13/cobra"
)

// MigrateGroup represents the migrate command group
type MigrateGroup struct {
	commands []core.Command
}

// NewMigrateGroup creates a new migrate command group
func NewMigrateGroup() *MigrateGroup {
	return &MigrateGroup{
		commands: []core.Command{
			NewUpCommand(),
			NewToCommand(),
			NewRollbackCommand(),
			NewStatusCommand(),
			NewShowCommand(),
			NewLintCommand(),
			NewMakeMigrationsCommand(),
			NewRecoverCommand(),
			NewBaselineCommand(),
			NewIdentityCommand(),
		},
	}
}

// Definition returns the cobra command definition for the group
func (g *MigrateGroup) Definition() *cobra.Command {
	return &cobra.Command{
		Use:     "migrate",
		Aliases: []string{"migrations"},
		Short:   "Migration management commands",
		Long:    "Commands for managing database migrations",
	}
}

// Execute runs the group command (usually just shows help)
func (g *MigrateGroup) Execute(ctx *core.Context, args []string) error {
	// Group commands typically just show help
	return ctx.Cmd.Help()
}

// Commands returns subcommands in this group
func (g *MigrateGroup) Commands() []core.Command {
	return g.commands
}
