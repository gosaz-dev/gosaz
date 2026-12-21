package validation

import (
	"testing"

	"github.com/gosaz-dev/gosaz/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateField_RequiredJSONFieldAcceptsEmptyObjectAndArray(t *testing.T) {
	fv := NewFieldValidator(NewValidator())
	field := schema.JSONField("attributes", schema.Required())

	require.NoError(t, fv.ValidateField(field, map[string]interface{}{}))
	require.NoError(t, fv.ValidateField(field, []interface{}{}))
	require.NoError(t, fv.ValidateField(field, schema.JSON("{}")))
	require.NoError(t, fv.ValidateField(field, false))
	require.NoError(t, fv.ValidateField(field, float64(0)))

	require.Error(t, fv.ValidateField(field, nil))
	require.Error(t, fv.ValidateField(field, ""))
	require.Error(t, fv.ValidateField(field, schema.JSON(nil)))
	require.Error(t, fv.ValidateField(field, schema.JSON("   ")))
	require.Error(t, fv.ValidateField(field, []byte{}))
}

func TestIsEmptyValue_SchemaJSON(t *testing.T) {
	assert.True(t, isEmptyValue(schema.JSON(nil)))
	assert.True(t, isEmptyValue(schema.JSON{}))
	assert.False(t, isEmptyValue(schema.JSON("{}")))
}
