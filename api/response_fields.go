package api

import (
	"reflect"
	"strings"

	"github.com/gosaz-dev/gosaz/schema"
)

// NonSerializableFields returns the names of fields on model whose Serialize
// flag is false (write-only values such as passwords). Both the field Name
// and every concrete Go, JSON, and database alias are returned. It returns
// nil when model does not implement schema.Schema.
func NonSerializableFields(model interface{}) []string {
	return schema.NonSerializableFieldNames(model)
}

// NonEditableFields returns the names of fields on model that must not be
// written through create or update: fields whose Editable flag is false as
// well as database-owned auto-managed fields (AutoNow, AutoNowAdd and
// generated columns), which normally keep Editable: true. Every schema,
// concrete Go, JSON, and database alias is returned. It returns nil when model
// does not implement schema.Schema.
func NonEditableFields(model interface{}) []string {
	if model == nil {
		return nil
	}
	if s, ok := model.(schema.Schema); ok {
		return nonEditableFromFields(model, schema.FieldsOf(s))
	}
	// Handle a non-pointer model whose pointer implements schema.Schema.
	v := reflect.ValueOf(model)
	if v.IsValid() && v.Kind() != reflect.Ptr {
		ptr := reflect.New(v.Type())
		ptr.Elem().Set(v)
		if s, ok := ptr.Interface().(schema.Schema); ok {
			return nonEditableFromFields(ptr.Interface(), schema.FieldsOf(s))
		}
	}
	return nil
}

func nonEditableFromFields(model interface{}, fields []schema.Field) []string {
	var out []string
	seen := make(map[string]bool)
	appendUnique := func(name string) {
		if name == "" || name == "-" || seen[name] {
			return
		}
		seen[name] = true
		out = append(out, name)
	}
	for _, f := range fields {
		if f.Editable && !isRequestReadOnly(f) {
			continue
		}
		for _, name := range resolvedFieldNames(model, f) {
			appendUnique(name)
		}
	}
	return out
}

func resolvedFieldNames(model interface{}, field schema.Field) []string {
	if resolved, ok := schema.ResolveField(model, field); ok {
		return resolved.Names()
	}
	return schema.ResolvedField{SchemaName: field.Name, DBColumn: field.DBColumn}.Names()
}

// isRequestReadOnly reports whether a field is owned by the database and must
// therefore be ignored on requests even when it keeps Editable: true.
// Mirrors admin/core isAutoManaged for the request path and includes an
// auto-increment primary key, whose value is always owned by the database.
func isRequestReadOnly(f schema.Field) bool {
	return (f.PrimaryKey && f.AutoIncrement) || f.AutoNow || f.AutoNowAdd || f.Generated
}

// applyResponseVisibility removes schema fields that are not serializable.
// modelToMap calls it for every model, including populated nested relations.
func applyResponseVisibility(model interface{}, m map[string]interface{}) map[string]interface{} {
	for _, name := range NonSerializableFields(model) {
		delete(m, name)
	}
	return m
}

// serializeResponse applies the model, viewset, and serializer response rules.
func (vs *BaseViewSet) serializeResponse(model interface{}) map[string]interface{} {
	return vs.serializeResponseForAction(model, "")
}

func (vs *BaseViewSet) serializeResponseForAction(model interface{}, action string) map[string]interface{} {
	m := SerializeModel(model)
	var ser Serializer
	if vs.Serializer != nil {
		ser = vs.Serializer()
	}
	if cf, ok := ser.(ComputedFieldSerializer); ok && cf != nil {
		cf.ApplyComputedFields(model, m)
	}
	for _, name := range vs.ExcludeResponseFields {
		delete(m, name)
	}
	m = filterOutputMap(ser, m)
	var allow []string
	if action == "list" && len(vs.ListFields) > 0 {
		allow = vs.ListFields
	} else if action != "list" && len(vs.DetailFields) > 0 {
		allow = vs.DetailFields
	}
	if len(allow) > 0 {
		m = projectResponseFields(vs.Model, allow, m)
	}
	return m
}

func projectResponseFields(model interface{}, allow []string, m map[string]interface{}) map[string]interface{} {
	if len(m) == 0 || len(allow) == 0 {
		return m
	}
	allowedKeys := make(map[string]bool, len(allow)*2)
	for _, entry := range allow {
		if entry == "" {
			continue
		}
		allowedKeys[strings.ToLower(entry)] = true
		if _, field, ok := resolveQueryField(model, entry); ok {
			for _, alias := range resolvedFieldNames(model, field) {
				allowedKeys[strings.ToLower(alias)] = true
			}
		}
	}
	projected := make(map[string]interface{}, len(allow))
	for k, v := range m {
		if allowedKeys[strings.ToLower(k)] {
			projected[k] = v
		}
	}
	return projected
}

func (vs *BaseViewSet) serializeResponsesForAction(models []interface{}, action string) []map[string]interface{} {
	result := make([]map[string]interface{}, 0, len(models))
	for _, model := range models {
		result = append(result, vs.serializeResponseForAction(model, action))
	}
	return result
}
