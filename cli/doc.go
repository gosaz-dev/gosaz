// Package cli constructs the root Cobra command for the saz command-line tool.
//
// BuildRootCommand registers all subcommands from cli/commands into the
// command registry in cli/core and returns the assembled *cobra.Command.
//
// The cmd/saz binary executes BuildRootCommand to expose commands for project
// scaffolding, running codegen, generating and applying database migrations,
// and starting the development server.
//
// See https://gosaz-dev.github.io/gosaz/docs/cli for the guide.
package cli
