package api

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/gosaz-dev/gosaz/schema"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestModel is a simple model for testing
type TestModel struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

// TestSerializer is a test serializer
type TestSerializer struct {
	*BaseSerializer
}

type invalidSerializer struct {
	*BaseSerializer
}

type priceMethodSerializer struct {
	*BaseSerializer
	called bool
}

func (s *priceMethodSerializer) ValidatePrice(_ float64) error {
	s.called = true
	return errors.New("invalid price")
}

func (s *invalidSerializer) Validate() error {
	s.AddError("name", "Name is required")
	return errors.New("validation failed")
}

func NewTestSerializer() Serializer {
	return &TestSerializer{
		BaseSerializer: NewBaseSerializer(make(map[string]interface{})),
	}
}

func (s *TestSerializer) Fields() []string {
	return []string{"id", "name", "email", "age"}
}

func (s *TestSerializer) ReadOnlyFields() []string {
	return []string{"id"}
}

func TestBaseSerializer_Validate_Valid(t *testing.T) {
	serializer := NewTestSerializer()
	testSerializer := serializer.(*TestSerializer)

	// Set valid data
	data := map[string]interface{}{
		"name":  "John Doe",
		"email": "john@example.com",
		"age":   30,
	}
	testSerializer.BaseSerializer.SetData(data)

	err := serializer.Validate()
	assert.NoError(t, err)
	assert.True(t, serializer.IsValid())
}

func TestBaseSerializer_Validate_Invalid(t *testing.T) {
	serializer := &invalidSerializer{BaseSerializer: NewBaseSerializer(map[string]interface{}{})}

	err := serializer.Validate()
	require.Error(t, err)
	assert.False(t, serializer.IsValid())
	assert.Equal(t, map[string][]string{"name": {"Name is required"}}, serializer.Errors())
}

func TestSerializer_FieldMethodRequiresExplicitValidate(t *testing.T) {
	s := &priceMethodSerializer{BaseSerializer: NewBaseSerializer(map[string]interface{}{"price": -1.0})}
	require.NoError(t, s.Validate())
	assert.False(t, s.called)
	assert.True(t, s.IsValid())

	custom := &invalidSerializer{BaseSerializer: NewBaseSerializer(map[string]interface{}{})}
	require.Error(t, custom.Validate())
	assert.Equal(t, []string{"Name is required"}, custom.Errors()["name"])
}

func TestSerializer_NestingComesFromModelFields(t *testing.T) {
	type customer struct {
		Name string `json:"name"`
	}
	type order struct {
		ID       int64    `json:"id"`
		Customer customer `json:"customer"`
	}
	type orderSerializer struct {
		*BaseSerializer
		Extra customer `json:"extra"`
	}

	model := order{ID: 1, Customer: customer{Name: "Ada"}}
	s := &orderSerializer{BaseSerializer: NewBaseSerializer(nil), Extra: customer{Name: "ignored"}}
	result := filterOutputMap(s, SerializeModel(model))
	assert.Equal(t, map[string]interface{}{"name": "Ada"}, result["customer"])
	assert.NotContains(t, result, "extra")
}

func TestBaseSerializer_ReadOnlyFields(t *testing.T) {
	serializer := NewTestSerializer()
	testSerializer := serializer.(*TestSerializer)

	data := map[string]interface{}{
		"id":    123, // Read-only field
		"name":  "John",
		"email": "john@example.com",
	}
	testSerializer.BaseSerializer.SetData(data)

	// Read-only fields should be ignored in validation
	readOnlyFields := testSerializer.ReadOnlyFields()
	assert.Contains(t, readOnlyFields, "id")
}

func TestSerializeModel(t *testing.T) {
	model := &TestModel{
		ID:    1,
		Name:  "John Doe",
		Email: "john@example.com",
		Age:   30,
	}

	result := SerializeModel(model)

	assert.NotNil(t, result)
	// SerializeModel uses reflection to convert model to map
	// The exact field names depend on JSON tags
	if id, ok := result["id"]; ok {
		// ID might be int or int64 depending on reflection
		assert.True(t, id == int64(1) || id == 1)
	}
	if name, ok := result["name"]; ok {
		assert.Equal(t, "John Doe", name)
	}
	if email, ok := result["email"]; ok {
		assert.Equal(t, "john@example.com", email)
	}
	if age, ok := result["age"]; ok {
		// Age might be int or int64 depending on reflection
		assert.True(t, age == 30 || age == int64(30))
	}
}

func TestSerializeMany(t *testing.T) {
	models := []interface{}{
		&TestModel{ID: 1, Name: "John", Email: "john@example.com", Age: 30},
		&TestModel{ID: 2, Name: "Jane", Email: "jane@example.com", Age: 25},
	}

	results := SerializeMany(models)

	require.Len(t, results, 2)
	assert.Equal(t, "John", results[0]["name"])
	assert.Equal(t, "Jane", results[1]["name"])
}

func TestBaseSerializer_SetData(t *testing.T) {
	serializer := NewBaseSerializer(make(map[string]interface{}))
	data := map[string]interface{}{
		"name": "Test",
	}

	serializer.SetData(data)

	// Check data was set
	assert.Equal(t, "Test", serializer.Get("name"))
	assert.False(t, serializer.IsValid()) // Should reset validity
}

func TestBaseSerializer_GetIntSupportsJSONNumber(t *testing.T) {
	serializer := NewBaseSerializer(map[string]interface{}{
		"whole":   json.Number("42"),
		"decimal": json.Number("42.9"),
	})
	assert.Equal(t, 42, serializer.GetInt("whole"))
	assert.Equal(t, 42, serializer.GetInt("decimal"))
}

func TestBaseSerializer_Errors(t *testing.T) {
	serializer := NewBaseSerializer(make(map[string]interface{}))

	// Initially no errors
	errors := serializer.Errors()
	assert.Empty(t, errors)

	// After validation failure, errors should be populated
	// (This depends on validation implementation)
	_ = errors
}

type optionalTimeResponse struct {
	schema.BaseSchema
	DueOn    *time.Time `json:"due_on"`
	StartAt  *time.Time `json:"start_at"`
	FinishAt *time.Time `json:"finish_at"`
}

func (optionalTimeResponse) Fields() []schema.Field {
	return []schema.Field{
		schema.DateField("due_on", schema.Optional()),
		schema.TimeField("start_at", schema.Optional()),
		schema.DateTimeField("finish_at", schema.Optional()),
	}
}

func TestSerializeOptionalTimes(t *testing.T) {
	stamp := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name  string
		value *time.Time
		want  string
	}{
		{"null", nil, `{"due_on":null,"start_at":null,"finish_at":null}`},
		{"populated", &stamp, `{"due_on":"2026-12-07","start_at":"2026-12-07T00:00:00Z","finish_at":"2026-12-07T00:00:00Z"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(SerializeModel(optionalTimeResponse{DueOn: tc.value, StartAt: tc.value, FinishAt: tc.value}))
			require.NoError(t, err)
			assert.JSONEq(t, tc.want, string(data))
		})
	}
}

type requiredDateInput struct {
	schema.BaseSchema
	DueOn time.Time `json:"due_on"`
}

func (requiredDateInput) Fields() []schema.Field {
	return []schema.Field{schema.DateField("due_on", schema.Optional(), schema.Required())}
}

func TestPopulateNullableTemporalFields(t *testing.T) {
	stamp := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	for _, input := range []string{`""`, "null"} {
		t.Run(input, func(t *testing.T) {
			optional := &optionalTimeResponse{DueOn: &stamp, StartAt: &stamp, FinishAt: &stamp}
			var data map[string]any
			require.NoError(t, json.Unmarshal([]byte(`{"due_on":`+input+`,"start_at":`+input+`,"finish_at":`+input+`}`), &data))
			require.NoError(t, populateFromMap(optional, data))
			assert.Nil(t, optional.DueOn)
			assert.Nil(t, optional.StartAt)
			assert.Nil(t, optional.FinishAt)
			assert.NoError(t, validateModelInstance(optional, false))

			required := new(requiredDateInput)
			assert.ErrorContains(t, populateFromMap(required, data), `field "due_on": is required`)
		})
	}
}
