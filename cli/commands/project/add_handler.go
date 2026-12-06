package project

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/AlecAivazis/survey/v2"
	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/gosaz-dev/gosaz/cli/templates"
	"github.com/gosaz-dev/gosaz/internal/safepath"
	"github.com/spf13/cobra"
)

// AddHandlerCommand creates the "add handler" command
type AddHandlerCommand struct{}

// NewAddHandlerCommand creates a new instance of AddHandlerCommand
func NewAddHandlerCommand() *AddHandlerCommand {
	return &AddHandlerCommand{}
}

// Definition returns the cobra command definition
func (c *AddHandlerCommand) Definition() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "handler [handler-name]",
		Short: "Add a new HTTP handler to an app",
		Long:  "Add a new HTTP handler function to an app's handlers.go file",
		Args:  cobra.ExactArgs(1),
	}
	cmd.Flags().String("app", "", "App name (auto-detected if in app directory)")
	cmd.Flags().String("method", "GET", "HTTP method (GET, POST, PUT, DELETE, PATCH)")
	cmd.Flags().String("path", "", "URL path for the handler")
	cmd.Flags().Bool("dry-run", false, "Preview changes without writing files")
	return cmd
}

// Execute runs the command logic
func (c *AddHandlerCommand) Execute(ctx *core.Context, args []string) error {
	handlerName := args[0]

	// Detect project root and app
	projectRoot, err := detectProjectRoot()
	if err != nil {
		return fmt.Errorf("failed to detect project root: %w", err)
	}

	appName, err := detectAppName(ctx, projectRoot)
	if err != nil {
		return fmt.Errorf("failed to detect app name: %w", err)
	}

	// Get method
	method, _ := ctx.Cmd.Flags().GetString("method")
	if method == "" {
		if err := survey.AskOne(&survey.Select{
			Message: "HTTP method:",
			Options: []string{"GET", "POST", "PUT", "DELETE", "PATCH"},
			Default: "GET",
		}, &method); err != nil {
			return err
		}
	}

	// Get path
	path, _ := ctx.Cmd.Flags().GetString("path")
	if path == "" {
		if err := survey.AskOne(&survey.Input{
			Message: "URL path:",
			Default: "/" + strings.ToLower(handlerName),
		}, &path); err != nil {
			return err
		}
	}

	// Check dry-run
	dryRun, _ := ctx.Cmd.Flags().GetBool("dry-run")
	if dryRun {
		fmt.Printf("Dry-run mode - would create handler %s in app %s\n", handlerName, appName)
		fmt.Printf("Method: %s, Path: %s\n", method, path)
		return nil
	}

	// Prepare template data
	templateData := templates.TemplateData{
		AppName:     appName,
		HandlerName: handlerName,
		Method:      method,
		HandlerPath: path,
	}

	// Create or append to handlers.go
	appPath := filepath.Join(projectRoot, "app", appName)
	handlersPath := filepath.Join(appPath, "handlers.go")

	// Render handler code
	handlerCode, err := renderHandlerTemplate(templateData)
	if err != nil {
		return fmt.Errorf("failed to render handler template: %w", err)
	}

	// Create handlers.go or append handler functions to existing file.
	existing, err := os.ReadFile(filepath.Clean(handlersPath))
	var combined []byte
	if err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("failed to read handlers.go: %w", err)
		}
		if hasPackageDecl(handlerCode) {
			combined = handlerCode
		} else {
			combined = append([]byte(fmt.Sprintf("package %s\n\n", appName)), handlerCode...)
		}
	} else {
		combined = append(existing, append([]byte("\n"), stripHandlerPreamble(handlerCode)...)...)
	}

	if err := writeFormattedGoFile(handlersPath, combined, 0600); err != nil {
		return fmt.Errorf("failed to write handler: %w", err)
	}

	fmt.Printf("✓ Added handler %s to app %s\n", handlerName, appName)
	fmt.Printf("  Method: %s, Path: %s\n", method, path)

	return nil
}

// renderHandlerTemplate supplies the route path under both names used by
// existing handler templates, including project overrides.
func renderHandlerTemplate(data templates.TemplateData) ([]byte, error) {
	path := filepath.Join(".gosaz", "templates", "handlers.go.tmpl")
	content, err := safepath.ReadFile(filepath.Join(".", ".gosaz", "templates"), path)
	if os.IsNotExist(err) {
		content, err = templates.ReadTemplate("handlers.go.tmpl")
	}
	if err != nil {
		return nil, err
	}
	view := struct {
		templates.TemplateData
		Path string
	}{data, data.HandlerPath}
	tmpl, err := template.New("handler").Parse(string(content))
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := tmpl.Execute(&out, view); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// hasPackageDecl reports whether src begins with a package clause (ignoring
// leading blank lines and line comments).
func hasPackageDecl(src []byte) bool {
	for _, line := range bytes.Split(src, []byte("\n")) {
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) == 0 || bytes.HasPrefix(trimmed, []byte("//")) {
			continue
		}
		return bytes.HasPrefix(trimmed, []byte("package "))
	}
	return false
}

// stripHandlerPreamble strips leading package and import blocks from a rendered
// handler template when appending to an existing handlers.go file.
func stripHandlerPreamble(src []byte) []byte {
	lines := bytes.Split(src, []byte("\n"))
	i := 0
	for i < len(lines) {
		trimmed := bytes.TrimSpace(lines[i])
		if len(trimmed) == 0 || bytes.HasPrefix(trimmed, []byte("package ")) {
			i++
			continue
		}
		if bytes.HasPrefix(trimmed, []byte("import (")) {
			if bytes.Contains(trimmed, []byte(")")) {
				i++
				continue
			}
			i++
			for i < len(lines) && !bytes.HasPrefix(bytes.TrimSpace(lines[i]), []byte(")")) {
				i++
			}
			if i < len(lines) {
				i++
			}
			continue
		}
		if bytes.HasPrefix(trimmed, []byte("import ")) {
			i++
			continue
		}
		break
	}
	return bytes.Join(lines[i:], []byte("\n"))
}
