package project

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/gosaz-dev/gosaz/utils"
	"github.com/spf13/cobra"
)

// AddModelCommand creates the "add model" command
type AddModelCommand struct{}

// NewAddModelCommand creates a new instance of AddModelCommand
func NewAddModelCommand() *AddModelCommand {
	return &AddModelCommand{}
}

// Definition returns the cobra command definition
func (c *AddModelCommand) Definition() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "model [model-name]",
		Short: "Add a new model to an app",
		Long:  "Add a new model definition to an app's models.go file",
		Args:  cobra.ExactArgs(1),
	}
	cmd.Flags().String("app", "", "App name (auto-detected if in app directory)")
	cmd.Flags().String("table", "", "Table name (default: pluralized model name)")
	cmd.Flags().StringArray("field", nil, "Field definition in name:type[:opt,...] format (repeatable; opts: required, unique, max_length=N, default=V)")
	cmd.Flags().Bool("no-admin", false, "Skip automatic admin.go registration")
	cmd.Flags().Bool("dry-run", false, "Preview changes without writing files")
	return cmd
}

// Execute runs the command logic
func (c *AddModelCommand) Execute(ctx *core.Context, args []string) error {
	out := ctx.Cmd.OutOrStdout()
	modelName := args[0]

	// Validate model name
	if err := validateModelName(modelName); err != nil {
		return err
	}

	fieldSpecs, err := ctx.Cmd.Flags().GetStringArray("field")
	if err != nil {
		return fmt.Errorf("failed to read --field flags: %w", err)
	}
	if len(fieldSpecs) == 0 {
		return fmt.Errorf("at least one field required: pass --field name:type[:opt,...] (repeatable)")
	}
	fields, err := parseFieldSpecs(fieldSpecs)
	if err != nil {
		return fmt.Errorf("invalid --field flag: %w", err)
	}

	// Detect project root and app
	projectRoot, err := detectProjectRoot()
	if err != nil {
		return fmt.Errorf("failed to detect project root: %w", err)
	}

	appName, err := detectAppName(ctx, projectRoot)
	if err != nil {
		return err
	}

	// Check if app exists
	appsRoot := resolveAppsRoot(projectRoot, ctx)
	appPath := filepath.Join(appsRoot, appName)
	if _, err := os.Stat(appPath); err != nil {
		return fmt.Errorf("app %s does not exist", appName)
	}

	// Get table name
	tableName, _ := ctx.Cmd.Flags().GetString("table")
	if tableName == "" {
		// Match the fallback in codegen's combined template.
		tableName = utils.ToSnake(modelName) + "s"
	}

	// Check dry-run
	dryRun, _ := ctx.Cmd.Flags().GetBool("dry-run")
	if dryRun {
		fmt.Fprintf(out, "Dry-run mode - would create model %s in app %s\n", modelName, appName)
		fmt.Fprintf(out, "Table name: %s\n", tableName)
		fmt.Fprintf(out, "Fields: %d\n", len(fields))
		return nil
	}

	noAdmin, _ := ctx.Cmd.Flags().GetBool("no-admin")

	// Read admin.go before writing models.go so an unreadable admin.go
	// cannot leave the command half-applied.
	adminPath := filepath.Join(appPath, "admin.go")
	var adminContent []byte
	adminMissing := false
	if !noAdmin {
		adminContent, err = os.ReadFile(filepath.Clean(adminPath))
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) {
				return fmt.Errorf("cannot read %s: %w", adminPath, err)
			}
			adminMissing = true
		}
	}

	// Generate model code
	modelCode := generateModelCode(modelName, tableName, fields)

	// Append to models.go
	modelsPath := filepath.Join(appPath, "models.go")
	if err := appendToModelsFile(modelsPath, appName, modelCode); err != nil {
		return fmt.Errorf("failed to add model to models.go: %w", err)
	}

	if !noAdmin {
		if adminMissing {
			fmt.Fprintf(out, "  admin.go not found in app %s; skipped admin registration. Register it with:\n", appName)
			fmt.Fprintf(out, "  admin.Register(&admin.Config[%s]{})\n", modelName)
		} else {
			// Update admin.go to register the model.
			if err := registerModelInAdmin(adminPath, adminContent, modelName); err != nil {
				return fmt.Errorf("failed to register model in admin: %w", err)
			}
		}
	}

	fmt.Fprintf(out, "✓ Added model %s to app %s\n", modelName, appName)
	fmt.Fprintf(out, "  Table: %s\n", tableName)
	fmt.Fprintf(out, "  Fields: %d\n", len(fields))

	return nil
}

// validateModelName validates the model name
func validateModelName(name string) error {
	if name == "" {
		return fmt.Errorf("model name cannot be empty")
	}
	if !strings.HasPrefix(name, strings.ToUpper(name[:1])) {
		return fmt.Errorf("model name must start with uppercase letter")
	}
	return nil
}

// detectAppName detects the app name from current directory or flag
func detectAppName(ctx *core.Context, projectRoot string) (string, error) {
	// Check flag first
	appFlag, _ := ctx.Cmd.Flags().GetString("app")
	if appFlag != "" {
		return appFlag, nil
	}

	// Try to detect from current directory
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("failed to detect app name: %w", err)
	}

	// Check if we're in an app directory
	appDir := resolveAppsRoot(projectRoot, ctx)
	relPath, err := filepath.Rel(appDir, cwd)
	if err == nil && !strings.HasPrefix(relPath, "..") {
		parts := strings.Split(relPath, string(filepath.Separator))
		if len(parts) > 0 && parts[0] != "." {
			return parts[0], nil
		}
	}

	return "", fmt.Errorf("app name required: pass --app <name>")
}

// FieldDefinition represents a field in a model
type FieldDefinition struct {
	Name      string
	Type      string
	Required  bool
	Unique    bool
	Default   string
	MaxLength int
}

func parseFieldSpecs(specs []string) ([]FieldDefinition, error) {
	fields := make([]FieldDefinition, 0, len(specs))
	seen := make(map[string]bool, len(specs))
	for _, spec := range specs {
		field, err := parseFieldSpec(spec)
		if err != nil {
			return nil, err
		}
		if seen[field.Name] {
			return nil, fmt.Errorf("duplicate field %q", field.Name)
		}
		seen[field.Name] = true
		fields = append(fields, field)
	}
	return fields, nil
}

func parseFieldSpec(spec string) (FieldDefinition, error) {
	parts := strings.SplitN(spec, ":", 3)
	if len(parts) < 2 {
		return FieldDefinition{}, fmt.Errorf("field %q must use name:type[:opt,...] format", spec)
	}

	name := strings.TrimSpace(parts[0])
	if name == "" {
		return FieldDefinition{}, fmt.Errorf("field name cannot be empty in %q", spec)
	}
	if name == "id" {
		return FieldDefinition{}, fmt.Errorf("field name %q is reserved (generated automatically)", name)
	}
	if !isValidFieldName(name) {
		return FieldDefinition{}, fmt.Errorf("invalid field name %q: must match ^[a-z][a-z0-9_]*$", name)
	}

	fieldType, err := normalizeFieldType(parts[1])
	if err != nil {
		return FieldDefinition{}, err
	}

	field := FieldDefinition{
		Name: name,
		Type: fieldType,
	}

	if len(parts) == 3 {
		if strings.TrimSpace(parts[2]) == "" {
			return FieldDefinition{}, fmt.Errorf("empty field option in %q", spec)
		}
		for _, rawOpt := range strings.Split(parts[2], ",") {
			if err := applyFieldOption(&field, rawOpt); err != nil {
				return FieldDefinition{}, fmt.Errorf("field %q: %w", name, err)
			}
		}
	}

	return field, nil
}

func isValidFieldName(name string) bool {
	if len(name) == 0 {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		isLower := c >= 'a' && c <= 'z'
		isDigit := c >= '0' && c <= '9'
		if i == 0 {
			if !isLower {
				return false
			}
			continue
		}
		if !isLower && !isDigit && c != '_' {
			return false
		}
	}
	return true
}

func normalizeFieldType(raw string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "string":
		return "String", nil
	case "int64", "int":
		return "Int64", nil
	case "bool":
		return "Bool", nil
	case "time":
		return "Time", nil
	case "float64", "float":
		return "Float64", nil
	default:
		return "", fmt.Errorf("unsupported field type %q (supported: string, int64, bool, time, float64)", raw)
	}
}

func applyFieldOption(field *FieldDefinition, rawOpt string) error {
	opt := strings.TrimSpace(rawOpt)
	if opt == "" {
		return fmt.Errorf("empty field option")
	}
	key, val, hasVal := strings.Cut(opt, "=")
	key = strings.ToLower(strings.TrimSpace(key))
	val = strings.TrimSpace(val)

	switch key {
	case "required":
		if hasVal {
			return fmt.Errorf("option %q does not take a value", key)
		}
		field.Required = true
	case "unique":
		if hasVal {
			return fmt.Errorf("option %q does not take a value", key)
		}
		field.Unique = true
	case "max_length", "maxlength":
		if field.Type != "String" {
			return fmt.Errorf("max_length is only supported on string fields")
		}
		if !hasVal {
			return fmt.Errorf("max_length requires a positive integer value")
		}
		n, err := strconv.Atoi(val)
		if err != nil || n <= 0 {
			return fmt.Errorf("max_length must be a positive integer, got %q", val)
		}
		field.MaxLength = n
	case "default":
		if !hasVal || val == "" {
			return fmt.Errorf("default requires a value")
		}
		formatted, err := formatFieldDefault(field.Type, val)
		if err != nil {
			return err
		}
		field.Default = formatted
	default:
		return fmt.Errorf("unknown field option %q (supported: required, unique, max_length=N, default=V)", opt)
	}
	return nil
}

func formatFieldDefault(fieldType, val string) (string, error) {
	switch fieldType {
	case "String", "Time":
		if unquoted, err := strconv.Unquote(val); err == nil {
			val = unquoted
		}
		return strconv.Quote(val), nil
	case "Int64":
		n, err := strconv.ParseInt(val, 10, 64)
		if err != nil {
			return "", fmt.Errorf("invalid int64 default %q: %w", val, err)
		}
		return strconv.FormatInt(n, 10), nil
	case "Float64":
		f, err := strconv.ParseFloat(val, 64)
		if err != nil {
			return "", fmt.Errorf("invalid float64 default %q: %w", val, err)
		}
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return "", fmt.Errorf("invalid float64 default %q: must be a finite number", val)
		}
		return strconv.FormatFloat(f, 'g', -1, 64), nil
	case "Bool":
		b, err := strconv.ParseBool(val)
		if err != nil {
			return "", fmt.Errorf("invalid bool default %q: %w", val, err)
		}
		return strconv.FormatBool(b), nil
	default:
		return "", fmt.Errorf("unsupported field type %q for default value", fieldType)
	}
}

// generateModelCode generates the model code
func generateModelCode(modelName, tableName string, fields []FieldDefinition) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("\n// %s represents a %s model\n", modelName, modelName))
	sb.WriteString(fmt.Sprintf("type %s struct {\n", modelName))
	fmt.Fprintf(&sb, "\t%sGenerated\n", modelName)
	sb.WriteString("}\n\n")

	sb.WriteString(fmt.Sprintf("// Fields returns all field definitions for %s\n", modelName))
	sb.WriteString(fmt.Sprintf("func (%s) Fields() []schema.Field {\n", modelName))
	sb.WriteString("\treturn []schema.Field{\n")
	sb.WriteString("\t\tschema.Int64Field(\"id\", schema.Primary(), schema.AutoIncrement()),\n")

	for _, field := range fields {
		fieldCode := generateFieldCode(field)
		sb.WriteString(fmt.Sprintf("\t\t%s,\n", fieldCode))
	}

	sb.WriteString("\t}\n")
	sb.WriteString("}\n\n")

	sb.WriteString("// Meta returns model metadata\n")
	sb.WriteString(fmt.Sprintf("func (%s) Meta() schema.Meta {\n", modelName))
	sb.WriteString("\treturn schema.Meta{\n")
	sb.WriteString(fmt.Sprintf("\t\tTableName: %q,\n", tableName))
	sb.WriteString(fmt.Sprintf("\t\tVerboseName:      \"%s\",\n", modelName))
	sb.WriteString(fmt.Sprintf("\t\tVerboseNamePlural: \"%s\",\n", pluralizeModelName(modelName)))
	sb.WriteString("\t}\n")
	sb.WriteString("}\n\n")

	sb.WriteString("// Relations returns all relationship definitions\n")
	sb.WriteString(fmt.Sprintf("func (%s) Relations() []schema.Relation {\n", modelName))
	sb.WriteString("\treturn []schema.Relation{}\n")
	sb.WriteString("}\n\n")

	sb.WriteString("// Hooks returns model lifecycle hooks\n")
	sb.WriteString(fmt.Sprintf("func (%s) Hooks() *schema.ModelHooks {\n", modelName))
	sb.WriteString("\treturn nil\n")
	sb.WriteString("}\n")

	return sb.String()
}

// generateFieldCode generates code for a single field using the functional
// field constructors (schema.StringField and friends) that the schema package
// exports.
func generateFieldCode(field FieldDefinition) string {
	var constructor string
	var opts []string

	switch field.Type {
	case "String":
		constructor = "StringField"
		if field.MaxLength > 0 {
			opts = append(opts, fmt.Sprintf("schema.MaxLength(%d)", field.MaxLength))
		}
	case "Int64":
		constructor = "Int64Field"
	case "Bool":
		constructor = "BoolField"
	case "Time":
		constructor = "TimeField"
	case "Float64":
		constructor = "Float64Field"
	}

	if field.Required {
		opts = append(opts, "schema.Required()")
	}
	if field.Unique {
		opts = append(opts, "schema.Unique()")
	}
	if field.Default != "" {
		opts = append(opts, fmt.Sprintf("schema.Default(%s)", field.Default))
	}

	args := append([]string{fmt.Sprintf("%q", field.Name)}, opts...)
	return fmt.Sprintf("schema.%s(%s)", constructor, strings.Join(args, ", "))
}

// appendToModelsFile appends model code to models.go and formats the file.
func appendToModelsFile(filePath, appName, modelCode string) error {
	existing, err := os.ReadFile(filepath.Clean(filePath))
	if os.IsNotExist(err) {
		existing = fmt.Appendf(nil, "package %s\n", appName)
	} else if err != nil {
		return err
	}
	modelOffset := len(existing)
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filePath, append(existing, modelCode...), parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	schemaName := ensureModelSchemaImport(fset, file)
	if schemaName != "schema" {
		// Use the existing alias in the new declarations and leave existing references alone.
		modelStart := fset.File(file.Package).Pos(modelOffset)
		for node := range ast.Preorder(file) {
			if sel, ok := node.(*ast.SelectorExpr); ok && sel.Pos() >= modelStart {
				if ident, ok := sel.X.(*ast.Ident); ok && ident.Name == "schema" {
					ident.Name = schemaName
				}
			}
		}
	}
	var formatted bytes.Buffer
	if err := format.Node(&formatted, fset, file); err != nil {
		return err
	}
	return writeFormattedGoFile(filePath, formatted.Bytes(), 0600)
}

func ensureModelSchemaImport(fset *token.FileSet, file *ast.File) string {
	const schemaPath = "github.com/gosaz-dev/gosaz/schema"
	for _, spec := range file.Imports {
		path, _ := strconv.Unquote(spec.Path.Value)
		if path == schemaPath {
			if spec.Name == nil {
				return "schema"
			}
			if spec.Name.Name != "_" && spec.Name.Name != "." {
				return spec.Name.Name
			}
		}
	}

	// Place the new declaration after the package line, before existing imports.
	pos := fset.File(file.Package).LineStart(fset.PositionFor(file.Name.End(), false).Line + 1)
	spec := &ast.ImportSpec{Path: &ast.BasicLit{ValuePos: pos, Kind: token.STRING, Value: strconv.Quote(schemaPath)}}
	decl := &ast.GenDecl{TokPos: pos, Tok: token.IMPORT, Specs: []ast.Spec{spec}}
	file.Decls = append([]ast.Decl{decl}, file.Decls...)
	return "schema"
}

// adminRegistrationCode returns the active admin.Register statement for
// modelName, tab-indented for insertion inside a function body.
func adminRegistrationCode(adminPkg, modelName string) string {
	return strings.Join([]string{
		fmt.Sprintf("if _, err := %s.Register(&%s.Config[%s]{}); err != nil {", adminPkg, adminPkg, modelName),
		"\tpanic(err)",
		"}",
	}, "\n\t")
}

func ensureAdminImport(fset *token.FileSet, file *ast.File) string {
	const adminPath = "github.com/gosaz-dev/gosaz/admin"
	for _, spec := range file.Imports {
		path, _ := strconv.Unquote(spec.Path.Value)
		if path == adminPath {
			if spec.Name == nil {
				return "admin"
			}
			if spec.Name.Name != "_" && spec.Name.Name != "." {
				return spec.Name.Name
			}
		}
	}

	pos := fset.File(file.Package).LineStart(fset.PositionFor(file.Name.End(), false).Line + 1)
	spec := &ast.ImportSpec{Path: &ast.BasicLit{ValuePos: pos, Kind: token.STRING, Value: strconv.Quote(adminPath)}}
	decl := &ast.GenDecl{TokPos: pos, Tok: token.IMPORT, Specs: []ast.Spec{spec}}
	file.Decls = append([]ast.Decl{decl}, file.Decls...)
	return "admin"
}

// registerModelInAdmin ensures the admin import is present and adds an active
// admin.Register call for modelName to admin.go if not already registered.
func registerModelInAdmin(adminPath string, content []byte, modelName string) error {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, adminPath, content, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return err
	}

	adminPkg := "admin"
	for _, spec := range file.Imports {
		path, _ := strconv.Unquote(spec.Path.Value)
		if path == "github.com/gosaz-dev/gosaz/admin" && spec.Name != nil && spec.Name.Name != "_" && spec.Name.Name != "." {
			adminPkg = spec.Name.Name
			break
		}
	}

	contentStr := string(content)
	if strings.Contains(contentStr, adminPkg+".Config["+modelName+"]") || strings.Contains(contentStr, "admin.Config["+modelName+"]") {
		return nil
	}

	adminPkg = ensureAdminImport(fset, file)
	var withImport bytes.Buffer
	if err := format.Node(&withImport, fset, file); err != nil {
		return err
	}

	updatedStr := withImport.String()
	stmt := adminRegistrationCode(adminPkg, modelName)
	var newContent string
	if strings.Contains(updatedStr, "func init() {") {
		newContent = strings.Replace(updatedStr,
			"func init() {",
			fmt.Sprintf("func init() {\n\t%s", stmt),
			1)
	} else {
		newContent = strings.TrimRight(updatedStr, "\n") + "\n\nfunc init() {\n\t" + stmt + "\n}\n"
	}

	return writeFormattedGoFile(adminPath, []byte(newContent), 0600)
}

// pluralizeModelName creates a simple plural form
func pluralizeModelName(name string) string {
	if strings.HasSuffix(name, "y") {
		return strings.TrimSuffix(name, "y") + "ies"
	}
	if strings.HasSuffix(name, "s") || strings.HasSuffix(name, "x") || strings.HasSuffix(name, "z") {
		return name + "es"
	}
	return name + "s"
}
