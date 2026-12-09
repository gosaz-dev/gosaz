package core

import (
	"context"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"strings"
	"time"

	"github.com/gosaz-dev/gosaz/orm"
	"github.com/gosaz-dev/gosaz/schema"
	"github.com/gosaz-dev/gosaz/utils"
)

var bareDatePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// Data operations

func (a *Admin[T]) ListObjects(ctx context.Context, params ListParams) (*PaginatedResponse, error) {
	qs, err := a.GetQueryset(ctx)
	if err != nil {
		return nil, err
	}

	qs = a.applySearchFilter(qs, params.Search)
	qs = a.applyLookupFilters(ctx, qs, params.Filters)
	qs = a.applyOrdering(qs, params.Ordering)

	pagedQs, pagination, err := a.paginateQueryset(ctx, qs, params.Page, params.PageSize)
	if err != nil {
		return nil, err
	}

	if len(a.config.ListSelectRelated) > 0 {
		pagedQs = pagedQs.SelectRelated(queryArgs(a.config.ListSelectRelated)...)
	}
	if len(a.config.ListPrefetchRelated) > 0 {
		pagedQs = pagedQs.PrefetchRelated(queryArgs(a.config.ListPrefetchRelated)...)
	}
	return a.serializeListRows(ctx, pagedQs, pagination)
}

// ListResponseHiddenFields identifies preloaded association payloads. Parent
// row access does not imply access to the related rows. The REST layer keeps
// the scalar foreign keys and resolves related labels through their own admin.
func (a *Admin[T]) ListResponseHiddenFields() []string {
	if a.modelSchema == nil || (len(a.config.ListSelectRelated) == 0 && len(a.config.ListPrefetchRelated) == 0) {
		return nil
	}
	var hidden []string
	model := a.ModelType()
	for _, path := range a.config.ListSelectRelated {
		relation := a.modelSchema.GetRelation(path)
		if relation == nil {
			continue
		}
		trimmed := strings.TrimSuffix(strings.TrimSuffix(relation.Name, "_id"), "ID")
		names := []string{
			relation.Name, utils.ToPascal(relation.Name),
			relation.TargetModel, utils.ToPascal(relation.TargetModel),
			utils.ToPascal(trimmed),
		}
		for _, name := range names {
			if field, ok := model.FieldByName(name); ok && isAssociationField(field) {
				hidden = append(hidden, jsonFieldName(field))
				break
			}
		}
	}
	for _, path := range a.config.ListPrefetchRelated {
		if relation := a.modelSchema.GetRelation(path); relation != nil {
			if field, ok := model.FieldByName(relation.Name); ok && isAssociationField(field) {
				hidden = append(hidden, jsonFieldName(field))
			}
		}
	}
	return hidden
}

func isAssociationField(field reflect.StructField) bool {
	typ := field.Type
	for typ.Kind() == reflect.Slice || typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	return typ.Kind() == reflect.Struct
}

func jsonFieldName(field reflect.StructField) string {
	name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
	if name == "" {
		return field.Name
	}
	return name
}

func (a *Admin[T]) applySearchFilter(qs orm.QuerySet[T], search string) orm.QuerySet[T] {
	if search != "" && len(a.config.SearchFields) > 0 {
		searchQueries := make([]orm.Expression, 0, len(a.config.SearchFields))
		for _, field := range a.config.SearchFields {
			// Use F() helper for dynamic field names
			searchQueries = append(searchQueries, orm.F(orm.ExtractPathFromAny(field)).IContains(search))
		}
		return qs.Filter(orm.Or(searchQueries...))
	}
	return qs
}

func (a *Admin[T]) applyLookupFilters(ctx context.Context, qs orm.QuerySet[T], filters map[string]interface{}) orm.QuerySet[T] {
	for key, value := range filters {
		// Check for manual filter overrides
		applied := false
		for _, filter := range a.config.Filters {
			if filter.Name == key && filter.Handler != nil {
				qs = filter.Handler(ctx, qs, value)
				applied = true
				break
			}
		}
		if !applied {
			field, lookup := parseLookup(key)
			lookup, value = a.normalizeTemporalDateLookup(field, lookup, value)
			qs = qs.Filter(buildLookupExpression(field, lookup, value))
		}
	}
	return qs
}

func (a *Admin[T]) normalizeTemporalDateLookup(fieldName, lookup string, value interface{}) (string, interface{}) {
	date, ok := value.(string)
	if !ok || !bareDatePattern.MatchString(date) {
		return lookup, value
	}

	var fieldType schema.FieldType
	found := false
	for _, field := range schema.FieldsOf(a.schema) {
		if field.Name == fieldName {
			fieldType = field.Type
			found = true
			break
		}
	}
	if !found || (fieldType != schema.TypeDateTime && fieldType != schema.TypeTime) {
		return lookup, value
	}

	parsed, err := time.Parse("2006-01-02", date)
	if err != nil {
		return lookup, value
	}
	nextDay := parsed.AddDate(0, 0, 1).Format("2006-01-02")
	switch lookup {
	case "lte":
		return "lt", nextDay
	case "gt":
		return "gte", nextDay
	default:
		return lookup, value
	}
}

func buildLookupExpression(field, lookup string, value interface{}) orm.Expression {
	f := orm.F(field)

	switch lookup {
	case "exact":
		return f.Eq(value)
	case "ne":
		return f.Ne(value)
	case "gt":
		return f.Gt(value)
	case "gte":
		return f.Gte(value)
	case "lt":
		return f.Lt(value)
	case "lte":
		return f.Lte(value)
	case "contains":
		if s, ok := value.(string); ok {
			return f.Contains(s)
		}
		return f.Eq(value) // Fallback
	case "icontains":
		if s, ok := value.(string); ok {
			return f.IContains(s)
		}
		return f.Eq(value) // Fallback
	case "startswith":
		if s, ok := value.(string); ok {
			return f.StartsWith(s)
		}
		return f.Eq(value)
	case "istartswith":
		if s, ok := value.(string); ok {
			return f.IStartsWith(s)
		}
		return f.Eq(value)
	case "endswith":
		if s, ok := value.(string); ok {
			return f.EndsWith(s)
		}
		return f.Eq(value)
	case "iendswith":
		if s, ok := value.(string); ok {
			return f.IEndsWith(s)
		}
		return f.Eq(value)
	case "in":
		// value should be slice or comma-separated string
		// For now assume value is single string from query param
		if s, ok := value.(string); ok {
			parts := strings.Split(s, ",")
			args := make([]interface{}, 0, len(parts))
			for _, v := range parts {
				if trimmed := strings.TrimSpace(v); trimmed != "" {
					args = append(args, trimmed)
				}
			}
			if len(args) > 0 {
				return f.In(args...)
			}
			return f.Eq(value)
		}
		return f.Eq(value)
	case "isnull":
		if s, ok := value.(string); ok && (s == "true" || s == "1") {
			return f.IsNull()
		}
		return f.IsNotNull()
	default:
		return f.Eq(value)
	}
}

func (a *Admin[T]) applyOrdering(qs orm.QuerySet[T], reqOrdering []string) orm.QuerySet[T] {
	// Request ordering wins; unknown fields are dropped so a bad `ordering`
	// param can never produce a SQL error.
	if validOrdering := sanitizeOrdering(reqOrdering, a.orderableFields()); len(validOrdering) > 0 {
		return qs.OrderBy(queryArgs(validOrdering)...)
	}
	if len(a.config.Ordering) > 0 {
		// The ORM parses the leading "-" on strings. Passing an admin.Field
		// directly makes the ORM treat that prefix as part of the column name.
		return qs.OrderBy(queryArgs(toStringSlice(a.config.Ordering))...)
	}
	return qs
}

func queryArgs(paths []string) []any {
	args := make([]any, len(paths))
	for i, path := range paths {
		args[i] = path
	}
	return args
}

type listPagination struct {
	page       int
	limit      int
	count      int64
	totalPages int
}

func (a *Admin[T]) paginateQueryset(ctx context.Context, qs orm.QuerySet[T], requestedPage, requestedPageSize int) (orm.QuerySet[T], listPagination, error) {
	// Guard against zero/negative/huge values so direct callers can never produce
	// a negative offset or div-by-zero.
	page := requestedPage
	if page < 1 {
		page = 1
	}
	limit := requestedPageSize
	if limit <= 0 {
		limit = a.config.ListPerPage
	}
	if limit <= 0 {
		limit = 25
	}
	const maxListLimit = 1000
	if limit > maxListLimit {
		limit = maxListLimit
	}
	offset := (page - 1) * limit

	count, err := qs.Count(ctx)
	if err != nil {
		return nil, listPagination{}, err
	}

	totalPages := (int(count) + limit - 1) / limit

	return qs.Limit(limit).Offset(offset), listPagination{
		page:       page,
		limit:      limit,
		count:      count,
		totalPages: totalPages,
	}, nil
}

func (a *Admin[T]) serializeListRows(ctx context.Context, qs orm.QuerySet[T], p listPagination) (*PaginatedResponse, error) {
	results, err := qs.All(ctx)
	if err != nil {
		return nil, err
	}

	return &PaginatedResponse{
		Count:      p.count,
		PageSize:   p.limit,
		Page:       p.page,
		TotalPages: p.totalPages,
		Results:    results,
	}, nil
}

// orderableFields returns the set of schema field names that may be used
// for ordering (plus the conventional "id"/"pk" aliases).
func (a *Admin[T]) orderableFields() map[string]bool {
	return orderableFields(a.schema, a.config.SortableBy)
}

// OrderableSchemaFields returns the set of schema field names eligible for
// ordering (plus the conventional "id" and "pk" aliases).
func OrderableSchemaFields(s schema.Schema) map[string]bool {
	fields := map[string]bool{"id": true, "pk": true}
	if s != nil {
		for _, field := range schema.FieldsOf(s) {
			if IsSafeOrderField(field.Name) {
				fields[field.Name] = true
			}
		}
	}
	return fields
}

func orderableFields(s schema.Schema, sortableBy []Field) map[string]bool {
	fields := OrderableSchemaFields(s)
	if sortableBy == nil {
		return fields
	}
	allowed := make(map[string]bool, len(sortableBy))
	for _, field := range sortableBy {
		if name := field.Path(); fields[name] {
			allowed[name] = true
		}
	}
	return allowed
}

// sanitizeOrdering drops ordering keys that reference unknown fields or
// contain unsafe characters, so user input can never break the query.
func sanitizeOrdering(ordering []string, valid map[string]bool) []string {
	sanitized := make([]string, 0, len(ordering))
	for _, key := range ordering {
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		desc := strings.HasPrefix(key, "-")
		name := strings.TrimPrefix(key, "-")
		if !isSafeOrderField(name) {
			continue
		}
		if !valid[name] {
			continue
		}
		if desc {
			sanitized = append(sanitized, "-"+name)
		} else {
			sanitized = append(sanitized, name)
		}
	}
	return sanitized
}

// IsSafeOrderField reports whether name is a plain field identifier.
func IsSafeOrderField(name string) bool {
	if name == "" {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '.' {
			continue
		}
		return false
	}
	return true
}

func isSafeOrderField(name string) bool {
	return IsSafeOrderField(name)
}

func (a *Admin[T]) Autocomplete(ctx context.Context, query string, limit int) ([]AutocompleteItem, error) {
	qs, err := a.GetQueryset(ctx)
	if err != nil {
		return nil, err
	}

	// Apply search
	if query != "" && len(a.config.SearchFields) > 0 {
		searchQueries := make([]orm.Expression, 0, len(a.config.SearchFields))
		for _, field := range a.config.SearchFields {
			searchQueries = append(searchQueries, orm.F(orm.ExtractPathFromAny(field)).IContains(query))
		}
		qs = qs.Filter(orm.Or(searchQueries...))
	}

	// Fetch results
	results, err := qs.Limit(limit).All(ctx)
	if err != nil {
		return nil, err
	}

	// Convert to AutocompleteItem
	items := make([]AutocompleteItem, 0, len(results))
	for _, res := range results {
		items = append(items, AutocompleteItem{
			Value: a.getObjectID(res),
			Label: a.getObjectLabel(res),
		})
	}

	return items, nil
}

// LabelResolver is implemented by admins that can label objects by id in bulk.
type LabelResolver interface {
	ObjectLabels(ctx context.Context, ids []interface{}) (map[string]string, error)
}

// ObjectLabels resolves human-readable labels for objects by their primary keys in bulk.
func (a *Admin[T]) ObjectLabels(ctx context.Context, ids []interface{}) (map[string]string, error) {
	if len(ids) == 0 {
		return make(map[string]string), nil
	}

	if len(ids) > 1000 {
		ids = ids[:1000]
	}

	qs, err := a.GetQueryset(ctx)
	if err != nil {
		return nil, err
	}

	pkField := "id"
	if a.modelSchema != nil && a.modelSchema.PrimaryKey != "" {
		pkField = a.modelSchema.PrimaryKey
	}

	normalizedIDs := make([]interface{}, len(ids))
	for i, id := range ids {
		if f, ok := id.(float64); ok && f == math.Floor(f) && !math.IsNaN(f) && !math.IsInf(f, 0) {
			normalizedIDs[i] = int64(f)
		} else {
			normalizedIDs[i] = id
		}
	}

	qs = qs.Filter(orm.F(pkField).In(normalizedIDs...))

	results, err := qs.All(ctx)
	if err != nil {
		return nil, err
	}

	labels := make(map[string]string, len(results))
	for _, obj := range results {
		objID := a.getObjectID(obj)
		if objID != nil {
			labels[fmt.Sprint(objID)] = a.getObjectLabel(obj)
		}
	}

	return labels, nil
}

// parseLookup splits key into field path and lookup (e.g. "price__gt" -> "price", "gt")
func parseLookup(key string) (string, string) {
	parts := strings.Split(key, "__")
	if len(parts) > 1 {
		last := parts[len(parts)-1]
		// Check if last part is a known lookup
		switch last {
		case "exact", "ne", "gt", "gte", "lt", "lte", "contains", "icontains", "startswith", "istartswith", "endswith", "iendswith", "in", "isnull":
			return strings.Join(parts[:len(parts)-1], "__"), last
		}
	}
	return key, "exact"
}
