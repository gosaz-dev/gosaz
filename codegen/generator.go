package generator

import (
	"fmt"
	"path/filepath"
)

// FileStatus describes how code generation treated a target file.
type FileStatus string

const (
	FileCreated   FileStatus = "created"
	FileUpdated   FileStatus = "updated"
	FileUnchanged FileStatus = "unchanged"
)

// FileResult records the outcome for one generated or scaffolded file.
type FileResult struct {
	Path   string
	Status FileStatus
}

// GenerateOptions controls a generation run.
type GenerateOptions struct {
	DryRun bool
}

// GenerateResult summarizes what a generation run parsed and produced.
type GenerateResult struct {
	Models       []*ModelDefinition
	Files        []FileResult
	HasAPIRoutes bool
}

// Generator is the main code generator
type Generator struct {
	parser       *ASTParser
	writer       *Writer
	modelsDir    string
	outputDir    string
	generateAPI  bool
	nonRecursive bool
}

// GetParser returns the AST parser
func (g *Generator) GetParser() *ASTParser {
	return g.parser
}

// Diagnostics returns expressions the generator could not evaluate.
func (g *Generator) Diagnostics() []Diagnostic {
	return g.parser.Diagnostics()
}

// SetGenerateAPI enables or disables REST API generation
func (g *Generator) SetGenerateAPI(enabled bool) *Generator {
	g.generateAPI = enabled
	return g
}

// SetNonRecursive restricts schema parsing to Go files directly inside modelsDir.
func (g *Generator) SetNonRecursive(nonRecursive bool) *Generator {
	g.nonRecursive = nonRecursive
	return g
}

// NewGenerator creates a new generator
func NewGenerator(modelsDir, outputDir string) *Generator {
	return &Generator{
		modelsDir: modelsDir,
		outputDir: outputDir,
		parser:    NewASTParser(),
		writer:    NewWriter(),
	}
}

// Generate generates code from schema definitions.
func (g *Generator) Generate() error {
	_, err := g.GenerateWithOptions(GenerateOptions{})
	return err
}

// GenerateWithOptions parses schemas, generates or plans output files, and
// reports per-file outcomes without rewriting files whose content is unchanged.
func (g *Generator) GenerateWithOptions(opts GenerateOptions) (*GenerateResult, error) {
	var (
		definitions []*ModelDefinition
		err         error
	)
	if g.nonRecursive {
		definitions, err = g.parser.ParsePackageDir(g.modelsDir)
	} else {
		definitions, err = g.parser.ParseDirectory(g.modelsDir)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to parse schemas: %w", err)
	}

	result := &GenerateResult{Models: definitions}
	if len(definitions) == 0 {
		return result, nil
	}

	if g.generateAPI {
		apiPath := filepath.Join(g.outputDir, "api.go")
		apiExists, err := apiFileExists(apiPath)
		if err != nil {
			return nil, fmt.Errorf("failed to generate API code: %w", err)
		}
		if !apiExists {
			if err := ValidateAPIModels(definitions); err != nil {
				return nil, fmt.Errorf("failed to generate API code: %w", err)
			}
			apiDefinitions, register, err := g.apiDefinitions(definitions)
			if err != nil {
				return nil, fmt.Errorf("failed to inspect API declarations: %w", err)
			}
			files, err := g.writer.writeCombinedAndAPIWithResult(definitions, apiDefinitions, register, g.outputDir, opts.DryRun)
			if err != nil {
				return nil, fmt.Errorf("failed to generate API code: %w", err)
			}
			result.Files = files
			if register {
				result.HasAPIRoutes = true
			} else {
				hasRoutes, _ := HasRegisterAPIRoutes(g.outputDir)
				result.HasAPIRoutes = hasRoutes
			}
			return result, nil
		}

		// api.go already exists: preserve it untouched and only sync gen.go.
		genResult, err := g.writer.writeCombinedWithResult(definitions, g.outputDir, opts.DryRun)
		if err != nil {
			return nil, fmt.Errorf("failed to generate combined code: %w", err)
		}
		result.Files = []FileResult{genResult, {Path: apiPath, Status: FileUnchanged}}
		hasRoutes, _ := HasRegisterAPIRoutes(g.outputDir)
		result.HasAPIRoutes = hasRoutes
		return result, nil
	}

	genResult, err := g.writer.writeCombinedWithResult(definitions, g.outputDir, opts.DryRun)
	if err != nil {
		return nil, fmt.Errorf("failed to generate combined code: %w", err)
	}
	result.Files = []FileResult{genResult}
	hasRoutes, _ := HasRegisterAPIRoutes(g.outputDir)
	result.HasAPIRoutes = hasRoutes
	return result, nil
}

// GenerateAPI parses schemas and generates editable REST API code (api.go) if it does not already exist.
func (g *Generator) GenerateAPI() error {
	definitions, err := g.parser.ParseDirectory(g.modelsDir)
	if err != nil {
		return fmt.Errorf("failed to parse schemas: %w", err)
	}

	if len(definitions) == 0 {
		return nil
	}

	exists, err := apiFileExists(filepath.Join(g.outputDir, "api.go"))
	if err != nil {
		return fmt.Errorf("failed to generate API code: %w", err)
	}
	if exists {
		return nil
	}

	if err := ValidateAPIModels(definitions); err != nil {
		return fmt.Errorf("failed to generate API code: %w", err)
	}

	apiDefinitions, register, err := g.apiDefinitions(definitions)
	if err != nil {
		return fmt.Errorf("failed to inspect API declarations: %w", err)
	}
	return g.writer.writeAPI(definitions, apiDefinitions, register, g.outputDir)
}

// apiDefinitions leaves models with handwritten API declarations under their
// existing owner's control and skips models that opted out via Meta{API: false}.
func (g *Generator) apiDefinitions(definitions []*ModelDefinition) ([]apiModel, bool, error) {
	declared, err := DeclaredNames(g.outputDir, "gen.go")
	if err != nil {
		return nil, false, err
	}
	filtered := make([]apiModel, 0, len(definitions))
	for _, def := range definitions {
		if !def.APIEnabled() {
			continue
		}
		name := def.Name
		for _, pair := range [][2]string{{name + "Serializer", "New" + name + "Serializer"}, {name + "ViewSet", "New" + name + "ViewSet"}} {
			if declared[pair[0]] && !declared[pair[1]] {
				return nil, false, fmt.Errorf("handwritten %s requires handwritten %s", pair[0], pair[1])
			}
		}
		filtered = append(filtered, apiModel{
			ModelDefinition: def,
			Serializer:      !declared[name+"Serializer"],
			NewSerializer:   !declared["New"+name+"Serializer"],
			ViewSet:         !declared[name+"ViewSet"],
			NewViewSet:      !declared["New"+name+"ViewSet"],
			Routes:          !declared["Register"+name+"Routes"],
		})
	}
	if len(filtered) == 0 {
		return nil, false, nil
	}
	return filtered, !declared["RegisterAPIRoutes"], nil
}

// generateCombined generates all models in a single gen.go file
func (g *Generator) generateCombined(definitions []*ModelDefinition) error {
	return g.writer.WriteCombined(definitions, g.outputDir)
}

// int64APIKeyFieldTypes are the canonical schema field type names codegen maps
// to int64, used as a fallback when GoType is empty.
var int64APIKeyFieldTypes = map[string]bool{
	"BigInt":     true,
	"ForeignKey": true,
	"Int":        true,
	"Int64":      true,
	"ManyToMany": true,
	"OneToMany":  true,
	"OneToOne":   true,
}

// ValidateAPIModels rejects models whose primary key cannot be used by the
// generated REST API manager, which requires an int64 field named id.
// Models that opt out with Meta{API: false} are skipped.
func ValidateAPIModels(definitions []*ModelDefinition) error {
	for _, def := range definitions {
		if def == nil || !def.APIEnabled() {
			continue
		}
		primaryKeys := primaryKeyFields(def)
		if len(primaryKeys) == 0 {
			return fmt.Errorf("model %s has no primary key; generated REST APIs require an int64 primary key named \"id\" (or set schema.Meta{API: false})", def.Name)
		}
		if len(primaryKeys) > 1 {
			return fmt.Errorf("model %s has more than one primary key field (%q and %q); generated REST APIs require exactly one int64 primary key named \"id\" (or set schema.Meta{API: false})", def.Name, primaryKeys[0].Name, primaryKeys[1].Name)
		}

		primaryKey := primaryKeys[0]
		label := primaryKey.Type
		if label == "" {
			label = primaryKey.GoType
		}
		if label == "" {
			label = "unknown"
		}
		isInt64 := primaryKey.GoType == "int64" || (primaryKey.GoType == "" && int64APIKeyFieldTypes[NormalizeFieldType(primaryKey.Type)])
		if !isInt64 {
			if (primaryKey.GoType == "" && !isKnownIntegerAPIKeyType(primaryKey.Type)) ||
				(primaryKey.GoType != "" && !isIntegerGoType(primaryKey.GoType)) {
				return fmt.Errorf("model %s has non-integer primary key field %q (type %s): generated REST APIs require an int64 primary key named \"id\" (or set schema.Meta{API: false})", def.Name, primaryKey.Name, label)
			}
			return fmt.Errorf("model %s has primary key field %q with type %s; generated REST APIs require an int64 primary key named \"id\" (or set schema.Meta{API: false})", def.Name, primaryKey.Name, label)
		}
		if primaryKey.Name != "id" {
			return fmt.Errorf("model %s has primary key field %q; generated REST APIs require an int64 primary key named \"id\" (or set schema.Meta{API: false})", def.Name, primaryKey.Name)
		}
		if !primaryKey.AutoIncrement {
			return fmt.Errorf("model %s has a non-auto-increment primary key field \"id\"; the generated API requires an auto-increment id (or set schema.Meta{API: false})", def.Name)
		}
		if def.structFieldsKnown && !def.hasWritableIntegerID {
			return fmt.Errorf("model %s declares an auto-increment id in Fields() but has no concrete int64 ID or Id field and does not implement orm.ModelWithID", def.Name)
		}
	}
	return nil
}

func isKnownIntegerAPIKeyType(fieldType string) bool {
	normalized := NormalizeFieldType(fieldType)
	return normalized == "Int32" || int64APIKeyFieldTypes[normalized]
}

func isIntegerGoType(goType string) bool {
	switch goType {
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64":
		return true
	default:
		return false
	}
}

// ModelDefinition represents a parsed model definition
type ModelDefinition struct {
	Hooks                HooksDefinition
	Package              string
	Name                 string
	Meta                 MetaDefinition
	Fields               []FieldDefinition
	Relations            []RelationDefinition
	structFieldsKnown    bool
	hasWritableIntegerID bool
}

// FieldDefinition represents a field definition
type FieldDefinition struct {
	Default       interface{}
	Options       map[string]interface{}
	Name          string
	Type          string
	GoType        string
	ValidationTag string
	Required      bool
	PrimaryKey    bool
	AutoIncrement bool
}

// RelationDefinition represents a relation definition
type RelationDefinition struct {
	Options map[string]interface{}
	Name    string
	Type    string
	To      string
}

// APIEnabled reports whether REST API generation is enabled for this model.
// Models default to API-enabled unless Meta{API: false} is explicitly set.
func (m *ModelDefinition) APIEnabled() bool {
	return m != nil && (m.Meta.API == nil || *m.Meta.API)
}

// MetaDefinition represents model metadata
type MetaDefinition struct {
	TableName         string
	DBColumn          string
	OrderBy           []string
	VerboseName       string
	VerboseNamePlural string
	Indexes           []IndexDefinition
	Constraints       []ConstraintDefinition
	UniqueTogether    [][]string
	AppLabel          string
	TableComment      string
	Proxy             bool
	Abstract          bool
	Managed           bool
	Extends           string
	API               *bool
	// ... other Meta options
}

// IndexDefinition represents an index
type IndexDefinition struct {
	Name   string
	Fields []string
	Unique bool
}

// ConstraintDefinition represents a database constraint
type ConstraintDefinition struct {
	Name      string
	Type      string
	Condition string
	Fields    []string
}

// HooksDefinition represents model hooks
type HooksDefinition struct {
	BeforeCreate string
	AfterCreate  string
	BeforeUpdate string
	AfterUpdate  string
	BeforeSave   string
	AfterSave    string
	BeforeDelete string
	AfterDelete  string
	Clean        string
}
