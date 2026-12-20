package rest

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/gosaz-dev/gosaz/admin/core"
	apicore "github.com/gosaz-dev/gosaz/api/core"
	"github.com/gosaz-dev/gosaz/audit"
)

// handleHistory returns change history for an object
func (r *Router) handleHistory(admin core.AdminInterface) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		ctx := req.Context()
		user, _ := apicore.UserFromContext(ctx)
		idStr := chi.URLParam(req, "id")

		if idStr == "" {
			respondError(w, http.StatusBadRequest, "invalid_id", "Missing ID", nil)
			return
		}

		if !admin.HasViewPermission(ctx, user, nil) {
			respondError(w, http.StatusForbidden, "permission_denied", "You don't have permission to view this object", nil)
			return
		}

		id, err := normalizePathID(idStr)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid_id", "Invalid ID format", nil)
			return
		}
		obj, err := admin.GetObject(ctx, id)
		if err != nil {
			respondError(w, http.StatusNotFound, "not_found", "Object not found", nil)
			return
		}
		if !admin.HasViewPermission(ctx, user, obj) {
			respondError(w, http.StatusForbidden, "permission_denied", "You don't have permission to view this object", nil)
			return
		}

		history, err := admin.GetHistory(ctx, idStr)
		if err != nil {
			respondInternalError(w, req, "history_failed", "Failed to load object history", err)
			return
		}

		entries := filterHistoryEntries(admin, history)
		if r.auditReader != nil {
			auditEvents, auditErr := r.auditReader.List(ctx, audit.Query{
				Models:   adminModelAliases(admin),
				ObjectID: idStr,
				Outcome:  audit.OutcomeSuccess,
				Limit:    maxAuditActivityEntries,
			})
			if auditErr != nil {
				respondInternalError(w, req, "history_failed", "Failed to load object audit history", auditErr)
				return
			}
			merged := 0
			for _, event := range auditEvents {
				if event.Outcome != audit.OutcomeSuccess || event.ObjectID != idStr {
					continue
				}
				entries = append(entries, filterHistoryEntry(admin, auditEventToLogEntry(event, admin.ModelName())))
				merged++
			}
			if merged > 0 {
				sortActivityEntries(entries)
			}
		}

		respondJSON(w, http.StatusOK, map[string]interface{}{
			"entries": entries,
		})
	}
}

func filterHistoryEntry(admin core.AdminInterface, entry core.LogEntry) core.LogEntry {
	if admin == nil {
		return entry
	}
	if filterer, ok := admin.(interface{ VisibleHistoryChanges(string) string }); ok {
		entry.ChangeStats = filterer.VisibleHistoryChanges(entry.ChangeStats)
		return entry
	}
	entry.ChangeStats = core.FilterHistoryChanges(entry.ChangeStats, hiddenResponseFields(admin))
	return entry
}

func filterHistoryEntries(admin core.AdminInterface, entries []core.LogEntry) []core.LogEntry {
	filtered := make([]core.LogEntry, len(entries))
	for i, entry := range entries {
		filtered[i] = filterHistoryEntry(admin, entry)
	}
	return filtered
}

// handleList returns a paginated list of objects
func (r *Router) handleList(admin core.AdminInterface) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		ctx := req.Context()
		user, _ := apicore.UserFromContext(ctx)

		// Check view permission
		if !admin.HasViewPermission(ctx, user, nil) {
			respondError(w, http.StatusForbidden, "permission_denied", "You don't have permission to view this model", nil)
			return
		}

		// Parse query parameters
		params := parseListParams(req)

		// Call implementation
		response, err := admin.ListObjects(ctx, params)
		if err != nil {
			respondInternalError(w, req, "list_failed", "Failed to list objects", err)
			return
		}
		response.Results = visibleAdminRows(ctx, admin, user, response.Results)

		if err := filterAdminList(ctx, admin, user, response); err != nil {
			respondInternalError(w, req, "serialization_failed", "Unable to serialize objects", err)
			return
		}
		r.attachDisplayLabels(ctx, admin, user, response)

		respondJSON(w, http.StatusOK, response)
	}
}

// handleDetail returns a single object
func (r *Router) handleDetail(admin core.AdminInterface) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		ctx := req.Context()
		user, _ := apicore.UserFromContext(ctx)
		idStr := chi.URLParam(req, "id")

		id, err := normalizePathID(idStr)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid_id", "Invalid ID format", nil)
			return
		}

		// Check view permission
		if !admin.HasViewPermission(ctx, user, nil) {
			respondError(w, http.StatusForbidden, "permission_denied", "You don't have permission to view this object", nil)
			return
		}

		// Call implementation
		obj, err := admin.GetObject(ctx, id)
		if err != nil {
			respondError(w, http.StatusNotFound, "not_found", "Object not found", nil)
			return
		}

		if !admin.HasViewPermission(ctx, user, obj) {
			respondError(w, http.StatusForbidden, "permission_denied", "You don't have permission to view this object", nil)
			return
		}
		respondAdminObjectReq(w, req, http.StatusOK, admin, obj)
	}
}

func normalizePathID(rawID string) (interface{}, error) {
	return normalizeBulkID(rawID)
}

// handleAutocomplete returns autocomplete suggestions
func (r *Router) handleAutocomplete(admin core.AdminInterface) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		ctx := req.Context()
		user, _ := apicore.UserFromContext(ctx)

		// Check view permission
		if !admin.HasViewPermission(ctx, user, nil) {
			respondError(w, http.StatusForbidden, "permission_denied", "You don't have permission to view this model", nil)
			return
		}

		field := req.URL.Query().Get("field")
		query := req.URL.Query().Get("q")
		limit := 10

		if limitStr := req.URL.Query().Get("limit"); limitStr != "" {
			if l, err := strconv.Atoi(limitStr); err == nil {
				limit = l
			}
		}
		// Clamp so a bad `limit` can neither blow up memory nor kill results.
		const maxAutocompleteLimit = 50
		if limit < 1 {
			limit = 10
		}
		if limit > maxAutocompleteLimit {
			limit = maxAutocompleteLimit
		}

		results, err := admin.Autocomplete(ctx, query, limit)
		if err != nil {
			respondInternalError(w, req, "autocomplete_failed", "Failed to load autocomplete suggestions", err)
			return
		}
		results = visibleAutocompleteItems(ctx, admin, user, results)

		_ = field // Currently not using field-specific autocomplete, but available for future

		respondJSON(w, http.StatusOK, core.AutocompleteResponse{
			Results: results,
		})
	}
}

// Helper types and functions

func parseListParams(req *http.Request) core.ListParams {
	params := core.ListParams{
		Page:    1,
		Filters: make(map[string]interface{}),
	}

	if pageStr := req.URL.Query().Get("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil && page > 0 {
			params.Page = page
		}
	}

	if pageSizeStr := req.URL.Query().Get("page_size"); pageSizeStr != "" {
		if pageSize, err := strconv.Atoi(pageSizeStr); err == nil && pageSize > 0 && pageSize <= 100 {
			params.PageSize = pageSize
		}
	}

	params.Search = req.URL.Query().Get("search")

	if ordering := req.URL.Query().Get("ordering"); ordering != "" {
		params.Ordering = strings.Split(ordering, ",")
	}

	// Parse filters from query params
	for key, values := range req.URL.Query() {
		if key == "page" || key == "page_size" || key == "search" || key == "ordering" || key == "format" {
			continue
		}
		if len(values) > 0 {
			params.Filters[key] = values[0]
		}
	}

	return params
}
