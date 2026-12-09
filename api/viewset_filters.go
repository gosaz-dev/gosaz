package api

import (
	"strings"

	"github.com/gosaz-dev/gosaz/api/exceptions"
	"github.com/gosaz-dev/gosaz/api/versioning"
	"github.com/gosaz-dev/gosaz/schema"
)

// MaxFilterConditions is the maximum number of filter conditions permitted in a single request.
const MaxFilterConditions = 20

// CodeFilterTooComplex is the error code returned when filter conditions exceed MaxFilterConditions.
const CodeFilterTooComplex = "filter_too_complex"

// FilterableFields returns the schema names of fields safe for generated list
// filters. Non-serializable fields are excluded.
func FilterableFields(model interface{}) []string {
	s, ok := model.(schema.Schema)
	if !ok {
		return nil
	}
	fields := schema.FieldsOf(s)
	result := make([]string, 0, len(fields))
	for _, field := range fields {
		if field.Serialize && field.Name != "" {
			result = append(result, field.Name)
		}
	}
	return result
}

func (vs *BaseViewSet) listControlParameter(key string) bool {
	switch key {
	case "page", "page_size", "limit", "offset", "cursor", "ordering", "search":
		return true
	case "format":
		return vs != nil && len(vs.effectiveRenderers()) > 0
	}
	if param := queryVersionParam(vs.effectiveVersioning()); param != "" && key == param {
		return true
	}
	return false
}

func queryVersionParam(scheme versioning.Version) string {
	qp, ok := scheme.(*versioning.QueryParameterVersioning)
	if !ok || qp == nil {
		return ""
	}
	param := strings.TrimSpace(qp.VersionParam)
	if param == "" {
		return "version"
	}
	return param
}

func filterLookupAllowed(lookup string) bool {
	switch lookup {
	case "exact", "ne", "gt", "gte", "lt", "lte", "contains", "icontains", "startswith", "istartswith", "endswith", "iendswith", "in", "isnull":
		return true
	default:
		return false
	}
}

func filterNameAllowed(model interface{}, name string, allowed []string) bool {
	for _, candidate := range allowed {
		if strings.EqualFold(name, candidate) {
			return true
		}
		_, field, ok := resolveQueryField(model, candidate)
		if !ok {
			continue
		}
		for _, alias := range resolvedFieldNames(model, field) {
			if strings.EqualFold(name, alias) {
				return true
			}
		}
	}
	return false
}

func filterParameterError(key, message string) error {
	return exceptions.NewValidationError(map[string][]string{key: {"invalid filter: " + message}})
}
