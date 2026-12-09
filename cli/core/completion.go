package core

import (
	"fmt"

	"github.com/spf13/cobra"
)

// MustMarkDirFlags marks the named flags on cmd as directory paths for shell
// completion. It panics if any flag name is not registered on cmd.
func MustMarkDirFlags(cmd *cobra.Command, names ...string) {
	for _, name := range names {
		if err := cmd.MarkFlagDirname(name); err != nil {
			panic(fmt.Sprintf("mark --%s as directory flag on %q: %v", name, cmd.CommandPath(), err))
		}
	}
}
