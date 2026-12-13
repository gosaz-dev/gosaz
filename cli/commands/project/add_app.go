package project

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/gosaz-dev/gosaz/cli/templates"
	codegen "github.com/gosaz-dev/gosaz/codegen"
	"github.com/spf13/cobra"
)

var runAppGenerate = func(appPath string) error {
	return codegen.NewGenerator(appPath, appPath).SetNonRecursive(true).SetGenerateAPI(true).Generate()
}

func resolveAppsRoot(projectRoot string, ctx *core.Context) string {
	dir := core.ModelsDir(ctx)
	if filepath.IsAbs(dir) {
		return dir
	}
	return filepath.Join(projectRoot, dir)
}

// AddAppCommand creates the "add app" command
type AddAppCommand struct{}

// NewAddAppCommand creates a new instance of AddAppCommand
func NewAddAppCommand() *AddAppCommand {
	return &AddAppCommand{}
}

// Definition returns the cobra command definition
func (c *AddAppCommand) Definition() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "app [app-name]",
		Short: "Add a new app to the project",
		Long:  "Create a new app directory with models.go and admin.go files",
		Args:  cobra.ExactArgs(1),
	}
	cmd.Flags().Bool("example", false, "Include an example model in models.go")
	return cmd
}

// Execute runs the command logic
func (c *AddAppCommand) Execute(ctx *core.Context, args []string) error {
	appName := args[0]

	// Validate app name
	if err := validateAppName(appName); err != nil {
		return err
	}

	// Detect project root
	projectRoot, err := detectProjectRoot()
	if err != nil {
		return fmt.Errorf("failed to detect project root: %w", err)
	}

	// Check if app already exists
	appsRoot := resolveAppsRoot(projectRoot, ctx)
	appPath := filepath.Join(appsRoot, appName)
	if _, err := os.Stat(appPath); err == nil {
		return fmt.Errorf("app %s already exists", appName)
	}
	if err := validateAppWiringPath(projectRoot, appPath); err != nil {
		return err
	}

	exampleFlag, _ := ctx.Cmd.Flags().GetBool("example")

	// Create app directory
	if err := os.MkdirAll(appPath, 0750); err != nil {
		return fmt.Errorf("failed to create app directory: %w", err)
	}

	// Prepare models.go content
	modelsPath := filepath.Join(appPath, "models.go")
	modelsContent := `package ` + appName + `

// Add models with saz add model.
`

	// Create admin.go. Example apps register their generated model with the
	// default site mounted by the project template; blank apps remain a stub.
	adminPath := filepath.Join(appPath, "admin.go")
	if exampleFlag {
		adminContent := `package ` + appName + `

import "github.com/gosaz-dev/gosaz/admin"

func init() {
	if _, err := admin.Register(&admin.Config[Example]{}); err != nil {
		panic(err)
	}
}
`
		if err := writeFormattedGoFile(adminPath, []byte(adminContent), 0600); err != nil {
			return fmt.Errorf("failed to create admin.go: %w", err)
		}
	} else if err := templates.WriteTemplateFile(filepath.Clean(adminPath), "admin.go.tmpl", templates.TemplateData{AppName: appName}, 0600); err != nil {
		return fmt.Errorf("failed to create admin.go: %w", err)
	}

	// Optionally create example model.
	if exampleFlag {
		exampleModel := `package ` + appName + `

import (
	"github.com/gosaz-dev/gosaz/schema"
)

// Example represents an example model. Its Go fields come from the embedded
// ExampleGenerated, which ` + "`saz generate`" + ` writes to gen.go from Fields().
type Example struct {
	ExampleGenerated
}

// Fields returns all field definitions for Example
func (Example) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("name", schema.Required(), schema.MaxLength(255)),
		schema.BoolField("is_active", schema.Default(true)),
	}
}

// Meta returns model metadata
func (Example) Meta() schema.Meta {
	return schema.Meta{
		TableName:        "` + appName + `_examples",
		VerboseName:      "Example",
		VerboseNamePlural: "Examples",
	}
}

// Relations returns all relationship definitions
func (Example) Relations() []schema.Relation {
	return []schema.Relation{}
}

// Hooks returns model lifecycle hooks
func (Example) Hooks() *schema.ModelHooks {
	return nil
}
`
		modelsContent = exampleModel
	}
	if err := writeFormattedGoFile(modelsPath, []byte(modelsContent), 0600); err != nil {
		return fmt.Errorf("failed to create models.go: %w", err)
	}

	mainExists, err := wireAppPath(projectRoot, appPath)
	if err != nil {
		_ = os.RemoveAll(appPath)
		return err
	}

	files := []string{"models.go", "admin.go"}
	if exampleFlag {
		if err := runAppGenerate(appPath); err != nil {
			fmt.Fprintf(os.Stderr, "warning: code generation failed: %v\n", err)
			fmt.Fprintf(os.Stderr, "Run manually: saz generate %s\n", appName)
			return fmt.Errorf("generate code for app %s: %w", appName, err)
		}
		if _, err := codegen.SyncAppRoutes(appsRoot, nil, false); err != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to update app/routes_gen.go: %v\n", err)
			fmt.Fprintf(os.Stderr, "Run manually: saz generate\n")
			return fmt.Errorf("sync app routes for %s: %w", appName, err)
		}
		extra, err := listAdditionalAppFiles(appPath, files)
		if err != nil {
			return fmt.Errorf("list generated files for app %s: %w", appName, err)
		}
		files = append(files, extra...)
	}

	fmt.Printf("✓ Created app: %s\n", appName)
	fmt.Printf("  Location: %s\n", appPath)
	fmt.Printf("  Files: %s\n", strings.Join(files, ", "))
	if !mainExists {
		fmt.Printf("  Note: cmd/server/main.go not found; import this app from your server entry point.\n")
	}
	if exampleFlag {
		fmt.Printf("\nNext steps:\n")
		fmt.Printf("  1. Run: saz makemigrations\n")
		fmt.Printf("  2. Run: saz migrate up\n")
	} else {
		fmt.Printf("\nNext steps:\n")
		fmt.Printf("  1. Add a model: saz add model <Name> --app %s --field name:string:required\n", appName)
		fmt.Printf("  2. Run: saz generate, then saz makemigrations\n")
	}

	return nil
}

func listAdditionalAppFiles(appPath string, base []string) ([]string, error) {
	entries, err := os.ReadDir(appPath)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(base))
	for _, name := range base {
		seen[name] = struct{}{}
	}
	var extra []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if _, ok := seen[name]; ok {
			continue
		}
		extra = append(extra, name)
	}
	return extra, nil
}

// validateAppName validates the app name
func validateAppName(name string) error {
	if name == "" {
		return fmt.Errorf("app name cannot be empty")
	}
	if strings.Contains(name, " ") {
		return fmt.Errorf("app name cannot contain spaces")
	}
	if strings.Contains(name, "/") || strings.Contains(name, "\\") {
		return fmt.Errorf("app name cannot contain path separators")
	}
	return nil
}

// detectProjectRoot detects the project root by looking for go.mod
func detectProjectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		goModPath := filepath.Join(dir, "go.mod")
		if _, err := os.Stat(goModPath); err == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	return "", fmt.Errorf("project root not found (no go.mod)")
}
