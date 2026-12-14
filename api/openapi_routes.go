package api

import (
	"reflect"
	"strings"
	"time"

	"github.com/gosaz-dev/gosaz/api/authentication"
	"github.com/gosaz-dev/gosaz/api/docs"
	"github.com/gosaz-dev/gosaz/schema"
)

// DocsRoutes converts a slice of RouteDescriptors into docs.Routes.
// It copies Method, Path, Resource, Action, and Detail. Use Router.DocsRoutes()
// to automatically populate Fields, Security, and QueryParams from registered ViewSets.
func DocsRoutes(descs []RouteDescriptor) []docs.Route {
	if descs == nil {
		return nil
	}
	routes := make([]docs.Route, len(descs))
	for i, d := range descs {
		routes[i] = docs.Route{
			Method:   d.Method,
			Path:     d.Path,
			Resource: d.Resource,
			Action:   d.Action,
			Detail:   d.Detail,
		}
	}
	return routes
}

// DocsRoutes returns OpenAPI route definitions for all routes mounted by r,
// automatically populating Fields (from ViewSet model/serializer), Security
// (from ViewSet/default authenticators), and list QueryParams.
func (r *Router) DocsRoutes() []docs.Route {
	if r == nil {
		return nil
	}
	descs := r.Routes()
	routes := DocsRoutes(descs)

	skipAuth := make(map[string]bool)
	for _, act := range r.actions {
		if !act.cfg.SkipAuth {
			continue
		}
		for _, m := range act.cfg.Methods {
			skipAuth[act.resource+"\x00"+act.name+"\x00"+strings.ToUpper(m)] = true
		}
	}

	type resourceMeta struct {
		fields      []docs.Field
		security    []string
		queryParams []docs.Parameter
	}
	cache := make(map[string]resourceMeta, len(r.routes))

	for i := range routes {
		res := routes[i].Resource
		if res == "" {
			continue
		}
		meta, ok := cache[res]
		if !ok {
			bvs := extractBaseViewSet(r.routes[res])
			if bvs != nil {
				fields := docsFieldsForViewSet(bvs)
				meta = resourceMeta{
					fields:      fields,
					security:    docsSecurityForViewSet(bvs),
					queryParams: docsListQueryParams(bvs, fields),
				}
			}
			cache[res] = meta
		}
		routes[i].Fields = meta.fields
		if !skipAuth[res+"\x00"+routes[i].Action+"\x00"+strings.ToUpper(routes[i].Method)] {
			routes[i].Security = meta.security
		}
		if routes[i].Action == "list" {
			routes[i].QueryParams = meta.queryParams
		}
	}

	return routes
}

func docsFieldsForViewSet(bvs *BaseViewSet) []docs.Field {
	if bvs == nil {
		return nil
	}

	var ser Serializer
	if bvs.Serializer != nil {
		ser = bvs.Serializer()
	}

	serFields := toNameSet(extractStringSliceMethod(ser, "Fields"))
	serExclude := toNameSet(extractStringSliceMethod(ser, "Exclude"))
	serReadOnly := toNameSet(extractStringSliceMethod(ser, "ReadOnlyFields"))
	for k := range toNameSet(extractStringSliceMethod(ser, "ReadonlyFields")) {
		serReadOnly[k] = true
	}
	serWriteOnly := toNameSet(extractStringSliceMethod(ser, "WriteOnlyFields"))

	vsExclude := toNameSet(bvs.ExcludeResponseFields)
	vsReadOnly := toNameSet(bvs.ReadOnlyRequestFields)

	var fields []docs.Field
	seen := make(map[string]bool)

	if s, ok := modelAsSchema(bvs.Model); ok {
		for _, sf := range schema.FieldsOf(s) {
			name, goType := resolveSchemaFieldNameAndType(bvs.Model, sf)
			if name == "" || name == "-" || seen[name] {
				continue
			}
			seen[name] = true

			oaType, oaFormat := schemaTypeToOpenAPI(sf.Type, goType)
			excludedFromResp := vsExclude[name] || vsExclude[sf.Name] ||
				serExclude[name] || serExclude[sf.Name] ||
				(len(serFields) > 0 && !serFields[name] && !serFields[sf.Name])
			readOnly := !sf.Editable || isRequestReadOnly(sf) ||
				vsReadOnly[name] || vsReadOnly[sf.Name] ||
				serReadOnly[name] || serReadOnly[sf.Name]
			writeOnly := !sf.Serialize || serWriteOnly[name] || serWriteOnly[sf.Name]
			hidden := false
			if excludedFromResp && readOnly {
				hidden = true
			} else if excludedFromResp && !writeOnly {
				writeOnly = true
			}
			if !sf.Serialize && !sf.Editable {
				hidden = true
			}

			fields = append(fields, docs.Field{
				Name:      name,
				Type:      oaType,
				Format:    oaFormat,
				Required:  sf.Required && sf.Default == nil && !readOnly,
				ReadOnly:  readOnly,
				WriteOnly: writeOnly,
				Hidden:    hidden,
			})
		}
	} else if bvs.Model != nil {
		for _, sf := range reflectStructDocFields(bvs.Model) {
			if seen[sf.Name] {
				continue
			}
			seen[sf.Name] = true
			excludedFromResp := vsExclude[sf.Name] || serExclude[sf.Name] ||
				(len(serFields) > 0 && !serFields[sf.Name])
			readOnly := vsReadOnly[sf.Name] || serReadOnly[sf.Name]
			writeOnly := serWriteOnly[sf.Name]
			hidden := excludedFromResp && readOnly
			if excludedFromResp && !writeOnly && !hidden {
				writeOnly = true
			}
			sf.ReadOnly = readOnly
			sf.WriteOnly = writeOnly
			sf.Hidden = hidden
			fields = append(fields, sf)
		}
	}

	if cfs, ok := ser.(ComputedFieldSerializer); ok {
		for _, name := range cfs.ComputedFieldNames() {
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			fields = append(fields, docs.Field{
				Name:     name,
				Type:     "string",
				ReadOnly: true,
			})
		}
	}

	return fields
}

func modelAsSchema(model interface{}) (schema.Schema, bool) {
	if model == nil {
		return nil, false
	}
	if s, ok := model.(schema.Schema); ok {
		return s, true
	}
	v := reflect.ValueOf(model)
	if v.IsValid() && v.Kind() != reflect.Ptr {
		ptr := reflect.New(v.Type())
		ptr.Elem().Set(v)
		if s, ok := ptr.Interface().(schema.Schema); ok {
			return s, true
		}
	}
	return nil, false
}

func resolveSchemaFieldNameAndType(model interface{}, sf schema.Field) (string, reflect.Type) {
	var goType reflect.Type
	if resolved, ok := schema.ResolveField(model, sf); ok {
		goType = resolved.StructField.Type
		if resolved.JSONName != "" {
			return resolved.JSONName, goType
		}
	}
	if sf.DBColumn != "" {
		return sf.DBColumn, goType
	}
	return sf.Name, goType
}

func reflectStructDocFields(model interface{}) []docs.Field {
	t := reflect.TypeOf(model)
	for t != nil && t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t == nil || t.Kind() != reflect.Struct {
		return nil
	}
	var out []docs.Field
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() || f.Anonymous {
			continue
		}
		name := f.Name
		if tag := f.Tag.Get("json"); tag != "" {
			parts := strings.Split(tag, ",")
			if parts[0] == "-" {
				continue
			}
			if parts[0] != "" {
				name = parts[0]
			}
		} else {
			name = strings.ToLower(name)
		}
		oaType, oaFormat := goTypeToOpenAPI(f.Type)
		out = append(out, docs.Field{
			Name:   name,
			Type:   oaType,
			Format: oaFormat,
		})
	}
	return out
}

func schemaTypeToOpenAPI(fieldType schema.FieldType, goType reflect.Type) (string, string) {
	switch fieldType {
	case schema.TypeInt64, schema.TypeInt32, schema.TypeForeignKey, schema.TypeOneToOne:
		return "integer", "int64"
	case schema.TypeFloat32, schema.TypeFloat64, schema.TypeDecimal:
		return "number", ""
	case schema.TypeBool:
		return "boolean", ""
	case schema.TypeDateTime:
		return "string", "date-time"
	case schema.TypeDate:
		return "string", "date"
	case schema.TypeUUID:
		return "string", "uuid"
	case schema.TypeEmail:
		return "string", "email"
	case schema.TypeURL:
		return "string", "uri"
	case schema.TypeJSON:
		return "object", ""
	case schema.TypeManyToMany:
		return "array", ""
	case schema.TypeBytes:
		return "string", "byte"
	case schema.TypeString, schema.TypeText, schema.TypeTime:
		return "string", ""
	}
	if goType != nil {
		return goTypeToOpenAPI(goType)
	}
	return "string", ""
}

func goTypeToOpenAPI(t reflect.Type) (string, string) {
	for t != nil && t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t == nil {
		return "string", ""
	}
	if t == reflect.TypeOf(time.Time{}) {
		return "string", "date-time"
	}
	switch t.Kind() {
	case reflect.Bool:
		return "boolean", ""
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return "integer", "int64"
	case reflect.Float32, reflect.Float64:
		return "number", ""
	case reflect.Slice, reflect.Array:
		return "array", ""
	case reflect.Map, reflect.Struct:
		return "object", ""
	default:
		return "string", ""
	}
}

func extractStringSliceMethod(ser Serializer, method string) []string {
	if ser == nil {
		return nil
	}
	v := reflect.ValueOf(ser)
	if !v.IsValid() || (v.Kind() == reflect.Ptr && v.IsNil()) {
		return nil
	}
	m := v.MethodByName(method)
	if !m.IsValid() || m.Type().NumIn() != 0 || m.Type().NumOut() != 1 {
		return nil
	}
	res := m.Call(nil)[0]
	if out, ok := res.Interface().([]string); ok {
		return out
	}
	return nil
}

func toNameSet(items []string) map[string]bool {
	if len(items) == 0 {
		return nil
	}
	set := make(map[string]bool, len(items))
	for _, item := range items {
		if item != "" {
			set[item] = true
		}
	}
	return set
}

func docsSecurityForViewSet(bvs *BaseViewSet) []string {
	if bvs == nil {
		return nil
	}
	auths := bvs.Authentication
	if auths == nil {
		if settings := GetSettings(); settings != nil {
			auths = settings.DefaultAuthentication
		}
	}
	if len(auths) == 0 {
		return nil
	}

	var schemes []string
	seen := make(map[string]bool)
	add := func(name string) {
		if name != "" && !seen[name] {
			seen[name] = true
			schemes = append(schemes, name)
		}
	}
	for _, auth := range auths {
		if auth == nil {
			continue
		}
		switch auth.(type) {
		case *authentication.JWTAuthentication:
			add("bearerAuth")
		case *authentication.TokenAuthentication:
			add("tokenAuth")
		case *authentication.BasicAuthentication:
			add("basicAuth")
		case *authentication.APIKeyAuthentication:
			add("apiKeyAuth")
		case *authentication.SessionAuthentication:
			add("sessionAuth")
		default:
			hdr := strings.ToLower(auth.AuthenticateHeader(nil))
			switch {
			case strings.Contains(hdr, "bearer"):
				add("bearerAuth")
			case strings.Contains(hdr, "basic"):
				add("basicAuth")
			case strings.Contains(hdr, "token"):
				add("tokenAuth")
			}
		}
	}
	return schemes
}

func docsListQueryParams(bvs *BaseViewSet, fields []docs.Field) []docs.Parameter {
	if bvs == nil {
		return nil
	}
	var params []docs.Parameter
	switch bvs.Pagination {
	case PaginationPageNumber:
		params = append(params,
			docs.Parameter{Name: "page", In: "query", Schema: &docs.Schema{Type: "integer"}},
			docs.Parameter{Name: "page_size", In: "query", Schema: &docs.Schema{Type: "integer"}},
		)
	case PaginationLimitOffset:
		params = append(params,
			docs.Parameter{Name: "limit", In: "query", Schema: &docs.Schema{Type: "integer"}},
			docs.Parameter{Name: "offset", In: "query", Schema: &docs.Schema{Type: "integer"}},
		)
	default: // PaginationAuto supports both page/page_size and limit/offset
		params = append(params,
			docs.Parameter{Name: "page", In: "query", Schema: &docs.Schema{Type: "integer"}},
			docs.Parameter{Name: "page_size", In: "query", Schema: &docs.Schema{Type: "integer"}},
			docs.Parameter{Name: "limit", In: "query", Schema: &docs.Schema{Type: "integer"}},
			docs.Parameter{Name: "offset", In: "query", Schema: &docs.Schema{Type: "integer"}},
		)
	}

	if len(bvs.Searchable) > 0 {
		params = append(params, docs.Parameter{
			Name:        "search",
			In:          "query",
			Description: "Case-insensitive search across: " + strings.Join(bvs.Searchable, ", "),
			Schema:      &docs.Schema{Type: "string"},
		})
	}

	orderingDesc := "Comma-separated sort fields (prefix '-' for descending)"
	if len(bvs.Ordering) > 0 {
		orderingDesc = "Allowed sort fields: " + strings.Join(bvs.Ordering, ", ")
	}
	params = append(params, docs.Parameter{
		Name:        "ordering",
		In:          "query",
		Description: orderingDesc,
		Schema:      &docs.Schema{Type: "string"},
	})
	params = append(params, docs.Parameter{
		Name:        "format",
		In:          "query",
		Description: "Response format override (json, csv, html)",
		Schema:      &docs.Schema{Type: "string"},
	})

	fieldTypes := make(map[string]string, len(fields))
	hiddenFields := make(map[string]bool, len(fields))
	for _, f := range fields {
		fieldTypes[f.Name] = f.Type
		if f.Hidden || f.WriteOnly {
			hiddenFields[f.Name] = true
		}
	}

	filterable := bvs.Filterable
	if filterable == nil && bvs.Model != nil {
		filterable = FilterableFields(bvs.Model)
	}
	seenFilter := make(map[string]bool, len(filterable))
	for _, name := range filterable {
		if name == "" || seenFilter[name] || hiddenFields[name] {
			continue
		}
		seenFilter[name] = true
		pType := fieldTypes[name]
		if pType == "" {
			pType = "string"
		}
		params = append(params, docs.Parameter{
			Name:   name,
			In:     "query",
			Schema: &docs.Schema{Type: pType},
		})
	}

	return params
}
