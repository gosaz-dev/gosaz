package project

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/gosaz-dev/gosaz/cli/templates"
	"github.com/gosaz-dev/gosaz/config"
	"github.com/spf13/cobra"
)

// runGoModTidy resolves the generated project's dependencies. It is a variable
// so tests can stub it instead of reaching the network.
var runGoModTidy = tidyModule

// tidyError carries the combined output of a failed `go mod tidy` so the
// command can show the user the actual failure reason.
type tidyError struct {
	err    error
	output string
}

func (e *tidyError) Error() string { return e.err.Error() }
func (e *tidyError) Unwrap() error { return e.err }

// tidyModule runs `go mod tidy` inside dir and writes go.sum. Combined output
// is captured rather than streamed so the command can report it on failure.
func tidyModule(ctx context.Context, dir string) error {
	cmd := exec.CommandContext(ctx, "go", "mod", "tidy")
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	if err != nil {
		return &tidyError{err: err, output: string(output)}
	}
	return nil
}

// tidyFailureDetail returns the first lines of the go command output, or the
// error text when a stubbed error carries no output.
func tidyFailureDetail(err error) string {
	output := err.Error()
	var te *tidyError
	if errors.As(err, &te) && strings.TrimSpace(te.output) != "" {
		output = te.output
	}
	lines := strings.Split(strings.TrimSpace(output), "\n")
	const maxLines = 5
	if len(lines) > maxLines {
		lines = lines[:maxLines]
	}
	return strings.Join(lines, "\n")
}

func generateHexSecret() (string, error) {
	var buf [32]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf[:]), nil
}

var (
	projectTemplates = []string{"simple", "advanced"}
	projectDatabases = []string{"postgres", "sqlite"}
)

// NewCommand creates the "new" command for creating new projects
type NewCommand struct{}

// NewNewCommand creates a new instance of NewCommand
func NewNewCommand() *NewCommand {
	return &NewCommand{}
}

// Definition returns the cobra command definition
func (c *NewCommand) Definition() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "new [project-name]",
		Short: "Create a new Gosaz project",
		Long:  "Create a new Gosaz project with the specified name. Choose between Simple (default) or Advanced template.",
		Args:  cobra.ExactArgs(1),
	}
	cmd.Flags().String("path", "", "Path where project will be created (default: project-name)")
	cmd.Flags().String("template", "", "Project template: simple or advanced (default: simple)")
	cmd.Flags().String("database", "", "Database type: postgres or sqlite (default: postgres)")
	cmd.Flags().Bool("docker", false, "Include Docker setup (Dockerfile and compose.yaml)")
	cmd.Flags().Bool("skip-tidy", false, "Don't run go mod tidy (for offline use); run it yourself before building")
	core.MustMarkDirFlags(cmd, "path")
	if err := cmd.RegisterFlagCompletionFunc("template", cobra.FixedCompletions(projectTemplates, cobra.ShellCompDirectiveNoFileComp)); err != nil {
		panic(fmt.Sprintf("register --template completion on %q: %v", cmd.CommandPath(), err))
	}
	if err := cmd.RegisterFlagCompletionFunc("database", cobra.FixedCompletions(projectDatabases, cobra.ShellCompDirectiveNoFileComp)); err != nil {
		panic(fmt.Sprintf("register --database completion on %q: %v", cmd.CommandPath(), err))
	}
	return cmd
}

// Execute runs the command logic
func (c *NewCommand) Execute(ctx *core.Context, args []string) error {
	projectName := args[0]

	// Get path flag
	projectPath, err := ctx.Cmd.Flags().GetString("path")
	if err != nil {
		return fmt.Errorf("failed to get path flag: %w", err)
	}
	if projectPath == "" {
		projectPath = projectName
	}

	// Check if directory already exists
	if _, err := os.Stat(projectPath); err == nil {
		return fmt.Errorf("directory %s already exists", projectPath)
	}

	// Interactive prompts (if not provided via flags)
	var templateChoice string
	templateFlag, _ := ctx.Cmd.Flags().GetString("template")
	if templateFlag == "" {
		prompt := &survey.Select{
			Message: "Choose project template:",
			Options: projectTemplates,
			Default: "simple",
			Help:    "Simple: Django-like app structure (recommended for most projects)\nAdvanced: same app layout, plus a complete, commented config.yaml",
		}
		if err := survey.AskOne(prompt, &templateChoice); err != nil {
			return fmt.Errorf("failed to get template choice: %w", err)
		}
	} else {
		templateChoice = templateFlag
	}

	var databaseType string
	dbFlag, _ := ctx.Cmd.Flags().GetString("database")
	if dbFlag == "" {
		prompt := &survey.Select{
			Message: "Choose database type:",
			Options: projectDatabases,
			Default: "postgres",
		}
		if err := survey.AskOne(prompt, &databaseType); err != nil {
			return fmt.Errorf("failed to get database choice: %w", err)
		}
	} else {
		databaseType = dbFlag
	}

	// Prompt only when --docker was not given, so --docker=false skips the prompt.
	includeDocker, _ := ctx.Cmd.Flags().GetBool("docker")
	if !ctx.Cmd.Flags().Changed("docker") {
		prompt := &survey.Confirm{
			Message: "Include Docker setup?",
			Default: false,
		}
		if err := survey.AskOne(prompt, &includeDocker); err != nil {
			return fmt.Errorf("failed to get docker choice: %w", err)
		}
	}

	// Determine template
	var projectTemplate templates.ProjectTemplate
	if templateChoice == "advanced" {
		projectTemplate = templates.TemplateAdvanced
	} else {
		projectTemplate = templates.TemplateSimple
	}

	// Create project structure
	if err := createProjectStructure(projectPath, projectName, projectTemplate, databaseType, includeDocker); err != nil {
		return fmt.Errorf("failed to create project structure: %w", err)
	}

	// Resolve dependencies so the generated go.sum exists and `go build ./...`
	// (and the Dockerfile's `COPY go.mod go.sum ./`) works out of the box.
	skipTidy, err := ctx.Cmd.Flags().GetBool("skip-tidy")
	if err != nil {
		return fmt.Errorf("failed to get skip-tidy flag: %w", err)
	}
	var tidyErr error
	if !skipTidy {
		tidyErr = runGoModTidy(ctx.Cmd.Context(), projectPath)
	}

	fmt.Printf("✓ Created new Gosaz project: %s\n", projectName)
	fmt.Printf("  Directory: %s\n", projectPath)
	fmt.Printf("  Template: %s\n", templateChoice)
	fmt.Printf("  Database: %s\n", databaseType)
	fmt.Printf("\nSecrets: generated into %s/.env (not committed; listed in .gitignore).\n", projectPath)
	fmt.Printf("  In production, supply GOSAZ_SECURITY_SECRET_KEY and GOSAZ_SECURITY_SESSION_SECRET\n")
	fmt.Printf("  from the environment or a secrets manager.\n")
	fmt.Printf("\nNext steps:\n")
	fmt.Printf("  cd %s\n", projectPath)
	if skipTidy || tidyErr != nil {
		fmt.Printf("  go mod tidy\n")
	}
	fmt.Printf("  saz generate\n")
	fmt.Printf("  saz makemigrations\n")
	fmt.Printf("  saz migrate up\n")
	fmt.Printf("  saz runserver\n")
	fmt.Printf("  Admin: set GOSAZ_ADMIN_USERNAME and GOSAZ_ADMIN_PASSWORD in .env, then open /admin/\n")

	if tidyErr != nil {
		fmt.Fprintf(os.Stderr, "\nWarning: the project was created, but its dependencies could not be resolved.\n")
		fmt.Fprintf(os.Stderr, "%s\n", tidyFailureDetail(tidyErr))
		fmt.Fprintf(os.Stderr, "Run: cd %s && go mod tidy\n", projectPath)
		return fmt.Errorf("project %s created at %s, but its dependencies could not be resolved: %w (run: cd %s && go mod tidy)", projectName, projectPath, tidyErr, projectPath)
	}

	return nil
}

// createProjectStructure creates the project structure based on template
func createProjectStructure(projectPath, projectName string, template templates.ProjectTemplate, databaseType string, includeDocker bool) error {
	structure := templates.GetStructure(template)

	// Create directories
	for _, dir := range structure.Directories {
		fullPath := filepath.Join(projectPath, dir)
		if err := os.MkdirAll(fullPath, 0750); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	// Prepare template data
	templateData := templates.TemplateData{
		ProjectName:  projectName,
		DatabaseType: databaseType,
		GosazVersion: core.Version(),
	}

	// Render and write files from structure
	for _, file := range structure.Files {
		fullPath := filepath.Join(projectPath, file.Path)
		if err := templates.WriteTemplateFile(filepath.Clean(fullPath), file.Template, templateData, file.Permissions); err != nil {
			return fmt.Errorf("failed to create file %s: %w", file.Path, err)
		}
	}

	// Create config.yaml with database settings and a separate local
	// secrets file (see createConfigFileForTemplate). The secrets must never be
	// committed; config.yaml references them through the environment.
	if err := createConfigFileForTemplate(projectPath, template, databaseType); err != nil {
		return fmt.Errorf("failed to create config file: %w", err)
	}

	// Write .gitignore so the local secrets file (and build output) are
	// not committed.
	if err := createGitignore(projectPath, projectName); err != nil {
		return fmt.Errorf("failed to create .gitignore: %w", err)
	}

	// Create Docker files if requested
	if includeDocker {
		if err := createDockerFiles(projectPath, projectName); err != nil {
			return fmt.Errorf("failed to create docker files: %w", err)
		}
	}

	return nil
}

// createConfigFile creates the short config.yaml (simple template) and .env.
func createConfigFile(projectPath, databaseType string) error {
	return createConfigFileForTemplate(projectPath, templates.TemplateSimple, databaseType)
}

// createConfigFileForTemplate creates config/config.yaml and .env for the
// selected project template. Secret values are never written to config.yaml:
// fresh secrets are generated into a local .env file (excluded from git via
// .gitignore) and config.yaml references them through environment variables,
// which gosaz/config binds (GOSAZ_SECURITY_SECRET_KEY and friends).
func createConfigFileForTemplate(projectPath string, template templates.ProjectTemplate, databaseType string) error {
	var dbConfig string
	dbOverrides := map[string]string{}
	switch databaseType {
	case "sqlite", "sqlite3":
		dbConfig = `database:
  driver: sqlite3
  name: ./gosaz.db
`
		dbOverrides["database.driver"] = "sqlite3"
		dbOverrides["database.name"] = "./gosaz.db"
	case "postgres", "postgresql", "":
		dbConfig = `database:
  driver: postgres
  host: localhost
  port: 5432
  user: postgres
  password: postgres
  name: gosaz_db
  sslmode: disable
`
		dbOverrides["database.driver"] = "postgres"
		dbOverrides["database.host"] = "localhost"
		dbOverrides["database.port"] = "5432"
		dbOverrides["database.user"] = "postgres"
		dbOverrides["database.name"] = "gosaz_db"
		dbOverrides["database.sslmode"] = "disable"
	default:
		return fmt.Errorf("unsupported database type: %s", databaseType)
	}

	secretKey, err := generateHexSecret()
	if err != nil {
		return fmt.Errorf("failed to generate security.secret_key: %w", err)
	}
	sessionSecret, err := generateHexSecret()
	if err != nil {
		return fmt.Errorf("failed to generate security.session_secret: %w", err)
	}

	var configContent string
	if template == templates.TemplateAdvanced {
		overrides := map[string]string{
			"server.host":              "localhost",
			"server.port":              `"8000"`,
			"server.read_timeout":      "30",
			"server.write_timeout":     "30",
			"server.static_files_path": "./static",
			"admin.enabled":            "true",
			"admin.path":               "/admin",
			"logging.level":            "info",
			"logging.format":           "json",
		}
		for k, v := range dbOverrides {
			overrides[k] = v
		}
		configContent = config.RenderReferenceYAML(overrides)
	} else {
		configContent = dbConfig + `
server:
  host: localhost
  port: 8000
  read_timeout: 30
  write_timeout: 30
  # Files under static/ are served at /static/ (server.static_files_url).
  static_files_path: ./static

admin:
  enabled: true
  path: /admin

logging:
  # Read by log.NewLoggerFromSettings in main.go. These are the production
  # values; the local .env switches to debug level and console output.
  level: info
  format: json

# Security secrets are generated into .env (local use only, never committed)
# and read from the environment:
#   GOSAZ_SECURITY_SECRET_KEY
#   GOSAZ_SECURITY_SESSION_SECRET
security: {}
`
	}

	configPath := filepath.Join(projectPath, "config", "config.yaml")
	if err := os.WriteFile(filepath.Clean(configPath), []byte(configContent), 0600); err != nil {
		return err
	}

	envContent := fmt.Sprintf(`# Local development settings generated by "saz new". DO NOT COMMIT.
# In production, supply secrets from the environment or a secrets manager
# instead, and leave app.debug off (it is rejected in production).
GOSAZ_APP_DEBUG=true
GOSAZ_LOGGING_LEVEL=debug
GOSAZ_LOGGING_FORMAT=console
GOSAZ_SECURITY_SECRET_KEY=%s
GOSAZ_SECURITY_SESSION_SECRET=%s

# Bootstrap admin login (until a superuser exists in the users table).
# GOSAZ_ADMIN_USERNAME=admin
# GOSAZ_ADMIN_PASSWORD=
`, secretKey, sessionSecret)

	return os.WriteFile(filepath.Clean(filepath.Join(projectPath, ".env")), []byte(envContent), 0600)
}

// createGitignore writes a .gitignore that excludes the local secrets file
// and usual build output.
func createGitignore(projectPath, projectName string) error {
	content := `# Local environment with generated secrets (created by "saz new"). Do not commit.
.env

# Build output
/` + projectName + `
*.exe
*.test
*.out
dist/
`
	return os.WriteFile(filepath.Clean(filepath.Join(projectPath, ".gitignore")), []byte(content), 0600)
}

// createDockerFiles creates Dockerfile and compose.yaml
func createDockerFiles(projectPath, projectName string) error {
	templateData := templates.TemplateData{
		ProjectName: projectName,
	}

	// Create Dockerfile
	dockerfilePath := filepath.Join(projectPath, "Dockerfile")
	if err := templates.WriteTemplateFile(filepath.Clean(dockerfilePath), "dockerfile.tmpl", templateData, 0600); err != nil {
		return fmt.Errorf("failed to create Dockerfile: %w", err)
	}

	// Create compose.yaml
	composePath := filepath.Join(projectPath, "compose.yaml")
	if err := templates.WriteTemplateFile(filepath.Clean(composePath), "compose.tmpl", templateData, 0600); err != nil {
		return fmt.Errorf("failed to create compose.yaml: %w", err)
	}

	return nil
}
