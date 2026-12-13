package project

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/gosaz-dev/gosaz/codegen"
	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"
)

const (
	authRouteAnchor          = "srv.RegisterRoutes(func(router *server.Router) {"
	authDefaultBlockStart    = "\t// Verify user model configuration and register built-in user admin and login."
	authCustomBlockStart     = "\t// Register custom user model, verify config, and wire user admin and login."
	authImportUserAdmin      = `"github.com/gosaz-dev/gosaz/admin/useradmin"`
	authImportIdentity       = `"github.com/gosaz-dev/gosaz/identity"`
	authImportBackends       = `"github.com/gosaz-dev/gosaz/identity/backends"`
	authImportIdentityModels = `identitymodels "github.com/gosaz-dev/gosaz/identity/models"`
	authImportRepository     = `"github.com/gosaz-dev/gosaz/identity/repository"`
)

// AuthCommand creates the "auth" command for enabling authentication.
type AuthCommand struct{}

// NewAuthCommand creates a new instance of AuthCommand.
func NewAuthCommand() *AuthCommand {
	return &AuthCommand{}
}

// Definition returns the cobra command definition.
func (c *AuthCommand) Definition() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Enable built-in authentication and user admin",
		Long:  "Enable authentication backed by Gosaz's built-in identity user model and UserAdmin. Pass --custom to scaffold an extendable app/auth User model.",
	}
	cmd.Flags().Bool("custom", false, "Scaffold a custom User model in app/auth that extends identity.User")
	return cmd
}

// Execute runs the command logic.
func (c *AuthCommand) Execute(ctx *core.Context, args []string) error {
	projectRoot, err := detectProjectRoot()
	if err != nil {
		return fmt.Errorf("failed to detect project root: %w", err)
	}

	var custom bool
	if ctx != nil && ctx.Cmd != nil {
		custom, err = ctx.Cmd.Flags().GetBool("custom")
		if err != nil {
			return fmt.Errorf("failed to read --custom flag: %w", err)
		}
	}

	if custom {
		return executeCustomAuth(projectRoot)
	}
	return executeDefaultAuth(projectRoot)
}

func executeDefaultAuth(projectRoot string) error {
	if err := validateAuthWiring(projectRoot, false); err != nil {
		return err
	}
	if err := validateAuthConfigYAML(projectRoot); err != nil {
		return err
	}

	configUpdated, err := updateAuthConfigYAML(projectRoot, false)
	if err != nil {
		return err
	}
	mainWired, err := wireAuthMain(projectRoot, false)
	if err != nil {
		return err
	}

	fmt.Printf("✓ Enabled built-in authentication (identity.User + UserAdmin)\n")
	if configUpdated {
		fmt.Printf("  Config: config/config.yaml (identity.enabled: true)\n")
	}
	if mainWired {
		fmt.Printf("  Wired:  cmd/server/main.go (UserAdmin + staff admin login)\n")
	}
	fmt.Printf("\nNext steps:\n")
	fmt.Printf("  1. Run: saz migrate up\n")
	fmt.Printf("  2. Run: saz createsuperuser\n")
	fmt.Printf("  3. Run: saz runserver\n")
	return nil
}

func executeCustomAuth(projectRoot string) error {
	appPath := filepath.Join(projectRoot, "app", "auth")
	if _, err := os.Stat(appPath); err == nil {
		return fmt.Errorf("auth app already exists")
	}

	// Validate wiring and config before creating any files so a failure cannot
	// leave a partial app/auth directory behind.
	if err := validateAuthWiring(projectRoot, true); err != nil {
		return err
	}
	if err := validateAuthConfigYAML(projectRoot); err != nil {
		return err
	}

	if err := os.MkdirAll(appPath, 0750); err != nil {
		return fmt.Errorf("failed to create auth app directory: %w", err)
	}

	cleanup := func() {
		_ = os.RemoveAll(appPath)
	}

	if err := writeFormattedGoFile(filepath.Join(appPath, "models.go"), []byte(customUserModelsCode), 0600); err != nil {
		cleanup()
		return fmt.Errorf("failed to create models.go: %w", err)
	}
	if err := writeFormattedGoFile(filepath.Join(appPath, "admin.go"), []byte(customUserAdminCode), 0600); err != nil {
		cleanup()
		return fmt.Errorf("failed to create admin.go: %w", err)
	}

	gen := generator.NewGenerator(appPath, appPath)
	if err := gen.Generate(); err != nil {
		cleanup()
		return fmt.Errorf("failed to generate code for app/auth: %w", err)
	}

	configUpdated, err := updateAuthConfigYAML(projectRoot, true)
	if err != nil {
		cleanup()
		return err
	}
	mainWired, err := wireAuthMain(projectRoot, true)
	if err != nil {
		cleanup()
		return err
	}

	fmt.Printf("✓ Scaffolded custom auth app (extends identity.User)\n")
	fmt.Printf("  Location: %s\n", appPath)
	fmt.Printf("  Created:  models.go, admin.go, gen.go\n")
	if configUpdated {
		fmt.Printf("  Config:   config/config.yaml (identity.enabled: true, auth.user_model: auth.User)\n")
	}
	if mainWired {
		fmt.Printf("  Wired:    cmd/server/main.go (UseUserModel, RegisterAdmin, staff admin login)\n")
	}
	fmt.Printf("\nNext steps:\n")
	fmt.Printf("  1. Run: saz makemigrations\n")
	fmt.Printf("  2. Run: saz migrate up\n")
	fmt.Printf("  3. Run: saz createsuperuser\n")
	fmt.Printf("  4. Run: saz runserver\n")
	return nil
}

const customUserModelsCode = `package auth

import "github.com/gosaz-dev/gosaz/schema"

// User extends Gosaz's built-in identity user with application-specific fields.
// Base columns are owned by identity migrations; add nullable or defaulted
// fields in Fields() and run ` + "`saz generate`" + ` + ` + "`saz makemigrations`" + `.
type User struct {
	UserGenerated
}

// Fields declares application-specific columns added to the users table.
// Every field declared here must be nullable (schema.Optional()) or have a default.
func (User) Fields() []schema.Field {
	return []schema.Field{
		schema.StringField("display_name", schema.Optional(), schema.MaxLength(150)),
	}
}

// Meta links User to the framework-owned identity user table.
// API is disabled by default so user records are not exposed without auth rules.
func (User) Meta() schema.Meta {
	return schema.Meta{
		Extends: schema.ExtendsIdentityUser,
		API:     false,
	}
}
`

const customUserAdminCode = `package auth

import (
	"github.com/gosaz-dev/gosaz/admin"
	"github.com/gosaz-dev/gosaz/admin/useradmin"
)

// RegisterAdmin registers the custom User model on the default admin site,
// extending Gosaz's built-in UserAdmin configuration.
func RegisterAdmin() error {
	cfg := useradmin.Config[User]()
	cfg.ListDisplay = append(cfg.ListDisplay, UserFields.DisplayName)
	cfg.Fieldsets = append(cfg.Fieldsets, admin.NewFieldset[User](
		"Profile",
		UserFields.DisplayName,
	))
	_, err := admin.Register(cfg)
	return err
}
`

const defaultAuthMainBlock = authDefaultBlockStart + `
	if err := identity.CheckUserModel(settings.Auth.UserModel); err != nil {
		stdlog.Fatal(err)
	}
	if _, err := useradmin.Register[identitymodels.User](); err != nil {
		stdlog.Fatal(err)
	}
	adminSite.SetLoginAuthenticator(backends.NewStaffLoginAuthenticator(
		backends.NewPasswordBackend(repository.NewUserRepository(database)),
	))

	`

const customAuthMainBlock = authCustomBlockStart + `
	identity.UseUserModel[auth.User]()
	if err := identity.CheckUserModel(settings.Auth.UserModel); err != nil {
		stdlog.Fatal(err)
	}
	if err := auth.RegisterAdmin(); err != nil {
		stdlog.Fatal(err)
	}
	adminSite.SetLoginAuthenticator(backends.NewStaffLoginAuthenticator(
		backends.NewPasswordBackend(repository.NewUserRepository(database)),
	))

	`

type authWiringPlan struct {
	mainPath       string
	modulePath     string
	content        string
	mainExists     bool
	alreadyWired   bool
	upgradeDefault bool
}

func validateAuthWiring(projectRoot string, custom bool) error {
	_, err := checkAuthWiring(projectRoot, custom)
	return err
}

func checkAuthWiring(projectRoot string, custom bool) (*authWiringPlan, error) {
	mainPath := serverMainPath(projectRoot)
	mainBytes, readErr := os.ReadFile(filepath.Clean(mainPath))
	if os.IsNotExist(readErr) {
		return &authWiringPlan{mainPath: mainPath, mainExists: false}, nil
	}
	if readErr != nil {
		return nil, fmt.Errorf("failed to read cmd/server/main.go: %w", readErr)
	}

	modulePath, err := projectModulePath(projectRoot)
	if err != nil {
		return nil, fmt.Errorf("failed to wire auth: %w", err)
	}

	content := string(mainBytes)
	hasCustom := strings.Contains(content, "identity.UseUserModel[")
	hasDefault := strings.Contains(content, "useradmin.Register[identitymodels.User]()")

	if !custom {
		if hasCustom {
			return nil, fmt.Errorf("custom auth is already configured in cmd/server/main.go; edit app/auth directly or remove the custom wiring first")
		}
		if hasDefault && strings.Contains(content, "backends.NewStaffLoginAuthenticator(") {
			return &authWiringPlan{
				mainPath:     mainPath,
				modulePath:   modulePath,
				content:      content,
				mainExists:   true,
				alreadyWired: true,
			}, nil
		}
	} else {
		if hasCustom {
			return &authWiringPlan{
				mainPath:     mainPath,
				modulePath:   modulePath,
				content:      content,
				mainExists:   true,
				alreadyWired: true,
			}, nil
		}
	}

	if !strings.Contains(content, gosazServerImport) {
		return nil, fmt.Errorf("failed to wire auth: server import not found in cmd/server/main.go")
	}
	if !strings.Contains(content, authRouteAnchor) {
		return nil, fmt.Errorf("failed to wire auth: route registration block not found in cmd/server/main.go")
	}

	return &authWiringPlan{
		mainPath:       mainPath,
		modulePath:     modulePath,
		content:        content,
		mainExists:     true,
		alreadyWired:   false,
		upgradeDefault: custom && hasDefault,
	}, nil
}

func wireAuthMain(projectRoot string, custom bool) (bool, error) {
	plan, err := checkAuthWiring(projectRoot, custom)
	if err != nil {
		return false, err
	}
	if !plan.mainExists {
		return false, nil
	}
	if plan.alreadyWired {
		return true, nil
	}

	content := plan.content
	if plan.upgradeDefault {
		content = removeDefaultAuthBlock(content)
		content = removeImportLine(content, authImportUserAdmin)
		content = removeImportLine(content, authImportIdentityModels)
	}

	var requiredImports []string
	var block string
	if custom {
		requiredImports = []string{
			fmt.Sprintf("%q", plan.modulePath+"/app/auth"),
			authImportIdentity,
			authImportBackends,
			authImportRepository,
		}
		block = customAuthMainBlock
	} else {
		requiredImports = []string{
			authImportUserAdmin,
			authImportIdentity,
			authImportBackends,
			authImportIdentityModels,
			authImportRepository,
		}
		block = defaultAuthMainBlock
	}

	var missingImports []string
	for _, imp := range requiredImports {
		if !strings.Contains(content, imp) {
			missingImports = append(missingImports, imp)
		}
	}
	if len(missingImports) > 0 {
		replacement := strings.Join(missingImports, "\n\t") + "\n\t" + gosazServerImport
		content = strings.Replace(content, gosazServerImport, replacement, 1)
	}

	content = strings.Replace(content, "\t"+authRouteAnchor, block+authRouteAnchor, 1)

	if err := writeFormattedGoFile(plan.mainPath, []byte(content), 0600); err != nil {
		return false, fmt.Errorf("failed to update cmd/server/main.go: %w", err)
	}
	return true, nil
}

func removeDefaultAuthBlock(content string) string {
	start := strings.Index(content, authDefaultBlockStart)
	if start < 0 {
		return content
	}
	end := strings.Index(content[start:], "\t"+authRouteAnchor)
	if end < 0 {
		return content
	}
	return content[:start] + content[start+end:]
}

func removeImportLine(content, importSpec string) string {
	lines := strings.Split(content, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.TrimSpace(line) == importSpec {
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

func authConfigPath(projectRoot string) string {
	return filepath.Join(projectRoot, "config", "config.yaml")
}

func validateAuthConfigYAML(projectRoot string) error {
	path := authConfigPath(projectRoot)
	raw, err := os.ReadFile(filepath.Clean(path))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to read config/config.yaml: %w", err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return fmt.Errorf("failed to parse config/config.yaml: %w", err)
	}
	return nil
}

func updateAuthConfigYAML(projectRoot string, custom bool) (bool, error) {
	path := authConfigPath(projectRoot)
	raw, err := os.ReadFile(filepath.Clean(path))
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("failed to read config/config.yaml: %w", err)
	}

	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return false, fmt.Errorf("failed to parse config/config.yaml: %w", err)
	}

	var root *yaml.Node
	if doc.Kind == 0 || len(doc.Content) == 0 {
		root = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		doc = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{root}}
	} else {
		root = doc.Content[0]
		if root.Kind != yaml.MappingNode {
			return false, fmt.Errorf("config/config.yaml root must be a YAML mapping")
		}
	}

	setYAMLMappingScalar(root, []string{"identity", "enabled"}, "true", "!!bool")
	if custom {
		setYAMLMappingScalar(root, []string{"auth", "user_model"}, "auth.User", "!!str")
	}

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return false, fmt.Errorf("failed to encode config/config.yaml: %w", err)
	}
	if err := enc.Close(); err != nil {
		return false, fmt.Errorf("failed to finalize config/config.yaml: %w", err)
	}
	if err := os.WriteFile(filepath.Clean(path), buf.Bytes(), 0600); err != nil {
		return false, fmt.Errorf("failed to write config/config.yaml: %w", err)
	}
	return true, nil
}

func setYAMLMappingScalar(mapping *yaml.Node, path []string, value, tag string) {
	cur := mapping
	for i, key := range path {
		var valNode *yaml.Node
		for j := 0; j+1 < len(cur.Content); j += 2 {
			if cur.Content[j].Value == key {
				valNode = cur.Content[j+1]
				break
			}
		}
		if i == len(path)-1 {
			if valNode == nil {
				cur.Content = append(cur.Content,
					&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key},
					&yaml.Node{Kind: yaml.ScalarNode, Tag: tag, Value: value},
				)
			} else {
				valNode.Kind = yaml.ScalarNode
				valNode.Tag = tag
				valNode.Value = value
				valNode.Style = 0
			}
			return
		}
		if valNode == nil || valNode.Kind != yaml.MappingNode {
			child := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
			if valNode == nil {
				cur.Content = append(cur.Content,
					&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key},
					child,
				)
			} else {
				*valNode = *child
			}
			cur = child
		} else {
			cur = valNode
		}
	}
}
