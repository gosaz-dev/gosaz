package customfields

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/gosaz-dev/gosaz/schema"
)

// binding is a custom schema field resolved to its model struct field.
type binding struct {
	resolved schema.ResolvedField
}

// jsonKey is the key encoding/json uses for the field, or "" when the field
// is not encoded.
func (b binding) jsonKey() string {
	switch b.resolved.JSONName {
	case "-":
		return ""
	case "":
		return b.resolved.GoName
	default:
		return b.resolved.JSONName
	}
}

// bindings lists the schema.TypeCustom fields of a model that resolve to a
// struct field.
func bindings(model any) []binding {
	modelSchema, ok := model.(schema.Schema)
	if !ok {
		return nil
	}
	var result []binding
	for _, field := range schema.FieldsOf(modelSchema) {
		if field.Type != schema.TypeCustom {
			continue
		}
		if resolved, ok := schema.ResolveField(model, field); ok {
			result = append(result, binding{resolved: resolved})
		}
	}
	return result
}

// addressableStruct returns the struct a model value or pointer holds, as an
// addressable value so pointer-receiver codecs can run.
func addressableStruct(model any) (reflect.Value, bool) {
	v := reflect.ValueOf(model)
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return reflect.Value{}, false
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return reflect.Value{}, false
	}
	if !v.CanAddr() {
		addressable := reflect.New(v.Type()).Elem()
		addressable.Set(v)
		v = addressable
	}
	return v, true
}

// EncodeModel returns the JSON-facing form of a model. A model without
// custom fields is returned unchanged; otherwise it is converted to a map in
// which every custom field holds its JSONValue.
func EncodeModel(model any) (any, error) {
	fields := bindings(model)
	if len(fields) == 0 {
		return model, nil
	}
	v, ok := addressableStruct(model)
	if !ok {
		return model, nil
	}
	encoded, err := toJSONMap(v.Addr().Interface(), fields)
	if err != nil {
		return nil, err
	}
	for _, field := range fields {
		key := field.jsonKey()
		if key == "" {
			continue
		}
		fieldValue, err := v.FieldByIndexErr(field.resolved.StructField.Index)
		if err != nil {
			encoded[key] = nil
			continue
		}
		value, err := JSONValue(fieldValue)
		if err != nil {
			return nil, fmt.Errorf("field %s: %w", key, err)
		}
		encoded[key] = value
	}
	return encoded, nil
}

// toJSONMap encodes the model with encoding/json, except its custom fields,
// whose own encoding may fail or differ and is replaced by the caller.
func toJSONMap(model any, fields []binding) (map[string]any, error) {
	raw, err := json.Marshal(model)
	if err != nil {
		// A custom field without a usable JSON form must not break the
		// rest of the object: encode a copy with those fields zeroed.
		raw, err = marshalWithoutCustomFields(model, fields)
		if err != nil {
			return nil, err
		}
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber() // Never round integer primary keys through float64.
	var result map[string]any
	if err := decoder.Decode(&result); err != nil {
		return nil, err
	}
	return result, nil
}

func marshalWithoutCustomFields(model any, fields []binding) ([]byte, error) {
	v, _ := addressableStruct(model)
	clone := reflect.New(v.Type()).Elem()
	clone.Set(v)
	for _, field := range fields {
		if fieldValue, err := clone.FieldByIndexErr(field.resolved.StructField.Index); err == nil && fieldValue.CanSet() {
			fieldValue.Set(reflect.Zero(fieldValue.Type()))
		}
	}
	return json.Marshal(clone.Addr().Interface())
}

// DecodeInto assigns the custom fields present in data to model, which must
// be a pointer to a struct, and returns a copy of data without them so the
// caller can decode the remaining fields generically.
func DecodeInto(model any, data map[string]any) (map[string]any, error) {
	fields := bindings(model)
	if len(fields) == 0 {
		return data, nil
	}
	v, ok := addressableStruct(model)
	if !ok || reflect.ValueOf(model).Kind() != reflect.Pointer {
		return nil, fmt.Errorf("decode custom fields: %T is not a pointer to a struct", model)
	}
	remaining := make(map[string]any, len(data))
	for key, value := range data {
		remaining[key] = value
	}
	for _, field := range fields {
		key, value, present := lookup(remaining, field)
		if !present {
			continue
		}
		delete(remaining, key)
		fieldValue, err := v.FieldByIndexErr(field.resolved.StructField.Index)
		if err != nil {
			return nil, fmt.Errorf("field %s: %w", key, err)
		}
		if err := SetJSONValue(fieldValue, value); err != nil {
			return nil, fmt.Errorf("field %s: %w", key, err)
		}
	}
	return remaining, nil
}

// GoValues returns a copy of data in which every custom field value of the
// model type is decoded to its Go value, ready for an ORM update.
func GoValues(model any, data map[string]any) (map[string]any, error) {
	fields := bindings(model)
	if len(fields) == 0 {
		return data, nil
	}
	result := make(map[string]any, len(data))
	for key, value := range data {
		result[key] = value
	}
	for _, field := range fields {
		key, value, present := lookup(result, field)
		if !present {
			continue
		}
		decoded := reflect.New(field.resolved.StructField.Type).Elem()
		if err := SetJSONValue(decoded, value); err != nil {
			return nil, fmt.Errorf("field %s: %w", key, err)
		}
		result[key] = decoded.Interface()
	}
	return result, nil
}

func lookup(data map[string]any, field binding) (string, any, bool) {
	for _, name := range field.resolved.Names() {
		if value, ok := data[name]; ok {
			return name, value, true
		}
	}
	return "", nil, false
}
