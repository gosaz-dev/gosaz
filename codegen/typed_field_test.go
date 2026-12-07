package generator

import (
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseTypedFieldsResolvesGoTypesAndImports(t *testing.T) {
	src := `package models

import (
	s "github.com/gosaz-dev/gosaz/schema"
	"example.com/types/citext"
	pgv "example.com/vector"
)

type Money string
type Ledger struct { s.BaseSchema }

func (Ledger) Fields() []s.Field {
	return []s.Field{
		s.TypedField[Money]("balance", "numeric(20,4)", s.Required()),
		s.TypedField[citext.Text]("label", "citext", s.Optional(), s.SQLiteType("TEXT")),
		s.TypedField[pgv.Vector]("embedding", "vector(3)", s.Required()),
		s.TypedField[Money]("chained", "money").Build(),
	}
}
`
	def := parseSingleModelDefinition(t, src)
	require.Len(t, def.Fields, 4)

	assert.Equal(t, FieldDefinition{
		Name:          "balance",
		Type:          "TypedField",
		GoType:        "Money",
		ValidationTag: "",
		Required:      true,
		Options: map[string]interface{}{
			"custom":   true,
			"db_type":  "numeric(20,4)",
			"go_type":  "Money",
			"required": true,
		},
	}, def.Fields[0])

	assert.Equal(t, "*citext.Text", def.Fields[1].GoType)
	assert.Equal(t, "citext.Text", def.Fields[1].Options["go_type"])
	assert.Equal(t, []string{`"example.com/types/citext"`}, def.Fields[1].Options["go_imports"])
	assert.Equal(t, "TEXT", def.Fields[1].Options["sqlite_type"])
	assert.Empty(t, def.Fields[1].ValidationTag)

	assert.Equal(t, "pgv.Vector", def.Fields[2].GoType)
	assert.Equal(t, []string{`pgv "example.com/vector"`}, def.Fields[2].Options["go_imports"])
	assert.Equal(t, "*Money", def.Fields[3].GoType, "a TypedField without Required() is nullable")
	assert.Equal(t, "money", def.Fields[3].Options["db_type"])
}

func TestTypedFieldDiagnostics(t *testing.T) {
	src := `package models

import "github.com/gosaz-dev/gosaz/schema"

const sqlType = "money"
type Money string
type Box[T any] struct{}
type Ledger struct { schema.BaseSchema }

func (Ledger) Fields() []schema.Field {
	return []schema.Field{
		schema.TypedField[Money]("computed", sqlType),
		schema.TypedField[citext.Text]("unimported", "citext"),
		schema.TypedField[*Money]("pointer", "money"),
		schema.TypedField[Box[other.Money]]("generic", "box"),
		schema.TypedField[Money]("missing"),
		schema.TypedField[Money]("blank", "  "),
		schema.TypedField[Money, *Box[Money]]("mismatched", "money"),
	}
}
`
	dir := t.TempDir()
	filename := filepath.Join(dir, "models.go")
	require.NoError(t, os.WriteFile(filename, []byte(src), 0o600))
	p := NewASTParser()
	_, err := p.ParseFile(filename)
	require.NoError(t, err)

	diagnostics := p.Diagnostics()
	require.Len(t, diagnostics, 7)
	want := []string{
		"TypedField SQL type must be a string literal",
		"TypedField type argument citext.Text cannot be resolved; use a named type from an imported package",
		"TypedField type argument *Money cannot be resolved; use a named type from an imported package",
		"TypedField type argument Box[other.Money] cannot be resolved; use a named type from an imported package",
		"TypedField SQL type argument is required",
		"TypedField SQL type cannot be empty",
		"TypedField type argument expression cannot be resolved; use a named type from an imported package",
	}
	for i, diagnostic := range diagnostics {
		assert.Equal(t, "Ledger", diagnostic.Model)
		assert.Equal(t, "Fields", diagnostic.Method)
		assert.Equal(t, want[i], diagnostic.Message)
		assert.NotZero(t, diagnostic.Line)
		assert.NotZero(t, diagnostic.Column)
	}
}

func TestRenderCombinedTypedFieldsGolden(t *testing.T) {
	definitions := []*ModelDefinition{{
		Package: "models",
		Name:    "Document",
		Meta:    MetaDefinition{TableName: "documents"},
		Fields: []FieldDefinition{
			{
				Name:     "label",
				Type:     "TypedField",
				GoType:   "citext.Text",
				Required: true,
				Options: map[string]interface{}{
					"custom":     true,
					"db_type":    "citext",
					"go_type":    "citext.Text",
					"go_imports": []string{`"example.com/types/citext"`},
				},
			},
			{
				Name:   "embedding",
				Type:   "TypedField",
				GoType: "*pgv.Vector",
				Options: map[string]interface{}{
					"custom":      true,
					"db_type":     "vector(3)",
					"sqlite_type": "TEXT",
					"go_type":     "pgv.Vector",
					"go_imports":  []string{`pgv "example.com/vector"`},
				},
			},
			{Name: "created_at", Type: "TimeField", GoType: "time.Time", Required: true},
			{Name: "due_on", Type: "DateField", GoType: "*time.Time"},
		},
	}}

	got, err := NewWriter().renderCombined(definitions)
	require.NoError(t, err)
	want, err := os.ReadFile(filepath.Join("testdata", "typed_fields_combined.golden"))
	require.NoError(t, err)
	assert.Equal(t, string(want), string(got))

	_, err = parser.ParseFile(token.NewFileSet(), "gen.go", got, parser.AllErrors)
	require.NoError(t, err)
	_, err = format.Source(got)
	require.NoError(t, err, "generated output must be valid Go syntax")
}

func TestRenderCombinedAllocatesUniqueNamesForCollidingTypedFieldImports(t *testing.T) {
	definitions := []*ModelDefinition{{
		Package: "models",
		Name:    "Document",
		Fields: []FieldDefinition{
			{Name: "one", Type: "TypedField", GoType: "value.One", Options: map[string]interface{}{"go_type": "value.One", "db_type": "one", "go_imports": []string{`value "example.com/one"`}}},
			{Name: "two", Type: "TypedField", GoType: "*value.Two", Options: map[string]interface{}{"go_type": "value.Two", "db_type": "two", "go_imports": []string{`value "example.com/two"`}}},
		},
	}}

	source, err := NewWriter().renderCombined(definitions)
	require.NoError(t, err)
	got := string(source)
	assert.Contains(t, got, `value "example.com/one"`)
	assert.Contains(t, got, `value2 "example.com/two"`)
	assert.Contains(t, got, "Two *value2.Two `")
	assert.Contains(t, got, `schema.TypedField[value2.Two]("two"`)
	assert.Equal(t, "value.Two", definitions[0].Fields[1].Options["go_type"], "rendering must not mutate the parsed definitions")
	requireParses(t, source)
}

func TestRenderCombinedRenamesTypedFieldImportShadowedByStandardTime(t *testing.T) {
	definitions := []*ModelDefinition{{
		Package: "models",
		Name:    "Event",
		Fields: []FieldDefinition{
			{Name: "at", Type: "TimeField", GoType: "time.Time", Required: true},
			{
				Name: "window", Type: "TypedField", GoType: "time.Window[time.Clock]", Required: true,
				Options: map[string]interface{}{
					"go_type": "time.Window[time.Clock]", "db_type": "tstzrange",
					"go_imports": []string{`"example.com/time"`},
				},
			},
		},
	}}

	source, err := NewWriter().renderCombined(definitions)
	require.NoError(t, err)
	got := string(source)
	assert.Contains(t, got, "\n\t\"time\"\n")
	assert.Contains(t, got, `time2 "example.com/time"`)
	assert.Contains(t, got, "Window time2.Window[time2.Clock] `")
	requireParses(t, source)
}

func TestRenderCombinedReusesTypedFieldImportPathUnderOneName(t *testing.T) {
	definitions := []*ModelDefinition{{
		Package: "models",
		Name:    "Document",
		Fields: []FieldDefinition{
			{Name: "one", Type: "TypedField", GoType: "value.One", Options: map[string]interface{}{"go_type": "value.One", "db_type": "one", "go_imports": []string{`"example.com/value"`}}},
			{Name: "two", Type: "TypedField", GoType: "v.Two", Options: map[string]interface{}{"go_type": "v.Two", "db_type": "two", "go_imports": []string{`v "example.com/value"`}}},
		},
	}}

	source, err := NewWriter().renderCombined(definitions)
	require.NoError(t, err)
	got := string(source)
	assert.Equal(t, 1, strings.Count(got, `"example.com/value"`))
	assert.Contains(t, got, "Two value.Two `")
	requireParses(t, source)
}

func TestTypedFieldWithoutResolvedTypesFailsBeforeWriting(t *testing.T) {
	tests := []struct {
		name    string
		options map[string]interface{}
		want    string
	}{
		{name: "unresolved type", options: map[string]interface{}{"db_type": "money"}, want: "Ledger.amount: TypedField type argument cannot be resolved"},
		{name: "missing SQL type", options: map[string]interface{}{"go_type": "Money"}, want: "Ledger.amount: TypedField SQL type must be a non-empty string literal"},
		{name: "blank SQL type", options: map[string]interface{}{"go_type": "Money", "db_type": " "}, want: "Ledger.amount: TypedField SQL type must be a non-empty string literal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			definitions := []*ModelDefinition{{
				Package: "models",
				Name:    "Ledger",
				Fields:  []FieldDefinition{{Name: "amount", Type: "TypedField", Options: tt.options}},
			}}
			err := NewWriter().WriteCombined(definitions, dir)
			require.ErrorContains(t, err, tt.want)
			_, statErr := os.Stat(filepath.Join(dir, "gen.go"))
			assert.True(t, os.IsNotExist(statErr), "gen.go must not be written")
		})
	}
}

func TestParseTypedFieldResolvesImportPackageNames(t *testing.T) {
	src := `package models

import (
	"github.com/gosaz-dev/gosaz/schema"
	"github.com/cockroachdb/apd/v3"
	"gopkg.in/money.v2"
	"github.com/example/go-vector"
	"github.com/example/geo-go"
)

type Place struct { schema.BaseSchema }

func (Place) Fields() []schema.Field {
	return []schema.Field{
		schema.TypedField[apd.Decimal]("amount", "numeric", schema.Required()),
		schema.TypedField[money.Amount]("price", "numeric", schema.Required()),
		schema.TypedField[vector.Vector]("embedding", "vector(3)", schema.Required()),
		schema.TypedField[geo.Point]("location", "point", schema.Required()),
	}
}
`
	def := parseSingleModelDefinition(t, src)
	require.Len(t, def.Fields, 4)
	want := [][]string{
		{`"github.com/cockroachdb/apd/v3"`},
		{`"gopkg.in/money.v2"`},
		{`vector "github.com/example/go-vector"`},
		{`geo "github.com/example/geo-go"`},
	}
	for i, field := range def.Fields {
		assert.Equal(t, want[i], field.Options["go_imports"], field.Name)
	}
}

func TestParseTypedFieldAcceptsExplicitPointerAndGenericTypeArguments(t *testing.T) {
	src := `package models

import (
	"database/sql"
	"github.com/gosaz-dev/gosaz/schema"
	pgv "example.com/vector"
)

type Money string
type Box[T any] struct{}
type Ledger struct { schema.BaseSchema }

func (Ledger) Fields() []schema.Field {
	return []schema.Field{
		schema.TypedField[Money, *Money]("explicit", "money", schema.Required()),
		schema.TypedField[sql.Null[string]]("nullable", "text", schema.Required()),
		schema.TypedField[pgv.Vec[float32]]("embedding", "vector(3)", schema.Required()),
		schema.TypedField[Box[map[string][]*pgv.Vector], *Box[map[string][]*pgv.Vector]]("boxed", "jsonb", schema.Required()),
	}
}
`
	def := parseSingleModelDefinition(t, src)
	require.Len(t, def.Fields, 4)
	tests := []struct {
		goType  string
		imports interface{}
	}{
		{goType: "Money", imports: nil},
		{goType: "sql.Null[string]", imports: []string{`"database/sql"`}},
		{goType: "pgv.Vec[float32]", imports: []string{`pgv "example.com/vector"`}},
		{goType: "Box[map[string][]*pgv.Vector]", imports: []string{`pgv "example.com/vector"`}},
	}
	for i, tt := range tests {
		field := def.Fields[i]
		assert.Equal(t, tt.goType, field.GoType, field.Name)
		assert.Equal(t, tt.goType, field.Options["go_type"], field.Name)
		assert.Equal(t, tt.imports, field.Options["go_imports"], field.Name)
	}

	source, err := NewWriter().renderCombined([]*ModelDefinition{def})
	require.NoError(t, err)
	assert.Contains(t, string(source), `schema.TypedField[Money]("explicit"`)
	requireParses(t, source)
}

func TestTypedFieldPointerShapeFollowsFinalRequiredness(t *testing.T) {
	tests := []struct {
		options string
		want    string
	}{
		{options: "", want: "*Money"},
		{options: ", schema.Required()", want: "Money"},
		{options: ", schema.Optional()", want: "*Money"},
		{options: ", schema.Optional(), schema.Required()", want: "Money"},
		{options: ", schema.Required(), schema.Optional()", want: "*Money"},
		{options: ", schema.Primary()", want: "Money"},
	}
	for _, tt := range tests {
		t.Run(tt.options, func(t *testing.T) {
			src := `package models

import "github.com/gosaz-dev/gosaz/schema"

type Money string
type Ledger struct { schema.BaseSchema }

func (Ledger) Fields() []schema.Field {
	return []schema.Field{schema.TypedField[Money]("amount", "money"` + tt.options + `)}
}
`
			def := parseSingleModelDefinition(t, src)
			require.Len(t, def.Fields, 1)
			assert.Equal(t, tt.want, def.Fields[0].GoType)
			assert.Equal(t, "Money", def.Fields[0].Options["go_type"])
		})
	}
}

func requireParses(t *testing.T, source []byte) {
	t.Helper()
	_, err := parser.ParseFile(token.NewFileSet(), "gen.go", source, parser.AllErrors)
	require.NoError(t, err, string(source))
}

func TestRenderCombinedDeduplicatesTypedFieldImportsByAliasAndPath(t *testing.T) {
	definitions := []*ModelDefinition{{
		Package: "models",
		Name:    "Document",
		Fields: []FieldDefinition{
			{Name: "one", Type: "TypedField", GoType: "value.One", Options: map[string]interface{}{"go_type": "value.One", "db_type": "one", "go_imports": []string{`"example.com/value"`}}},
			{Name: "two", Type: "TypedField", GoType: "value.Two", Options: map[string]interface{}{"go_type": "value.Two", "db_type": "two", "go_imports": []string{`value "example.com/value"`}}},
		},
	}}

	source, err := NewWriter().renderCombined(definitions)
	require.NoError(t, err)
	assert.Equal(t, 1, strings.Count(string(source), `"example.com/value"`))
}

func TestRenderCombinedDoesNotConfuseTypedImportAliasWithStandardTime(t *testing.T) {
	definitions := []*ModelDefinition{{
		Package: "models",
		Name:    "Event",
		Fields: []FieldDefinition{{
			Name: "clock", Type: "TypedField", GoType: "time.Clock",
			Options: map[string]interface{}{
				"go_type": "time.Clock", "db_type": "clock",
				"go_imports": []string{`time "example.com/time"`},
			},
		}},
	}}

	source, err := NewWriter().renderCombined(definitions)
	require.NoError(t, err)
	assert.Contains(t, string(source), `"example.com/time"`)
	assert.Contains(t, string(source), "Clock time.Clock `")
	assert.NotContains(t, string(source), `
	"time"
`)
}
