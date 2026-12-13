package rest

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"reflect"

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

// redactAdminObject encodes custom fields through their codec and removes
// the hidden fields.
func redactAdminObject(obj any, hidden []string) (any, error) {
	if obj == nil {
		return nil, nil
	}
	obj, err := customfields.EncodeModel(obj)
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

func respondAdminObjectReq(w http.ResponseWriter, req *http.Request, status int, admin core.AdminInterface, obj any) {
	data, err := safeAdminObject(admin, obj)
	if err != nil {
		respondInternalError(w, req, "serialization_failed", "Unable to serialize object", gosazerrors.WithStackSkip(err, 1))
		return
	}
	respondJSON(w, status, data)
}

func filterAdminList(admin core.AdminInterface, response *core.PaginatedResponse) error {
	hidden := hiddenListResponseFields(admin)
	items := interfaceSlice(response.Results)
	results := make([]any, 0, len(items))
	for _, item := range items {
		safe, err := redactAdminObject(item, hidden)
		if err != nil {
			return err
		}
		results = append(results, safe)
	}
	response.Results = results
	return nil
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
