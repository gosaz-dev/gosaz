package rest

import (
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/gosaz-dev/gosaz/admin/core"
	apicore "github.com/gosaz-dev/gosaz/api/core"
	apierrors "github.com/gosaz-dev/gosaz/api/errors"
	gosazerrors "github.com/gosaz-dev/gosaz/errors"
	"github.com/gosaz-dev/gosaz/schema"
	validation "github.com/gosaz-dev/gosaz/validate"
)

type bulkItemError struct {
	Index   int    `json:"index"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func operationOnlyFieldsForAdmin(admin core.AdminInterface) []string {
	if admin == nil {
		return nil
	}
	var fields []string
	if provider, ok := admin.(interface{ OperationOnlyFields() []string }); ok {
		fields = append(fields, provider.OperationOnlyFields()...)
	}
	if cfg, ok := admin.ConfigInterface().(interface{ GetOperationOnlyFields() []string }); ok {
		fields = append(fields, cfg.GetOperationOnlyFields()...)
	}
	if modelType := admin.ModelType(); modelType != nil {
		for modelType.Kind() == reflect.Ptr {
			modelType = modelType.Elem()
		}
		fields = append(fields, schema.OperationOnlyFieldNames(reflect.New(modelType).Interface())...)
	}
	return dedupeStrings(fields)
}

func dedupeStrings(items []string) []string {
	if len(items) == 0 {
		return nil
	}
	result := make([]string, 0, len(items))
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		lower := strings.ToLower(item)
		if !seen[lower] {
			seen[lower] = true
			result = append(result, item)
		}
	}
	return result
}

// UpdateHandler returns the update HTTP handler for admin
func (r *Router) UpdateHandler(admin core.AdminInterface) http.HandlerFunc {
	return r.handleUpdate(admin)
}

// ReplaceHandler returns the replace HTTP handler for admin
func (r *Router) ReplaceHandler(admin core.AdminInterface) http.HandlerFunc {
	return r.handleReplace(admin)
}

func rejectMultipartUpload(w http.ResponseWriter, req *http.Request) bool {
	ct := req.Header.Get("Content-Type")
	if ct == "" {
		return false
	}
	mediaType, _, err := mime.ParseMediaType(ct)
	if (err == nil && mediaType == "multipart/form-data") || strings.HasPrefix(strings.ToLower(strings.TrimSpace(ct)), "multipart/form-data") {
		respondError(w, http.StatusUnsupportedMediaType, "unsupported_capability", "File uploads are not supported by the admin API", nil)
		return true
	}
	return false
}

// handleCreate creates a new object
func (r *Router) handleCreate(admin core.AdminInterface) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		if rejectMultipartUpload(w, req) {
			return
		}

		ctx := req.Context()
		user, _ := apicore.UserFromContext(ctx)

		// Check add permission
		if !admin.HasAddPermission(ctx, user) {
			respondError(w, http.StatusForbidden, "permission_denied", "You don't have permission to add this model", nil)
			return
		}

		// Parse body
		var data map[string]interface{}
		if err := json.NewDecoder(req.Body).Decode(&data); err != nil {
			respondError(w, http.StatusBadRequest, "invalid_body", err.Error(), nil)
			return
		}

		if !apicore.EnforceOperationOnlyFields(w, req, data, operationOnlyFieldsForAdmin(admin)) {
			return
		}

		// Call implementation
		obj, err := admin.CreateObject(ctx, data)
		if err != nil {
			respondWriteErrorReq(w, req, "create_failed", err)
			return
		}

		respondAdminObjectReq(w, req, http.StatusCreated, admin, obj)
	}
}

// handleUpdate partially updates an object
func (r *Router) handleUpdate(admin core.AdminInterface) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		if rejectMultipartUpload(w, req) {
			return
		}

		ctx := req.Context()
		user, _ := apicore.UserFromContext(ctx)
		idStr := chi.URLParam(req, "id")

		id, err := normalizePathID(idStr)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid_id", "Invalid ID format", nil)
			return
		}

		// Check change permission
		if !admin.HasChangePermission(ctx, user, nil) {
			respondError(w, http.StatusForbidden, "permission_denied", "You don't have permission to change this object", nil)
			return
		}

		existing, err := admin.GetObject(ctx, id)
		if err != nil {
			respondError(w, http.StatusNotFound, "not_found", "Object not found", nil)
			return
		}
		if !admin.HasChangePermission(ctx, user, existing) {
			respondError(w, http.StatusForbidden, "permission_denied", "You don't have permission to change this object", nil)
			return
		}

		// Parse body
		var data map[string]interface{}
		if err := json.NewDecoder(req.Body).Decode(&data); err != nil {
			respondError(w, http.StatusBadRequest, "invalid_body", err.Error(), nil)
			return
		}

		if !apicore.EnforceOperationOnlyFields(w, req, data, operationOnlyFieldsForAdmin(admin)) {
			return
		}

		// Call implementation
		obj, err := admin.UpdateObject(ctx, id, data)
		if err != nil {
			respondWriteErrorReq(w, req, "update_failed", err)
			return
		}

		respondAdminObjectReq(w, req, http.StatusOK, admin, obj)
	}
}

// handleReplace fully replaces an object
func (r *Router) handleReplace(admin core.AdminInterface) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		if rejectMultipartUpload(w, req) {
			return
		}

		ctx := req.Context()
		user, _ := apicore.UserFromContext(ctx)
		idStr := chi.URLParam(req, "id")

		id, err := normalizePathID(idStr)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid_id", "Invalid ID format", nil)
			return
		}

		// Check change permission
		if !admin.HasChangePermission(ctx, user, nil) {
			respondError(w, http.StatusForbidden, "permission_denied", "You don't have permission to change this object", nil)
			return
		}

		existing, err := admin.GetObject(ctx, id)
		if err != nil {
			respondError(w, http.StatusNotFound, "not_found", "Object not found", nil)
			return
		}

		if !admin.HasChangePermission(ctx, user, existing) {
			respondError(w, http.StatusForbidden, "permission_denied", "You don't have permission to change this object", nil)
			return
		}

		var data map[string]interface{}
		if err := json.NewDecoder(req.Body).Decode(&data); err != nil {
			respondError(w, http.StatusBadRequest, "invalid_body", err.Error(), nil)
			return
		}
		if len(data) == 0 {
			respondError(w, http.StatusBadRequest, "invalid_body", "Request body must include at least one field", nil)
			return
		}

		if !apicore.EnforceOperationOnlyFields(w, req, data, operationOnlyFieldsForAdmin(admin)) {
			return
		}

		obj, err := admin.UpdateObject(ctx, id, data)
		if err != nil {
			respondWriteErrorReq(w, req, "update_failed", err)
			return
		}

		respondAdminObjectReq(w, req, http.StatusOK, admin, obj)
	}
}

// bulkFailure responds for a bulk operation in which every item failed.
// Client-caused failures (bad input, not found, permission denied,
// validation, constraint conflicts) map to 4xx; any unexpected storage error
// makes the whole response 500. When every item failed with the same client
// status (for example all 403 or all 400) that status is used, otherwise 400.
func bulkFailure(w http.ResponseWriter, req *http.Request, code, message string, errs []bulkItemError) {
	status := 0
	for _, e := range errs {
		itemStatus := bulkItemStatus(e.Code)
		switch {
		case itemStatus == http.StatusInternalServerError:
			status = itemStatus
		case status == 0:
			status = itemStatus
		case status != itemStatus && status != http.StatusInternalServerError:
			status = http.StatusBadRequest
		}
	}
	if status == 0 {
		status = http.StatusBadRequest
	}
	respondErrorReq(w, req, status, code, message, map[string]interface{}{
		"errors": errs,
	})
}

// bulkItemStatus is the HTTP status a single bulk item's failure code would
// carry on the matching single-object endpoint.
func bulkItemStatus(code string) int {
	switch code {
	case "permission_denied":
		return http.StatusForbidden
	case "conflict":
		return http.StatusConflict
	case "in_use", "invalid_item", "invalid_id", "not_found", "validation_error", "invalid_reference":
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

// validationDetails converts field validation errors into the per-field
// details map the admin UI renders next to each input.
func validationDetails(err error) map[string]interface{} {
	var verrs *validation.ValidationErrors
	if !errors.As(err, &verrs) {
		return nil
	}
	grouped := make(map[string][]string, len(verrs.Errors))
	for _, e := range verrs.Errors {
		field := e.Field
		if field == "" {
			field = "non_field_errors"
		}
		grouped[field] = append(grouped[field], e.Message)
	}
	details := make(map[string]interface{}, len(grouped))
	for field, messages := range grouped {
		details[field] = messages
	}
	return details
}

func isValidationError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "validation") ||
		strings.Contains(msg, "not null constraint") ||
		strings.Contains(msg, "violates not-null") ||
		strings.Contains(msg, "required") ||
		strings.Contains(msg, "invalid input") ||
		strings.Contains(msg, "cannot be null") ||
		strings.Contains(msg, "is required")
}

// handleDelete deletes an object
func (r *Router) handleDelete(admin core.AdminInterface) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		ctx := req.Context()
		user, _ := apicore.UserFromContext(ctx)
		idStr := chi.URLParam(req, "id")

		id, err := normalizePathID(idStr)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid_id", "Invalid ID format", nil)
			return
		}

		// Check delete permission
		if !admin.HasDeletePermission(ctx, user, nil) {
			respondError(w, http.StatusForbidden, "permission_denied", "You don't have permission to delete this object", nil)
			return
		}

		existing, err := admin.GetObject(ctx, id)
		if err != nil {
			respondError(w, http.StatusNotFound, "not_found", "Object not found", nil)
			return
		}
		if !admin.HasDeletePermission(ctx, user, existing) {
			respondError(w, http.StatusForbidden, "permission_denied", "You don't have permission to delete this object", nil)
			return
		}

		// Call implementation
		err = admin.DeleteObject(ctx, id)
		if err != nil {
			status, code, message := deleteFailure(err)
			if status >= http.StatusInternalServerError {
				respondInternalError(w, req, code, message, err)
				return
			}
			respondErrorReq(w, req, status, code, message, nil)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// handleBulkCreate creates multiple objects
func (r *Router) handleBulkCreate(admin core.AdminInterface) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		ctx := req.Context()
		user, _ := apicore.UserFromContext(ctx)

		// Check add permission
		if !admin.HasAddPermission(ctx, user) {
			respondError(w, http.StatusForbidden, "permission_denied", "You don't have permission to add this model", nil)
			return
		}

		var rawBody interface{}
		if err := json.NewDecoder(req.Body).Decode(&rawBody); err != nil {
			respondError(w, http.StatusBadRequest, "invalid_body", err.Error(), nil)
			return
		}

		var rawObjects []interface{}
		switch payload := rawBody.(type) {
		case []interface{}:
			rawObjects = payload
		case map[string]interface{}:
			objectsValue, exists := payload["objects"]
			if !exists {
				respondError(w, http.StatusBadRequest, "invalid_body", "Request body must be an array of objects or include an 'objects' array", nil)
				return
			}
			objectsArray, ok := objectsValue.([]interface{})
			if !ok {
				respondError(w, http.StatusBadRequest, "invalid_body", "'objects' must be an array", nil)
				return
			}
			rawObjects = objectsArray
		default:
			respondError(w, http.StatusBadRequest, "invalid_body", "Request body must be an array of objects or include an 'objects' array", nil)
			return
		}

		if len(rawObjects) == 0 {
			respondError(w, http.StatusBadRequest, "invalid_body", "Request body must include at least one object", nil)
			return
		}

		objects := make([]interface{}, 0, len(rawObjects))
		errors := make([]bulkItemError, 0)

		for i, rawObject := range rawObjects {
			data, ok := rawObject.(map[string]interface{})
			if !ok {
				errors = append(errors, bulkItemError{
					Index:   i,
					Code:    "invalid_item",
					Message: "Each item must be a JSON object",
				})
				continue
			}
			if len(data) == 0 {
				errors = append(errors, bulkItemError{
					Index:   i,
					Code:    "invalid_item",
					Message: "Each item must include at least one field",
				})
				continue
			}

			obj, err := admin.CreateObject(ctx, data)
			if err != nil {
				f := classifyWriteErrorWithRequest(req, "create_failed", err)
				if f.status >= http.StatusInternalServerError {
					apierrors.RecordRequestError(ctx, gosazerrors.WithStack(err))
				}
				errors = append(errors, bulkItemError{
					Index:   i,
					Code:    f.code,
					Message: f.message,
				})
				continue
			}
			safe, err := safeAdminObject(admin, obj)
			if err != nil {
				respondInternalError(w, req, "serialization_failed", "Unable to serialize object", err)
				return
			}
			objects = append(objects, safe)
		}

		if len(objects) == 0 {
			bulkFailure(w, req, "create_failed", "Failed to create any objects", errors)
			return
		}

		status := http.StatusCreated
		if len(errors) > 0 {
			status = http.StatusMultiStatus
		}

		response := map[string]interface{}{
			"created": len(objects),
			"objects": objects,
		}
		if len(errors) > 0 {
			response["errors"] = errors
		}

		respondJSON(w, status, response)
	}
}

// handleBulkUpdate updates multiple objects
func (r *Router) handleBulkUpdate(admin core.AdminInterface) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		ctx := req.Context()
		user, _ := apicore.UserFromContext(ctx)

		// Check change permission
		if !admin.HasChangePermission(ctx, user, nil) {
			respondError(w, http.StatusForbidden, "permission_denied", "You don't have permission to change this model", nil)
			return
		}

		var payload struct {
			IDs  []interface{}          `json:"ids"`
			Data map[string]interface{} `json:"data"`
		}
		if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
			respondError(w, http.StatusBadRequest, "invalid_body", err.Error(), nil)
			return
		}
		if len(payload.IDs) == 0 {
			respondError(w, http.StatusBadRequest, "invalid_body", "Request body must include at least one ID", nil)
			return
		}
		if len(payload.Data) == 0 {
			respondError(w, http.StatusBadRequest, "invalid_body", "Request body must include update data", nil)
			return
		}

		if !apicore.EnforceOperationOnlyFields(w, req, payload.Data, operationOnlyFieldsForAdmin(admin)) {
			return
		}

		objects := make([]interface{}, 0, len(payload.IDs))
		errors := make([]bulkItemError, 0)

		for i, rawID := range payload.IDs {
			id, err := normalizeBulkID(rawID)
			if err != nil {
				errors = append(errors, bulkItemError{
					Index:   i,
					Code:    "invalid_id",
					Message: err.Error(),
				})
				continue
			}

			existing, err := admin.GetObject(ctx, id)
			if err != nil {
				errors = append(errors, bulkItemError{
					Index:   i,
					Code:    "not_found",
					Message: "Object not found",
				})
				continue
			}
			if !admin.HasChangePermission(ctx, user, existing) {
				errors = append(errors, bulkItemError{
					Index:   i,
					Code:    "permission_denied",
					Message: "You don't have permission to change this object",
				})
				continue
			}

			obj, err := admin.UpdateObject(ctx, id, payload.Data)
			if err != nil {
				f := classifyWriteErrorWithRequest(req, "update_failed", err)
				if f.status >= http.StatusInternalServerError {
					apierrors.RecordRequestError(ctx, gosazerrors.WithStack(err))
				}
				errors = append(errors, bulkItemError{
					Index:   i,
					Code:    f.code,
					Message: f.message,
				})
				continue
			}
			safe, err := safeAdminObject(admin, obj)
			if err != nil {
				respondInternalError(w, req, "serialization_failed", "Unable to serialize object", err)
				return
			}
			objects = append(objects, safe)
		}

		if len(objects) == 0 {
			bulkFailure(w, req, "update_failed", "Failed to update any objects", errors)
			return
		}

		status := http.StatusOK
		if len(errors) > 0 {
			status = http.StatusMultiStatus
		}

		response := map[string]interface{}{
			"updated": len(objects),
			"objects": objects,
		}
		if len(errors) > 0 {
			response["errors"] = errors
		}

		respondJSON(w, status, response)
	}
}

func normalizeBulkID(rawID interface{}) (interface{}, error) {
	switch id := rawID.(type) {
	case float64:
		if id != float64(int64(id)) {
			return nil, fmt.Errorf("ID must be an integer")
		}
		return int64(id), nil
	case int:
		return int64(id), nil
	case int64:
		return id, nil
	case string:
		trimmed := strings.TrimSpace(id)
		if trimmed == "" {
			return nil, fmt.Errorf("ID cannot be empty")
		}
		if parsed, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
			return parsed, nil
		}
		return trimmed, nil
	default:
		return nil, fmt.Errorf("ID must be a string or number")
	}
}

// handleBulkDelete deletes multiple objects
func (r *Router) handleBulkDelete(admin core.AdminInterface) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		ctx := req.Context()
		user, _ := apicore.UserFromContext(ctx)

		// Check delete permission
		if !admin.HasDeletePermission(ctx, user, nil) {
			respondError(w, http.StatusForbidden, "permission_denied", "You don't have permission to delete this model", nil)
			return
		}

		var payload struct {
			IDs []interface{} `json:"ids"`
		}
		if err := json.NewDecoder(req.Body).Decode(&payload); err != nil {
			respondError(w, http.StatusBadRequest, "invalid_body", err.Error(), nil)
			return
		}
		if len(payload.IDs) == 0 {
			respondError(w, http.StatusBadRequest, "invalid_body", "Request body must include at least one ID", nil)
			return
		}

		deleted := 0
		errors := make([]bulkItemError, 0)

		for i, rawID := range payload.IDs {
			id, err := normalizeBulkID(rawID)
			if err != nil {
				errors = append(errors, bulkItemError{
					Index:   i,
					Code:    "invalid_id",
					Message: err.Error(),
				})
				continue
			}

			existing, err := admin.GetObject(ctx, id)
			if err != nil {
				errors = append(errors, bulkItemError{
					Index:   i,
					Code:    "not_found",
					Message: "Object not found",
				})
				continue
			}
			if !admin.HasDeletePermission(ctx, user, existing) {
				errors = append(errors, bulkItemError{
					Index:   i,
					Code:    "permission_denied",
					Message: "You don't have permission to delete this object",
				})
				continue
			}

			if err := admin.DeleteObject(ctx, id); err != nil {
				status, code, message := deleteFailure(err)
				if status >= http.StatusInternalServerError {
					apierrors.RecordRequestError(ctx, gosazerrors.WithStack(err))
				}
				errors = append(errors, bulkItemError{
					Index:   i,
					Code:    code,
					Message: message,
				})
				continue
			}

			deleted++
		}

		if deleted == 0 {
			bulkFailure(w, req, "delete_failed", "Failed to delete any objects", errors)
			return
		}

		if len(errors) > 0 {
			respondJSON(w, http.StatusMultiStatus, map[string]interface{}{
				"deleted": deleted,
				"errors":  errors,
			})
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
