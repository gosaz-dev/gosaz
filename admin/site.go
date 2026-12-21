package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/gosaz-dev/gosaz/admin/api/rest"
	"github.com/gosaz-dev/gosaz/admin/core"
	"github.com/gosaz-dev/gosaz/admin/ui"
	apierrors "github.com/gosaz-dev/gosaz/api/errors"
	"github.com/gosaz-dev/gosaz/audit"
	"github.com/gosaz-dev/gosaz/db"
	gosazerrors "github.com/gosaz-dev/gosaz/errors"
	"github.com/gosaz-dev/gosaz/identity/repository"
	"github.com/gosaz-dev/gosaz/orm"
	"github.com/gosaz-dev/gosaz/server"
	"github.com/gosaz-dev/gosaz/stores"
	"github.com/gosaz-dev/gosaz/stores/adminstore"
)

// Site represents an admin site instance
type Site struct {
	Name               string
	Title              string
	Header             string
	IndexTitle         string
	SiteURL            string
	db                 *db.DB
	registry           *core.Registry
	uiConfig           UIConfig
	loginAuthenticator rest.LoginAuthenticator
	userStore          rest.AdminUserStore
	// history and apiStores are set by UseDatabaseStores.
	history     core.HistoryManager
	auditReader audit.Reader
	apiStores   rest.Stores
	// corsAllowedOrigins is the exact-origin allow-list passed to the admin
	// REST router. Empty means no CORS middleware (same-origin only).
	corsAllowedOrigins []string
	storesErr          error
	storesErrOnce      sync.Once
	logger             any

	extensionsMu sync.RWMutex
	extensions   []Extension
}

// SetLoginAuthenticator sets the custom login authenticator for the admin site.
func (s *Site) SetLoginAuthenticator(a rest.LoginAuthenticator) {
	s.loginAuthenticator = a
}

// SetUserStore configures the identity records used to authorize admin API tokens.
func (s *Site) SetUserStore(users rest.AdminUserStore) *Site {
	s.userStore = users
	return s
}

// SetAuditReader overrides the audit event reader used by the admin activity
// and record history endpoints. When unset on a database-backed site, Gosaz
// automatically reads gosaz_audit_events once the audit migration is applied.
func (s *Site) SetAuditReader(reader audit.Reader) *Site {
	s.auditReader = reader
	return s
}

// SetCORSAllowedOrigins restricts which origins the admin REST API allows
// credentialed cross-origin requests from. By default no CORS middleware is
// installed, because the admin UI is served same-origin (embedded assets, or
// the Vite dev server proxying /api) and browsers already enforce the
// same-origin policy.
//
// Each origin must be an absolute http or https URL with a host and no path,
// query, fragment or trailing slash; "*" is rejected because the admin API
// sends credentials. Invalid origins panic, since this is startup
// configuration and must fail loudly.
func (s *Site) SetCORSAllowedOrigins(origins ...string) *Site {
	if err := rest.ValidateCORSOrigins(origins); err != nil {
		panic(fmt.Sprintf("admin: SetCORSAllowedOrigins: %v", err))
	}
	s.corsAllowedOrigins = append([]string(nil), origins...)
	return s
}

// UISource defines where the Admin UI assets come from
type UISource string

const (
	UISourceEmbedded UISource = "embedded" // Use UI files embedded in the gosaz binary
	UISourceStatic   UISource = "static"   // Use UI files from a local directory
	UISourceExternal UISource = "external" // Proxy the UI to a local dev server at ExternalURL (development only)
)

const adminContentSecurityPolicy = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob:; font-src 'self' data:; connect-src 'self'; object-src 'none'; " +
	"base-uri 'self'; frame-ancestors 'self'; form-action 'self'"

// UIConfig configures the Admin UI
type UIConfig struct {
	Source      UISource
	StaticDir   string
	EmbedFS     fs.FS
	Prefix      string // URL prefix for the admin site, e.g. "/admin"
	ExternalURL string // dev server URL used when Source == UISourceExternal, e.g. http://localhost:3000
}

func DefaultUIConfig() UIConfig {
	return UIConfig{
		Source:  UISourceEmbedded,
		Prefix:  "",
		EmbedFS: ui.GetFS(),
	}
}

// NewSite creates a new admin site
func NewSite(name string) *Site {
	return &Site{
		Name:       name,
		Title:      "Admin",
		Header:     "Administration",
		IndexTitle: "Site Administration",
		registry:   core.NewRegistry(),
		uiConfig:   DefaultUIConfig(),
	}
}

// WithUIConfig sets the UI configuration for the site
func (s *Site) WithUIConfig(config UIConfig) *Site {
	s.uiConfig = config
	return s
}

// SetDB sets the database connection for the site and all registered admins.
// It automatically applies database stores (tokens, login lockout, saved views,
// and change history) when given a database.
func (s *Site) SetDB(database *db.DB) *Site {
	s.bindDB(database)
	if database != nil {
		if err := s.useDatabaseStores(context.Background(), database); err != nil {
			s.storesErr = err
		}
	} else {
		s.storesErr = nil
		s.storesErrOnce = sync.Once{}
	}
	return s
}

func (s *Site) bindDB(database *db.DB) {
	s.db = database
	for _, registered := range s.registry.GetAll() {
		registered.SetDB(database)
	}
}

func (s *Site) database() *db.DB {
	if s.db != nil {
		return s.db
	}
	return orm.DefaultDB()
}

// UseDatabaseStores keeps the admin's bearer tokens, login lockout counts,
// saved views and change history in the site database. A site without an
// explicit database adopts the ORM default for both stores and registered
// models. The framework store tables must exist
// (saz migrate up, or stores.Migrate); otherwise it returns an error
// wrapping stores.ErrNotMigrated.
//
// Registered models whose config leaves HistoryManager unset, or uses
// admin.HistoryManager, write their history to the database; a model with
// its own HistoryManager keeps it. Call it before Handler.
func (s *Site) UseDatabaseStores(ctx context.Context) error {
	return s.useDatabaseStores(ctx, s.database())
}

func (s *Site) useDatabaseStores(ctx context.Context, database *db.DB) error {
	if database == nil {
		return errors.New("admin: UseDatabaseStores needs a database; call SetDB first or configure the ORM default with orm.SetDefaultDB")
	}
	if err := stores.CheckMigrated(ctx, database); err != nil {
		s.storesErr = err
		return err
	}
	shared, err := stores.New(database)
	if err != nil {
		s.storesErr = err
		return err
	}
	if s.db == nil {
		s.bindDB(database)
	}
	s.storesErr = nil
	s.storesErrOnce = sync.Once{}
	s.history = adminstore.NewHistory(shared)
	s.apiStores = rest.Stores{
		Tokens:        shared.AdminTokens(),
		SavedViews:    adminstore.NewSavedViews(shared),
		LoginAttempts: shared.LoginAttempts(adminLoginMaxFailures, adminLoginWindow),
	}
	for _, registered := range s.registry.GetAll() {
		useSiteHistory(registered, s.history)
	}
	return nil
}

// The admin login lockout policy, the same as the in-memory default: five
// failed logins per client IP or username lock it out for 15 minutes.
const (
	adminLoginMaxFailures = 5
	adminLoginWindow      = 15 * time.Minute
)

func useSiteHistory(registered core.AdminInterface, hm core.HistoryManager) {
	if hm == nil {
		return
	}
	if user, ok := registered.(interface{ UseSiteHistory(core.HistoryManager) }); ok {
		user.UseSiteHistory(hm)
	}
}

// GetUIConfig returns the current UI configuration
func (s *Site) GetUIConfig() UIConfig {
	return s.uiConfig
}

// GetRegistry returns the registry for this site
func (s *Site) GetRegistry() *core.Registry {
	return s.registry
}

// RegisterPlugin registers a plugin with the site
func (s *Site) RegisterPlugin(ctx context.Context, p core.Plugin) error {
	if err := s.registry.RegisterPlugin(p); err != nil {
		return err
	}
	return p.Init(ctx, s)
}

// IndexView handles the admin index/dashboard
func (s *Site) IndexView() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		allAdmins := s.registry.GetAll()

		models := make([]map[string]interface{}, 0, len(allAdmins))
		for name, admin := range allAdmins {
			models = append(models, map[string]interface{}{
				"name":        name,
				"verboseName": name, // Should ideally come from metadata
				"modelType":   admin.ModelType().String(),
			})
		}

		allPlugins := s.registry.GetAllPlugins()
		plugins := make([]map[string]interface{}, 0, len(allPlugins))
		for _, p := range allPlugins {
			plugins = append(plugins, map[string]interface{}{
				"id":          p.ID(),
				"name":        p.Name(),
				"menuEntries": p.GetMenuItems(),
			})
		}

		w.Header().Set("Content-Type", "application/json")
		respondJSON(w, r, http.StatusOK, map[string]interface{}{
			"models":  models,
			"plugins": plugins,
		})
	}
}

func respondJSON(w http.ResponseWriter, r *http.Request, status int, data interface{}) {
	body, err := json.Marshal(data)
	if err != nil {
		_ = server.SendErrorWithRequest(w, r, http.StatusInternalServerError, "Failed to encode response", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

func (s *Site) logStoresError(err error) {
	if s.logger != nil {
		type printfLogger interface {
			Printf(string, ...any)
		}
		type errLogger interface {
			Error(string, ...any)
		}
		if pl, ok := s.logger.(printfLogger); ok {
			pl.Printf("gosaz/admin: stores unavailable: %v", err)
			return
		}
		if el, ok := s.logger.(errLogger); ok {
			el.Error(fmt.Sprintf("gosaz/admin: stores unavailable: %v", err))
			return
		}
	}
	log.Printf("gosaz/admin: stores unavailable: %v", err)
}

// Handler returns the HTTP handler for the admin site
func (s *Site) Handler() http.Handler {
	if err := s.ValidateExtensions(); err != nil {
		panic(fmt.Sprintf("admin: invalid extension: %v", err))
	}

	if database := s.database(); database != nil && (s.db == nil || s.history == nil || s.apiStores.Tokens == nil) {
		if err := s.useDatabaseStores(context.Background(), database); err != nil {
			s.storesErr = err
		}
	}
	if s.storesErr != nil {
		s.storesErrOnce.Do(func() {
			s.logStoresError(s.storesErr)
		})
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			s.storesErrOnce.Do(func() {
				s.logStoresError(s.storesErr)
			})
			apierrors.RecordRequestError(r.Context(), gosazerrors.WithStackSkip(s.storesErr, 0))
			payload := map[string]string{
				"error": "admin stores unavailable: run saz migrate up",
			}
			if reqID := apierrors.GetRequestIDFromRequest(r); reqID != "" {
				payload["request_id"] = reqID
			}
			respondJSON(w, r, http.StatusServiceUnavailable, payload)
		})
	}

	r := chi.NewRouter()

	// 1. Register API Routes
	apiRouter := rest.NewRouter(s.registry)
	if len(s.corsAllowedOrigins) > 0 {
		apiRouter.SetCORSAllowedOrigins(s.corsAllowedOrigins)
	}
	siteTitle := strings.TrimSpace(s.Title)
	if siteTitle == "" || siteTitle == "Admin" {
		siteTitle = "Gosaz Admin"
	}
	apiRouter.SetSiteInfo(siteTitle, "")
	users := s.userStore
	if users == nil && s.db != nil {
		users = repository.NewUserRepository(s.db)
	}
	if users != nil {
		apiRouter.SetUserRepository(users)
	}
	if s.loginAuthenticator != nil {
		apiRouter.SetLoginAuthenticator(s.loginAuthenticator)
	}
	apiRouter.SetStores(s.apiStores)
	apiRouter.SetHistory(s.history)
	auditReader := s.auditReader
	if auditReader == nil && s.db != nil {
		auditReader = newOptionalSQLAuditReader(s.db)
	}
	if auditReader != nil {
		apiRouter.SetAuditReader(auditReader)
	}
	apiRouter.WithAdminPrefix(s.uiConfig.Prefix)

	var extInfos []rest.ExtensionMetadata
	s.extensionsMu.RLock()
	for _, ext := range s.extensions {
		extInfos = append(extInfos, rest.ExtensionMetadata{
			Name:    ext.Name,
			Version: ext.Version,
		})
	}
	s.extensionsMu.RUnlock()
	apiRouter.SetExtensions(extInfos)

	apiRouter.RegisterRoutes(r)

	// 2. Build Static UI Assets handler so extension routes can fall back to the SPA on browser navigation
	prefix := normalizeAdminPrefix(s.uiConfig.Prefix)
	transformOpt := server.WithIndexTransform(adminIndexTransform(prefix))
	var handler http.Handler
	var wrapCSP bool
	switch s.uiConfig.Source {
	case UISourceStatic:
		if s.uiConfig.StaticDir != "" {
			handler = server.StaticFiles("", s.uiConfig.StaticDir, server.WithPrefix(prefix), server.WithIndexFiles("index.html"), server.WithFallback("index.html"), server.WithDisableCache(true), transformOpt)
			wrapCSP = true
		}
	case UISourceEmbedded:
		if s.uiConfig.EmbedFS != nil {
			handler = server.StaticFS("", s.uiConfig.EmbedFS, server.WithPrefix(prefix), server.WithIndexFiles("index.html"), server.WithFallback("index.html"), server.WithDisableCache(true), transformOpt)
			wrapCSP = true
		}
	case UISourceExternal:
		target, err := validateExternalUIURL(s.uiConfig.ExternalURL)
		if err != nil {
			panic(fmt.Sprintf("admin: %v", err))
		}
		handler = httputil.NewSingleHostReverseProxy(target)
	}
	if handler != nil && wrapCSP {
		handler = withAdminCSP(handler)
	}

	// 3. Serve Extension Assets (with SPA fallback for browser navigation to /ext/<page>)
	s.mountExtensions(r, prefix, handler)

	if handler != nil {
		r.Handle("/*", handler)
		if prefix == "" {
			r.Handle("/", handler)
		}
	}

	return r
}

func validateExternalUIURL(raw string) (*url.URL, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, errors.New(`admin UI source "external" needs UIConfig.ExternalURL`)
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, fmt.Errorf("admin UI external URL %q must use http or https", raw)
	}
	host := u.Hostname()
	if !strings.EqualFold(host, "localhost") {
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			return nil, fmt.Errorf("admin UI external URL %q must point to localhost: the external source is for local UI development only", raw)
		}
	}
	return u, nil
}

func withAdminCSP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const header = "Content-Security-Policy"
		if _, present := w.Header()[header]; !present {
			w.Header().Set(header, adminContentSecurityPolicy)
		}
		next.ServeHTTP(w, r)
	})
}

func normalizeAdminPrefix(prefix string) string {
	prefix = strings.TrimSpace(prefix)
	prefix = strings.Trim(prefix, "/")
	if prefix == "" {
		return ""
	}
	return "/" + prefix
}

var headTagRegex = regexp.MustCompile(`(?i)<head(\s[^>]*)?>`)

func adminIndexTransform(prefix string) func([]byte) []byte {
	return func(content []byte) []byte {
		out := content

		// Rewrite build's default "/admin/" asset base to runtime prefix
		if prefix != "/admin" {
			out = bytes.ReplaceAll(out, []byte("\"/admin/"), []byte("\""+prefix+"/"))
			out = bytes.ReplaceAll(out, []byte("'/admin/"), []byte("'"+prefix+"/"))
		}

		// Inject runtime prefix meta tag immediately after <head> or prepend if absent
		metaTag := []byte(fmt.Sprintf(`<meta name="gosaz-admin-prefix" content="%s">`, html.EscapeString(prefix)))
		loc := headTagRegex.FindIndex(out)
		if loc != nil {
			res := make([]byte, 0, len(out)+len(metaTag))
			res = append(res, out[:loc[1]]...)
			res = append(res, metaTag...)
			res = append(res, out[loc[1]:]...)
			return res
		}

		res := make([]byte, 0, len(out)+len(metaTag))
		res = append(res, metaTag...)
		res = append(res, out...)
		return res
	}
}
