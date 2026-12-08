package core

import (
	"context"
	"fmt"
	"sync"

	"github.com/gosaz-dev/gosaz/config"
	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/identity/repository"
	"github.com/spf13/cobra"
)

// Registry manages command registration and discovery
type Registry struct {
	commands map[string]Command
	groups   map[string]CommandGroup
	plugins  []CLIPlugin
	mu       sync.RWMutex
}

var globalRegistry = &Registry{
	commands: make(map[string]Command),
	groups:   make(map[string]CommandGroup),
	plugins:  []CLIPlugin{},
}

// GetRegistry returns the global command registry
func GetRegistry() *Registry {
	return globalRegistry
}

// RegisterCommand registers a command
func (r *Registry) RegisterCommand(name string, cmd Command) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.commands[name] = cmd
}

// RegisterGroup registers a command group
func (r *Registry) RegisterGroup(name string, group CommandGroup) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.groups[name] = group
}

// RegisterPlugin registers a CLI plugin
func (r *Registry) RegisterPlugin(plugin CLIPlugin) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Register commands from plugin
	for _, cmd := range plugin.Commands() {
		cmdDef := cmd.Definition()
		if cmdDef == nil {
			continue
		}
		r.commands[cmdDef.Use] = cmd
	}

	// Register command groups from plugin
	for _, group := range plugin.CommandGroups() {
		groupDef := group.Definition()
		if groupDef == nil {
			continue
		}
		r.groups[groupDef.Use] = group
	}

	r.plugins = append(r.plugins, plugin)
	return nil
}

// GetCommand retrieves a command by name
func (r *Registry) GetCommand(name string) (Command, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	cmd, exists := r.commands[name]
	if !exists {
		return nil, fmt.Errorf("command %s not found", name)
	}
	return cmd, nil
}

// GetGroup retrieves a command group by name
func (r *Registry) GetGroup(name string) (CommandGroup, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	group, exists := r.groups[name]
	if !exists {
		return nil, fmt.Errorf("command group %s not found", name)
	}
	return group, nil
}

// BuildRootCommand builds the root cobra command with all registered commands
func (r *Registry) BuildRootCommand() *cobra.Command {
	r.mu.RLock()
	defer r.mu.RUnlock()

	rootCmd := &cobra.Command{
		Use:           "saz",
		Short:         "Gosaz framework CLI",
		Long:          "Command-line interface for the Gosaz framework",
		SilenceErrors: true,
	}
	rootCmd.PersistentFlags().String("as", "", "run business commands as an existing username")
	cfg := config.NewConfig()

	// Add all standalone commands
	for _, cmd := range r.commands {
		cobraCmd := cmd.Definition()
		if cobraCmd != nil {
			cobraCmd.RunE = commandRunE(cmd, cfg)
			rootCmd.AddCommand(cobraCmd)
		}
	}

	// Add all command groups
	for _, group := range r.groups {
		groupCmd := group.Definition()
		if groupCmd != nil {
			// Wrap RunE for the group command itself (if it has one)
			if groupCmd.RunE != nil {
				groupCmd.RunE = commandRunE(group, cfg)
			}

			// Add subcommands to the group
			for _, subCmd := range group.Commands() {
				subCobraCmd := subCmd.Definition()
				if subCobraCmd != nil {
					subCobraCmd.RunE = commandRunE(subCmd, cfg)
					groupCmd.AddCommand(subCobraCmd)
				}
			}

			rootCmd.AddCommand(groupCmd)
		}
	}

	rootCmd.InitDefaultCompletionCmd()
	var completionCmd *cobra.Command
	for _, sub := range rootCmd.Commands() {
		if sub.Name() == "completion" {
			completionCmd = sub
			break
		}
	}
	if completionCmd == nil {
		panic("completion command not initialized on root command")
	}
	completionCmd.Long = `Generate a shell completion script for saz. Load it into your shell; it is not meant to be read.

  # bash (needs the bash-completion package), current user:
  echo 'source <(saz completion bash)' >> ~/.bashrc
  # zsh
  saz completion zsh > "${fpath[1]}/_saz"
  # fish
  saz completion fish > ~/.config/fish/completions/saz.fish
  # PowerShell
  saz completion powershell | Out-String | Invoke-Expression`

	return rootCmd
}

func commandRunE(cmd Command, cfg *config.Config) func(*cobra.Command, []string) error {
	return func(c *cobra.Command, args []string) error {
		// Cobra has already validated flags and arguments before invoking RunE.
		// Silence usage for failures from command execution, while leaving usage
		// visible for validation errors.
		c.SilenceUsage = true

		ctx := NewContextWithConfig(cfg)
		ctx.Cmd = c
		username, err := c.Flags().GetString("as")
		if err == nil && username != "" {
			database, err := db.NewDBFromConfig(ctx.Config)
			if err != nil {
				return fmt.Errorf("open database to resolve --as user: %w", err)
			}
			defer database.Close()
			if err := ctx.AssumeUser(context.Background(), repository.NewUserRepository(database), username); err != nil {
				return err
			}
		}
		return cmd.Execute(ctx, args)
	}
}
