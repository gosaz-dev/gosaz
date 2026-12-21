package rest

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"

	"github.com/gosaz-dev/gosaz/admin/core"
	gosazerrors "github.com/gosaz-dev/gosaz/errors"
	"github.com/gosaz-dev/gosaz/internal/customfields"
	"github.com/gosaz-dev/gosaz/schema"
)

func hiddenResponseFields(admin core.AdminInterface) []string {
	modelType := admin.ModelType()
	if modelType == nil {
		return nil
	}
	for modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}
	return schema.NonSerializableFieldNames(reflect.New(modelType).Interface())
}

func hiddenListResponseFields(admin core.AdminInterface) []string {
	hidden := hiddenResponseFields(admin)
	if configured, ok := admin.(interface{ ListResponseHiddenFields() []string }); ok {
		hidden = append(hidden, configured.ListResponseHiddenFields()...)
	}
	return hidden
}

func safeAdminObject(admin core.AdminInterface, obj any) (any, error) {
	return redactAdminObject(obj, hiddenResponseFields(admin))
}

// redactAdminObject encodes custom fields through their codec, normalizes
// legacy []byte JSON schema fields to raw JSON, and removes hidden fields.
func redactAdminObject(obj any, hidden []string) (any, error) {
	if obj == nil {
		return nil, nil
	}
	originalObj := obj
	obj, err := customfields.EncodeModel(obj)
	if err != nil {
		return nil, err
	}
	obj, err = encodeJSONByteFields(originalObj, obj)
	if err != nil {
		return nil, err
	}
	if len(hidden) == 0 {
		return obj, nil
	}
	var result map[string]any
	if original, ok := obj.(map[string]any); ok {
		result = make(map[string]any, len(original))
		for key, value := range original {
			result[key] = value
		}
	} else {
		raw, err := json.Marshal(obj)
		if err != nil {
			return nil, err
		}
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.UseNumber() // Never round integer primary keys through float64.
		if err := decoder.Decode(&result); err != nil {
			return nil, err
		}
	}
	for _, name := range hidden {
		delete(result, name)
	}
	return result, nil
}

// encodeJSONByteFields converts valid []byte fields declared as schema.TypeJSON
// into json.RawMessage so hand-written or pre-schema.JSON models still serialize
// structured JSON instead of base64, while schema.TypeBytes fields stay base64.
func encodeJSONByteFields(model any, current any) (any, error) {
	modelSchema, ok := model.(schema.Schema)
	if !ok {
		return current, nil
	}
	v := reflect.ValueOf(model)
	for v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return current, nil
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return current, nil
	}

	type jsonByteReplacement struct {
		key   string
		value any
	}
	var replacements []jsonByteReplacement
	for _, field := range schema.FieldsOf(modelSchema) {
		if field.Type != schema.TypeJSON {
			continue
		}
		resolved, ok := schema.ResolveField(model, field)
		if !ok || resolved.JSONName == "-" {
			continue
		}
		fv, err := v.FieldByIndexErr(resolved.StructField.Index)
		if err != nil || !fv.IsValid() || !fv.CanInterface() {
			continue
		}
		raw, ok := fv.Interface().([]byte)
		if !ok {
			continue
		}
		key := resolved.JSONName
		if key == "" {
			key = resolved.GoName
		}
		trimmed := bytes.TrimSpace(raw)
		if len(trimmed) == 0 {
			replacements = append(replacements, jsonByteReplacement{key: key, value: nil})
		} else if json.Valid(trimmed) {
			replacements = append(replacements, jsonByteReplacement{key: key, value: json.RawMessage(raw)})
		}
	}
	if len(replacements) == 0 {
		return current, nil
	}

	var result map[string]any
	if existing, ok := current.(map[string]any); ok {
		result = make(map[string]any, len(existing))
		for k, val := range existing {
			result[k] = val
		}
	} else {
		raw, err := json.Marshal(current)
		if err != nil {
			return nil, err
		}
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.UseNumber()
		if err := decoder.Decode(&result); err != nil {
			return nil, err
		}
	}
	for _, repl := range replacements {
		result[repl.key] = repl.value
	}
	return result, nil
}

func respondAdminObjectReq(w http.ResponseWriter, req *http.Request, status int, admin core.AdminInterface, obj any) {
	data, err := safeAdminObject(admin, obj)
	if err != nil {
		respondInternalError(w, req, "serialization_failed", "Unable to serialize object", gosazerrors.WithStackSkip(err, 1))
		return
	}
	respondJSON(w, status, data)
}

func filterAdminList(ctx context.Context, admin core.AdminInterface, user any, response *core.PaginatedResponse) error {
	hidden := hiddenListResponseFields(admin)
	computedCols := computedListColumns(ctx, admin, user)
	items := interfaceSlice(response.Results)
	results := make([]any, 0, len(items))
	for _, item := range items {
		computedVals, err := evaluateComputedColumns(ctx, item, computedCols)
		if err != nil {
			return err
		}
		safe, err := redactAdminObject(item, hidden)
		if err != nil {
			return err
		}
		if len(computedVals) > 0 {
			rowMap, err := toAdminRowMap(safe)
			if err != nil {
				return err
			}
			for k, v := range computedVals {
				rowMap[k] = v
			}
			safe = rowMap
		}
		results = append(results, safe)
	}
	response.Results = results
	return nil
}

func toAdminRowMap(obj any) (map[string]any, error) {
	if existing, ok := obj.(map[string]any); ok {
		return existing, nil
	}
	raw, err := json.Marshal(obj)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&result); err != nil {
		return nil, err
	}
	return result, nil
}

func computedListColumns(ctx context.Context, admin core.AdminInterface, user any) []string {
	meta, err := admin.GetMetadata(ctx, user)
	if err != nil || meta == nil || len(meta.ListDisplay) == 0 {
		return nil
	}
	known := make(map[string]struct{}, len(meta.Fields)+len(meta.ListFields))
	for _, f := range meta.Fields {
		known[f.Name] = struct{}{}
	}
	for _, f := range meta.ListFields {
		known[f.Name] = struct{}{}
	}
	var computed []string
	for _, col := range meta.ListDisplay {
		if col == "" || strings.Contains(col, ".") {
			continue
		}
		if _, ok := known[col]; !ok {
			computed = append(computed, col)
		}
	}
	return computed
}

var (
	contextType = reflect.TypeOf((*context.Context)(nil)).Elem()
	errorType   = reflect.TypeOf((*error)(nil)).Elem()
)

func evaluateComputedColumns(ctx context.Context, item any, cols []string) (map[string]any, error) {
	if item == nil || len(cols) == 0 {
		return nil, nil
	}
	rv := reflect.ValueOf(item)
	var out map[string]any
	for _, col := range cols {
		m := rv.MethodByName(col)
		if !m.IsValid() && rv.Kind() == reflect.Ptr && !rv.IsNil() {
			m = rv.Elem().MethodByName(col)
		}
		if !m.IsValid() {
			continue
		}
		val, ok, err := invokeComputedMethod(ctx, m)
		if err != nil {
			return nil, err
		}
		if ok {
			if out == nil {
				out = make(map[string]any, len(cols))
			}
			out[col] = val
		}
	}
	return out, nil
}

func invokeComputedMethod(ctx context.Context, m reflect.Value) (any, bool, error) {
	mt := m.Type()
	var args []reflect.Value
	switch mt.NumIn() {
	case 0:
		// zero-argument method
	case 1:
		if mt.In(0) != contextType {
			return nil, false, nil
		}
		args = []reflect.Value{reflect.ValueOf(ctx)}
	default:
		return nil, false, nil
	}

	switch mt.NumOut() {
	case 1:
		res := m.Call(args)
		return res[0].Interface(), true, nil
	case 2:
		if !mt.Out(1).Implements(errorType) {
			return nil, false, nil
		}
		res := m.Call(args)
		if !res[1].IsNil() {
			return nil, false, res[1].Interface().(error)
		}
		return res[0].Interface(), true, nil
	default:
		return nil, false, nil
	}
}

// visibleAdminRows applies the same object check used by detail and history
// before a row can reach a list response or export.
func visibleAdminRows(ctx context.Context, admin core.AdminInterface, user any, results any) []any {
	items := interfaceSlice(results)
	visible := make([]any, 0, len(items))
	for _, item := range items {
		if item != nil && admin.HasViewPermission(ctx, user, item) {
			visible = append(visible, item)
		}
	}
	return visible
}

// visibleAutocompleteItems resolves suggestions before exposing their labels.
func visibleAutocompleteItems(ctx context.Context, admin core.AdminInterface, user any, items []core.AutocompleteItem) []core.AutocompleteItem {
	visible := make([]core.AutocompleteItem, 0, len(items))
	for _, item := range items {
		obj, err := admin.GetObject(ctx, item.Value)
		if err != nil || obj == nil || !admin.HasViewPermission(ctx, user, obj) {
			continue
		}
		visible = append(visible, item)
	}
	return visible
}
