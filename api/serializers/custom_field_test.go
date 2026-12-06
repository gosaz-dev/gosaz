package serializers

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/gosaz-dev/gosaz/schema"
	"github.com/stretchr/testify/require"
)

type typedSerializerCustom string

func (value typedSerializerCustom) Value() (driver.Value, error) {
	return strings.ToUpper(string(value)), nil
}

func (value *typedSerializerCustom) Scan(src interface{}) error {
	text, ok := src.(string)
	if !ok {
		return fmt.Errorf("expected string, got %T", src)
	}
	*value = typedSerializerCustom("scan:" + text)
	return nil
}

type typedSerializerCustomModel struct {
	schema.BaseSchema
	Value typedSerializerCustom `json:"value" db:"value"`
}

func (typedSerializerCustomModel) Fields() []schema.Field {
	return []schema.Field{schema.TypedField[typedSerializerCustom]("value", "citext")}
}

func TestFromSchemaCustomFieldRoundTrip(t *testing.T) {
	serializer := FromSchema[typedSerializerCustomModel](typedSerializerCustomModel{})
	encoded, err := serializer.Serialize(&typedSerializerCustomModel{Value: "mixed"})
	require.NoError(t, err)
	jsonBytes, err := json.Marshal(encoded)
	require.NoError(t, err)
	require.JSONEq(t, `{"value":"MIXED"}`, string(jsonBytes))

	var decoded typedSerializerCustomModel
	require.NoError(t, serializer.Deserialize(map[string]interface{}{"value": "input"}, &decoded))
	require.Equal(t, typedSerializerCustom("scan:input"), decoded.Value)
}

var countedScanCalls int

type countedScan string

func (value countedScan) Value() (driver.Value, error) { return string(value), nil }

func (value *countedScan) Scan(src interface{}) error {
	countedScanCalls++
	*value = countedScan(fmt.Sprint(src))
	return nil
}

type customDefaultModel struct {
	schema.BaseSchema
	Label countedScan `json:"label" db:"label"`
	Tag   countedScan `json:"tag" db:"tag"`
}

func (customDefaultModel) Fields() []schema.Field {
	return []schema.Field{
		schema.TypedField[countedScan]("label", "text"),
		schema.TypedField[countedScan]("tag", "text", schema.Default(countedScan("fallback"))),
	}
}

func TestDeserializeDecodesCustomFieldOnceAndAssignsGoDefaults(t *testing.T) {
	serializer := FromSchema[customDefaultModel](customDefaultModel{})
	countedScanCalls = 0
	var decoded customDefaultModel
	require.NoError(t, serializer.Deserialize(map[string]interface{}{"label": "given"}, &decoded))
	require.Equal(t, countedScan("given"), decoded.Label)
	require.Equal(t, countedScan("fallback"), decoded.Tag)
	require.Equal(t, 1, countedScanCalls, "the request value is decoded once and the default is not decoded")
}
