package rest

import (
	"cmp"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/gosaz-dev/gosaz/admin/core"
	apicore "github.com/gosaz-dev/gosaz/api/core"
	"github.com/gosaz-dev/gosaz/audit"
)

const (
	defaultActivityLimit    = 50
	maxActivityLimit        = 200
	maxAuditActivityEntries = 1000
)

// ActivityResponse represents the paginated response for GET /activity.
type ActivityResponse struct {
	Results []core.LogEntry `json:"results"`
	Count   int             `json:"count"`
	Limit   int             `json:"limit"`
	Offset  int             `json:"offset"`
}

func parseActivityParams(req *http.Request) (limit int, offset int, model string, code string, msg string) {
	limit = defaultActivityLimit
	if limitStr := strings.TrimSpace(req.URL.Query().Get("limit")); limitStr != "" {
		parsed, err := strconv.Atoi(limitStr)
		if err != nil || parsed < 1 || parsed > maxActivityLimit {
			return 0, 0, "", "invalid_limit", "limit must be an integer between 1 and 200"
		}
		limit = parsed
	}

	offset = 0
	if offsetStr := strings.TrimSpace(req.URL.Query().Get("offset")); offsetStr != "" {
		parsed, err := strconv.Atoi(offsetStr)
		if err != nil || parsed < 0 {
			return 0, 0, "", "invalid_offset", "offset must be a non-negative integer"
		}
		offset = parsed
	}

	model = strings.TrimSpace(req.URL.Query().Get("model"))
	return limit, offset, model, "", ""
}

// handleActivity returns global recent audit activity across all permitted models,
// combining admin change history (gosaz_admin_log) and successful business
// operation audit events (gosaz_audit_events).
func (r *Router) handleActivity(w http.ResponseWriter, req *http.Request) {
	limit, offset, modelFilter, errCode, errMsg := parseActivityParams(req)
	if errCode != "" {
		respondError(w, http.StatusBadRequest, errCode, errMsg, nil)
		return
	}

	if (r.history == nil && r.auditReader == nil) || r.registry == nil {
		respondJSON(w, http.StatusOK, ActivityResponse{
			Results: []core.LogEntry{},
			Count:   0,
			Limit:   limit,
			Offset:  offset,
		})
		return
	}

	ctx := req.Context()
	user, _ := apicore.UserFromContext(ctx)

	var filterAdmin core.AdminInterface
	queryModel := ""
	if modelFilter != "" {
		admin, err := r.registry.Get(modelFilter)
		if err != nil || admin == nil || !admin.HasModulePermission(ctx, user) || !admin.HasViewPermission(ctx, user, nil) {
			respondJSON(w, http.StatusOK, ActivityResponse{
				Results: []core.LogEntry{},
				Count:   0,
				Limit:   limit,
				Offset:  offset,
			})
			return
		}
		filterAdmin = admin
		queryModel = admin.ModelName()
	}

	var historyEntries []core.LogEntry
	if r.history != nil {
		var err error
		historyEntries, err = r.history.GetHistory(ctx, queryModel, "")
		if err != nil {
			respondInternalError(w, req, "history_failed", "Failed to load activity history", err)
			return
		}
	}

	var auditEvents []audit.Event
	if r.auditReader != nil {
		auditQuery := audit.Query{
			Outcome: audit.OutcomeSuccess,
			Limit:   maxAuditActivityEntries,
		}
		if filterAdmin != nil {
			auditQuery.Models = adminModelAliases(filterAdmin)
		}
		var err error
		auditEvents, err = r.auditReader.List(ctx, auditQuery)
		if err != nil {
			respondInternalError(w, req, "audit_history_failed", "Failed to load operation audit history", err)
			return
		}
	}

	type modelAccess struct {
		admin   core.AdminInterface
		allowed bool
	}
	type objectKey struct {
		model    string
		objectID string
	}
	accessCache := make(map[string]modelAccess)
	objectAccessCache := make(map[objectKey]bool)

	resolveModelAccess := func(modelName string) modelAccess {
		key := strings.ToLower(strings.TrimSpace(modelName))
		if key == "" {
			return modelAccess{}
		}
		if access, cached := accessCache[key]; cached {
			return access
		}
		admin, err := r.registry.Get(modelName)
		allowed := err == nil && admin != nil &&
			admin.HasModulePermission(ctx, user) &&
			admin.HasViewPermission(ctx, user, nil)
		access := modelAccess{admin: admin, allowed: allowed}
		accessCache[key] = access
		return access
	}

	allowObject := func(access modelAccess, objectID string) bool {
		if objectID == "" || access.admin == nil {
			return true
		}
		objKey := objectKey{model: strings.ToLower(access.admin.ModelName()), objectID: objectID}
		if objAllowed, cached := objectAccessCache[objKey]; cached {
			return objAllowed
		}
		objAllowed := true
		if id, idErr := normalizePathID(objectID); idErr == nil {
			if obj, getErr := access.admin.GetObject(ctx, id); getErr == nil && obj != nil {
				objAllowed = access.admin.HasViewPermission(ctx, user, obj)
			}
		}
		objectAccessCache[objKey] = objAllowed
		return objAllowed
	}

	visible := make([]core.LogEntry, 0, len(historyEntries)+len(auditEvents))
	for _, entry := range historyEntries {
		access := resolveModelAccess(entry.ModelName)
		if !access.allowed || !allowObject(access, entry.ObjectID) {
			continue
		}
		visible = append(visible, filterHistoryEntry(access.admin, entry))
	}

	mergedAuditCount := 0
	for _, event := range auditEvents {
		if event.Outcome != audit.OutcomeSuccess {
			continue
		}
		access := resolveModelAccess(event.Model)
		if !access.allowed {
			continue
		}
		if filterAdmin != nil && !strings.EqualFold(access.admin.ModelName(), filterAdmin.ModelName()) {
			continue
		}
		if !allowObject(access, event.ObjectID) {
			continue
		}
		entry := auditEventToLogEntry(event, access.admin.ModelName())
		visible = append(visible, filterHistoryEntry(access.admin, entry))
		mergedAuditCount++
	}

	if mergedAuditCount > 0 {
		sortActivityEntries(visible)
	}

	count := len(visible)
	var page []core.LogEntry
	if offset >= count {
		page = []core.LogEntry{}
	} else {
		end := offset + limit
		if end > count {
			end = count
		}
		page = visible[offset:end]
	}

	respondJSON(w, http.StatusOK, ActivityResponse{
		Results: page,
		Count:   count,
		Limit:   limit,
		Offset:  offset,
	})
}

func adminModelAliases(admin core.AdminInterface) []string {
	if admin == nil {
		return nil
	}
	seen := make(map[string]struct{}, 3)
	aliases := make([]string, 0, 3)
	add := func(value string) {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			return
		}
		key := strings.ToLower(trimmed)
		if _, exists := seen[key]; exists {
			return
		}
		seen[key] = struct{}{}
		aliases = append(aliases, trimmed)
	}
	add(admin.ModelName())
	t := admin.ModelType()
	for t != nil && t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t != nil {
		add(t.String())
		add(t.Name())
	}
	return aliases
}

func auditEventToLogEntry(event audit.Event, normalizedModel string) core.LogEntry {
	id := event.ID
	if id > 0 {
		// Negate audit event IDs so they stay deterministic and never collide
		// with positive gosaz_admin_log IDs in UI lists.
		id = -id
	}
	action := core.ActionType(strings.TrimSpace(event.Operation))
	if action == "" {
		action = core.ActionChange
	}
	modelName := normalizedModel
	if modelName == "" {
		modelName = event.Model
	}
	return core.LogEntry{
		ID:            id,
		Timestamp:     event.OccurredAt,
		UserID:        event.ActorID,
		ModelName:     modelName,
		ObjectID:      event.ObjectID,
		ObjectRepr:    event.ObjectRepr,
		Action:        action,
		ChangeStats:   event.Changes,
		Source:        event.Source,
		Operation:     event.Operation,
		Outcome:       string(event.Outcome),
		CorrelationID: event.CorrelationID,
	}
}

func sortActivityEntries(entries []core.LogEntry) {
	slices.SortStableFunc(entries, func(a, b core.LogEntry) int {
		if !a.Timestamp.Equal(b.Timestamp) {
			if a.Timestamp.After(b.Timestamp) {
				return -1
			}
			return 1
		}
		aAudit := a.ID < 0
		bAudit := b.ID < 0
		if aAudit != bAudit {
			if !aAudit {
				return -1
			}
			return 1
		}
		if aAudit {
			return cmp.Compare(a.ID, b.ID)
		}
		return cmp.Compare(b.ID, a.ID)
	})
}
