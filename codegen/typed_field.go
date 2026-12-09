package generator

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/types"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// Option keys recorded on FieldDefinition.Options for schema.TypedField and
// the database type options it shares with other fields.
const (
	optionCustom     = "custom"
	optionDBType     = "db_type"
	optionSQLiteType = "sqlite_type"
	optionGoType     = "go_type"
	optionGoImports  = "go_imports"
)

const typedFieldType = "TypedField"

const (
	ormImportPath            = "github.com/gosaz-dev/gosaz/orm"
	schemaImportPath         = "github.com/gosaz-dev/gosaz/schema"
	validateImportPath       = "github.com/gosaz-dev/gosaz/validate"
	identityModelsImportPath = "github.com/gosaz-dev/gosaz/identity/models"
	timeImportPath           = "time"
)

func isTypedField(field FieldDefinition) bool {
	return NormalizeFieldType(field.Type) == typedFieldType
}

// goImport is one import of a source or generated file: the name code uses
// to refer to the package and its import path.
type goImport struct {
	name string
	path string
}

// spec renders the import as it appears in an import block, omitting the
// name when Go would infer the same one from the path.
func (imp goImport) spec() string {
	if imp.name == defaultImportName(imp.path) {
		return strconv.Quote(imp.path)
	}
	return imp.name + " " + strconv.Quote(imp.path)
}

// defaultImportName returns the package name assumed for an unaliased
// import: the last path element, skipping a /vN major-version suffix and
// dropping the .vN suffix of gopkg.in paths.
func defaultImportName(importPath string) string {
	elements := strings.Split(importPath, "/")
	name := elements[len(elements)-1]
	if len(elements) > 1 && isMajorVersionElement(name) {
		name = elements[len(elements)-2]
	}
	if strings.HasPrefix(importPath, "gopkg.in/") {
		if i := strings.LastIndex(name, ".v"); i > 0 && isDigits(name[i+2:]) {
			name = name[:i]
		}
	}
	return name
}

// importNameCandidates lists the names an unaliased import may be referred
// to by: the default name, plus that name without a "go-" prefix or a "-go"
// suffix, the common spellings of repositories whose package drops them.
func importNameCandidates(importPath string) []string {
	name := defaultImportName(importPath)
	candidates := []string{name}
	if trimmed, ok := strings.CutPrefix(name, "go-"); ok && trimmed != "" {
		candidates = append(candidates, trimmed)
	}
	if trimmed, ok := strings.CutSuffix(name, "-go"); ok && trimmed != "" {
		candidates = append(candidates, trimmed)
	}
	return candidates
}

func isMajorVersionElement(element string) bool {
	return len(element) > 1 && element[0] == 'v' && isDigits(element[1:])
}

func isDigits(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func parseGoImportSpec(spec string) (goImport, error) {
	parts := strings.Fields(spec)
	if len(parts) != 1 && len(parts) != 2 {
		return goImport{}, fmt.Errorf("expected a quoted path with an optional name")
	}
	importPath, err := strconv.Unquote(parts[len(parts)-1])
	if err != nil || importPath == "" {
		return goImport{}, fmt.Errorf("invalid import path")
	}
	imp := goImport{name: defaultImportName(importPath), path: importPath}
	if len(parts) == 2 {
		imp.name = parts[0]
	}
	return imp, nil
}

// typedFieldTypeArgument returns the type argument T of
// schema.TypedField[T] or schema.TypedField[T, *T].
func typedFieldTypeArgument(call *ast.CallExpr) (ast.Expr, bool) {
	switch indexed := call.Fun.(type) {
	case *ast.IndexExpr:
		return indexed.Index, true
	case *ast.IndexListExpr:
		switch len(indexed.Indices) {
		case 1:
			return indexed.Indices[0], true
		case 2:
			pointer, ok := indexed.Indices[1].(*ast.StarExpr)
			if ok && types.ExprString(pointer.X) == types.ExprString(indexed.Indices[0]) {
				return indexed.Indices[0], true
			}
		}
	}
	return nil, false
}

// resolveTypedFieldType returns the TypedField type argument as source text
// and the imports it needs. The argument must be a named type, optionally
// instantiated, whose package qualifiers all refer to imports of the file.
func (p *ASTParser) resolveTypedFieldType(call *ast.CallExpr) (string, []string, bool) {
	typeArg, ok := typedFieldTypeArgument(call)
	if !ok {
		return "", nil, false
	}
	var imports []string
	if !p.namedTypeImports(typeArg, &imports) {
		return types.ExprString(typeArg), nil, false
	}
	return types.ExprString(typeArg), imports, true
}

func (p *ASTParser) namedTypeImports(expr ast.Expr, imports *[]string) bool {
	switch typed := expr.(type) {
	case *ast.Ident:
		return true
	case *ast.SelectorExpr:
		qualifier, ok := typed.X.(*ast.Ident)
		if !ok {
			return false
		}
		imported, ok := p.sourceImports[qualifier.Name]
		if !ok {
			return false
		}
		if spec := imported.spec(); !slices.Contains(*imports, spec) {
			*imports = append(*imports, spec)
		}
		return true
	case *ast.IndexExpr:
		return p.namedTypeImports(typed.X, imports) && p.typeExprImports(typed.Index, imports)
	case *ast.IndexListExpr:
		if !p.namedTypeImports(typed.X, imports) {
			return false
		}
		for _, index := range typed.Indices {
			if !p.typeExprImports(index, imports) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

// typeExprImports accepts the type expressions allowed as type arguments of
// an instantiated named type: named types, pointers, slices, arrays and maps.
func (p *ASTParser) typeExprImports(expr ast.Expr, imports *[]string) bool {
	switch typed := expr.(type) {
	case *ast.StarExpr:
		return p.typeExprImports(typed.X, imports)
	case *ast.ArrayType:
		if typed.Len != nil {
			if _, ok := typed.Len.(*ast.BasicLit); !ok {
				return false
			}
		}
		return p.typeExprImports(typed.Elt, imports)
	case *ast.MapType:
		return p.typeExprImports(typed.Key, imports) && p.typeExprImports(typed.Value, imports)
	default:
		return p.namedTypeImports(expr, imports)
	}
}

// validateTypedFields rejects TypedFields whose Go type or SQL type could
// not be read from source, so generation never writes broken code.
func validateTypedFields(definitions []*ModelDefinition) error {
	for _, definition := range definitions {
		for _, field := range definition.Fields {
			if !isTypedField(field) {
				continue
			}
			if goType, _ := field.Options[optionGoType].(string); goType == "" {
				return fmt.Errorf("%s.%s: TypedField type argument cannot be resolved; use a named type from an imported package", definition.Name, field.Name)
			}
			if dbType, _ := field.Options[optionDBType].(string); strings.TrimSpace(dbType) == "" {
				return fmt.Errorf("%s.%s: TypedField SQL type must be a non-empty string literal", definition.Name, field.Name)
			}
		}
	}
	return nil
}

// generatedImports holds the imports of a combined generated file and the
// model definitions with TypedField types rewritten to those import names.
type generatedImports struct {
	specs       []string
	definitions []*ModelDefinition
}

// allocateGoImports gives every imported path one name in the generated
// file. A TypedField import whose name is already taken by another path gets
// a numbered name, and the field's Go type is rewritten to use it.
func allocateGoImports(definitions []*ModelDefinition, needsTime, needsIdentityModels bool) (generatedImports, error) {
	pathNames := map[string]string{
		ormImportPath:      "orm",
		schemaImportPath:   "schema",
		validateImportPath: "validate",
	}
	if needsTime {
		pathNames[timeImportPath] = "time"
	}
	if needsIdentityModels {
		pathNames[identityModelsImportPath] = "identitymodels"
	}
	takenNames := make(map[string]bool, len(pathNames))
	for _, name := range pathNames {
		takenNames[name] = true
	}

	result := generatedImports{definitions: make([]*ModelDefinition, len(definitions))}
	for i, definition := range definitions {
		rewritten := *definition
		rewritten.Fields = slices.Clone(definition.Fields)
		for j := range rewritten.Fields {
			field := &rewritten.Fields[j]
			if !isTypedField(*field) {
				continue
			}
			renames := make(map[string]string)
			specs, _ := field.Options[optionGoImports].([]string)
			for _, spec := range specs {
				imp, err := parseGoImportSpec(spec)
				if err != nil {
					return generatedImports{}, fmt.Errorf("invalid generated import %q: %w", spec, err)
				}
				name, allocated := pathNames[imp.path]
				if !allocated {
					name = unusedImportName(imp.name, takenNames)
					pathNames[imp.path] = name
					takenNames[name] = true
					result.specs = append(result.specs, goImport{name: name, path: imp.path}.spec())
				}
				if name != imp.name {
					renames[imp.name] = name
				}
			}
			if err := renameFieldQualifiers(field, renames); err != nil {
				return generatedImports{}, fmt.Errorf("%s.%s: %w", definition.Name, field.Name, err)
			}
		}
		result.definitions[i] = &rewritten
	}
	sort.Strings(result.specs)
	return result, nil
}

func unusedImportName(name string, taken map[string]bool) string {
	if !taken[name] {
		return name
	}
	for n := 2; ; n++ {
		candidate := name + strconv.Itoa(n)
		if !taken[candidate] {
			return candidate
		}
	}
}

func renameFieldQualifiers(field *FieldDefinition, renames map[string]string) error {
	if len(renames) == 0 {
		return nil
	}
	goType, _ := field.Options[optionGoType].(string)
	renamed, err := renameTypeQualifiers(goType, renames)
	if err != nil {
		return err
	}
	options := maps.Clone(field.Options)
	options[optionGoType] = renamed
	field.Options = options
	if strings.HasPrefix(field.GoType, "*") {
		field.GoType = "*" + renamed
	} else {
		field.GoType = renamed
	}
	return nil
}

func renameTypeQualifiers(goType string, renames map[string]string) (string, error) {
	expr, err := parser.ParseExpr(goType)
	if err != nil {
		return "", fmt.Errorf("invalid Go type %q: %w", goType, err)
	}
	ast.Inspect(expr, func(node ast.Node) bool {
		selector, ok := node.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if qualifier, ok := selector.X.(*ast.Ident); ok {
			if name, ok := renames[qualifier.Name]; ok {
				qualifier.Name = name
			}
		}
		return true
	})
	return types.ExprString(expr), nil
}
