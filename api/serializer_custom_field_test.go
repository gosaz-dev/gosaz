package api

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/gosaz-dev/gosaz/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type customValuerText string

func (v customValuerText) Value() (driver.Value, error) {
	return strings.ToUpper(string(v)), nil
}

func (v *customValuerText) Scan(src any) error {
	value, ok := src.(string)
	if !ok {
		return fmt.Errorf("expected string, got %T", src)
	}
	*v = customValuerText("scan:" + value)
	return nil
}

type customJSONText string

func (v customJSONText) Value() (driver.Value, error) { return "valuer:" + string(v), nil }

func (v *customJSONText) Scan(src any) error {
	*v = customJSONText("scan-should-not-run")
	return nil
}

func (v customJSONText) MarshalJSON() ([]byte, error) {
	return json.Marshal("json:" + string(v))
}

func (v *customJSONText) UnmarshalJSON(data []byte) error {
	var decoded string
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*v = customJSONText("unmarshal:" + decoded)
	return nil
}

type customSerializerModel struct {
	schema.BaseSchema
	Valuer customValuerText `json:"valuer" db:"valuer"`
	JSON   customJSONText   `json:"json" db:"json"`
}

func (customSerializerModel) Fields() []schema.Field {
	return []schema.Field{
		schema.TypedField[customValuerText]("valuer", "citext"),
		schema.TypedField[customJSONText]("json", "citext"),
	}
}

func TestCustomFieldSerializerRoundTrip(t *testing.T) {
	input := &customSerializerModel{Valuer: "mixed", JSON: "mixed"}
	encoded, err := json.Marshal(SerializeModel(input))
	require.NoError(t, err)
	assert.JSONEq(t, `{"valuer":"MIXED","json":"json:mixed"}`, string(encoded))

	var request map[string]any
	require.NoError(t, json.Unmarshal([]byte(`{"valuer":"value","json":"value"}`), &request))
	fields := input.Fields()
	out := &customSerializerModel{}
	require.NoError(t, setFieldValue(reflect.ValueOf(&out.Valuer).Elem(), request["valuer"], &fields[0]))
	require.NoError(t, setFieldValue(reflect.ValueOf(&out.JSON).Elem(), request["json"], &fields[1]))
	assert.Equal(t, customValuerText("scan:value"), out.Valuer)
	assert.Equal(t, customJSONText("unmarshal:value"), out.JSON)
}

type customDefaultViewModel struct {
	schema.BaseSchema
	Label customValuerText `json:"label" db:"label"`
}

func (customDefaultViewModel) Fields() []schema.Field {
	return []schema.Field{
		schema.TypedField[customValuerText]("label", "text", schema.Default(customValuerText("preset"))),
	}
}

func TestSchemaDefaultReachesCustomFieldAsGoValue(t *testing.T) {
	data := map[string]interface{}{}
	applySchemaDefaults(&customDefaultViewModel{}, data)
	model := &customDefaultViewModel{}
	require.NoError(t, populateFromMap(model, data))
	assert.Equal(t, customValuerText("preset"), model.Label, "a default is assigned, not scanned")
}

// pointerMarshaled implements json.Marshaler only on its pointer.
type pointerMarshaled string

func (v pointerMarshaled) Value() (driver.Value, error) { return "valuer:" + string(v), nil }
func (v *pointerMarshaled) Scan(any) error              { return nil }
func (v *pointerMarshaled) MarshalJSON() ([]byte, error) {
	return json.Marshal("json:" + string(*v))
}

type EmbeddedCustomFields struct {
	Code pointerMarshaled `json:"code" db:"code"`
}

type embeddingCustomModel struct {
	schema.BaseSchema
	EmbeddedCustomFields
}

func (embeddingCustomModel) Fields() []schema.Field {
	return []schema.Field{schema.TypedField[pointerMarshaled]("code", "text")}
}

func TestSerializeUsesPointerMarshalerOfEmbeddedCustomField(t *testing.T) {
	model := embeddingCustomModel{EmbeddedCustomFields: EmbeddedCustomFields{Code: "x"}}
	for name, input := range map[string]any{"pointer": &model, "value": model} {
		t.Run(name, func(t *testing.T) {
			encoded, err := json.Marshal(SerializeModel(input))
			require.NoError(t, err)
			assert.JSONEq(t, `{"code":"json:x"}`, string(encoded))
		})
	}
}
