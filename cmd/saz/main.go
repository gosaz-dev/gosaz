// Command saz is the CLI for the Gosaz Go web framework. It scaffolds projects
// and apps, generates typed ORM and REST API code from Go model ASTs, and
// generates, lints, and applies PostgreSQL and SQLite migrations.
//
// See https://gosaz-dev.github.io/gosaz/docs/cli for the guide.
package main

import (
	"fmt"
	"os"

	"github.com/gosaz-dev/gosaz/cli"
)

func main() {
	rootCmd := cli.BuildRootCommand()

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
