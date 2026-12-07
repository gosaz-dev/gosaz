package generator

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLiteralChoicePairsAreParsed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "models.go")
	source := `package models
import "github.com/gosaz-dev/gosaz/schema"
type Order struct { schema.BaseSchema }
func (Order) Fields() []schema.Field {
	return []schema.Field{
		schema.StringField("status", schema.ChoicesFromPairsOpts("pending", "Pending", "paid", "Paid")),
	}
}`
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	parser := NewASTParser()
	models, err := parser.ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if diagnostics := parser.Diagnostics(); len(diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %#v", diagnostics)
	}
	if len(models) != 1 || len(models[0].Fields) != 1 {
		t.Fatalf("unexpected models: %#v", models)
	}
	want := []string{"pending", "paid"}
	if got := models[0].Fields[0].Options["choices"]; !reflect.DeepEqual(got, want) {
		t.Fatalf("choices = %#v, want %#v", got, want)
	}
}

func TestComputedChoicePairsAreRejected(t *testing.T) {
	path := filepath.Join(t.TempDir(), "models.go")
	source := `package models
import "github.com/gosaz-dev/gosaz/schema"
type Order struct { schema.BaseSchema }
func label() string { return "Pending" }
func (Order) Fields() []schema.Field {
	return []schema.Field{
		schema.StringField("status", schema.ChoicesFromPairsOpts("pending", label())),
	}
}`
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	parser := NewASTParser()
	if _, err := parser.ParseFile(path); err != nil {
		t.Fatal(err)
	}
	diagnostics := parser.Diagnostics()
	if len(diagnostics) == 0 || !strings.Contains(diagnostics[0].Message, "ChoicesFromPairsOpts") {
		t.Fatalf("expected computed choice diagnostic, got %#v", diagnostics)
	}
}

func TestLiteralChoicesOptsAreParsed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "models.go")
	source := `package models
import "github.com/gosaz-dev/gosaz/schema"
type Order struct { schema.BaseSchema }
func (Order) Fields() []schema.Field {
	return []schema.Field{
		schema.StringField("status", schema.ChoicesOpts(
			schema.NewChoice("pending", "Pending"),
			schema.Choice{Value: "paid", Label: "Paid"},
			schema.Choice{"archived", "Archived"},
		)),
	}
}`
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	parser := NewASTParser()
	models, err := parser.ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if diagnostics := parser.Diagnostics(); len(diagnostics) != 0 {
		t.Fatalf("unexpected diagnostics: %#v", diagnostics)
	}
	if len(models) != 1 || len(models[0].Fields) != 1 {
		t.Fatalf("unexpected models: %#v", models)
	}
	want := []string{"pending", "paid", "archived"}
	if got := models[0].Fields[0].Options["choices"]; !reflect.DeepEqual(got, want) {
		t.Fatalf("choices = %#v, want %#v", got, want)
	}
	if got := models[0].Fields[0].ValidationTag; !strings.Contains(got, "oneof=pending paid archived") {
		t.Fatalf("validate tag = %q, want oneof=pending paid archived", got)
	}
}

func TestComputedChoicesOptsAreRejected(t *testing.T) {
	cases := []struct {
		name string
		expr string
	}{
		{
			name: "computed NewChoice",
			expr: `schema.ChoicesOpts(schema.NewChoice("pending", label()))`,
		},
		{
			name: "Choice missing Value",
			expr: `schema.ChoicesOpts(schema.Choice{Label: "MissingValue"})`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "models.go")
			source := "package models\nimport \"github.com/gosaz-dev/gosaz/schema\"\ntype Order struct { schema.BaseSchema }\nfunc label() string { return \"Pending\" }\nfunc (Order) Fields() []schema.Field {\n\treturn []schema.Field{\n\t\tschema.StringField(\"status\", " + tc.expr + "),\n\t}\n}"
			if err := os.WriteFile(path, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			parser := NewASTParser()
			if _, err := parser.ParseFile(path); err != nil {
				t.Fatal(err)
			}
			diagnostics := parser.Diagnostics()
			if len(diagnostics) == 0 || !strings.Contains(diagnostics[0].Message, "ChoicesOpts") {
				t.Fatalf("expected ChoicesOpts diagnostic, got %#v", diagnostics)
			}
		})
	}
}
