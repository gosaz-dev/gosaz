package core

import (
	"encoding/json"
	"testing"

	"github.com/gosaz-dev/gosaz/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testSchema struct {
	schema.BaseSchema
	fields    []schema.Field
	relations []schema.Relation
}

func (s testSchema) Fields() []schema.Field {
	return s.fields
}

func (s testSchema) Relations() []schema.Relation {
	return s.relations
}

func TestBuildFiltersMetadata_RelatedModelForRelationFilters(t *testing.T) {
	s := testSchema{
		fields: []schema.Field{
			{Name: "category_id", Type: schema.TypeForeignKey, Editable: true},
			{Name: "tags", Type: schema.TypeManyToMany, Editable: true},
			{Name: "is_active", Type: schema.TypeBool, Editable: true},
		},
		relations: []schema.Relation{
			{Name: "category", To: "Category", Type: schema.RelationForeignKey},
			{Name: "tags", To: "Tag", Type: schema.RelationManyToMany},
		},
	}

	config := &Config[struct{}]{
		ListFilter: []Field[struct{}]{
			Name[struct{}]("category_id"),
			Name[struct{}]("tags"),
			Name[struct{}]("is_active"),
		},
	}

	filters := buildFiltersMetadata(s, config)
	require.Len(t, filters, 3)

	assert.Equal(t, "Category", filters[0].RelatedModel)
	assert.False(t, filters[0].Multiple)

	assert.Equal(t, "Tag", filters[1].RelatedModel)
	assert.True(t, filters[1].Multiple)

	assert.Empty(t, filters[2].RelatedModel)
	assert.False(t, filters[2].Multiple)
}

type testCustomField struct {
	name string
}

func (f testCustomField) GetName() string                  { return f.name }
func (f testCustomField) GetType() schema.FieldType        { return schema.TypeBytes }
func (f testCustomField) Validate(value interface{}) error { return nil }

func TestBuildFieldsMetadata_UploadSupported(t *testing.T) {
	s := testSchema{
		fields: []schema.Field{
			{Name: "document", CustomField: testCustomField{name: "file"}},
			{Name: "avatar", DBType: "file"},
			{Name: "photo", DBType: "image"},
			{Name: "title", Type: schema.TypeString},
		},
	}

	fieldsMeta, err := buildFieldsMetadata(s)
	require.NoError(t, err)
	require.Len(t, fieldsMeta, 4)

	// File and image fields have upload_supported = false
	for _, idx := range []int{0, 1, 2} {
		require.NotNil(t, fieldsMeta[idx].UploadSupported, "field %s should have UploadSupported", fieldsMeta[idx].Name)
		assert.False(t, *fieldsMeta[idx].UploadSupported, "field %s should have upload_supported = false", fieldsMeta[idx].Name)

		data, err := json.Marshal(fieldsMeta[idx])
		require.NoError(t, err)
		assert.Contains(t, string(data), `"upload_supported":false`)
	}

	// Char field has none (nil in struct, omitted in JSON)
	charField := fieldsMeta[3]
	assert.Nil(t, charField.UploadSupported, "char field should not have UploadSupported")

	charData, err := json.Marshal(charField)
	require.NoError(t, err)
	assert.NotContains(t, string(charData), "upload_supported")
}

type fieldsetTestModel struct {
	schema.BaseSchema
	ID           int64  `db:"id" json:"id"`
	Name         string `db:"name" json:"name"`
	Email        string `db:"email" json:"email"`
	Secret       string `db:"secret" json:"secret"`
	SecretOpOnly string `db:"secret_op_only" json:"secret_op_only"`
	Internal     string `db:"internal" json:"internal"`
	AuditTag     string `db:"audit_tag" json:"audit_tag"`
	OpField      string `db:"op_field" json:"op_field"`
	MetaOpField  string `db:"meta_op_field" json:"meta_op_field"`
}

func (fieldsetTestModel) Meta() schema.Meta {
	return schema.Meta{
		OperationOnlyFields: []string{"meta_op_field"},
	}
}

func (fieldsetTestModel) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("name", schema.Required()),
		schema.StringField("email"),
		schema.StringField("secret", schema.WriteOnly()),
		schema.StringField("secret_op_only", schema.WriteOnly(), schema.OperationOnly()),
		schema.StringField("internal"),
		schema.StringField("audit_tag", schema.Required()),
		schema.StringField("op_field", schema.Required(), schema.OperationOnly()),
		schema.StringField("meta_op_field", schema.Required()),
	}
}

func TestBuildMetadata_Fieldsets(t *testing.T) {
	modelSchema := fieldsetTestModel{}

	tests := []struct {
		name     string
		config   *Config[fieldsetTestModel]
		expected []FieldsetMetadata
	}{
		{
			name:   "no fieldsets configured",
			config: &Config[fieldsetTestModel]{},
		},
		{
			name: "fieldsets serialized in configured order with attributes",
			config: &Config[fieldsetTestModel]{
				Fieldsets: []Fieldset[fieldsetTestModel]{
					NewFieldset[fieldsetTestModel]("Primary", Name[fieldsetTestModel]("name"), Name[fieldsetTestModel]("email")).WithDescription("Main details"),
					NewFieldset[fieldsetTestModel]("Identity", Name[fieldsetTestModel]("id")).WithCollapsed(true),
				},
			},
			expected: []FieldsetMetadata{
				{Name: "Primary", Fields: []string{"name", "email"}, Description: "Main details"},
				{Name: "Identity", Fields: []string{"id"}, Collapsed: true},
			},
		},
		{
			name: "hidden excluded and unknown fields removed while operation-only fields stay in declared fieldsets",
			config: &Config[fieldsetTestModel]{
				Exclude:             []Field[fieldsetTestModel]{Name[fieldsetTestModel]("internal")},
				OperationOnlyFields: []Field[fieldsetTestModel]{Name[fieldsetTestModel]("audit_tag")},
				Fieldsets: []Fieldset[fieldsetTestModel]{
					NewFieldset[fieldsetTestModel](
						"Visible",
						Name[fieldsetTestModel]("name"),
						Name[fieldsetTestModel]("secret"),
						Name[fieldsetTestModel]("secret_op_only"),
						Name[fieldsetTestModel]("internal"),
						Name[fieldsetTestModel]("audit_tag"),
						Name[fieldsetTestModel]("op_field"),
						Name[fieldsetTestModel]("meta_op_field"),
						Name[fieldsetTestModel]("missing"),
						Name[fieldsetTestModel]("email"),
					),
					NewFieldset[fieldsetTestModel]("AllRestricted", Name[fieldsetTestModel]("secret"), Name[fieldsetTestModel]("secret_op_only"), Name[fieldsetTestModel]("internal"), Name[fieldsetTestModel]("missing")),
					NewFieldset[fieldsetTestModel]("Lifecycle", Name[fieldsetTestModel]("audit_tag"), Name[fieldsetTestModel]("op_field"), Name[fieldsetTestModel]("meta_op_field")),
					NewFieldset[fieldsetTestModel]("SecondVisible", Name[fieldsetTestModel]("id")),
				},
			},
			expected: []FieldsetMetadata{
				{Name: "Visible", Fields: []string{"name", "audit_tag", "op_field", "meta_op_field", "email"}},
				{Name: "Lifecycle", Fields: []string{"audit_tag", "op_field", "meta_op_field"}},
				{Name: "SecondVisible", Fields: []string{"id"}},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			meta, err := buildMetadata(modelSchema, tc.config, "fieldset_test_model")
			require.NoError(t, err)
			assert.Equal(t, tc.expected, meta.Fieldsets)

			raw, err := json.Marshal(meta)
			require.NoError(t, err)
			var decoded Metadata
			require.NoError(t, json.Unmarshal(raw, &decoded))
			assert.Equal(t, tc.expected, decoded.Fieldsets)
		})
	}
}

func TestBuildMetadata_OperationOnlyFieldsMarkedReadOnlyAndNotRequired(t *testing.T) {
	meta, err := buildMetadata(fieldsetTestModel{}, &Config[fieldsetTestModel]{
		OperationOnlyFields: []Field[fieldsetTestModel]{Name[fieldsetTestModel]("audit_tag")},
		Fieldsets: []Fieldset[fieldsetTestModel]{
			NewFieldset[fieldsetTestModel]("Order Lifecycle", Name[fieldsetTestModel]("name"), Name[fieldsetTestModel]("audit_tag"), Name[fieldsetTestModel]("op_field"), Name[fieldsetTestModel]("meta_op_field")),
		},
	}, "fieldset_test_model")
	require.NoError(t, err)

	byName := make(map[string]FieldMetadata, len(meta.Fields))
	for _, field := range meta.Fields {
		byName[field.Name] = field
	}

	assert.False(t, byName["name"].ReadOnly)
	assert.True(t, byName["name"].Required)

	for _, fieldName := range []string{"audit_tag", "op_field", "meta_op_field"} {
		field, ok := byName[fieldName]
		require.True(t, ok, "expected field %q in metadata", fieldName)
		assert.True(t, field.ReadOnly, "operation-only field %q must be read-only", fieldName)
		assert.False(t, field.Required, "operation-only field %q must not be required on generic forms", fieldName)
	}

	assert.Equal(t, []FieldsetMetadata{
		{Name: "Order Lifecycle", Fields: []string{"name", "audit_tag", "op_field", "meta_op_field"}},
	}, meta.Fieldsets)
}

func TestBuildMetadata_FormSelectionAndListOptions(t *testing.T) {
	meta, err := buildMetadata(fieldsetTestModel{}, &Config[fieldsetTestModel]{
		Fields:           []Field[fieldsetTestModel]{Name[fieldsetTestModel]("email"), Name[fieldsetTestModel]("name"), Name[fieldsetTestModel]("internal")},
		Exclude:          []Field[fieldsetTestModel]{Name[fieldsetTestModel]("internal")},
		ListDisplay:      []Field[fieldsetTestModel]{Name[fieldsetTestModel]("id"), Name[fieldsetTestModel]("name"), Name[fieldsetTestModel]("internal")},
		ListDisplayLinks: []Field[fieldsetTestModel]{Name[fieldsetTestModel]("name")},
		SortableBy:       []Field[fieldsetTestModel]{Name[fieldsetTestModel]("name"), Name[fieldsetTestModel]("missing")},
		Fieldsets:        []Fieldset[fieldsetTestModel]{NewFieldset[fieldsetTestModel]("Main", Name[fieldsetTestModel]("name"), Name[fieldsetTestModel]("id"), Name[fieldsetTestModel]("internal"))},
	}, "fieldset_test_model")
	require.NoError(t, err)
	var names []string
	for _, field := range meta.Fields {
		names = append(names, field.Name)
	}
	assert.Equal(t, []string{"email", "name"}, names)
	assert.Equal(t, []FieldsetMetadata{{Name: "Main", Fields: []string{"name"}}}, meta.Fieldsets)
	assert.Equal(t, []string{"id", "name", "internal"}, meta.ListDisplay)
	require.Len(t, meta.ListFields, 2)
	assert.Equal(t, "id", meta.ListFields[0].Name)
	assert.Equal(t, "Internal", meta.ListFields[1].Label)
	raw, err := json.Marshal(meta)
	require.NoError(t, err)
	var client struct {
		Links    []string `json:"list_display_links"`
		Sortable []string `json:"sortable_by"`
	}
	require.NoError(t, json.Unmarshal(raw, &client))
	assert.Equal(t, []string{"name"}, client.Links)
	assert.Equal(t, []string{"name"}, client.Sortable)
}

func TestBuildMetadata_EmptyListOptionsDisableLinksAndSorting(t *testing.T) {
	meta, err := buildMetadata(fieldsetTestModel{}, &Config[fieldsetTestModel]{
		ListDisplayLinks: []Field[fieldsetTestModel]{},
		SortableBy:       []Field[fieldsetTestModel]{},
	}, "fieldset_test_model")
	require.NoError(t, err)
	raw, err := json.Marshal(meta)
	require.NoError(t, err)
	assert.Contains(t, string(raw), `"list_display_links":[]`)
	assert.Contains(t, string(raw), `"sortable_by":[]`)
}

func TestBuildMetadata_ConfigureRelationWidgets(t *testing.T) {
	s := testSchema{
		fields: []schema.Field{
			{Name: "owner_id", Type: schema.TypeInt64},
			{Name: "reviewer_id", Type: schema.TypeForeignKey},
			{Name: "subject_id", Type: schema.TypeForeignKey},
			{Name: "title", Type: schema.TypeString},
		},
		relations: []schema.Relation{
			schema.ForeignKeyField("owner", "users"),
			schema.OneToOneField("reviewer_id", "users"),
			schema.ForeignKeyField("subject_id", "subjects"),
		},
	}
	meta, err := buildMetadata(s, &Config[struct{}]{
		RawIDFields:        []Field[struct{}]{Name[struct{}]("owner"), Name[struct{}]("title")},
		AutocompleteFields: []Field[struct{}]{Name[struct{}]("owner_id"), Name[struct{}]("reviewer")},
	}, "tasks")
	require.NoError(t, err)
	assert.Equal(t, "raw_id", meta.Fields[0].Widget)
	assert.Equal(t, "autocomplete", meta.Fields[1].Widget)
	assert.Equal(t, "users", meta.Fields[1].RelatedModel)
	assert.Equal(t, "select", meta.Fields[2].Widget)
	assert.Equal(t, "text", meta.Fields[3].Widget)
}

func TestInferFilterType_DateAndTimeFields(t *testing.T) {
	assert.Equal(t, "date_range", inferFilterType(schema.Field{Name: "created_on", Type: schema.TypeDate}))
	assert.Equal(t, "date_range", inferFilterType(schema.Field{Name: "updated_at", Type: schema.TypeDateTime}))
	assert.Equal(t, "date_range", inferFilterType(schema.Field{Name: "opens_at", Type: schema.TypeTime}))
}

func TestInferFilterType_ChoicesOverrideFieldType(t *testing.T) {
	statusField := schema.StringField("status", schema.ChoicesFromPairsOpts("draft", "Draft", "active", "Active"))
	assert.Equal(t, "choice", inferFilterType(statusField))

	priorityField := schema.Int64Field("priority", schema.ChoicesFromPairsOpts("1", "Low", "2", "High"))
	assert.Equal(t, "choice", inferFilterType(priorityField))
}

func TestInferWidget_LongStringStaysSingleLineText(t *testing.T) {
	slugField := schema.StringField("slug", schema.MaxLength(220))
	assert.Equal(t, "text", inferWidget(slugField))

	subtitleField := schema.StringField("subtitle", schema.MaxLength(500))
	assert.Equal(t, "text", inferWidget(subtitleField))

	bodyField := schema.TextField("body")
	assert.Equal(t, "rich_text", inferWidget(bodyField))
}
