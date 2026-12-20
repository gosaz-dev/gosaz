package rest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/gosaz-dev/gosaz/admin/core"
	apicore "github.com/gosaz-dev/gosaz/api/core"
	"github.com/gosaz-dev/gosaz/audit"
	"github.com/gosaz-dev/gosaz/identity/models"
	"github.com/gosaz-dev/gosaz/identity/principal"
	"github.com/gosaz-dev/gosaz/identity/repository"
)

// Router handles all admin API routes
type Router struct {
	registry *core.Registry
	prefix   string
	// adminPrefix is the public mount path of the admin UI, used for
	// absolute URLs in search results. Defaults to "/admin".
	adminPrefix   string
	authenticator LoginAuthenticator
	users         AdminUserStore

	// The stores the handlers use. SetStores configures them.
	// If a store is nil, routes requiring it return HTTP 503.
	tokens        TokenStore
	savedViews    SavedViewStore
	loginAttempts LoginAttemptStore
	history       core.HistoryManager
	auditReader   audit.Reader

	extensionsMu sync.RWMutex
	extensions   []ExtensionMetadata

	siteTitle   string
	siteVersion string

	// corsAllowedOrigins is the exact-origin allow-list for credentialed
	// cross-origin admin API requests. Empty means CORS middleware is not
	// installed at all (same-origin only).
	corsAllowedOrigins []string
}

// AdminUserStore resolves token subjects to current identity records.
type AdminUserStore interface {
	GetByUsername(context.Context, string) (*models.User, error)
}

// Stores are the stores the admin API keeps its state in. A nil field
// leaves that store unconfigured; routes requiring it return HTTP 503.
type Stores struct {
	Tokens        TokenStore
	SavedViews    SavedViewStore
	LoginAttempts LoginAttemptStore
}

// NewRouter creates a new admin API router.
// Stores must be configured via SetStores; routes requiring a store
// return HTTP 503 (Service Unavailable) if the corresponding store is nil.
func NewRouter(registry *core.Registry) *Router {
	return &Router{
		registry: registry,
		prefix:   "/api",
		// adminPrefix is the public path the admin UI is served from. It is
		// used to build absolute URLs (e.g. in global search results).
		adminPrefix: "/admin",
	}
}

// SetStores replaces the stores for tokens, saved views and login
// attempts. Nil fields keep the current store.
func (r *Router) SetStores(stores Stores) *Router {
	if stores.Tokens != nil {
		r.tokens = stores.Tokens
	}
	if stores.SavedViews != nil {
		r.savedViews = stores.SavedViews
	}
	if stores.LoginAttempts != nil {
		r.loginAttempts = stores.LoginAttempts
	}
	return r
}

// SetExtensions configures the admin extensions reported in metadata.
func (r *Router) SetExtensions(exts []ExtensionMetadata) *Router {
	r.extensionsMu.Lock()
	defer r.extensionsMu.Unlock()
	r.extensions = make([]ExtensionMetadata, len(exts))
	copy(r.extensions, exts)
	return r
}

// SetUserRepository configures the identity store used to resolve bearer-token
// subjects before granting access to the admin API.
func (r *Router) SetUserRepository(users AdminUserStore) *Router {
	r.users = users
	return r
}

// SetHistory configures the shared history manager used by global activity endpoints.
func (r *Router) SetHistory(history core.HistoryManager) *Router {
	r.history = history
	return r
}

// SetAuditReader configures the audit event reader merged into global activity
// and per-record history endpoints.
func (r *Router) SetAuditReader(reader audit.Reader) *Router {
	r.auditReader = reader
	return r
}

// SetSiteInfo configures the site title and version returned by /config.
func (r *Router) SetSiteInfo(title, version string) {
	r.siteTitle = strings.TrimSpace(title)
	r.siteVersion = strings.TrimSpace(version)
}

// ValidateCORSOrigins checks that every origin is an absolute http or https
// origin with no path, query, fragment or trailing slash. "*" is rejected
// because the admin API sends credentials, and the Fetch spec forbids wildcard
// origins on credentialed requests.
func ValidateCORSOrigins(origins []string) error {
	for _, origin := range origins {
		if origin == "*" {
			return fmt.Errorf("invalid CORS origin %q: wildcard origins are not allowed with credentials", origin)
		}
		parsed, err := url.Parse(origin)
		if err != nil {
			return fmt.Errorf("invalid CORS origin %q: %v", origin, err)
		}
		if parsed.Scheme != "http" && parsed.Scheme != "https" {
			return fmt.Errorf("invalid CORS origin %q: scheme must be http or https", origin)
		}
		if parsed.Host == "" {
			return fmt.Errorf("invalid CORS origin %q: host is required", origin)
		}
		if parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
			return fmt.Errorf("invalid CORS origin %q: must not include a path, query or fragment", origin)
		}
	}
	return nil
}

// SetCORSAllowedOrigins enables credentialed CORS for exactly the given
// origins. The default (empty) installs no CORS middleware, so browsers enforce
// the same-origin policy for the embedded admin UI and the Vite dev proxy.
// Invalid origins panic: this is startup configuration and must fail loudly.
func (r *Router) SetCORSAllowedOrigins(origins []string) *Router {
	if err := ValidateCORSOrigins(origins); err != nil {
		panic(fmt.Sprintf("admin/api/rest: SetCORSAllowedOrigins: %v", err))
	}
	r.corsAllowedOrigins = append([]string(nil), origins...)
	return r
}

// WithAdminPrefix sets the public path prefix of the admin UI (default
// "/admin") so generated URLs stay correct on custom mount points.
func (r *Router) WithAdminPrefix(prefix string) *Router {
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		prefix = "/admin"
	}
	if !strings.HasPrefix(prefix, "/") {
		prefix = "/" + prefix
	}
	r.adminPrefix = strings.TrimRight(prefix, "/")
	if r.adminPrefix == "" {
		r.adminPrefix = "/"
	}
	return r
}

// RegisterRoutes registers all admin routes
func (r *Router) RegisterRoutes(router chi.Router) {
	router.Route(r.prefix, func(sub chi.Router) {
		// Middleware. Request logging and panic recovery are owned by the
		// server middleware stack (log.Middleware and ErrorHandler); do not add
		// chi's stdlib logger or Recoverer here. Standalone routers that mount
		// the admin API without the server should add their own, for example
		// server.DefaultMiddlewares().
		//
		// CORS is off by default: the admin UI is served same-origin (embedded
		// assets, or the Vite dev server proxying /api), so browsers already
		// enforce the same-origin policy. Cross-origin deployments opt in with
		// SetCORSAllowedOrigins; only those exact origins are echoed back, and
		// credentials stay enabled because "*" is not a valid allow-list entry.
		if len(r.corsAllowedOrigins) > 0 {
			sub.Use(cors.Handler(cors.Options{
				AllowedOrigins:   r.corsAllowedOrigins,
				AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
				AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
				ExposedHeaders:   []string{"Link"},
				AllowCredentials: true,
				MaxAge:           300,
			}))
		}

		// Auth endpoints
		sub.Post("/login", r.handleLogin)

		sub.Group(func(protected chi.Router) {
			protected.Use(r.authMiddleware)

			// Auth endpoints
			protected.Post("/logout", r.handleLogout)

			// Configuration endpoint
			protected.Get("/config", r.handleConfig)

			// Metadata endpoints
			protected.Get("/meta", r.handleMetaList)
			protected.Get("/meta/{model}", r.handleMetaDetail)

			// Global search
			protected.Get("/search", r.handleGlobalSearch)

			// Global activity
			protected.Get("/activity", r.handleActivity)

			// Plugin page endpoint
			protected.Get("/plugins/{plugin}/pages/{page}", r.handlePluginPage)

			// Saved views
			protected.Route("/saved-views/{model}", func(viewRouter chi.Router) {
				viewRouter.Get("/", r.handleSavedViewsList)
				viewRouter.Post("/", r.handleSavedViewSave)
				viewRouter.Delete("/{id}", r.handleSavedViewDelete)
			})

			// Model routes (registered dynamically)
			r.registerModelRoutes(protected)
		})
	})
}

func (r *Router) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		token, err := bearerToken(req.Header.Get("Authorization"))
		if err != nil {
			respondError(w, http.StatusUnauthorized, "authentication_required", "Authentication required", nil)
			return
		}

		if r.tokens == nil {
			respondError(w, http.StatusServiceUnavailable, "token_store_unavailable", "Token store is not configured", nil)
			return
		}

		username, ok, err := r.tokens.ValidateToken(req.Context(), token)
		if err != nil {
			respondServiceUnavailable(w, req, "token_store_unavailable", "Could not verify the token", err)
			return
		}
		if !ok {
			respondError(w, http.StatusUnauthorized, "authentication_required", "Invalid or expired token", nil)
			return
		}

		var user *models.User
		var userErr error
		if r.users != nil {
			user, userErr = r.users.GetByUsername(req.Context(), username)
		}
		if user != nil && userErr != nil {
			respondServiceUnavailable(w, req, "user_store_unavailable", "Could not resolve the admin user", userErr)
			return
		}
		if user == nil {
			// Configured credentials are an independent admin identity source.
			// They remain usable when the identity table is absent or unavailable,
			// while a resolved identity row always takes precedence (including an
			// inactive or non-staff row, which must not be bypassed).
			user = configuredCredentialUser(username)
			if user == nil {
				if errors.Is(userErr, repository.ErrUserNotFound) || userErr == nil {
					respondErrorReq(w, req, http.StatusUnauthorized, "authentication_required", "Admin user could not be resolved", nil)
				} else {
					respondServiceUnavailable(w, req, "user_store_unavailable", "Could not resolve the admin user", userErr)
				}
				return
			}
		}
		principalValue, err := principal.FromUser(user)
		if err != nil {
			respondError(w, http.StatusUnauthorized, "authentication_required", "Admin user is unavailable", nil)
			return
		}
		if !user.IsStaff && !user.IsSuperuser {
			respondError(w, http.StatusForbidden, "permission_denied", "Staff access is required", nil)
			return
		}
		ctx := apicore.WithUser(req.Context(), user)
		ctx = apicore.WithPrincipal(ctx, principalValue)
		next.ServeHTTP(w, req.WithContext(ctx))
	})
}

// registerModelRoutes registers routes for each model
func (r *Router) registerModelRoutes(router chi.Router) {
	all := r.registry.GetAll()
	names := make([]string, 0, len(all))
	structNameCount := make(map[string]int, len(all))
	for name, modelAdmin := range all {
		names = append(names, name)
		if modelAdmin.ModelType() != nil {
			if structName := modelAdmin.ModelType().Name(); structName != "" {
				structNameCount[structName]++
			}
		}
	}
	sort.Strings(names)

	for _, name := range names {
		admin := all[name]
		basePaths := []string{fmt.Sprintf("/%s", name)}
		if admin.ModelType() != nil {
			structName := admin.ModelType().Name()
			if structName != "" && structName != name && structNameCount[structName] == 1 {
				if _, collidesWithCanonical := all[structName]; !collidesWithCanonical {
					basePaths = append(basePaths, fmt.Sprintf("/%s", structName))
				}
			}
		}

		for _, basePath := range basePaths {
			router.Route(basePath, func(sub chi.Router) {
				// List and create
				sub.Get("/", r.handleList(admin))
				sub.Get("/export", r.handleExport(admin))
				sub.Post("/", r.handleCreate(admin))

				// Detail, update, delete
				sub.Route("/{id}", func(subDetail chi.Router) {
					subDetail.Get("/", r.handleDetail(admin))
					subDetail.Get("/history", r.handleHistory(admin))
					subDetail.Patch("/", r.handleUpdate(admin))
					subDetail.Put("/", r.handleReplace(admin))
					subDetail.Delete("/", r.handleDelete(admin))
				})

				// Bulk operations
				sub.Post("/bulk-create", r.handleBulkCreate(admin))
				sub.Post("/bulk-update", r.handleBulkUpdate(admin))
				sub.Delete("/bulk-delete", r.handleBulkDelete(admin))

				// Actions
				sub.Post("/action/{action}", r.handleAction(admin))

				// Autocomplete
				sub.Get("/autocomplete", r.handleAutocomplete(admin))
			})
		}
	}
}

// handleAction executes a bulk action
func (r *Router) handleAction(admin core.AdminInterface) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		ctx := req.Context()
		user, _ := apicore.UserFromContext(ctx)
		actionName := chi.URLParam(req, "action")

		// Check change permission (actions typically require change permission)
		if !admin.HasChangePermission(ctx, user, nil) {
			respondError(w, http.StatusForbidden, "permission_denied", "You don't have permission to execute actions", nil)
			return
		}

		// Parse request
		var request core.BulkActionRequest
		if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
			respondError(w, http.StatusBadRequest, "invalid_body", err.Error(), nil)
			return
		}
		if len(request.IDs) == 0 {
			respondError(w, http.StatusBadRequest, "invalid_body", "Request body must include at least one ID", nil)
			return
		}
		if len(request.IDs) > core.MaxBulkActionIDs {
			respondError(w, http.StatusBadRequest, "too_many_ids", fmt.Sprintf("cannot execute action on more than %d items", core.MaxBulkActionIDs), nil)
			return
		}

		// Call implementation
		response, err := admin.ExecuteAction(ctx, actionName, request.IDs, request.Params)
		if err != nil {
			if errors.Is(err, core.ErrActionNotFound) {
				respondErrorReq(w, req, http.StatusNotFound, "action_not_found", err.Error(), nil)
				return
			}
			respondInternalError(w, req, "action_failed", "Action failed", err)
			return
		}

		status := http.StatusOK
		if bulkResponse, ok := response.(*core.BulkActionResponse); ok {
			status = actionResponseStatusCode(bulkResponse)
		}

		respondJSON(w, status, response)
	}
}

func actionResponseStatusCode(response *core.BulkActionResponse) int {
	if response == nil || len(response.Errors) == 0 {
		return http.StatusOK
	}
	if response.Affected > 0 {
		return http.StatusMultiStatus
	}
	return http.StatusBadRequest
}

// handleGlobalSearch handles global search across all models
func (r *Router) handleGlobalSearch(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	user, _ := apicore.UserFromContext(ctx)
	query := req.URL.Query().Get("q")

	if query == "" {
		respondError(w, http.StatusBadRequest, "missing_query", "Search query is required", nil)
		return
	}

	// Optional `models` param (comma-separated) restricts the search scope.
	allowedModels := make(map[string]bool)
	if modelsParam := strings.TrimSpace(req.URL.Query().Get("models")); modelsParam != "" {
		for _, name := range strings.Split(modelsParam, ",") {
			if trimmed := strings.TrimSpace(name); trimmed != "" {
				allowedModels[trimmed] = true
			}
		}
	}

	allAdmins := r.registry.GetAll()
	results := make([]core.SearchResultGroup, 0)

	adminBase := r.adminPrefix
	if adminBase == "" {
		adminBase = "/admin"
	}

	for name, admin := range allAdmins {
		if len(allowedModels) > 0 && !allowedModels[name] {
			continue
		}
		if !admin.HasViewPermission(ctx, user, nil) {
			continue
		}
		items, err := admin.Autocomplete(ctx, query, 5)
		if err != nil || len(items) == 0 {
			continue
		}
		items = visibleAutocompleteItems(ctx, admin, user, items)
		if len(items) == 0 {
			continue
		}

		group := core.SearchResultGroup{
			Model: name,
			Count: len(items),
			Items: make([]core.SearchResultItem, 0, len(items)),
		}

		for _, item := range items {
			group.Items = append(group.Items, core.SearchResultItem{
				ID:    item.Value,
				Title: item.Label,
				URL:   fmt.Sprintf("%s/%s/%v/view", strings.TrimRight(adminBase, "/"), name, item.Value),
			})
		}

		results = append(results, group)
	}

	respondJSON(w, http.StatusOK, core.SearchResponse{
		Results: results,
	})
}

// handlePluginPage returns the SDUI layout for a plugin page
func (r *Router) handlePluginPage(w http.ResponseWriter, req *http.Request) {
	pluginID := chi.URLParam(req, "plugin")
	pageID := chi.URLParam(req, "page")

	plugin, err := r.registry.GetPlugin(pluginID)
	if err != nil {
		respondError(w, http.StatusNotFound, "plugin_not_found", "Plugin not found", nil)
		return
	}

	pages := plugin.GetPages()
	if pages == nil {
		respondError(w, http.StatusNotFound, "page_not_found", "Page not found", nil)
		return
	}

	page, ok := pages[pageID]
	if !ok {
		respondError(w, http.StatusNotFound, "page_not_found", "Page not found", nil)
		return
	}

	respondJSON(w, http.StatusOK, page)
}
