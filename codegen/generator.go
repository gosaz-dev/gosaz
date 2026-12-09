package generator

import (
	"fmt"
	"path/filepath"
)

// Generator is the main code generator
type Generator struct {
	parser      *ASTParser
	writer      *Writer
	modelsDir   string
	outputDir   string
	generateAPI bool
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

// NewGenerator creates a new generator
func NewGenerator(modelsDir, outputDir string) *Generator {
	return &Generator{
		modelsDir: modelsDir,
		outputDir: outputDir,
		parser:    NewASTParser(),
		writer:    NewWriter(),
	}
}

// Generate generates code from schema definitions
func (g *Generator) Generate() error {
	// Parse all schema files
	definitions, err := g.parser.ParseDirectory(g.modelsDir)
	if err != nil {
		return fmt.Errorf("failed to parse schemas: %w", err)
	}

	if len(definitions) == 0 {
		fmt.Println("No schema definitions found")
		return nil
	}

	if g.generateAPI {
		apiExists, err := apiFileExists(filepath.Join(g.outputDir, "api.go"))
		if err != nil {
			return fmt.Errorf("failed to generate API code: %w", err)
		}
		if !apiExists {
			// Validate all API constraints before writing either file so a
			// failed API generation cannot leave models and API output out of sync.
			if err := ValidateAPIModels(definitions); err != nil {
				return fmt.Errorf("failed to generate API code: %w", err)
			}
			apiDefinitions, register, err := g.apiDefinitions(definitions)
			if err != nil {
				return fmt.Errorf("failed to inspect API declarations: %w", err)
			}
			if err := g.writer.writeCombinedAndAPI(definitions, apiDefinitions, register, g.outputDir); err != nil {
				return fmt.Errorf("failed to generate API code: %w", err)
			}
			return nil
		}
	}

	// Generate all models in a single gen.go file.
	if err := g.generateCombined(definitions); err != nil {
		return fmt.Errorf("failed to generate combined code: %w", err)
	}

	return nil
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
// existing owner's control. This applies to auth scaffolding and custom APIs.
func (g *Generator) apiDefinitions(definitions []*ModelDefinition) ([]apiModel, bool, error) {
	declared, err := DeclaredNames(g.outputDir, "gen.go")
	if err != nil {
		return nil, false, err
	}
	filtered := make([]apiModel, 0, len(definitions))
	for _, def := range definitions {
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
func ValidateAPIModels(definitions []*ModelDefinition) error {
	for _, def := range definitions {
		if def == nil {
			continue
		}
		var primaryKeys []FieldDefinition
		for _, f := range def.Fields {
			if f.PrimaryKey {
				primaryKeys = append(primaryKeys, f)
			}
		}
		if len(primaryKeys) == 0 {
			return fmt.Errorf("model %s has no primary key; generated REST APIs require an int64 primary key named \"id\"", def.Name)
		}
		if len(primaryKeys) > 1 {
			return fmt.Errorf("model %s has more than one primary key field (%q and %q); generated REST APIs require exactly one int64 primary key named \"id\"", def.Name, primaryKeys[0].Name, primaryKeys[1].Name)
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
				return fmt.Errorf("model %s has non-integer primary key field %q (type %s): generated REST APIs require an int64 primary key named \"id\"", def.Name, primaryKey.Name, label)
			}
			return fmt.Errorf("model %s has primary key field %q with type %s; generated REST APIs require an int64 primary key named \"id\"", def.Name, primaryKey.Name, label)
		}
		if primaryKey.Name != "id" {
			return fmt.Errorf("model %s has primary key field %q; generated REST APIs require an int64 primary key named \"id\"", def.Name, primaryKey.Name)
		}
		if !primaryKey.AutoIncrement {
			return fmt.Errorf("model %s has a non-auto-increment primary key field \"id\"; the generated API requires an auto-increment id", def.Name)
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
