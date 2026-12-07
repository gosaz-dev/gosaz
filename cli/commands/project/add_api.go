package project

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/gosaz-dev/gosaz/cli/templates"
	codegen "github.com/gosaz-dev/gosaz/codegen"
	"github.com/spf13/cobra"
)

// AddAPICommand creates the "add api" command. Its --graphql flag only adds
// a resolver placeholder; it does not generate GraphQL support.
type AddAPICommand struct{}

// NewAddAPICommand creates a new instance of AddAPICommand
func NewAddAPICommand() *AddAPICommand {
	return &AddAPICommand{}
}

// Definition returns the cobra command definition
func (c *AddAPICommand) Definition() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "api [resource-name]",
		Short: "Add a new API endpoint to an app",
		Long:  "Add a new REST API endpoint (viewset + serializer) to an app's api.go file",
		Args:  cobra.ExactArgs(1),
	}
	cmd.Flags().String("app", "", "App name (auto-detected if in app directory)")
	cmd.Flags().String("model", "", "Model name for the API")
	cmd.Flags().String("resource", "", "URL resource path (default: resource-name)")
	cmd.Flags().Bool("graphql", false, "Write a placeholder comment only; GraphQL is not supported")
	cmd.Flags().Bool("dry-run", false, "Preview changes without writing files")
	return cmd
}

// Execute runs the command logic
func (c *AddAPICommand) Execute(ctx *core.Context, args []string) error {
	resourceName := args[0]
	// The resource name becomes part of Go identifiers (Register<Name>API and
	// the default model name), so it must convert to one; the URL path keeps
	// the name as given.
	resourceIdent, err := templates.GoIdentifier(resourceName)
	if err != nil {
		return fmt.Errorf("invalid resource name: %w", err)
	}

	// Detect project root and app
	projectRoot, err := detectProjectRoot()
	if err != nil {
		return fmt.Errorf("failed to detect project root: %w", err)
	}

	appName, err := detectAppName(ctx, projectRoot)
	if err != nil {
		return fmt.Errorf("failed to detect app name: %w", err)
	}

	// Get model name
	modelName, _ := ctx.Cmd.Flags().GetString("model")
	if modelName == "" {
		if err := survey.AskOne(&survey.Input{
			Message: "Model name:",
			Default: resourceIdent,
		}, &modelName); err != nil {
			return err
		}
	}

	// Get resource path
	resourcePath, _ := ctx.Cmd.Flags().GetString("resource")
	if resourcePath == "" {
		resourcePath = resourceName
	}

	graphql, _ := ctx.Cmd.Flags().GetBool("graphql")
	if graphql {
		fmt.Fprintln(os.Stderr, "GraphQL is not supported; --graphql writes a placeholder comment only.")
	}

	// Check dry-run
	dryRun, _ := ctx.Cmd.Flags().GetBool("dry-run")
	if dryRun {
		fmt.Printf("Dry-run mode - would create API %s in app %s\n", resourceName, appName)
		fmt.Printf("Model: %s, Resource: %s\n", modelName, resourcePath)
		if graphql {
			fmt.Printf("GraphQL: resolver placeholder requested\n")
		}
		return nil
	}

	// Note: templateData not used in this implementation, using direct code generation

	// Read existing api.go
	appPath := filepath.Join(projectRoot, "app", appName)
	apiPath := filepath.Join(appPath, "api.go")
	declared, err := codegen.DeclaredNames(appPath)
	if err != nil {
		return fmt.Errorf("failed to inspect API declarations: %w", err)
	}
	for _, name := range []string{"Register" + resourceIdent + "API", modelName + "Serializer", "New" + modelName + "Serializer"} {
		if declared[name] {
			return fmt.Errorf("API declaration %s already exists in %s", name, appPath)
		}
	}

	// Read existing api.go or initialize a new one if absent
	existing, err := os.ReadFile(filepath.Clean(apiPath))
	if err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("failed to read api.go: %w", err)
		}
		existing = []byte(fmt.Sprintf(`package %s

import (
	"github.com/gosaz-dev/gosaz/api"
	httplib "github.com/gosaz-dev/gosaz/server"
)
`, appName))
	}

	// Generate API code using the server import alias already present in api.go.
	serverAlias := detectServerImportAlias(existing)
	apiCode, err := generateAPICodeWithServerAlias(appName, modelName, resourceName, resourcePath, graphql, serverAlias)
	if err != nil {
		return err
	}

	combined := append(existing, []byte("\n"+apiCode)...)
	if err := writeFormattedGoFile(apiPath, combined, 0600); err != nil {
		return fmt.Errorf("failed to write api.go: %w", err)
	}

	fmt.Printf("✓ Added API %s to app %s\n", resourceName, appName)
	fmt.Printf("  Model: %s, Resource: /api/v1/%s/\n", modelName, strings.Trim(resourcePath, "/"))
	if graphql {
		fmt.Printf("  GraphQL: resolver placeholder added (implementation required)\n")
	}

	return nil
}

// generateAPICode generates the API code
// The resource name is converted to a CamelCase Go identifier for the
// Register<Name>API function; resourcePath is used verbatim as the URL segment.
func generateAPICode(appName, modelName, resourceName, resourcePath string, graphql bool) (string, error) {
	return generateAPICodeWithServerAlias(appName, modelName, resourceName, resourcePath, graphql, "httplib")
}

func generateAPICodeWithServerAlias(appName, modelName, resourceName, resourcePath string, graphql bool, serverAlias string) (string, error) {
	resourceIdent, err := templates.GoIdentifier(resourceName)
	if err != nil {
		return "", fmt.Errorf("invalid resource name: %w", err)
	}
	if serverAlias == "" {
		serverAlias = "httplib"
	}
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("\n// Register%sAPI registers the %s API endpoints\n", resourceIdent, resourceName))
	sb.WriteString(fmt.Sprintf("func Register%sAPI(router *%s.Router) {\n", resourceIdent, serverAlias))
	sb.WriteString(fmt.Sprintf("\t// %sObjects is the manager `saz generate` writes for %s.\n", modelName, modelName))
	sb.WriteString("\tviewset := api.NewBaseViewSet(\n")
	sb.WriteString(fmt.Sprintf("\t\tNew%sSerializer,\n", modelName))
	sb.WriteString(fmt.Sprintf("\t\t%sObjects,\n", modelName))
	sb.WriteString(fmt.Sprintf("\t\t&%s{},\n", modelName))
	sb.WriteString("\t)\n")
	sb.WriteString(fmt.Sprintf("\tviewset.ExcludeResponseFields = api.NonSerializableFields(&%s{})\n", modelName))
	sb.WriteString(fmt.Sprintf("\tviewset.ReadOnlyRequestFields = api.NonEditableFields(&%s{})\n", modelName))
	sb.WriteString("\tviewset.RejectUnknownRequestFields = true\n\n")
	sb.WriteString("\t// Register routes\n")
	sb.WriteString("\tapiRouter := api.NewRouter(\"/api/v1\")\n")
	sb.WriteString(fmt.Sprintf("\tapiRouter.Register(\"%s\", viewset)\n", resourcePath))
	sb.WriteString("\tapiRouter.RegisterRoutes(router)\n")
	sb.WriteString("}\n\n")

	sb.WriteString(fmt.Sprintf("// %sSerializer serializes %s model\n", modelName, modelName))
	sb.WriteString(fmt.Sprintf("type %sSerializer struct {\n", modelName))
	sb.WriteString("\t*api.BaseSerializer\n")
	sb.WriteString("}\n\n")

	sb.WriteString(fmt.Sprintf("// New%sSerializer creates a new serializer\n", modelName))
	sb.WriteString(fmt.Sprintf("func New%sSerializer() api.Serializer {\n", modelName))
	sb.WriteString(fmt.Sprintf("\treturn &%sSerializer{\n", modelName))
	sb.WriteString("\t\tBaseSerializer: api.NewBaseSerializer(nil),\n")
	sb.WriteString("\t}\n")
	sb.WriteString("}\n\n")

	sb.WriteString("// Fields returns the fields to serialize\n")
	sb.WriteString(fmt.Sprintf("func (s *%sSerializer) Fields() []string {\n", modelName))
	sb.WriteString("\treturn []string{\"id\"} // Add your fields here\n")
	sb.WriteString("}\n")

	if graphql {
		sb.WriteString("\n// GraphQL resolver would go here\n")
	}

	return sb.String(), nil
}

// detectServerImportAlias inspects existing Go source for an import of
// github.com/gosaz-dev/gosaz/server and returns the package identifier to use
// for Router references (e.g., "gosazhttp", "httplib", or "server").
func detectServerImportAlias(src []byte) string {
	file, err := parser.ParseFile(token.NewFileSet(), "api.go", src, parser.ImportsOnly)
	if err != nil {
		return "httplib"
	}
	for _, spec := range file.Imports {
		importPath, err := strconv.Unquote(spec.Path.Value)
		if err != nil || importPath != "github.com/gosaz-dev/gosaz/server" {
			continue
		}
		if spec.Name != nil {
			if spec.Name.Name == "_" || spec.Name.Name == "." {
				continue
			}
			if spec.Name.Name != "" {
				return spec.Name.Name
			}
		}
		return "server"
	}
	return "httplib"
}
