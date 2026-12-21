package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/gosaz-dev/gosaz/schema"
)

// buildMetadata builds metadata from schema and config
func buildMetadata[T any](s schema.Schema, config *Config[T], name string) (*Metadata, error) {
	meta := s.Meta()

	// Build fields metadata
	fieldsMetadata, err := buildFieldsMetadata(s)
	if err != nil {
		return nil, err
	}
	markConfiguredReadOnly(fieldsMetadata, Paths(config.ReadOnlyFields))
	markOperationOnlyReadOnly(fieldsMetadata, s, config)

	// Build relations metadata
	relationsMetadata := buildRelationsMetadata(s, config)
	configureRelationWidgets(fieldsMetadata, relationsMetadata, Paths(config.RawIDFields), Paths(config.AutocompleteFields))

	// Build actions metadata
	actionsMetadata := buildActionsMetadata(config)

	// Build filters metadata
	filtersMetadata := buildFiltersMetadata(s, config)

	// Build fieldsets metadata
	formFields := selectFormFields(fieldsMetadata, Paths(config.Fields), Paths(config.Exclude))
	fieldsetsMetadata := buildFieldsetsMetadata(s, config, formFields)

	// Determine list display
	display := Paths(config.ListDisplay)
	if len(display) == 0 {
		display = inferListDisplay(fieldsMetadata)
	}

	var links []string
	if config.ListDisplayLinks != nil {
		// Keep configured links by name so a saved view can reorder its columns.
		links = nonNilPaths(config.ListDisplayLinks)
	}

	// Determine search fields
	searchFields := Paths(config.SearchFields)
	if len(searchFields) == 0 {
		searchFields = inferSearchFields(fieldsMetadata)
	}

	group := config.Group
	if group == "" {
		var zero T
		group = defaultGroupForType(reflect.TypeOf(zero))
	}

	sortable := append([]string{}, slices.Sorted(maps.Keys(orderableFields(s, config.SortableBy)))...)

	// Build metadata
	metadata := &Metadata{
		ContractVersion:   AdminContractVersion,
		Name:              name,
		VerboseName:       getOrDefault(config.VerboseName, meta.VerboseName, name),
		VerboseNamePlural: getOrDefault(config.VerboseNamePlural, meta.VerboseNamePlural, name+"s"),
		Description:       config.Description,
		Icon:              getOrDefault(config.Icon, "", "file"),
		Group:             group,
		Fields:            formFields,
		ListFields:        additionalListFields(fieldsMetadata, formFields, display),
		Fieldsets:         fieldsetsMetadata,
		Relations:         relationsMetadata,
		Permissions:       PermissionMetadata{}, // Set by GetMetadata based on user
		Actions:           actionsMetadata,
		Filters:           filtersMetadata,
		ListDisplay:       display,
		ListDisplayLinks:  links,
		SortableBy:        sortable,
		ListFilter:        nonNilPaths(config.ListFilter),
		SearchFields:      searchFields,
		Ordering:          nonNilPaths(config.Ordering),
		Pagination: PaginationConfig{
			PageSize:    config.ListPerPage,
			MaxPageSize: config.ListMaxShowAll,
		},
		UIOverrides: config.UIOverrides,
	}

	return metadata, nil
}

// selectFormFields applies the static field allowlist and exclusions.
func selectFormFields(fields []FieldMetadata, included, excluded []string) []FieldMetadata {
	if len(included) == 0 && len(excluded) == 0 {
		return fields
	}
	result := make([]FieldMetadata, 0, len(fields))
	if len(included) == 0 {
		for _, field := range fields {
			if !slices.Contains(excluded, field.Name) {
				result = append(result, field)
			}
		}
		return result
	}

	byName := make(map[string]FieldMetadata, len(fields))
	for _, field := range fields {
		byName[field.Name] = field
	}
	for _, name := range included {
		if field, ok := byName[name]; ok && !slices.Contains(excluded, name) {
			result = append(result, field)
			delete(byName, name)
		}
	}
	return result
}

// additionalListFields preserves column labels and types for display fields
// omitted from the form.
func additionalListFields(fields, formFields []FieldMetadata, display []string) []FieldMetadata {
	if len(fields) == len(formFields) {
		return nil
	}
	inForm := make(map[string]bool, len(formFields))
	for _, field := range formFields {
		inForm[field.Name] = true
	}
	var result []FieldMetadata
	for _, field := range fields {
		if !inForm[field.Name] && slices.Contains(display, field.Name) {
			result = append(result, field)
		}
	}
	return result
}

// configureRelationWidgets accepts the schema relation name or the FK column
// name, including for schemas that describe the column as a plain integer.
func configureRelationWidgets(fields []FieldMetadata, relations []RelationMetadata, rawIDs, autocomplete []string) {
	if len(rawIDs) == 0 && len(autocomplete) == 0 {
		return
	}
	relationName := func(name string) string {
		return strings.TrimSuffix(strings.ToLower(name), "_id")
	}
	for i := range fields {
		field := &fields[i]
		name := relationName(field.Name)
		isConfigured := func(names []string) bool {
			return slices.ContainsFunc(names, func(configured string) bool {
				return relationName(configured) == name
			})
		}
		raw, suggest := isConfigured(rawIDs), isConfigured(autocomplete)
		if !raw && !suggest {
			continue
		}
		for _, relation := range relations {
			if relationName(relation.Name) != name {
				continue
			}
			switch strings.ToLower(relation.Type) {
			case "foreign_key", "foreignkey", "one_to_one", "onetoone":
				if raw {
					field.Widget = "raw_id"
				} else {
					field.Widget = "autocomplete"
				}
				field.RelatedModel = relation.RelatedModel
			case "many_to_many", "manytomany":
				if suggest && strings.EqualFold(field.Type, schema.TypeManyToMany.String()) {
					field.Widget = "autocomplete"
					field.RelatedModel = relation.RelatedModel
				}
			}
			break
		}
	}
}

// staticDefault returns a field's Default for the create form to prefill.
// A callable default (such as time.Now) is evaluated per instance on the
// server and cannot be JSON-encoded, so it is reported as no default.
func staticDefault(def interface{}) interface{} {
	// A database function default (now(), gen_random_uuid(), ...) is not a
	// value the form can prefill; the database fills the column.
	if def == nil || reflect.ValueOf(def).Kind() == reflect.Func || schema.IsDatabaseFunctionDefault(def) {
		return nil
	}
	return def
}

func staticDefaultForField(field schema.Field) interface{} {
	def := staticDefault(field.Default)
	if def == nil || field.Type != schema.TypeJSON {
		return def
	}
	switch raw := def.(type) {
	case schema.JSON:
		if trimmed := bytes.TrimSpace(raw); len(trimmed) > 0 && json.Valid(trimmed) {
			return json.RawMessage(trimmed)
		}
	case []byte:
		if trimmed := bytes.TrimSpace(raw); len(trimmed) > 0 && json.Valid(trimmed) {
			return json.RawMessage(trimmed)
		}
	case string:
		if trimmed := bytes.TrimSpace([]byte(raw)); len(trimmed) > 0 && json.Valid(trimmed) {
			return json.RawMessage(trimmed)
		}
	}
	return def
}

// buildFieldsMetadata builds field metadata from schema fields
func buildFieldsMetadata(s schema.Schema) ([]FieldMetadata, error) {
	fields := schema.FieldsOf(s)
	result := make([]FieldMetadata, 0, len(fields))

	for _, field := range fields {
		fieldType := field.Type.String()
		if field.CustomField != nil && field.CustomField.GetName() != "" {
			fieldType = field.CustomField.GetName()
		} else if strings.EqualFold(field.DBType, "file") || strings.EqualFold(field.DBType, "image") {
			fieldType = strings.ToLower(field.DBType)
		}

		fieldMeta := FieldMetadata{
			Name:         field.Name,
			Type:         fieldType,
			Label:        getOrDefault(field.VerboseName, "", humanizeFieldLabel(field.Name)),
			HelpText:     field.HelpText,
			Required:     field.Required && !isAutoManaged(field),
			ReadOnly:     !field.Editable || isAutoManaged(field), // Auto-managed fields or non-editable fields are read-only
			Widget:       inferWidget(field),
			DefaultValue: staticDefaultForField(field),
			HasDefault:   field.Default != nil,
			Unique:       field.Unique,
		}

		if strings.EqualFold(fieldMeta.Type, "file") || strings.EqualFold(fieldMeta.Type, "image") {
			uploadSupported := false
			fieldMeta.UploadSupported = &uploadSupported
		}

		// Add field-specific metadata
		switch field.Type {
		case schema.TypeString, schema.TypeEmail:
			if field.MaxLength != nil && *field.MaxLength > 0 {
				fieldMeta.MaxLength = *field.MaxLength
			}
			if field.MinLength != nil && *field.MinLength > 0 {
				fieldMeta.MinLength = *field.MinLength
			}

		case schema.TypeInt64, schema.TypeInt32, schema.TypeFloat64:
			// Could add min/max values if schema supports it

		case schema.TypeBytes: // TypeFile/Image not in exported constants? Checked field.go, TypeBytes exists. Use loose match or check Schema
			// Could add accept, maxSize if schema supports it
		}

		// Add choices if available
		if len(field.Choices) > 0 {
			fieldMeta.Choices = make([]Choice, len(field.Choices))
			for i, choice := range field.Choices {
				fieldMeta.Choices[i] = Choice{
					Value: choice.Value,
					Label: choice.Label,
				}
			}
		}

		// Add validators
		fieldMeta.Validators = buildValidatorsMetadata(field)

		result = append(result, fieldMeta)
	}

	return result, nil
}

// buildFieldsetsMetadata resolves configured static fieldsets, filtering
// out hidden, excluded, and unknown field names and dropping any fieldset
// that ends up empty. Operation-only fields remain in their declared
// fieldsets and are marked read-only in field metadata.
func buildFieldsetsMetadata[T any](
	s schema.Schema,
	config *Config[T],
	fields []FieldMetadata,
) []FieldsetMetadata {
	if config == nil || len(config.Fieldsets) == 0 {
		return nil
	}
	configured := config.Fieldsets

	visibleFields := make(map[string]bool, len(fields))
	for _, f := range fields {
		visibleFields[f.Name] = true
	}

	disallowed := buildDisallowedFieldsetNames(s, config)

	result := make([]FieldsetMetadata, 0, len(configured))
	for _, fs := range configured {
		filtered := make([]string, 0, len(fs.Fields))
		for _, name := range Paths(fs.Fields) {
			if !visibleFields[name] || disallowed[strings.ToLower(name)] {
				continue
			}
			filtered = append(filtered, name)
		}
		if len(filtered) == 0 {
			continue
		}
		result = append(result, FieldsetMetadata{
			Name:        fs.Name,
			Fields:      filtered,
			Collapsed:   fs.Collapsed,
			Description: fs.Description,
		})
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

func buildDisallowedFieldsetNames[T any](s schema.Schema, config *Config[T]) map[string]bool {
	disallowed := make(map[string]bool)
	addNames := func(names ...string) {
		for _, name := range names {
			if trimmed := strings.TrimSpace(name); trimmed != "" {
				disallowed[strings.ToLower(trimmed)] = true
			}
		}
	}

	if config != nil {
		addNames(Paths(config.Exclude)...)
	}

	if s != nil {
		for _, field := range schema.FieldsOf(s) {
			if !field.Serialize {
				addNames(field.Name, field.DBColumn)
			}
		}
		addNames(schema.NonSerializableFieldNames(s)...)
	}

	var zero T
	addNames(schema.NonSerializableFieldNames(&zero)...)

	return disallowed
}

// markOperationOnlyReadOnly marks schema-level and config-level operation-only
// fields as read-only and non-required in form metadata so they render inside
// their declared fieldsets without being submitted on generic CRUD edits.
func markOperationOnlyReadOnly[T any](fields []FieldMetadata, s schema.Schema, config *Config[T]) {
	opOnly := make(map[string]bool)
	addNames := func(names ...string) {
		for _, name := range names {
			if trimmed := strings.TrimSpace(name); trimmed != "" {
				opOnly[strings.ToLower(trimmed)] = true
			}
		}
	}

	if config != nil {
		addNames(Paths(config.OperationOnlyFields)...)
	}

	dbColumns := make(map[string]string)
	if s != nil {
		addNames(s.Meta().OperationOnlyFields...)
		for _, field := range schema.FieldsOf(s) {
			if field.DBColumn != "" {
				dbColumns[strings.ToLower(field.Name)] = strings.ToLower(field.DBColumn)
			}
			if field.OperationOnly {
				addNames(field.Name, field.DBColumn)
			}
		}
		addNames(schema.OperationOnlyFieldNames(s)...)
	}

	var zero T
	addNames(schema.OperationOnlyFieldNames(&zero)...)

	if len(opOnly) == 0 {
		return
	}

	for i := range fields {
		lowerName := strings.ToLower(fields[i].Name)
		if opOnly[lowerName] || (dbColumns[lowerName] != "" && opOnly[dbColumns[lowerName]]) {
			fields[i].ReadOnly = true
			fields[i].Required = false
		}
	}
}

// markConfiguredReadOnly flags the admin's ReadOnlyFields as read-only in the
// metadata. The write path already drops these fields (see writableFields);
// without this the UI renders them as editable and silently discards edits.
// Read-only fields are never submitted by the form, so they are not required.
func markConfiguredReadOnly(fields []FieldMetadata, readOnly []string) {
	if len(readOnly) == 0 {
		return
	}
	names := make(map[string]bool, len(readOnly))
	for _, name := range readOnly {
		names[name] = true
	}
	for i := range fields {
		if names[fields[i].Name] {
			fields[i].ReadOnly = true
			fields[i].Required = false
		}
	}
}

// isAutoManaged reports whether the database/ORM owns this field's value.
func isAutoManaged(f schema.Field) bool {
	return f.AutoNow || f.AutoNowAdd || f.Generated || (f.PrimaryKey && f.AutoIncrement)
}

// buildRelationsMetadata builds relation metadata from schema relations
func buildRelationsMetadata[T any](s schema.Schema, config *Config[T]) []RelationMetadata {
	relations := s.Relations()
	result := make([]RelationMetadata, 0, len(relations))
	inlineConfigs := map[string]InlineRelationConfig{}
	if config != nil && config.InlineRelations != nil {
		inlineConfigs = config.InlineRelations
	}
	usedInline := map[string]struct{}{}

	for _, rel := range relations {
		relMeta := RelationMetadata{
			Name:         rel.Name,
			Type:         rel.Type.String(),
			RelatedModel: rel.To,
			RelatedField: rel.RelatedName,
			OnDelete:     string(rel.OnDelete),
			Through:      rel.Through,
			Label:        getOrDefault("", "", rel.Name), // Relation struct has no VerboseName
		}
		if inlineConfig, ok := inlineConfigs[rel.Name]; ok {
			relMeta.Inline = &inlineConfig
			if inlineConfig.Type != "" {
				relMeta.Type = inlineConfig.Type
			}
			if inlineConfig.Label != "" {
				relMeta.Label = inlineConfig.Label
			}
			if inlineConfig.RelatedModel != "" {
				relMeta.RelatedModel = inlineConfig.RelatedModel
			}
			if inlineConfig.RelatedField != "" {
				relMeta.RelatedField = inlineConfig.RelatedField
			}
			usedInline[rel.Name] = struct{}{}
		}
		result = append(result, relMeta)
	}

	for name, inlineConfig := range inlineConfigs {
		if _, ok := usedInline[name]; ok {
			continue
		}
		relMeta := RelationMetadata{
			Name:         name,
			Type:         inlineConfig.Type,
			RelatedModel: inlineConfig.RelatedModel,
			RelatedField: inlineConfig.RelatedField,
			Label:        getOrDefault(inlineConfig.Label, "", name),
			Inline:       &inlineConfig,
		}
		result = append(result, relMeta)
	}

	return result
}

// buildActionsMetadata builds action metadata from config
func buildActionsMetadata[T any](config *Config[T]) []ActionMetadata {
	if len(config.Actions) == 0 {
		return []ActionMetadata{}
	}

	result := make([]ActionMetadata, len(config.Actions))
	for i, action := range config.Actions {
		result[i] = ActionMetadata{
			Name:         action.Name,
			Label:        action.Label,
			Description:  action.Description,
			Confirmation: action.Confirmation,
			Permissions:  action.Permissions,
			Dangerous:    action.Dangerous,
			Icon:         action.Icon,
			UIComponent:  action.UIComponent,
		}
	}
	return result
}

// buildFiltersMetadata builds filter metadata from schema and config
func buildFiltersMetadata[T any](s schema.Schema, config *Config[T]) []FilterMetadata {
	if len(config.ListFilter) == 0 {
		return []FilterMetadata{}
	}

	fields := schema.FieldsOf(s)
	relations := s.Relations()
	fieldMap := make(map[string]schema.Field)
	for _, field := range fields {
		fieldMap[field.Name] = field
	}

	result := make([]FilterMetadata, 0, len(config.ListFilter))
	for _, filterName := range Paths(config.ListFilter) {
		field, ok := fieldMap[filterName]
		if !ok {
			continue
		}

		filterMeta := FilterMetadata{
			Name:  filterName,
			Type:  inferFilterType(field),
			Label: getOrDefault(field.VerboseName, "", humanizeFieldLabel(field.Name)),
		}

		// Add choices for choice fields
		if len(field.Choices) > 0 {
			filterMeta.Choices = make([]Choice, len(field.Choices))
			for i, choice := range field.Choices {
				filterMeta.Choices[i] = Choice{
					Value: choice.Value,
					Label: choice.Label,
				}
			}
		}

		// Add related model for relations
		if field.Type == schema.TypeForeignKey || field.Type == schema.TypeManyToMany {
			filterMeta.RelatedModel = findRelatedModelForFilter(filterName, relations)
			filterMeta.Multiple = field.Type == schema.TypeManyToMany
		}

		result = append(result, filterMeta)
	}

	return result
}

func findRelatedModelForFilter(filterName string, relations []schema.Relation) string {
	if filterName == "" || len(relations) == 0 {
		return ""
	}

	baseName := strings.TrimSuffix(filterName, "_id")
	for _, rel := range relations {
		if rel.Name == filterName || rel.Name == baseName {
			return rel.To
		}
	}
	return ""
}

// buildValidatorsMetadata builds validator metadata from field
func buildValidatorsMetadata(field schema.Field) []ValidatorMetadata {
	// For now, just basic validators
	validators := []ValidatorMetadata{}

	if field.Required {
		validators = append(validators, ValidatorMetadata{
			Name:    "required",
			Message: "This field is required",
		})
	}

	if field.MaxLength != nil && *field.MaxLength > 0 {
		validators = append(validators, ValidatorMetadata{
			Name:    "max_length",
			Message: fmt.Sprintf("Maximum length is %d", *field.MaxLength),
			Params:  map[string]interface{}{"max": *field.MaxLength},
		})
	}

	if field.MinLength != nil && *field.MinLength > 0 {
		validators = append(validators, ValidatorMetadata{
			Name:    "min_length",
			Message: fmt.Sprintf("Minimum length is %d", *field.MinLength),
			Params:  map[string]interface{}{"min": *field.MinLength},
		})
	}

	return validators
}

// inferWidget infers the widget type from field type
func inferWidget(field schema.Field) string {
	switch field.Type {
	case schema.TypeString:
		return "text"
	case schema.TypeCustom:
		return "text"
	case schema.TypeText:
		return "rich_text"
	case schema.TypeEmail:
		return "email"
	case schema.TypeBytes: // Password might be bytes or string? Assuming string for now
		return "password"
	case schema.TypeInt64, schema.TypeInt32:
		return "number"
	case schema.TypeFloat64:
		return "number"
	case schema.TypeBool:
		return "checkbox"
	case schema.TypeDate:
		return "date"
	// TimeField is a timestamp column like DateTimeField.
	case schema.TypeDateTime, schema.TypeTime:
		return "datetime"
	case schema.TypeForeignKey:
		return "select"
	case schema.TypeManyToMany:
		return "multi_select"
	default:
		return "text"
	}
}

// inferFilterType infers the filter type from field type
func inferFilterType(field schema.Field) string {
	if len(field.Choices) > 0 {
		return "choice"
	}
	switch field.Type {
	case schema.TypeString, schema.TypeText, schema.TypeEmail, schema.TypeCustom:
		return "text"
	case schema.TypeInt64, schema.TypeInt32, schema.TypeFloat64:
		return "number"
	case schema.TypeBool:
		return "boolean"
	case schema.TypeDate, schema.TypeDateTime, schema.TypeTime:
		return "date_range"
	case schema.TypeForeignKey:
		return "relation"
	case schema.TypeManyToMany:
		return "relation"
	default:
		return "text"
	}
}

// inferListDisplay infers which fields to display in list view
func inferListDisplay(fields []FieldMetadata) []string {
	result := []string{}

	for _, field := range fields {
		// Show up to 5 fields
		if len(result) >= 5 {
			break
		}

		// Skip large text fields and files
		if field.Type == "text" || field.Type == "file" || field.Type == "image" {
			continue
		}

		// Skip readonly technical fields
		if field.ReadOnly && (strings.HasSuffix(field.Name, "_at") || strings.HasSuffix(field.Name, "_by")) {
			continue
		}

		result = append(result, listDisplayFieldName(field))
	}

	// Always show at least ID if nothing else
	if len(result) == 0 {
		result = append(result, "id")
	}

	return result
}

func listDisplayFieldName(field FieldMetadata) string {
	if field.Name != "" {
		return field.Name
	}
	return field.Label
}

// inferSearchFields infers which fields to use for search
func inferSearchFields(fields []FieldMetadata) []string {
	result := []string{}

	for _, field := range fields {
		// Only include string/text fields
		if field.Type == "string" || field.Type == "text" || field.Type == "email" {
			result = append(result, field.Name)
		}
	}

	return result
}

// getOrDefault returns the first non-empty string
func getOrDefault(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func humanizeFieldLabel(name string) string {
	if name == "" {
		return ""
	}

	parts := strings.FieldsFunc(name, func(r rune) bool {
		return r == '_' || r == '-'
	})
	if len(parts) == 0 {
		return name
	}

	for i, part := range parts {
		if part == "" {
			continue
		}
		lower := strings.ToLower(part)
		if lower == "id" {
			parts[i] = "ID"
			continue
		}
		parts[i] = strings.ToUpper(lower[:1]) + lower[1:]
	}

	return strings.Join(parts, " ")
}

func nonNilPaths[T any](refs []Field[T]) []string {
	if p := Paths(refs); p != nil {
		return p
	}
	return []string{}
}
