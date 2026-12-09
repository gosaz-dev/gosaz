package core

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/gosaz-dev/gosaz/config"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

type registryExecutionTestCommand struct {
	use  string
	args cobra.PositionalArgs
	err  error
}

func (c *registryExecutionTestCommand) Definition() *cobra.Command {
	return &cobra.Command{Use: c.use, Args: c.args}
}

func (c *registryExecutionTestCommand) Execute(*Context, []string) error { return c.err }

type registryTestCommand struct {
	use  string
	seen *Context
}

func (c *registryTestCommand) Definition() *cobra.Command { return &cobra.Command{Use: c.use} }
func (c *registryTestCommand) Execute(ctx *Context, _ []string) error {
	c.seen = ctx
	return nil
}

type registryTestGroup struct {
	*registryTestCommand
	commands []Command
}

func (g *registryTestGroup) Commands() []Command { return g.commands }
func (g *registryTestGroup) Definition() *cobra.Command {
	return &cobra.Command{Use: g.use, RunE: func(*cobra.Command, []string) error { return nil }}
}

func TestBuildRootCommandEmptyRegistryDoesNotPanic(t *testing.T) {
	var root *cobra.Command
	require.NotPanics(t, func() {
		root = (&Registry{}).BuildRootCommand()
	})
	require.NotNil(t, root)
	require.Empty(t, root.Commands())
}

func TestBuildRootCommandProvidesContext(t *testing.T) {
	standalone := &registryTestCommand{use: "standalone"}
	groupCommand := &registryTestCommand{use: "group"}
	child := &registryTestCommand{use: "child"}
	group := &registryTestGroup{registryTestCommand: groupCommand, commands: []Command{child}}
	registry := &Registry{commands: map[string]Command{"standalone": standalone}, groups: map[string]CommandGroup{"group": group}}

	root := registry.BuildRootCommand()
	groupCmd, _, err := root.Find([]string{"group"})
	require.NoError(t, err)
	standaloneCmd, _, err := root.Find([]string{"standalone"})
	require.NoError(t, err)
	childCmd, _, err := root.Find([]string{"group", "child"})
	require.NoError(t, err)
	for _, tc := range []struct {
		name string
		cmd  *cobra.Command
		impl *registryTestCommand
	}{
		{"standalone", standaloneCmd, standalone},
		{"group", groupCmd, groupCommand},
		{"child", childCmd, child},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, tc.cmd.RunE(tc.cmd, nil))
			require.NotNil(t, tc.impl.seen)
			require.Same(t, tc.cmd, tc.impl.seen.Cmd)
			require.NotNil(t, tc.impl.seen.Config)
		})
	}
}

func TestBuildRootCommandUsageOnErrors(t *testing.T) {
	runtimeErr := errors.New("runtime failure")
	tests := []struct {
		name      string
		command   *registryExecutionTestCommand
		args      []string
		wantErr   error
		wantUsage bool
	}{
		{
			name:      "runtime error",
			command:   &registryExecutionTestCommand{use: "run", err: runtimeErr},
			args:      []string{"run"},
			wantErr:   runtimeErr,
			wantUsage: false,
		},
		{
			name:      "unknown flag",
			command:   &registryExecutionTestCommand{use: "run"},
			args:      []string{"run", "--bogus"},
			wantErr:   errors.New("unknown flag"),
			wantUsage: true,
		},
		{
			name:      "wrong argument count",
			command:   &registryExecutionTestCommand{use: "run <value>", args: cobra.ExactArgs(1)},
			args:      []string{"run"},
			wantErr:   errors.New("accepts 1 arg(s), received 0"),
			wantUsage: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := (&Registry{commands: map[string]Command{"run": tt.command}, groups: map[string]CommandGroup{}}).BuildRootCommand()
			var output bytes.Buffer
			root.SetOut(&output)
			root.SetErr(&output)
			root.SetArgs(tt.args)

			err := root.Execute()
			if tt.name == "runtime error" {
				require.ErrorIs(t, err, tt.wantErr)
			} else {
				require.Error(t, err)
				require.Contains(t, err.Error(), tt.wantErr.Error())
			}
			require.Equal(t, tt.wantUsage, bytes.Contains(output.Bytes(), []byte("Usage:")), output.String())
			require.NotContains(t, output.String(), "Error:", "output must not contain Error:; main.go is the single printer")
		})
	}
}

func TestCommandRunEDoesNotCreateLogsDir(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	cfg := config.NewConfig()
	cfg.Set("app.debug", false)

	cmd := &registryTestCommand{use: "noop"}
	cobraCmd := cmd.Definition()
	cobraCmd.RunE = commandRunE(cmd, cfg)

	require.NoError(t, cobraCmd.RunE(cobraCmd, nil))
	_, err := os.Stat(filepath.Join(dir, "logs"))
	require.ErrorIs(t, err, os.ErrNotExist)
}
