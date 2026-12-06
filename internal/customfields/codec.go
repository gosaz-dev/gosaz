// Package customfields converts schema.TypedField model fields to and from
// their JSON representation.
//
// A type that implements json.Marshaler and json.Unmarshaler controls its own
// JSON form. Otherwise the database form is used: driver.Valuer on output and
// sql.Scanner on input, limited to values that survive a JSON round trip:
// string, bool, int64, float64, time.Time (as an RFC 3339 string) and UTF-8
// []byte (as a string).
package customfields

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"time"
	"unicode/utf8"
)

var (
	jsonMarshalerType   = reflect.TypeFor[json.Marshaler]()
	jsonUnmarshalerType = reflect.TypeFor[json.Unmarshaler]()
	sqlScannerType      = reflect.TypeFor[sql.Scanner]()
	driverValuerType    = reflect.TypeFor[driver.Valuer]()
)

// JSONValue converts a custom model field to its JSON-facing value. JSON
// marshaling takes precedence over database conversion.
func JSONValue(field reflect.Value) (any, error) {
	if !field.IsValid() {
		return nil, nil
	}
	if (field.Kind() == reflect.Pointer || field.Kind() == reflect.Interface) && field.IsNil() {
		return nil, nil
	}

	if marshaler, ok := interfaceFor(field, jsonMarshalerType).(json.Marshaler); ok {
		raw, err := marshaler.MarshalJSON()
		if err != nil {
			return nil, fmt.Errorf("marshal custom field: %w", err)
		}
		if !json.Valid(raw) {
			return nil, errors.New("marshal custom field: invalid JSON")
		}
		return json.RawMessage(append([]byte(nil), raw...)), nil
	}

	valuer, ok := interfaceFor(field, driverValuerType).(driver.Valuer)
	if !ok {
		return nil, fmt.Errorf("custom field %s does not implement driver.Valuer", field.Type())
	}
	value, err := valuer.Value()
	if err != nil {
		return nil, fmt.Errorf("value custom field: %w", err)
	}
	switch value := value.(type) {
	case nil, string, bool, int64, float64:
		return value, nil
	case time.Time:
		return value.Format(time.RFC3339Nano), nil
	case []byte:
		if !utf8.Valid(value) {
			return nil, fmt.Errorf("custom field %s holds binary data; implement json.Marshaler and json.Unmarshaler to choose its JSON form", field.Type())
		}
		return string(value), nil
	default:
		return nil, fmt.Errorf("custom field Value returned unsupported type %T", value)
	}
}

// SetJSONValue assigns a value to a custom model field. A value already of
// the field's Go type (a schema default, for example) is assigned as is. Any
// other value is decoded request JSON: json.Unmarshaler receives it
// re-encoded, otherwise sql.Scanner receives the Go kind JSONValue produced.
func SetJSONValue(field reflect.Value, value any) error {
	if value == nil {
		field.Set(reflect.Zero(field.Type()))
		return nil
	}
	if assignGoValue(field, value) {
		return nil
	}

	valueType := field.Type()
	if valueType.Kind() == reflect.Pointer {
		valueType = valueType.Elem()
	}
	pointerType := reflect.PointerTo(valueType)
	var decoded reflect.Value
	var err error
	switch {
	case pointerType.Implements(jsonUnmarshalerType):
		decoded, err = unmarshalInto(valueType, value)
	case pointerType.Implements(sqlScannerType):
		decoded, err = scanInto(valueType, value)
	default:
		return fmt.Errorf("custom field %s implements neither json.Unmarshaler nor sql.Scanner", field.Type())
	}
	if err != nil {
		return err
	}
	if field.Kind() == reflect.Pointer {
		field.Set(decoded)
	} else {
		field.Set(decoded.Elem())
	}
	return nil
}

// assignGoValue sets field to value when value is a T or *T for a field of
// type T or *T.
func assignGoValue(field reflect.Value, value any) bool {
	rv := reflect.ValueOf(value)
	fieldType := field.Type()
	switch {
	case rv.Type() == fieldType:
		field.Set(rv)
	case fieldType.Kind() == reflect.Pointer && rv.Type() == fieldType.Elem():
		ptr := reflect.New(fieldType.Elem())
		ptr.Elem().Set(rv)
		field.Set(ptr)
	case rv.Kind() == reflect.Pointer && rv.Type().Elem() == fieldType:
		if rv.IsNil() {
			field.Set(reflect.Zero(fieldType))
		} else {
			field.Set(rv.Elem())
		}
	default:
		return false
	}
	return true
}

func unmarshalInto(valueType reflect.Type, value any) (reflect.Value, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return reflect.Value{}, fmt.Errorf("encode custom field value: %w", err)
	}
	target := reflect.New(valueType)
	if err := target.Interface().(json.Unmarshaler).UnmarshalJSON(raw); err != nil {
		return reflect.Value{}, err
	}
	return target, nil
}

// scanInto scans the first candidate source the type accepts into a fresh
// value, so a rejected candidate never leaves a partly written field.
func scanInto(valueType reflect.Type, value any) (reflect.Value, error) {
	candidates, err := scanSources(value)
	if err != nil {
		return reflect.Value{}, err
	}
	var firstErr error
	for _, source := range candidates {
		target := reflect.New(valueType)
		scanErr := target.Interface().(sql.Scanner).Scan(source)
		if scanErr == nil {
			return target, nil
		}
		if firstErr == nil {
			firstErr = scanErr
		}
	}
	return reflect.Value{}, firstErr
}

// scanSources maps a decoded JSON value back to the driver values JSONValue
// may have produced it from, most specific first.
func scanSources(value any) ([]any, error) {
	switch value := value.(type) {
	case string:
		if parsed, err := time.Parse(time.RFC3339Nano, value); err == nil {
			return []any{value, parsed}, nil
		}
		return []any{value}, nil
	case bool:
		return []any{value}, nil
	case float64:
		return numberSources(value), nil
	case json.Number:
		if integer, err := value.Int64(); err == nil {
			return []any{integer, float64(integer)}, nil
		}
		float, err := value.Float64()
		if err != nil {
			return nil, fmt.Errorf("invalid number %q for custom field", value)
		}
		return []any{float}, nil
	default:
		return nil, fmt.Errorf("custom field cannot scan %T; implement json.Unmarshaler to accept it", value)
	}
}

// numberSources offers an integral JSON number as int64 first, because a
// float64 JSON number cannot tell 2 from 2.0.
func numberSources(value float64) []any {
	if value == math.Trunc(value) && value >= math.MinInt64 && value < math.MaxInt64 {
		return []any{int64(value), value}
	}
	return []any{value}
}

func interfaceFor(value reflect.Value, target reflect.Type) any {
	if value.Type().Implements(target) && value.CanInterface() {
		return value.Interface()
	}
	if value.CanAddr() && value.Addr().Type().Implements(target) && value.Addr().CanInterface() {
		return value.Addr().Interface()
	}
	return nil
}
