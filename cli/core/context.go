package core

import (
	"context"

	"github.com/gosaz-dev/gosaz/config"
	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/identity/principal"
	"github.com/spf13/cobra"
)

// Context provides command execution context with shared dependencies
type Context struct {
	Config    *config.Config
	Database  *db.DB
	Cmd       *cobra.Command
	Principal *principal.Principal
}

// PrincipalFromContext makes a principal already attached to a context
// available to CLI command setup without changing authorization behavior.
func (c *Context) PrincipalFromContext(ctx context.Context) *Context {
	if p, ok := principal.PrincipalFromContext(ctx); ok {
		c.Principal = &p
	}
	return c
}

// NewContext creates a new command context with default configuration.
func NewContext() *Context {
	return NewContextWithConfig(config.NewConfig())
}

// NewContextWithConfig creates a new command context from the CLI configuration.
func NewContextWithConfig(cfg *config.Config) *Context {
	return &Context{
		Config:    cfg,
		Principal: principalPointer(principal.System("cli")),
	}
}

func principalPointer(p principal.Principal) *principal.Principal { return &p }

// WithDatabase sets the database in the context
func (c *Context) WithDatabase(database *db.DB) *Context {
	c.Database = database
	return c
}
