// Package blog is the unsupported schema DSL fixture for code generation.
//
// Each line marked `// want:` holds an expression that generation cannot
// evaluate from source. `saz generate` warns about each one and
// `saz generate --strict` rejects the package. codegen/dsl_contract_test.go
// asserts exactly one diagnostic per marker, at that marker's line, with the
// marker's text in the message.
package blog

import "github.com/gosaz-dev/gosaz/schema"

type Article struct {
	schema.BaseSchema
}

var translated bool

const customSQLType = "money"

type Money string
type Box[T any] struct{}

func titleField() schema.Field { return schema.StringField("title") }

func lengthOption() schema.FieldOpt { return schema.MaxLength(200) }

func auditFields() []schema.Field { return nil }

func statusLabel() string { return "Draft" }

func tableName() string { return "articles" }

func (Article) Fields() []schema.Field {
	fields := []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		titleField(), // want: helper call titleField
		schema.StringField("slug", lengthOption()),                                                 // want: helper call lengthOption
		schema.StringField("status", schema.ChoicesOpts(schema.NewChoice("draft", statusLabel()))), // want: helper call ChoicesOpts
		schema.TypedField[Money]("computed", customSQLType),                                        // want: TypedField SQL type must be a string literal
		schema.TypedField[citext.Text]("unimported", "citext"),                                     // want: TypedField type argument citext.Text cannot be resolved
		schema.TypedField[*Money]("pointer", "money"),                                              // want: TypedField type argument *Money cannot be resolved
		schema.TypedField[Box[other.Money]]("generic", "box"),                                      // want: TypedField type argument Box[other.Money] cannot be resolved
		schema.TypedField[Money]("missing"),                                                        // want: TypedField SQL type argument is required
	}
	for _, locale := range []string{"en", "fr"} { // want: loops cannot be evaluated
		fields = append(fields, schema.StringField("title_"+locale))
	}
	if translated { // want: conditional assembly cannot be evaluated
		fields = append(fields, schema.StringField("translation"))
	}
	fields = append(fields, auditFields()...) // want: append of a computed slice
	return fields
}

func (Article) Meta() schema.Meta {
	return schema.Meta{
		TableName: tableName(), // want: helper call tableName
	}
}

func (Article) Relations() []schema.Relation {
	return []schema.Relation{}
}
