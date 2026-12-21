package generator

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJSONFieldGeneratesSchemaJSON(t *testing.T) {
	parser := NewASTParser()
	assert.Equal(t, "schema.JSON", parser.mapFieldTypeToGoType("JSON"))
	assert.Equal(t, "[]byte", parser.mapFieldTypeToGoType("Bytes"))

	defs, err := parser.ParseFile("testdata/dsl/supported/models.go")
	require.NoError(t, err)

	writer := NewWriter()
	rendered, err := writer.renderCombined(defs)
	require.NoError(t, err)
	src := string(rendered)

	assert.Regexp(t, `Settings\s+schema\.JSON`, src)
	assert.Regexp(t, `Settings\s+orm\.ModelField\[Author, schema\.JSON\]`, src)
	assert.Regexp(t, `Avatar\s+\[\]byte`, src)
}
