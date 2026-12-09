package core

import (
	"testing"

	"github.com/gosaz-dev/gosaz/identity/principal"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

type principalCaptureCommand struct {
	use       string
	principal *principal.Principal
}

func (c *principalCaptureCommand) Definition() *cobra.Command {
	return &cobra.Command{Use: c.use}
}

func (c *principalCaptureCommand) Execute(ctx *Context, _ []string) error {
	c.principal = ctx.Principal
	return nil
}

func TestNewContextDefaultsToSystemPrincipal(t *testing.T) {
	ctx := NewContext()
	require.NotNil(t, ctx.Principal)
	require.Equal(t, principal.System("cli"), *ctx.Principal)
}

func TestRootCommandHasNoAsFlag(t *testing.T) {
	root := (&Registry{}).BuildRootCommand()
	require.Nil(t, root.PersistentFlags().Lookup("as"))
}

func TestRegisteredCommandRunsAsCLISystemPrincipal(t *testing.T) {
	cmd := &principalCaptureCommand{use: "principal-system-check"}
	registry := &Registry{
		commands: map[string]Command{},
		groups:   map[string]CommandGroup{},
	}
	registry.RegisterCommand(cmd.use, cmd)

	root := registry.BuildRootCommand()
	root.SetArgs([]string{cmd.use})
	require.NoError(t, root.Execute())
	require.NotNil(t, cmd.principal)
	require.Equal(t, principal.KindSystem, cmd.principal.Kind)
	require.Equal(t, "cli", cmd.principal.ID)
}
