package api

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"time"

	"github.com/gosaz-dev/gosaz/api/exceptions"
	"github.com/gosaz-dev/gosaz/internal/customfields"
	"github.com/gosaz-dev/gosaz/schema"
)

// customFieldSerializationError carries a custom field encoding error through
// the model map. SerializeModel and NewModelSerializer are public and return
// no error, so the error surfaces when the response map is JSON-encoded.
type customFieldSerializationError struct {
	err error
}

func (value customFieldSerializationError) MarshalJSON() ([]byte, error) {
	return nil, value.err
}

// Serializer is the base interface for all serializers
type Serializer interface {
	// Validate validates the serializer data
	Validate() error
	// ToJSON converts the serializer to JSON
	ToJSON() ([]byte, error)
	// IsValid returns whether the serializer is valid
	IsValid() bool
	// Errors returns validation errors
	Errors() map[string][]string
	// SetData sets the input data for the serializer
	SetData(data map[string]interface{})
	// New creates a new instance of the serializer
	New() Serializer
}

// ComputedFieldSerializer is optionally implemented by serializers that
// attach computed/method fields to serialized model responses.
type ComputedFieldSerializer interface {
	ComputedFieldNames() []string
	ApplyComputedFields(obj interface{}, out map[string]interface{})
}

type computedFieldDef struct {
	name string
	fn   func(obj interface{}) interface{}
}

// BaseSerializer provides common serializer functionality
type BaseSerializer struct {
	valid           bool
	errors          map[string][]string
	data            map[string]interface{}
	initial         map[string]interface{}
	computedFields  []computedFieldDef
	validators      []func(s *BaseSerializer) error
	fieldValidators map[string][]func(value interface{}) error
}

// NewBaseSerializer creates a new base serializer
func NewBaseSerializer(data map[string]interface{}) *BaseSerializer {
	return &BaseSerializer{
		valid:   false,
		errors:  make(map[string][]string),
		data:    data,
		initial: make(map[string]interface{}),
	}
}

// AddComputedField registers a computed field evaluated when serializing a model.
func (s *BaseSerializer) AddComputedField(name string, fn func(obj interface{}) interface{}) *BaseSerializer {
	if name == "" || fn == nil {
		return s
	}
	s.computedFields = append(s.computedFields, computedFieldDef{name: name, fn: fn})
	return s
}

// ComputedFieldNames returns the names of registered computed fields.
func (s *BaseSerializer) ComputedFieldNames() []string {
	if len(s.computedFields) == 0 {
		return nil
	}
	names := make([]string, len(s.computedFields))
	for i, cf := range s.computedFields {
		names[i] = cf.name
	}
	return names
}

// ApplyComputedFields populates out with values from registered computed fields.
func (s *BaseSerializer) ApplyComputedFields(obj interface{}, out map[string]interface{}) {
	if s == nil || out == nil {
		return
	}
	for _, cf := range s.computedFields {
		out[cf.name] = cf.fn(obj)
	}
}

// AddValidator registers a serializer-level validator executed during Validate().
func (s *BaseSerializer) AddValidator(fn func(s *BaseSerializer) error) *BaseSerializer {
	if fn != nil {
		s.validators = append(s.validators, fn)
	}
	return s
}

// AddFieldValidator registers a field-level validator executed during Validate().
func (s *BaseSerializer) AddFieldValidator(field string, fn func(value interface{}) error) *BaseSerializer {
	if field == "" || fn == nil {
		return s
	}
	if s.fieldValidators == nil {
		s.fieldValidators = make(map[string][]func(value interface{}) error)
	}
	s.fieldValidators[field] = append(s.fieldValidators[field], fn)
	return s
}

// Validate validates the serializer (runs registered field and object validators).
func (s *BaseSerializer) Validate() error {
	for field, validators := range s.fieldValidators {
		val := s.data[field]
		for _, fn := range validators {
			if err := fn(val); err != nil {
				s.AddError(field, err.Error())
			}
		}
	}
	for _, fn := range s.validators {
		if err := fn(s); err != nil {
			s.AddError("non_field_errors", err.Error())
		}
	}
	if len(s.errors) > 0 {
		s.valid = false
		return exceptions.NewValidationError(s.errors)
	}
	s.valid = true
	return nil
}

// IsValid returns whether the serializer is valid
func (s *BaseSerializer) IsValid() bool {
	return s.valid
}

// Errors returns validation errors
func (s *BaseSerializer) Errors() map[string][]string {
	return s.errors
}

// AddError adds a validation error
func (s *BaseSerializer) AddError(field, message string) {
	if s.errors == nil {
		s.errors = make(map[string][]string)
	}
	if s.errors[field] == nil {
		s.errors[field] = []string{}
	}
	s.errors[field] = append(s.errors[field], message)
	s.valid = false
}

// Get gets a value from the data
func (s *BaseSerializer) Get(key string) interface{} {
	return s.data[key]
}

// GetString gets a string value
func (s *BaseSerializer) GetString(key string) string {
	if val, ok := s.data[key].(string); ok {
		return val
	}
	return ""
}

// GetInt gets an int value
func (s *BaseSerializer) GetInt(key string) int {
	if val, ok := s.data[key].(float64); ok {
		return int(val)
	}
	if val, ok := s.data[key].(json.Number); ok {
		if parsed, err := val.Int64(); err == nil {
			return int(parsed)
		}
		if parsed, err := val.Float64(); err == nil {
			return int(parsed)
		}
	}
	if val, ok := s.data[key].(int); ok {
		return val
	}
	return 0
}

// GetFloat gets a numeric value, including a JSON number from an HTTP request.
func (s *BaseSerializer) GetFloat(key string) float64 {
	switch value := s.data[key].(type) {
	case float64:
		return value
	case float32:
		return float64(value)
	case json.Number:
		parsed, err := value.Float64()
		if err == nil {
			return parsed
		}
	case int:
		return float64(value)
	case int64:
		return float64(value)
	}
	return 0
}

// GetBool gets a bool value
func (s *BaseSerializer) GetBool(key string) bool {
	if val, ok := s.data[key].(bool); ok {
		return val
	}
	return false
}

// GetTime gets a time value
func (s *BaseSerializer) GetTime(key string) (time.Time, error) {
	if val, ok := s.data[key].(string); ok {
		return time.Parse(time.RFC3339, val)
	}
	return time.Time{}, nil
}

// Set sets a value in the data
func (s *BaseSerializer) Set(key string, value interface{}) {
	if s.data == nil {
		s.data = make(map[string]interface{})
	}
	s.data[key] = value
}

// SetData sets the entire data map
func (s *BaseSerializer) SetData(data map[string]interface{}) {
	s.data = data
}

// ToJSON converts the serializer to JSON
func (s *BaseSerializer) ToJSON() ([]byte, error) {
	return json.Marshal(s.data)
}

// New creates a new base serializer preserving registered computed fields and validators.
func (s *BaseSerializer) New() Serializer {
	clone := NewBaseSerializer(nil)
	if len(s.computedFields) > 0 {
		clone.computedFields = append([]computedFieldDef(nil), s.computedFields...)
	}
	if len(s.validators) > 0 {
		clone.validators = append([]func(s *BaseSerializer) error(nil), s.validators...)
	}
	if len(s.fieldValidators) > 0 {
		clone.fieldValidators = make(map[string][]func(value interface{}) error, len(s.fieldValidators))
		for k, v := range s.fieldValidators {
			clone.fieldValidators[k] = append([]func(value interface{}) error(nil), v...)
		}
	}
	return clone
}

// ModelSerializer is a serializer for models
type ModelSerializer struct {
	*BaseSerializer
	model interface{}
}

// NewModelSerializer creates a new model serializer
func NewModelSerializer(model interface{}) *ModelSerializer {
	data := modelToMap(model)
	return &ModelSerializer{
		BaseSerializer: NewBaseSerializer(data),
		model:          model,
	}
}

// modelToMap converts a model struct to a map
func modelToMap(model interface{}) map[string]interface{} {
	return modelToMapWithTypes(model, schemaFieldsForJSON(model))
}

// modelToMapWithTypes converts a model struct to a map using schema field
// types where their wire representation differs from Go's default encoding.
func modelToMapWithTypes(model interface{}, schemaFields map[string]schema.Field) map[string]interface{} {
	v := reflect.ValueOf(model)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return make(map[string]interface{})
	}
	if !v.CanAddr() {
		// Copy a struct passed by value so pointer-receiver marshalers of
		// its custom fields can run.
		addressable := reflect.New(v.Type()).Elem()
		addressable.Set(v)
		v = addressable
	}
	return structToMap(v, model, schemaFields)
}

// structToMap walks an addressable struct value. Embedded structs are walked
// as reflect values, not through Interface(), so their fields stay
// addressable.
func structToMap(v reflect.Value, model interface{}, schemaFields map[string]schema.Field) map[string]interface{} {
	result := make(map[string]interface{})
	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i)

		// Skip unexported fields
		if !value.CanInterface() {
			continue
		}

		if field.Anonymous {
			anonVal := value
			if anonVal.Kind() == reflect.Ptr && !anonVal.IsNil() {
				anonVal = anonVal.Elem()
			}
			if anonVal.Kind() == reflect.Struct {
				embeddedMap := structToMap(anonVal, anonVal.Interface(), schemaFields)
				for k, v := range embeddedMap {
					result[k] = v
				}
			}
			continue
		}

		// Get JSON tag or use field name
		jsonTag := field.Tag.Get("json")
		if jsonTag == "" || jsonTag == "-" {
			continue
		}

		tagParts := strings.Split(jsonTag, ",")
		key := tagParts[0]
		if key == "" {
			key = field.Name
		}
		fieldSchema := schemaFields[key]
		if fieldSchema.Type == schema.TypeCustom {
			customValue, err := customfields.JSONValue(value)
			if err != nil {
				result[key] = customFieldSerializationError{err: err}
			} else {
				result[key] = customValue
			}
			continue
		}

		// Handle different types
		switch value.Kind() {
		case reflect.String:
			result[key] = value.String()
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			result[key] = value.Int()
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			result[key] = value.Uint()
		case reflect.Float32, reflect.Float64:
			result[key] = value.Float()
		case reflect.Bool:
			result[key] = value.Bool()
		case reflect.Struct:
			if value.Type() == reflect.TypeOf(time.Time{}) {
				if timeVal, ok := value.Interface().(time.Time); ok {
					result[key] = formatSchemaTime(timeVal, fieldSchema.Type)
				}
			} else {
				result[key] = modelToMap(value.Interface())
			}
		case reflect.Ptr:
			if timeVal, ok := value.Interface().(*time.Time); ok {
				if timeVal != nil {
					result[key] = formatSchemaTime(*timeVal, fieldSchema.Type)
				} else {
					switch fieldSchema.Type {
					case schema.TypeDate, schema.TypeTime, schema.TypeDateTime:
						result[key] = nil
					}
				}
			} else if !value.IsNil() {
				elem := value.Elem()
				switch elem.Kind() {
				case reflect.Struct:
					result[key] = modelToMap(elem.Interface())
				case reflect.String:
					result[key] = elem.String()
				case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
					result[key] = elem.Int()
				case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
					result[key] = elem.Uint()
				case reflect.Float32, reflect.Float64:
					result[key] = elem.Float()
				case reflect.Bool:
					result[key] = elem.Bool()
				default:
					result[key] = elem.Interface()
				}
			} else if !hasJSONTagOption(tagParts[1:], "omitempty") {
				result[key] = nil
			}
		case reflect.Slice, reflect.Array:
			if fieldSchema.Type == schema.TypeJSON {
				switch raw := value.Interface().(type) {
				case schema.JSON:
					trimmed := bytes.TrimSpace(raw)
					if len(trimmed) == 0 {
						result[key] = nil
						break
					}
					if json.Valid(trimmed) {
						result[key] = json.RawMessage(raw)
						break
					}
					result[key] = raw
					break
				case []byte:
					if json.Valid(raw) {
						result[key] = json.RawMessage(raw)
						break
					}
				}
				if _, set := result[key]; set {
					break
				}
			}
			if nested, ok := nestedModelSlice(value); ok {
				result[key] = nested
			} else {
				result[key] = value.Interface()
			}
		default:
			result[key] = value.Interface()
		}
	}

	return applyResponseVisibility(model, result)
}

func hasJSONTagOption(options []string, target string) bool {
	for _, opt := range options {
		if opt == target {
			return true
		}
	}
	return false
}

func nestedModelSlice(value reflect.Value) ([]map[string]interface{}, bool) {
	element := value.Type().Elem()
	if element.Kind() == reflect.Ptr {
		element = element.Elem()
	}
	if element.Kind() != reflect.Struct || element == reflect.TypeOf(time.Time{}) {
		return nil, false
	}
	items := make([]map[string]interface{}, 0, value.Len())
	for i := 0; i < value.Len(); i++ {
		item := value.Index(i)
		if item.Kind() == reflect.Ptr && item.IsNil() {
			items = append(items, nil)
			continue
		}
		items = append(items, modelToMap(item.Interface()))
	}
	return items, true
}

func formatSchemaTime(value time.Time, fieldType schema.FieldType) string {
	switch fieldType {
	case schema.TypeDate:
		return value.Format("2006-01-02")
	default:
		return value.Format(time.RFC3339)
	}
}

// schemaFieldsForJSON maps response keys to fields whose schema changes their
// JSON representation. Field resolution also considers db tags.
func schemaFieldsForJSON(model interface{}) map[string]schema.Field {
	var s schema.Schema
	if v, ok := model.(schema.Schema); ok {
		s = v
	} else {
		// Handle a non-pointer model whose pointer implements schema.Schema.
		v := reflect.ValueOf(model)
		if v.IsValid() && v.Kind() != reflect.Ptr {
			ptr := reflect.New(v.Type())
			ptr.Elem().Set(v)
			if ps, ok := ptr.Interface().(schema.Schema); ok {
				s = ps
			}
		}
	}
	if s == nil {
		return nil
	}

	out := make(map[string]schema.Field)
	for _, field := range schema.FieldsOf(s) {
		switch field.Type {
		case schema.TypeJSON, schema.TypeCustom, schema.TypeDate, schema.TypeTime, schema.TypeDateTime:
		default:
			continue
		}
		if resolved, ok := schema.ResolveField(model, field); ok {
			name := resolved.JSONName
			if name == "" {
				name = resolved.GoName
			}
			if name != "" && name != "-" {
				out[name] = field
			}
		}
	}
	return out
}

// SerializeModel serializes a model to a map
func SerializeModel(model interface{}) map[string]interface{} {
	return modelToMap(model)
}

// SerializeMany serializes multiple models
func SerializeMany(models interface{}) []map[string]interface{} {
	result := []map[string]interface{}{}
	v := reflect.ValueOf(models)

	if v.Kind() == reflect.Slice || v.Kind() == reflect.Array {
		for i := 0; i < v.Len(); i++ {
			result = append(result, modelToMap(v.Index(i).Interface()))
		}
	}

	return result
}
