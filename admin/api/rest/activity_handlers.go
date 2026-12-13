package rest

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gosaz-dev/gosaz/admin/core"
	apicore "github.com/gosaz-dev/gosaz/api/core"
)

const (
	defaultActivityLimit = 50
	maxActivityLimit     = 200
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

// handleActivity returns global recent audit activity across all permitted models.
func (r *Router) handleActivity(w http.ResponseWriter, req *http.Request) {
	limit, offset, modelFilter, errCode, errMsg := parseActivityParams(req)
	if errCode != "" {
		respondError(w, http.StatusBadRequest, errCode, errMsg, nil)
		return
	}

	if r.history == nil || r.registry == nil {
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
		queryModel = admin.ModelName()
	}

	entries, err := r.history.GetHistory(ctx, queryModel, "")
	if err != nil {
		respondInternalError(w, req, "history_failed", "Failed to load activity history", err)
		return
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
	visible := make([]core.LogEntry, 0, len(entries))

	for _, entry := range entries {
		key := strings.ToLower(entry.ModelName)
		access, cached := accessCache[key]
		if !cached {
			admin, err := r.registry.Get(entry.ModelName)
			allowed := err == nil && admin != nil &&
				admin.HasModulePermission(ctx, user) &&
				admin.HasViewPermission(ctx, user, nil)
			access = modelAccess{admin: admin, allowed: allowed}
			accessCache[key] = access
		}
		if !access.allowed {
			continue
		}
		if entry.ObjectID != "" && access.admin != nil {
			objKey := objectKey{model: key, objectID: entry.ObjectID}
			objAllowed, objCached := objectAccessCache[objKey]
			if !objCached {
				objAllowed = true
				if id, idErr := normalizePathID(entry.ObjectID); idErr == nil {
					if obj, getErr := access.admin.GetObject(ctx, id); getErr == nil && obj != nil {
						objAllowed = access.admin.HasViewPermission(ctx, user, obj)
					}
				}
				objectAccessCache[objKey] = objAllowed
			}
			if !objAllowed {
				continue
			}
		}
		visible = append(visible, filterHistoryEntry(access.admin, entry))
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
