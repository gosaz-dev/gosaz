package generator

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExtractOptionFromMethod_AllOptions(t *testing.T) {
	const modelSrc = `package models

import "github.com/gosaz-dev/gosaz/schema"

type TestModel struct {
	schema.BaseSchema
}

func (TestModel) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64("f_primary").Primary().Build(),
		schema.Int64("f_autoincrement").AutoIncrement().Build(),
		schema.String("f_required").Required().Build(),
		schema.String("f_optional").Optional().Build(),
		schema.String("f_unique").Unique().Build(),
		schema.String("f_blank").Blank().Build(),
		schema.String("f_dbindex").DBIndex().Build(),
		schema.String("f_dbcolumn").DBColumn("custom_col").Build(),
		schema.String("f_maxlength").MaxLength(255).Build(),
		schema.String("f_minlength").MinLength(5).Build(),
		schema.Float64("f_maxvalue").MaxValue(99.5).Build(),
		schema.Float64("f_minvalue").MinValue(1.5).Build(),
		schema.String("f_default").Default("default_value").Build(),
		schema.String("f_helptext").HelpText("help text").Build(),
		schema.String("f_verbosename").VerboseName("verbose name").Build(),
		schema.Time("f_autonow").AutoNow().Build(),
		schema.Time("f_autonowadd").AutoNowAdd().Build(),
		schema.String("f_writeonly").WriteOnly().Build(),
		schema.Bool("f_editable").Editable(false).Build(),
		schema.String("f_choices_variadic").Choices("active", "inactive").Build(),
		schema.String("f_choices_composite").Choices([]string{"draft", "published"}).Build(),
		schema.Decimal("f_maxdigits").MaxDigits(10).Build(),
		schema.Decimal("f_decimalplaces").DecimalPlaces(2).Build(),
		schema.String("f_dbdefault").DBDefault("CURRENT_TIMESTAMP").Build(),
		schema.String("f_generatedcolumn").GeneratedColumn("col_a + col_b", true).Build(),
		schema.String("f_generatedcolumn_nostored").GeneratedColumn("col_a").Build(),
		schema.String("f_dbcomment").DBComment("column comment").Build(),
		schema.String("f_dbcollation").DBCollation("utf8mb4_bin").Build(),
		schema.String("f_dbtablespace").DBTablespace("fast_space").Build(),
		schema.String("f_dbtype").DBType("varchar(255)").Build(),
	}
}
`

	fset := token.NewFileSet()
	fileNode, err := parser.ParseFile(fset, "models.go", modelSrc, 0)
	require.NoError(t, err)

	callsByMethod := make(map[string][]*ast.CallExpr)
	ast.Inspect(fileNode, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
				callsByMethod[sel.Sel.Name] = append(callsByMethod[sel.Sel.Name], call)
			}
		}
		return true
	})

	tests := []struct {
		name       string
		methodName string
		index      int
		expected   map[string]interface{}
	}{
		{
			name:       "Primary",
			methodName: "Primary",
			expected: map[string]interface{}{
				"primary":     true,
				"primary_key": true,
			},
		},
		{
			name:       "AutoIncrement",
			methodName: "AutoIncrement",
			expected: map[string]interface{}{
				"auto_increment": true,
			},
		},
		{
			name:       "Required",
			methodName: "Required",
			expected: map[string]interface{}{
				"required": true,
			},
		},
		{
			name:       "Optional",
			methodName: "Optional",
			expected: map[string]interface{}{
				"required": false,
			},
		},
		{
			name:       "Unique",
			methodName: "Unique",
			expected: map[string]interface{}{
				"unique": true,
			},
		},
		{
			name:       "Blank",
			methodName: "Blank",
			expected: map[string]interface{}{
				"blank": true,
			},
		},
		{
			name:       "DBIndex",
			methodName: "DBIndex",
			expected: map[string]interface{}{
				"db_index": true,
			},
		},
		{
			name:       "DBColumn",
			methodName: "DBColumn",
			expected: map[string]interface{}{
				"db_column": "custom_col",
			},
		},
		{
			name:       "MaxLength",
			methodName: "MaxLength",
			expected: map[string]interface{}{
				"max_length": 255,
			},
		},
		{
			name:       "MinLength",
			methodName: "MinLength",
			expected: map[string]interface{}{
				"min_length": 5,
			},
		},
		{
			name:       "MaxValue",
			methodName: "MaxValue",
			expected: map[string]interface{}{
				"max_value": 99.5,
			},
		},
		{
			name:       "MinValue",
			methodName: "MinValue",
			expected: map[string]interface{}{
				"min_value": 1.5,
			},
		},
		{
			name:       "Default",
			methodName: "Default",
			expected: map[string]interface{}{
				"default": "default_value",
			},
		},
		{
			name:       "HelpText",
			methodName: "HelpText",
			expected: map[string]interface{}{
				"help_text": "help text",
			},
		},
		{
			name:       "VerboseName",
			methodName: "VerboseName",
			expected: map[string]interface{}{
				"verbose_name": "verbose name",
			},
		},
		{
			name:       "AutoNow",
			methodName: "AutoNow",
			expected: map[string]interface{}{
				"auto_now": true,
			},
		},
		{
			name:       "AutoNowAdd",
			methodName: "AutoNowAdd",
			expected: map[string]interface{}{
				"auto_now_add": true,
			},
		},
		{
			name:       "WriteOnly",
			methodName: "WriteOnly",
			expected: map[string]interface{}{
				"write_only": true,
			},
		},
		{
			name:       "Editable",
			methodName: "Editable",
			expected: map[string]interface{}{
				"editable": false,
			},
		},
		{
			name:       "Choices_Variadic",
			methodName: "Choices",
			index:      0,
			expected: map[string]interface{}{
				"has_choices": true,
				"choices":     []string{"active", "inactive"},
			},
		},
		{
			name:       "Choices_CompositeLiteral",
			methodName: "Choices",
			index:      1,
			expected: map[string]interface{}{
				"has_choices": true,
				"choices":     []string{"draft", "published"},
			},
		},
		{
			name:       "MaxDigits",
			methodName: "MaxDigits",
			expected: map[string]interface{}{
				"max_digits": 10,
			},
		},
		{
			name:       "DecimalPlaces",
			methodName: "DecimalPlaces",
			expected: map[string]interface{}{
				"decimal_places": 2,
			},
		},
		{
			name:       "DBDefault",
			methodName: "DBDefault",
			expected: map[string]interface{}{
				"db_default": "CURRENT_TIMESTAMP",
			},
		},
		{
			name:       "GeneratedColumn_WithStored",
			methodName: "GeneratedColumn",
			index:      0,
			expected: map[string]interface{}{
				"generated":        true,
				"generated_expr":   "col_a + col_b",
				"generated_stored": true,
			},
		},
		{
			name:       "GeneratedColumn_WithoutStored",
			methodName: "GeneratedColumn",
			index:      1,
			expected: map[string]interface{}{
				"generated":      true,
				"generated_expr": "col_a",
			},
		},
		{
			name:       "DBComment",
			methodName: "DBComment",
			expected: map[string]interface{}{
				"db_comment": "column comment",
			},
		},
		{
			name:       "DBCollation",
			methodName: "DBCollation",
			expected: map[string]interface{}{
				"db_collation": "utf8mb4_bin",
			},
		},
		{
			name:       "DBTablespace",
			methodName: "DBTablespace",
			expected: map[string]interface{}{
				"db_tablespace": "fast_space",
			},
		},
		{
			name:       "DBType",
			methodName: "DBType",
			expected: map[string]interface{}{
				"db_type": "varchar(255)",
			},
		},
	}

	p := NewASTParser()
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			calls, ok := callsByMethod[tc.methodName]
			require.True(t, ok, "calls for method %s should exist", tc.methodName)
			require.Greater(t, len(calls), tc.index, "call index %d for method %s out of range", tc.index, tc.methodName)

			options := make(map[string]interface{})
			require.NoError(t, p.extractOptionFromMethod(tc.methodName, calls[tc.index], options))
			assert.Equal(t, tc.expected, options)
		})
	}
}

func TestFunctionalFieldConstructorsEmitTypeValidationTags(t *testing.T) {
	src := `package models

import "github.com/gosaz-dev/gosaz/schema"

type Contact struct {
	schema.BaseSchema
}

func (Contact) Fields() []schema.Field {
	return []schema.Field{
		schema.EmailField("email", schema.Required(), schema.MaxLength(254)),
		schema.URLField("website", schema.MaxLength(500)),
		schema.UUIDField("external_id", schema.Optional()),
		schema.EmailField("secondary_email", schema.Optional(), schema.MaxLength(254)),
		schema.EmailField("blank_email", schema.Required(), schema.Blank()),
		schema.UUIDField("required_id", schema.Required()),
		schema.StringField("nickname", schema.Optional(), schema.MaxLength(50)),
	}
}
`
	def := parseSingleModelDefinition(t, src)
	require.Len(t, def.Fields, 7)

	assert.Equal(t, "required,email,max=254", def.Fields[0].ValidationTag)
	assert.Equal(t, "omitempty,url,max=500", def.Fields[1].ValidationTag)
	assert.Equal(t, "omitempty,uuid", def.Fields[2].ValidationTag)
	assert.Equal(t, "omitempty,email,max=254", def.Fields[3].ValidationTag)
	assert.Equal(t, "omitempty,email", def.Fields[4].ValidationTag)
	assert.Equal(t, "required,uuid", def.Fields[5].ValidationTag)
	assert.Equal(t, "max=50", def.Fields[6].ValidationTag)
}

func TestTypedFieldEmitsCustomMigrationOptions(t *testing.T) {
	src := `package models

import "github.com/gosaz-dev/gosaz/schema"

type Inet string
type Host struct { schema.BaseSchema; Address Inet }

func (Host) Fields() []schema.Field {
	return []schema.Field{
		schema.TypedField[Inet]("address", "inet", schema.SQLiteType("TEXT"), schema.Required()),
	}
}
`
	def := parseSingleModelDefinition(t, src)
	require.Len(t, def.Fields, 1)
	assert.Equal(t, "TypedField", def.Fields[0].Type)
	assert.Equal(t, "inet", def.Fields[0].Options["db_type"])
	assert.Equal(t, "TEXT", def.Fields[0].Options["sqlite_type"])
	assert.Equal(t, true, def.Fields[0].Options["custom"])
	assert.True(t, def.Fields[0].Required)
}

func TestNormalizeFieldType(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		// Bare names stay canonical (except Float alias -> Float64)
		{input: "Int64", want: "Int64"},
		{input: "Int32", want: "Int32"},
		{input: "Int", want: "Int"},
		{input: "String", want: "String"},
		{input: "Text", want: "Text"},
		{input: "Bool", want: "Bool"},
		{input: "Time", want: "Time"},
		{input: "Date", want: "Date"},
		{input: "DateTime", want: "DateTime"},
		{input: "Email", want: "Email"},
		{input: "URL", want: "URL"},
		{input: "UUID", want: "UUID"},
		{input: "JSON", want: "JSON"},
		{input: "Bytes", want: "Bytes"},
		{input: "Float64", want: "Float64"},
		{input: "Float", want: "Float64"},
		{input: "Float32", want: "Float32"},
		{input: "Decimal", want: "Decimal"},
		{input: "ForeignKey", want: "ForeignKey"},
		{input: "OneToOne", want: "OneToOne"},
		{input: "OneToMany", want: "OneToMany"},
		{input: "ManyToMany", want: "ManyToMany"},
		// Functional *Field constructor names
		{input: "Int64Field", want: "Int64"},
		{input: "Int32Field", want: "Int32"},
		{input: "IntField", want: "Int"},
		{input: "StringField", want: "String"},
		{input: "TextField", want: "Text"},
		{input: "BoolField", want: "Bool"},
		{input: "TimeField", want: "Time"},
		{input: "DateField", want: "Date"},
		{input: "DateTimeField", want: "DateTime"},
		{input: "EmailField", want: "Email"},
		{input: "URLField", want: "URL"},
		{input: "UUIDField", want: "UUID"},
		{input: "JSONField", want: "JSON"},
		{input: "BytesField", want: "Bytes"},
		{input: "Float64Field", want: "Float64"},
		{input: "FloatField", want: "Float64"},
		{input: "Float32Field", want: "Float32"},
		{input: "DecimalField", want: "Decimal"},
		{input: "ForeignKeyField", want: "ForeignKey"},
		{input: "OneToOneField", want: "OneToOne"},
		{input: "OneToManyField", want: "OneToMany"},
		{input: "ManyToManyField", want: "ManyToMany"},
		{input: "TypedField", want: "TypedField"},
		// Unknown names are returned unchanged
		{input: "", want: ""},
		{input: "Unknown", want: "Unknown"},
		{input: "CustomField", want: "CustomField"},
		{input: "Field", want: "Field"},
		{input: "BigInt", want: "BigInt"},
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			assert.Equal(t, tc.want, NormalizeFieldType(tc.input))
		})
	}
}

func TestFunctionalFieldOptions_SerializeOperationOnlyUniqueForValidationAndErrors(t *testing.T) {
	src := `package models

import "github.com/gosaz-dev/gosaz/schema"

type Article struct {
	schema.BaseSchema
}

func (Article) Fields() []schema.Field {
	return []schema.Field{
		schema.StringField("secret", schema.Serialize(false)),
		schema.StringField("public_note", schema.Serialize(true)),
		schema.StringField("status", schema.OperationOnly()),
		schema.StringField("daily_slug", schema.UniqueForDate("published_at")),
		schema.StringField("monthly_slug", schema.UniqueForMonth("published_at")),
		schema.StringField("yearly_slug", schema.UniqueForYear("published_at")),
		schema.StringField("code", schema.ValidationTag("required,alphanum")),
		schema.StringField("title", schema.ErrorMessages(map[string]string{
			"required": "title is required",
			"max":      "title is too long",
		})),
	}
}
`
	filename := filepath.Join(t.TempDir(), "models.go")
	require.NoError(t, os.WriteFile(filename, []byte(src), 0o600))

	p := NewASTParser()
	models, err := p.ParseFile(filename)
	require.NoError(t, err)
	require.Empty(t, p.Diagnostics(), "supported schema FieldOpt calls must not produce diagnostics")
	require.Len(t, models, 1)
	require.Len(t, models[0].Fields, 8)

	assert.Equal(t, false, models[0].Fields[0].Options["serialize"])
	assert.Equal(t, true, models[0].Fields[1].Options["serialize"])
	assert.Equal(t, true, models[0].Fields[2].Options["operation_only"])
	assert.Equal(t, "published_at", models[0].Fields[3].Options["unique_for_date"])
	assert.Equal(t, "published_at", models[0].Fields[4].Options["unique_for_month"])
	assert.Equal(t, "published_at", models[0].Fields[5].Options["unique_for_year"])
	assert.Equal(t, "required,alphanum", models[0].Fields[6].Options["validation_tag"])
	assert.Equal(t, "required,alphanum", models[0].Fields[6].ValidationTag)
	assert.Equal(t, map[string]string{
		"required": "title is required",
		"max":      "title is too long",
	}, models[0].Fields[7].Options["error_messages"])
}

func TestFieldOptions_UnsupportedStaticAndDynamicDiagnostics(t *testing.T) {
	tests := []struct {
		name        string
		fieldExpr   string
		wantSubstr  string
		wantNoMatch string
	}{
		{
			name:        "Validators produces precise static diagnostic",
			fieldExpr:   `schema.StringField("name", schema.Validators(customValidator{}))`,
			wantSubstr:  "schema.Validators",
			wantNoMatch: "helper call Validators",
		},
		{
			name:       "ErrorMessages with dynamic map value produces diagnostic",
			fieldExpr:  `schema.StringField("name", schema.ErrorMessages(map[string]string{"required": loadMsg()}))`,
			wantSubstr: "ErrorMessages",
		},
		{
			name:       "ErrorMessages with variable produces diagnostic",
			fieldExpr:  `schema.StringField("name", schema.ErrorMessages(customMsgs))`,
			wantSubstr: "customMsgs",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			src := "package models\nimport \"github.com/gosaz-dev/gosaz/schema\"\ntype Item struct { schema.BaseSchema }\nfunc (Item) Fields() []schema.Field {\n\treturn []schema.Field{" + tc.fieldExpr + "}\n}\n"
			filename := filepath.Join(t.TempDir(), "models.go")
			require.NoError(t, os.WriteFile(filename, []byte(src), 0o600))

			p := NewASTParser()
			_, err := p.ParseFile(filename)
			require.NoError(t, err)
			diags := p.Diagnostics()
			require.NotEmpty(t, diags, "expected diagnostic for %s", tc.name)
			assert.True(t, strings.Contains(diags[0].Message, tc.wantSubstr), "got %q, want substring %q", diags[0].Message, tc.wantSubstr)
			if tc.wantNoMatch != "" {
				assert.False(t, strings.Contains(diags[0].Message, tc.wantNoMatch), "got %q, should not contain %q", diags[0].Message, tc.wantNoMatch)
			}
		})
	}
}

func TestAllSchemaFieldOptsCoveredByCodegen(t *testing.T) {
	schemaDir := filepath.Join("..", "schema")
	fset := token.NewFileSet()
	paths, err := filepath.Glob(filepath.Join(schemaDir, "*.go"))
	require.NoError(t, err)
	var files []*ast.File
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		require.NoError(t, err)
		if file.Name.Name == "schema" {
			files = append(files, file)
		}
	}
	require.NotEmpty(t, files, "schema package not found in %s", schemaDir)

	var exportedOpts []string
	for _, file := range files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !fn.Name.IsExported() {
				continue
			}
			if fn.Type.Results == nil || len(fn.Type.Results.List) != 1 {
				continue
			}
			resIdent, ok := fn.Type.Results.List[0].Type.(*ast.Ident)
			if !ok || resIdent.Name != "FieldOpt" {
				continue
			}
			exportedOpts = append(exportedOpts, fn.Name.Name)
		}
	}
	sort.Strings(exportedOpts)
	require.NotEmpty(t, exportedOpts, "expected exported FieldOpt constructors in schema package")

	var missing []string
	var duplicate []string
	for _, name := range exportedOpts {
		hasParser := isStaticFieldOption(name)
		_, isUnsupported := unsupportedStaticFieldOptions[name]
		if !hasParser && !isUnsupported {
			missing = append(missing, name)
		}
		if hasParser && isUnsupported {
			duplicate = append(duplicate, name)
		}
	}

	assert.Empty(t, missing, "exported schema.FieldOpt constructors missing from codegen fieldOptionParsers (or unsupportedStaticFieldOptions): %v", missing)
	assert.Empty(t, duplicate, "schema.FieldOpt constructors listed in both fieldOptionParsers and unsupportedStaticFieldOptions: %v", duplicate)
}
