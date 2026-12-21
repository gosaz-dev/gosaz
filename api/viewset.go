package api

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"net/http"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gosaz-dev/gosaz/api/authentication"
	"github.com/gosaz-dev/gosaz/api/core"
	"github.com/gosaz-dev/gosaz/api/docs"
	apierrors "github.com/gosaz-dev/gosaz/api/errors"
	"github.com/gosaz-dev/gosaz/api/exceptions"
	"github.com/gosaz-dev/gosaz/api/parsers"
	"github.com/gosaz-dev/gosaz/api/permissions"
	"github.com/gosaz-dev/gosaz/api/renderers"
	"github.com/gosaz-dev/gosaz/api/throttling"
	"github.com/gosaz-dev/gosaz/api/versioning"
	gosazerrors "github.com/gosaz-dev/gosaz/errors"
	"github.com/gosaz-dev/gosaz/internal/customfields"
	"github.com/gosaz-dev/gosaz/orm"
	"github.com/gosaz-dev/gosaz/schema"
	gosazhttp "github.com/gosaz-dev/gosaz/server"
	"github.com/gosaz-dev/gosaz/validate"
	"go.uber.org/zap"
)

// MaxRequestBodySize is the maximum allowed request body size for create and update requests (1 MiB).
const MaxRequestBodySize = 1 << 20 // 1 MiB

// ViewSet is the base interface for all viewsets
type ViewSet interface {
	// List handles GET /resource/
	List(w http.ResponseWriter, r *http.Request)
	// Create handles POST /resource/
	Create(w http.ResponseWriter, r *http.Request)
	// Retrieve handles GET /resource/{id}/
	Retrieve(w http.ResponseWriter, r *http.Request)
	// Update handles PUT /resource/{id}/
	Update(w http.ResponseWriter, r *http.Request)
	// PartialUpdate handles PATCH /resource/{id}/
	PartialUpdate(w http.ResponseWriter, r *http.Request)
	// Destroy handles DELETE /resource/{id}/
	Destroy(w http.ResponseWriter, r *http.Request)
}

// BaseViewSet provides common viewset functionality
type BaseViewSet struct {
	Serializer func() Serializer
	Queryset   interface{} // This would be a QuerySet in real implementation
	Model      interface{}
	// ListFields restricts response keys returned by List (and computed fields) when non-empty.
	ListFields []string
	// DetailFields restricts response keys returned by Retrieve/Create/Update/PartialUpdate when non-empty.
	DetailFields []string
	// Filterable restricts list filters to the named model fields. When nil,
	// serialized schema fields are filterable for backward compatibility.
	Filterable []string
	// Searchable lists model fields searched case-insensitively (OR) by ?search=.
	Searchable []string
	// Ordering restricts ?ordering= to the named model fields when non-empty.
	Ordering []string
	// LookupField overrides the URL lookup column (default primary key "id").
	LookupField string
	// ExcludeResponseFields holds additional response keys to remove. Schema
	// fields with Serialize(false) are always excluded.
	ExcludeResponseFields []string
	// ReadOnlyRequestFields holds request keys ignored on create and update; nil accepts every field.
	ReadOnlyRequestFields []string
	// OperationOnlyFields holds fields that cannot be modified directly via generic updates.
	OperationOnlyFields []string
	// RejectUnknownRequestFields makes create and update fail with 400 when
	// the request body has a key that is not a model field, a declared
	// serializer field, or an ignored read-only key. False keeps the
	// historical behavior of silently ignoring unknown keys.
	RejectUnknownRequestFields bool
	// ReadOnly exposes only list and retrieve. Create, update, partial update
	// and destroy respond 405, and the Queryset needs only read operations.
	ReadOnly bool
	// Authentication uses the current defaults when nil; a non-nil empty slice disables authentication.
	Authentication []authentication.Authentication
	// Permissions uses the current defaults when nil; a non-nil empty slice disables permission checks.
	Permissions []permissions.Permission
	// Throttles uses the current defaults when nil; a non-nil empty slice disables throttling.
	Throttles []throttling.Throttle
	// Parsers uses the current defaults when nil (or [JSON] if no defaults are set).
	Parsers []parsers.Parser
	// Renderers uses the current defaults when nil (or [JSON] if no defaults are set).
	Renderers []renderers.Renderer
	// Versioning uses the current default versioning scheme when nil.
	Versioning versioning.Version
	// Pagination selects PageNumber, LimitOffset, or Auto pagination.
	Pagination PaginationStyle
	// PerPage overrides the default page size for list responses when > 0.
	PerPage int
	// RequestTimeout overrides Settings.RequestTimeout when > 0.
	RequestTimeout time.Duration
	ErrorWriter    func(http.ResponseWriter, *http.Request, error)
	// GetQueryset optionally scopes or replaces the base Queryset per request.
	GetQueryset func(r *http.Request, base interface{}) (interface{}, error)
	// PerformCreate optionally overrides persistence on Create.
	PerformCreate func(r *http.Request, instance interface{}) error
	// PerformUpdate optionally overrides persistence on Update and PartialUpdate.
	PerformUpdate func(r *http.Request, instance interface{}) error
	// PerformDestroy optionally overrides persistence on Destroy.
	PerformDestroy func(r *http.Request, instance interface{}) error

	actionMu sync.RWMutex
	action   string
}

type versionContextKey struct{}

func withRequestVersion(r *http.Request, version string) *http.Request {
	if r == nil {
		return r
	}
	return r.WithContext(context.WithValue(r.Context(), versionContextKey{}, version))
}

// RequestVersion returns the API version resolved for r, or an empty string if none was determined.
func RequestVersion(r *http.Request) string {
	if r == nil {
		return ""
	}
	if v, ok := r.Context().Value(versionContextKey{}).(string); ok {
		return v
	}
	return ""
}

// ActionFromContext returns the action name stored in ctx, or an empty string if none is set.
func ActionFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if action, ok := core.ActionFromContext(ctx); ok {
		return action
	}
	return ""
}

// GetActionFromRequest returns the action name stored in r's context, or an empty string if none is set.
func GetActionFromRequest(r *http.Request) string {
	if r == nil {
		return ""
	}
	return ActionFromContext(r.Context())
}

func withAction(r *http.Request, action string) *http.Request {
	if r == nil {
		return nil
	}
	return r.WithContext(core.WithAction(r.Context(), action))
}

// NewBaseViewSet creates a new base viewset
func NewBaseViewSet(serializer func() Serializer, queryset, model interface{}) *BaseViewSet {
	return &BaseViewSet{
		Serializer: serializer,
		Queryset:   queryset,
		Model:      model,
	}
}

// objectStore returns the store behind the Queryset. When the Queryset is not
// a manager it answers 500 "Manager not found" and reports false.
func (vs *BaseViewSet) objectStore(w http.ResponseWriter, r *http.Request) (objectStore, bool) {
	store, ok := objectStoreFor(vs.Queryset, vs.ReadOnly)
	if !ok {
		vs.handleException(w, r, apierrors.NewProblem(
			apierrors.ErrorTypeInternal,
			apierrors.CodeInternalError,
			http.StatusInternalServerError,
			"Internal Server Error",
			"Manager not found",
		))
	}
	return store, ok
}

// handleStoreError answers err from a store call. A Queryset missing the
// method is a 500 naming it; any other error goes through classify.
func (vs *BaseViewSet) handleStoreError(w http.ResponseWriter, r *http.Request, err error, classify func(error) error) {
	var missing *storeMethodError
	if errors.As(err, &missing) {
		vs.handleException(w, r, apierrors.NewProblem(
			apierrors.ErrorTypeInternal,
			apierrors.CodeInternalError,
			http.StatusInternalServerError,
			"Internal Server Error",
			missing.msg,
		))
		return
	}
	vs.handleException(w, r, classify(err))
}

// getManager gets the manager for operations
func (vs *BaseViewSet) getManager() reflect.Value {
	// If Queryset is set and looks like a manager (has Create method, or Get
	// for a read-only viewset), use it
	if vs.Queryset != nil {
		qsValue := reflect.ValueOf(vs.Queryset)
		qsType := qsValue.Type()

		required := "Create"
		if vs.ReadOnly {
			required = "Get"
		}
		// Use cached method lookup instead of MethodByName
		if _, ok := globalCache.GetMethod(qsType, required); ok {
			return qsValue
		}
	}

	return reflect.Value{}
}

// GetAction returns the dispatched action. Inside permission and throttle checks
// the view is request-scoped, so it returns that request's action; on the shared
// viewset it returns the most recently dispatched action.
func (vs *BaseViewSet) GetAction() string {
	vs.actionMu.RLock()
	defer vs.actionMu.RUnlock()
	return vs.action
}

// SetAction sets the fallback action name on BaseViewSet for backward compatibility.
// During normal HTTP request processing, actions are carried in the request context.
func (vs *BaseViewSet) SetAction(action string) {
	vs.actionMu.Lock()
	defer vs.actionMu.Unlock()
	vs.action = action
}

// authenticators returns the viewset's authentication classes, falling back to the configured defaults.
func (vs *BaseViewSet) authenticators() []authentication.Authentication {
	if vs.Authentication != nil {
		return vs.Authentication
	}
	return GetDefaultAuthentication()
}

// authenticateHeader returns the WWW-Authenticate challenge of the first
// authentication class, or "" when there is none or it cannot issue one.
// As in Django REST framework, only the first class is consulted.
func (vs *BaseViewSet) authenticateHeader(r *http.Request) string {
	authClasses := vs.authenticators()
	if len(authClasses) == 0 || authClasses[0] == nil {
		return ""
	}
	return authClasses[0].AuthenticateHeader(r)
}

// permissionDenied builds the error for a failed permission check. An
// unauthenticated request answers 401 Not Authenticated when the first
// authentication class can issue a WWW-Authenticate challenge; otherwise, and
// for authenticated requests, it answers 403 Permission Denied.
func (vs *BaseViewSet) permissionDenied(r *http.Request, message string) error {
	if _, authenticated := authentication.GetUserFromRequest(r); !authenticated && vs.authenticateHeader(r) != "" {
		return exceptions.NewNotAuthenticated("")
	}
	return exceptions.NewPermissionDenied(message)
}

func (vs *BaseViewSet) baseViewSet() *BaseViewSet {
	return vs
}

func (vs *BaseViewSet) authenticateRequest(r *http.Request) error {
	result, err := authentication.AuthenticateRequest(r, vs.authenticators())
	if err != nil {
		if errors.Is(err, authentication.ErrCSRFCheckFailed) {
			return exceptions.NewPermissionDenied(err.Error())
		}
		return exceptions.NewAuthenticationFailed(err.Error())
	}
	if result == nil {
		return nil
	}
	authentication.SetUserOnRequest(r, result.User)
	authentication.SetAuthOnRequest(r, result.Auth)
	return nil
}

// viewForRequest returns a request-scoped view carrying the request's action.
// When the request carries no action it returns vs unchanged.
func (vs *BaseViewSet) viewForRequest(r *http.Request) *BaseViewSet {
	action := GetActionFromRequest(r)
	if action == "" {
		return vs
	}
	return &BaseViewSet{
		Serializer:                 vs.Serializer,
		Queryset:                   vs.Queryset,
		Model:                      vs.Model,
		ListFields:                 vs.ListFields,
		DetailFields:               vs.DetailFields,
		Filterable:                 vs.Filterable,
		Searchable:                 vs.Searchable,
		Ordering:                   vs.Ordering,
		LookupField:                vs.LookupField,
		ExcludeResponseFields:      vs.ExcludeResponseFields,
		ReadOnlyRequestFields:      vs.ReadOnlyRequestFields,
		OperationOnlyFields:        vs.OperationOnlyFields,
		RejectUnknownRequestFields: vs.RejectUnknownRequestFields,
		ReadOnly:                   vs.ReadOnly,
		Authentication:             vs.Authentication,
		Permissions:                vs.Permissions,
		Throttles:                  vs.Throttles,
		Parsers:                    vs.Parsers,
		Renderers:                  vs.Renderers,
		Versioning:                 vs.Versioning,
		Pagination:                 vs.Pagination,
		PerPage:                    vs.PerPage,
		RequestTimeout:             vs.RequestTimeout,
		ErrorWriter:                vs.ErrorWriter,
		GetQueryset:                vs.GetQueryset,
		PerformCreate:              vs.PerformCreate,
		PerformUpdate:              vs.PerformUpdate,
		PerformDestroy:             vs.PerformDestroy,
		action:                     action,
	}
}

func (vs *BaseViewSet) checkPermissions(r *http.Request) error {
	perms := vs.Permissions
	if perms == nil {
		perms = GetDefaultPermissions()
	}
	reqView := vs.viewForRequest(r)
	for _, permission := range perms {
		if permission == nil {
			continue
		}
		if !permission.HasPermission(r, reqView) {
			return vs.permissionDenied(r, permission.GetMessage())
		}
	}
	return nil
}

func (vs *BaseViewSet) checkObjectPermissions(r *http.Request, object interface{}) error {
	perms := vs.Permissions
	if perms == nil {
		perms = GetDefaultPermissions()
	}
	reqView := vs.viewForRequest(r)
	for _, permission := range perms {
		if permission == nil {
			continue
		}
		if !permission.HasObjectPermission(r, reqView, object) {
			return vs.permissionDenied(r, permission.GetMessage())
		}
	}
	return nil
}

func (vs *BaseViewSet) checkThrottles(r *http.Request) error {
	throttles := vs.Throttles
	if throttles == nil {
		throttles = GetDefaultThrottles()
		if len(throttles) == 0 {
			throttles = DefaultThrottlesFromSettings()
		}
	}
	err := throttling.CheckThrottles(r, vs.viewForRequest(r), throttles)
	if err == nil {
		return nil
	}
	throttled, ok := err.(*throttling.ThrottledError)
	if !ok {
		return err
	}
	return exceptions.NewThrottled("Request was throttled", throttled.WaitDuration)
}

func (vs *BaseViewSet) checkRequest(w http.ResponseWriter, r *http.Request, action string) bool {
	vs.SetAction(action)
	if GetActionFromRequest(r) == "" {
		r = withAction(r, action)
	}
	checks := []func(*http.Request) error{
		vs.authenticateRequest,
		vs.checkPermissions,
		vs.checkThrottles,
	}
	for _, check := range checks {
		if err := check(r); err != nil {
			vs.handleException(w, r, err)
			return false
		}
	}
	return true
}

func (vs *BaseViewSet) handleException(w http.ResponseWriter, r *http.Request, err error) {
	switch err.(type) {
	case *exceptions.NotAuthenticated, *exceptions.AuthenticationFailed:
		if challenge := vs.authenticateHeader(r); challenge != "" {
			w.Header().Set("WWW-Authenticate", challenge)
		}
	}
	if vs.ErrorWriter != nil {
		vs.ErrorWriter(w, r, err)
		return
	}
	apierrors.WriteError(w, r, err)
}

func (vs *BaseViewSet) allowObject(w http.ResponseWriter, r *http.Request, object interface{}) bool {
	if err := vs.checkObjectPermissions(r, object); err != nil {
		vs.handleException(w, r, err)
		return false
	}
	return true
}

func (vs *BaseViewSet) effectiveParsers() []parsers.Parser {
	if vs.Parsers != nil {
		return vs.Parsers
	}
	if defaults := GetDefaultParsers(); len(defaults) > 0 {
		return defaults
	}
	return []parsers.Parser{parsers.NewJSONParser()}
}

func (vs *BaseViewSet) effectiveRenderers() []renderers.Renderer {
	if vs.Renderers != nil {
		return vs.Renderers
	}
	if defaults := GetDefaultRenderers(); len(defaults) > 0 {
		return defaults
	}
	return []renderers.Renderer{renderers.NewJSONRenderer()}
}

func (vs *BaseViewSet) effectiveVersioning() versioning.Version {
	if vs != nil && vs.Versioning != nil {
		return vs.Versioning
	}
	return GetDefaultVersioning()
}

func (vs *BaseViewSet) resolveVersion(w http.ResponseWriter, r *http.Request) (*http.Request, bool) {
	scheme := vs.effectiveVersioning()
	if scheme == nil {
		return r, true
	}
	version, err := scheme.DetermineVersion(r)
	if err != nil {
		vs.handleException(w, r, exceptions.NewNotFound("invalid version"))
		return r, false
	}
	return withRequestVersion(r, version), true
}

func (vs *BaseViewSet) selectRenderer(w http.ResponseWriter, r *http.Request) (renderers.Renderer, bool) {
	renderer := NewContentNegotiator(vs.effectiveRenderers(), nil).SelectRenderer(r)
	if renderer == nil {
		vs.handleException(w, r, exceptions.NewNotAcceptable("Not acceptable"))
		return nil, false
	}
	return renderer, true
}

func (vs *BaseViewSet) renderResponse(w http.ResponseWriter, r *http.Request, statusCode int, payload interface{}) {
	renderer, ok := vs.selectRenderer(w, r)
	if !ok {
		return
	}
	vs.renderWithRenderer(w, r, renderer, statusCode, payload)
}

func (vs *BaseViewSet) renderWithRenderer(w http.ResponseWriter, r *http.Request, renderer renderers.Renderer, statusCode int, payload interface{}) {
	if renderer == nil {
		vs.handleException(w, r, exceptions.NewNotAcceptable("Not acceptable"))
		return
	}
	if strings.EqualFold(renderer.Format(), "csv") || normalizeMediaType(renderer.MediaType()) == "text/csv" {
		payload = normalizeCSVPayload(payload)
	}
	body, err := renderer.Render(payload)
	if err != nil {
		vs.handleException(w, r, err)
		return
	}
	w.Header().Set("Content-Type", renderer.MediaType())
	w.WriteHeader(statusCode)
	_, _ = w.Write(body)
}

func normalizeCSVPayload(payload interface{}) interface{} {
	switch p := payload.(type) {
	case *PaginatedResponse:
		if p == nil || p.Results == nil {
			return []interface{}{}
		}
		return p.Results
	case PaginatedResponse:
		if p.Results == nil {
			return []interface{}{}
		}
		return p.Results
	case nil:
		return []interface{}{}
	}
	v := reflect.ValueOf(payload)
	switch v.Kind() {
	case reflect.Slice, reflect.Array:
		return payload
	case reflect.Map, reflect.Struct:
		return []interface{}{payload}
	case reflect.Ptr:
		if v.IsNil() {
			return []interface{}{}
		}
		switch v.Elem().Kind() {
		case reflect.Slice, reflect.Array:
			return v.Elem().Interface()
		case reflect.Map, reflect.Struct:
			return []interface{}{payload}
		}
	}
	return payload
}

func (vs *BaseViewSet) withTimeout(r *http.Request) (*http.Request, context.CancelFunc) {
	if r == nil {
		return r, func() {}
	}
	timeout := vs.RequestTimeout
	if timeout <= 0 {
		if s := GetSettings(); s != nil && s.RequestTimeout > 0 {
			timeout = s.RequestTimeout
		}
	}
	if timeout <= 0 {
		return r, func() {}
	}
	if deadline, hasDeadline := r.Context().Deadline(); hasDeadline && time.Until(deadline) <= timeout {
		return r, func() {}
	}
	ctx, cancel := context.WithTimeout(r.Context(), timeout)
	return r.WithContext(ctx), cancel
}

func (vs *BaseViewSet) resolveQueryset(r *http.Request) (interface{}, error) {
	if vs.GetQueryset == nil {
		return vs.Queryset, nil
	}
	return vs.GetQueryset(r, vs.Queryset)
}

func (vs *BaseViewSet) useLimitOffset(r *http.Request) bool {
	switch vs.Pagination {
	case PaginationLimitOffset:
		return true
	case PaginationPageNumber:
		return false
	default:
		if r == nil || r.URL == nil {
			return false
		}
		q := r.URL.Query()
		if q.Has("page") || q.Has("page_size") {
			return false
		}
		return q.Has("limit") || q.Has("offset")
	}
}

func (vs *BaseViewSet) lookupObject(w http.ResponseWriter, r *http.Request, qsObj interface{}) (interface{}, int64, bool, bool) {
	ctx := r.Context()
	rawParam := gosazhttp.GetParam(r, "id")
	if rawParam == "" {
		vs.handleException(w, r, apierrors.NewProblem(
			apierrors.ErrorTypeBadRequest,
			apierrors.CodeValidationError,
			http.StatusBadRequest,
			"Bad Request",
			"ID is required",
		))
		return nil, 0, false, false
	}

	if vs.LookupField == "" {
		id, err := strconv.ParseInt(rawParam, 10, 64)
		if err != nil {
			vs.handleException(w, r, apierrors.NewProblem(
				apierrors.ErrorTypeBadRequest,
				apierrors.CodeValidationError,
				http.StatusBadRequest,
				"Bad Request",
				"Invalid ID",
			))
			return nil, 0, false, false
		}
		if vs.GetQueryset == nil {
			store, ok := objectStoreFor(qsObj, true)
			if ok {
				instance, err := store.Get(ctx, id)
				if err != nil {
					vs.handleStoreError(w, r, err, lookupException)
					return nil, 0, false, false
				}
				return instance, id, true, true
			}
		}
		pkCol := primaryKeyOrdering(vs.Model)
		qs, ok := listSource(qsObj)
		if !ok {
			if store, hasStore := objectStoreFor(qsObj, true); hasStore {
				instance, err := store.Get(ctx, id)
				if err != nil {
					vs.handleStoreError(w, r, err, lookupException)
					return nil, 0, false, false
				}
				return instance, id, true, true
			}
			vs.handleException(w, r, apierrors.NewProblem(
				apierrors.ErrorTypeInternal,
				apierrors.CodeInternalError,
				http.StatusInternalServerError,
				"Internal Server Error",
				"Manager not found",
			))
			return nil, 0, false, false
		}
		filtered, err := qs.Filter(orm.F(pkCol).Eq(id))
		if err != nil {
			if vs.GetQueryset == nil {
				if store, hasStore := objectStoreFor(qsObj, true); hasStore {
					instance, getErr := store.Get(ctx, id)
					if getErr != nil {
						vs.handleStoreError(w, r, getErr, lookupException)
						return nil, 0, false, false
					}
					return instance, id, true, true
				}
			}
			vs.handleException(w, r, err)
			return nil, 0, false, false
		}
		if limited, err := filtered.Limit(1); err == nil {
			filtered = limited
		}
		rows, err := filtered.All(ctx)
		if err != nil {
			vs.handleStoreError(w, r, err, lookupException)
			return nil, 0, false, false
		}
		if len(rows) == 0 {
			vs.handleException(w, r, exceptions.NewNotFound("Not found"))
			return nil, 0, false, false
		}
		return rows[0], id, true, true
	}

	col, sf, found := resolveQueryField(vs.Model, vs.LookupField)
	if !found {
		col = vs.LookupField
	}
	var lookupVal interface{} = rawParam
	if found && (sf.Type == schema.TypeInt64 || sf.Type == schema.TypeInt32) {
		parsed, err := strconv.ParseInt(rawParam, 10, 64)
		if err != nil {
			vs.handleException(w, r, apierrors.NewProblem(
				apierrors.ErrorTypeBadRequest,
				apierrors.CodeValidationError,
				http.StatusBadRequest,
				"Bad Request",
				"Invalid lookup identifier",
			))
			return nil, 0, false, false
		}
		lookupVal = parsed
	}
	qs, ok := listSource(qsObj)
	if !ok {
		vs.handleException(w, r, apierrors.NewProblem(
			apierrors.ErrorTypeInternal,
			apierrors.CodeInternalError,
			http.StatusInternalServerError,
			"Internal Server Error",
			"Queryset not set",
		))
		return nil, 0, false, false
	}
	filtered, err := qs.Filter(orm.F(col).Eq(lookupVal))
	if err != nil {
		vs.handleException(w, r, err)
		return nil, 0, false, false
	}
	if limited, err := filtered.Limit(1); err == nil {
		filtered = limited
	}
	rows, err := filtered.All(ctx)
	if err != nil {
		vs.handleStoreError(w, r, err, lookupException)
		return nil, 0, false, false
	}
	if len(rows) == 0 {
		vs.handleException(w, r, exceptions.NewNotFound("Not found"))
		return nil, 0, false, false
	}
	instance := rows[0]
	pkGoName, pkDBName, pkJSONName := vs.getSchemaPrimaryKeyField()
	pkID, hasPK := primaryKeyInt64(instance, pkGoName, pkDBName, pkJSONName)
	return instance, pkID, hasPK, true
}

// List handles GET /resource/. A page_size above the configured maximum is clamped to the maximum.
func (vs *BaseViewSet) List(w http.ResponseWriter, r *http.Request) {
	r, cancel := vs.withTimeout(r)
	defer cancel()
	var ok bool
	if r, ok = vs.resolveVersion(w, r); !ok {
		return
	}
	r = withAction(r, "list")
	if !vs.checkRequest(w, r, "list") {
		return
	}
	ctx := r.Context()

	if r.URL != nil && r.URL.Query().Has("cursor") {
		vs.handleException(w, r, exceptions.NewValidationError(map[string][]string{
			"cursor": {"cursor pagination is not supported"},
		}))
		return
	}

	// Get pagination parameters, defaulting to the configured page size.
	defaultPageSize := 20
	if s := GetSettings(); s != nil && s.PageSize > 0 {
		defaultPageSize = s.PageSize
	}
	if vs.PerPage > 0 {
		defaultPageSize = vs.PerPage
	}
	useLimitOffset := vs.useLimitOffset(r)
	var page, pageSize, limit, offset int
	if useLimitOffset {
		limit, offset = ParseLimitOffsetParams(r, defaultPageSize)
	} else {
		page, pageSize, offset = ParsePaginationParams(r, defaultPageSize)
		limit = pageSize
	}

	qsObj, err := vs.resolveQueryset(r)
	if err != nil {
		vs.handleException(w, r, err)
		return
	}

	// A bare manager that cannot paginate lists through its QuerySet, so
	// Offset/Limit run in the store instead of loading all rows.
	qs, ok := listSource(qsObj)
	if !ok {
		vs.handleException(w, r, apierrors.NewProblem(
			apierrors.ErrorTypeInternal,
			apierrors.CodeInternalError,
			http.StatusInternalServerError,
			"Internal Server Error",
			"Queryset not set",
		))
		return
	}

	// Apply filtering from query params
	qs, err = applyFilters(qs, r, vs, vs.Model, vs.Filterable)
	if err != nil {
		if _, ok := err.(*exceptions.ValidationError); ok {
			vs.handleException(w, r, err)
		} else if _, ok := err.(*exceptions.APIException); ok {
			vs.handleException(w, r, err)
		} else {
			vs.listConfigurationError(w, r, err)
		}
		return
	}

	// Apply ?search= across configured Searchable fields
	if qs, err = applySearch(qs, r, vs.Model, vs.Searchable); err != nil {
		vs.listError(w, r, err)
		return
	}

	// Apply explicit ordering, model Meta ordering, or a stable primary-key fallback.
	qs, err = applyOrderingWithAllowlist(qs, r, vs.Model, vs.Ordering, defaultOrdering(vs.Model)...)
	if err != nil {
		if _, ok := err.(*exceptions.ValidationError); ok {
			vs.handleException(w, r, err)
		} else if _, ok := err.(*exceptions.APIException); ok {
			vs.handleException(w, r, err)
		} else {
			vs.listConfigurationError(w, r, err)
		}
		return
	}
	// Object permissions can differ by row. Scan the filtered, ordered queryset
	// before pagination so count and page links describe only visible rows.
	perms := vs.Permissions
	if perms == nil {
		perms = GetDefaultPermissions()
	}
	needsObjectScan := false
	for _, permission := range perms {
		if reporter, ok := permission.(permissions.ObjectRuleReporter); !ok || reporter.HasObjectRules(r) {
			needsObjectScan = true
			break
		}
	}
	if needsObjectScan {
		rows, err := qs.All(ctx)
		if err != nil {
			vs.listError(w, r, err)
			return
		}
		visible := make([]interface{}, 0, len(rows))
		for _, row := range rows {
			if vs.checkObjectPermissions(r, row) == nil {
				visible = append(visible, row)
			}
		}
		count := len(visible)
		start := offset
		if start > count {
			start = count
		}
		end := start + limit
		if end > count {
			end = count
		}
		serialized := vs.serializeResponsesForAction(visible[start:end], "list")
		if useLimitOffset {
			vs.renderResponse(w, r, http.StatusOK, BuildLimitOffsetResponse(r, serialized, count, limit, offset))
			return
		}
		vs.renderResponse(w, r, http.StatusOK, BuildPaginatedResponse(r, serialized, count, page, pageSize))
		return
	}

	totalCount, err := qs.Count(ctx)
	if err != nil {
		vs.listError(w, r, err)
		return
	}
	if qs, err = qs.Offset(offset); err != nil {
		vs.listError(w, r, err)
		return
	}
	if qs, err = qs.Limit(limit); err != nil {
		vs.listError(w, r, err)
		return
	}
	rows, err := qs.All(ctx)
	if err != nil {
		vs.listError(w, r, err)
		return
	}
	serialized := vs.serializeResponsesForAction(rows, "list")
	if useLimitOffset {
		vs.renderResponse(w, r, http.StatusOK, BuildLimitOffsetResponse(r, serialized, int(totalCount), limit, offset))
		return
	}
	vs.renderResponse(w, r, http.StatusOK, BuildPaginatedResponse(r, serialized, int(totalCount), page, pageSize))
}

// listError answers err from the list chain: a chain value List cannot call
// is a configuration error; anything else is the store's own error.
func (vs *BaseViewSet) listError(w http.ResponseWriter, r *http.Request, err error) {
	if isListCallError(err) {
		vs.listConfigurationError(w, r, err)
		return
	}
	vs.handleException(w, r, err)
}

type contentTypeReader struct {
	io.Reader
	contentType string
}

func (r contentTypeReader) ContentType() string {
	return r.contentType
}

func (vs *BaseViewSet) decodeRequestBody(w http.ResponseWriter, r *http.Request, data *map[string]interface{}) (func(), bool) {
	parser := NewContentNegotiator(nil, vs.effectiveParsers()).SelectParser(r)
	if parser == nil {
		vs.handleException(w, r, exceptions.NewUnsupportedMediaType("Unsupported media type"))
		return nil, false
	}
	if r.ContentLength > MaxRequestBodySize {
		vs.handleException(w, r, apierrors.NewProblem(
			apierrors.ErrorTypeBadRequest,
			apierrors.CodeValidationError,
			http.StatusRequestEntityTooLarge,
			"Request Entity Too Large",
			"Request entity too large",
		))
		return nil, false
	}
	if r.Body == nil {
		vs.handleException(w, r, exceptions.NewParseError("Empty request body"))
		return nil, false
	}
	r.Body = http.MaxBytesReader(w, r.Body, MaxRequestBodySize)
	if _, ok := parser.(*parsers.JSONParser); ok {
		if err := gosazhttp.GetJSONUseNumber(r, data); err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				vs.handleException(w, r, apierrors.NewProblem(
					apierrors.ErrorTypeBadRequest,
					apierrors.CodeValidationError,
					http.StatusRequestEntityTooLarge,
					"Request Entity Too Large",
					"Request entity too large",
				))
				return nil, false
			}
			vs.handleException(w, r, exceptions.NewParseError("Invalid JSON"))
			return nil, false
		}
		return nil, true
	}
	contentType, _ := resolveRequestContentType(r)
	reader := contentTypeReader{
		Reader:      r.Body,
		contentType: contentType,
	}
	var cleanup func()
	if mp, ok := parser.(*parsers.MultiPartParser); ok {
		form, err := mp.ParseForm(reader)
		if err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				vs.handleException(w, r, apierrors.NewProblem(
					apierrors.ErrorTypeBadRequest,
					apierrors.CodeValidationError,
					http.StatusRequestEntityTooLarge,
					"Request Entity Too Large",
					"Request entity too large",
				))
				return nil, false
			}
			vs.handleException(w, r, exceptions.NewParseError(err.Error()))
			return nil, false
		}
		cleanup = func() { _ = form.RemoveAll() }
		mp.PopulateValues(form, data)
	} else if err := parser.Parse(reader, data); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			vs.handleException(w, r, apierrors.NewProblem(
				apierrors.ErrorTypeBadRequest,
				apierrors.CodeValidationError,
				http.StatusRequestEntityTooLarge,
				"Request Entity Too Large",
				"Request entity too large",
			))
			return nil, false
		}
		vs.handleException(w, r, exceptions.NewParseError(err.Error()))
		return nil, false
	}
	if *data == nil {
		*data = make(map[string]interface{})
	}
	coerceFormBoolFields(vs.Model, *data)
	return cleanup, true
}

func coerceFormBoolFields(model interface{}, data map[string]interface{}) {
	if model == nil || len(data) == 0 {
		return
	}
	t := reflect.TypeOf(model)
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return
	}
	var walk func(rt reflect.Type, depth int)
	walk = func(rt reflect.Type, depth int) {
		if depth > 8 {
			return
		}
		for i := 0; i < rt.NumField(); i++ {
			field := rt.Field(i)
			if field.Anonymous {
				embedded := field.Type
				for embedded.Kind() == reflect.Ptr {
					embedded = embedded.Elem()
				}
				if embedded.Kind() == reflect.Struct {
					walk(embedded, depth+1)
				}
				continue
			}
			if !field.IsExported() {
				continue
			}
			ft := field.Type
			for ft.Kind() == reflect.Ptr {
				ft = ft.Elem()
			}
			if ft.Kind() != reflect.Bool {
				continue
			}
			keys := []string{field.Name}
			if tag := field.Tag.Get("json"); tag != "" && tag != "-" {
				jsonName, _, _ := strings.Cut(tag, ",")
				if jsonName != "" && jsonName != "-" {
					keys = append(keys, jsonName)
				}
			}
			if tag := field.Tag.Get("db"); tag != "" && tag != "-" {
				dbName, _, _ := strings.Cut(tag, ",")
				if dbName != "" && dbName != "-" {
					keys = append(keys, dbName)
				}
			}
			for _, k := range keys {
				if raw, ok := data[k].(string); ok {
					if parsed, err := strconv.ParseBool(strings.TrimSpace(raw)); err == nil {
						data[k] = parsed
					}
				}
			}
		}
	}
	walk(t, 0)
}

// Create handles POST /resource/
func (vs *BaseViewSet) Create(w http.ResponseWriter, r *http.Request) {
	r, cancel := vs.withTimeout(r)
	defer cancel()
	var ok bool
	if r, ok = vs.resolveVersion(w, r); !ok {
		return
	}
	r = withAction(r, "create")
	if !vs.checkRequest(w, r, "create") || !vs.allowWrite(w, r) {
		return
	}
	renderer, ok := vs.selectRenderer(w, r)
	if !ok {
		return
	}
	ctx := r.Context()

	var data map[string]interface{}
	cleanup, decoded := vs.decodeRequestBody(w, r, &data)
	if cleanup != nil {
		defer cleanup()
	}
	if !decoded {
		return
	}
	if data == nil {
		vs.handleException(w, r, exceptions.NewParseError("Invalid JSON"))
		return
	}

	serializer := vs.Serializer()
	if !vs.allowRequestFields(w, r, serializer, data) {
		return
	}
	applySchemaDefaults(vs.Model, data)
	stripReadOnlyInput(serializer, data)
	serializer.SetData(data)

	if err := serializer.Validate(); err != nil {
		vs.handleException(w, r, exceptions.NewValidationError(serializer.Errors()))
		return
	}

	// Create model instance from serializer data
	modelValue := reflect.New(reflect.TypeOf(vs.Model).Elem())
	instance := modelValue.Interface()

	// Drop read-only request fields (serializer read-only fields and
	// viewset-level ReadOnlyRequestFields) before populating the model.
	var ignoredKeys []string
	ignoredKeys = append(ignoredKeys, vs.ReadOnlyRequestFields...)
	ignoredKeys = append(ignoredKeys, serializerReadOnly(serializer)...)
	if missing := missingRequiredFields(instance, data, ignoredKeys, true); len(missing) > 0 {
		vs.handleException(w, r, exceptions.NewValidationError(missing))
		return
	}

	// Populate instance from data
	if err := populateFromMap(instance, data, ignoredKeys...); err != nil {
		vs.handleException(w, r, validationErrorForPopulate(err))
		return
	}

	// Validate the populated model before the manager runs business hooks
	// (BeforeCreate/BeforeSave), so an invalid request fails with 400 without
	// triggering hook side effects.
	if err := validateModelInstance(instance, true); err != nil {
		vs.handleException(w, r, modelValidationException(err))
		return
	}

	if vs.PerformCreate != nil {
		if err := vs.PerformCreate(r, instance); err != nil {
			vs.handleException(w, r, persistenceException(err))
			return
		}
	} else {
		// Get manager and call Create
		store, ok := vs.objectStore(w, r)
		if !ok {
			return
		}
		if err := store.Create(orm.WithModelValidationCompleted(ctx), instance); err != nil {
			vs.handleStoreError(w, r, err, persistenceException)
			return
		}

		pkGoName, pkDBName, pkJSONName := vs.getSchemaPrimaryKeyField()
		if id, ok := primaryKeyInt64(instance, pkGoName, pkDBName, pkJSONName); ok && id != 0 {
			refetched, err := refetchInstance(ctx, store, id)
			if err != nil {
				logRefetchFailure(r, "create", id, err)
			} else {
				instance = refetched
			}
		}
	}

	// Serialize and return created instance
	serialized := vs.serializeResponseForAction(instance, "create")
	vs.renderWithRenderer(w, r, renderer, http.StatusCreated, serialized)
}

// Retrieve handles GET /resource/{id}/
func (vs *BaseViewSet) Retrieve(w http.ResponseWriter, r *http.Request) {
	r, cancel := vs.withTimeout(r)
	defer cancel()
	var ok bool
	if r, ok = vs.resolveVersion(w, r); !ok {
		return
	}
	r = withAction(r, "retrieve")
	if !vs.checkRequest(w, r, "retrieve") {
		return
	}

	qsObj, err := vs.resolveQueryset(r)
	if err != nil {
		vs.handleException(w, r, err)
		return
	}
	instance, _, _, ok := vs.lookupObject(w, r, qsObj)
	if !ok {
		return
	}
	if !vs.allowObject(w, r, instance) {
		return
	}
	serialized := vs.serializeResponseForAction(instance, "retrieve")
	vs.renderResponse(w, r, http.StatusOK, serialized)
}

// Update handles PUT /resource/{id}/ as a full replacement of writable
// fields. Omitted optional fields reset to their schema default or zero value;
// omitted required fields fail validation. Primary-key and read-only values
// remain unchanged.
func (vs *BaseViewSet) Update(w http.ResponseWriter, r *http.Request) {
	vs.update(w, r, "update")
}

func (vs *BaseViewSet) getOperationOnlyFields() []string {
	var fields []string
	model := vs.Model
	if model == nil {
		manager := vs.getManager()
		if manager.IsValid() {
			modelType := manager.Type()
			for modelType.Kind() == reflect.Ptr {
				modelType = modelType.Elem()
			}
			model = reflect.New(modelType).Interface()
		}
	}
	if len(vs.OperationOnlyFields) > 0 {
		fields = append(fields, expandFieldAliases(model, vs.OperationOnlyFields)...)
	}
	if model != nil {
		fields = append(fields, expandFieldAliases(model, schema.OperationOnlyFieldNames(model))...)
	}
	return dedupeFieldStrings(fields)
}

func expandFieldAliases(model interface{}, names []string) []string {
	if len(names) == 0 {
		return nil
	}
	expanded := make([]string, 0, len(names))
	expanded = append(expanded, names...)
	if model == nil {
		return expanded
	}
	if s, ok := model.(schema.Schema); ok {
		for _, field := range schema.FieldsOf(s) {
			aliases := resolvedFieldNames(model, field)
			matched := false
			for _, name := range names {
				for _, alias := range aliases {
					if strings.EqualFold(name, alias) {
						matched = true
						break
					}
				}
				if matched {
					break
				}
			}
			if matched {
				expanded = append(expanded, aliases...)
			}
		}
	}
	rt := reflect.TypeOf(model)
	for rt != nil && rt.Kind() == reflect.Ptr {
		rt = rt.Elem()
	}
	if rt != nil && rt.Kind() == reflect.Struct {
		var walk func(t reflect.Type, depth int)
		walk = func(t reflect.Type, depth int) {
			if depth > 8 {
				return
			}
			for i := 0; i < t.NumField(); i++ {
				f := t.Field(i)
				if f.Anonymous {
					et := f.Type
					for et.Kind() == reflect.Ptr {
						et = et.Elem()
					}
					if et.Kind() == reflect.Struct {
						walk(et, depth+1)
					}
					continue
				}
				if !f.IsExported() {
					continue
				}
				aliases := []string{f.Name}
				if tag := f.Tag.Get("json"); tag != "" && tag != "-" {
					if jn, _, _ := strings.Cut(tag, ","); jn != "" && jn != "-" {
						aliases = append(aliases, jn)
					}
				}
				if tag := f.Tag.Get("db"); tag != "" && tag != "-" {
					if dn, _, _ := strings.Cut(tag, ","); dn != "" && dn != "-" {
						aliases = append(aliases, dn)
					}
				}
				matched := false
				for _, name := range names {
					for _, alias := range aliases {
						if strings.EqualFold(name, alias) {
							matched = true
							break
						}
					}
					if matched {
						break
					}
				}
				if matched {
					expanded = append(expanded, aliases...)
				}
			}
		}
		walk(rt, 0)
	}
	return expanded
}

func dedupeFieldStrings(items []string) []string {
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

func (vs *BaseViewSet) checkOperationOnlyFields(w http.ResponseWriter, r *http.Request, data map[string]interface{}) bool {
	if opErr := core.CheckOperationOnlyFields(data, vs.getOperationOnlyFields()); opErr != nil {
		problem := apierrors.NewProblem(
			apierrors.ErrorTypeAuthorization,
			opErr.Code(),
			http.StatusForbidden,
			"Forbidden",
			opErr.Error(),
		).WithMeta("field", opErr.Field)
		vs.handleException(w, r, problem)
		return false
	}
	return true
}

func (vs *BaseViewSet) update(w http.ResponseWriter, r *http.Request, action string) {
	r, cancel := vs.withTimeout(r)
	defer cancel()
	var ok bool
	if r, ok = vs.resolveVersion(w, r); !ok {
		return
	}
	r = withAction(r, action)
	if !vs.checkRequest(w, r, action) || !vs.allowWrite(w, r) {
		return
	}
	renderer, ok := vs.selectRenderer(w, r)
	if !ok {
		return
	}
	ctx := r.Context()

	qsObj, err := vs.resolveQueryset(r)
	if err != nil {
		vs.handleException(w, r, err)
		return
	}
	instance, id, hasIntPK, ok := vs.lookupObject(w, r, qsObj)
	if !ok {
		return
	}
	if !vs.allowObject(w, r, instance) {
		return
	}

	var data map[string]interface{}
	cleanup, decoded := vs.decodeRequestBody(w, r, &data)
	if cleanup != nil {
		defer cleanup()
	}
	if !decoded {
		return
	}
	if data == nil {
		vs.handleException(w, r, exceptions.NewParseError("Invalid JSON"))
		return
	}

	if !vs.checkOperationOnlyFields(w, r, data) {
		return
	}

	serializer := vs.Serializer()
	if !vs.allowRequestFields(w, r, serializer, data) {
		return
	}
	stripReadOnlyInput(serializer, data)
	serializer.SetData(data)

	if err := serializer.Validate(); err != nil {
		vs.handleException(w, r, exceptions.NewValidationError(serializer.Errors()))
		return
	}

	// Get schema primary key field info
	pkGoName, pkDBName, pkJSONName := vs.getSchemaPrimaryKeyField()

	// Capture primary key from existing instance before populating
	origPK := getPrimaryKeyValue(instance, pkGoName, pkDBName, pkJSONName)

	// Collect primary-key fields and read-only fields to ignore from body
	ignoredKeys := []string{"id", "ID", "Id"}
	if pkJSONName != "" {
		ignoredKeys = append(ignoredKeys, pkJSONName)
	}
	if pkGoName != "" {
		ignoredKeys = append(ignoredKeys, pkGoName)
	}
	if pkDBName != "" && pkDBName != pkGoName && pkDBName != pkJSONName {
		ignoredKeys = append(ignoredKeys, pkDBName)
	}
	ignoredKeys = append(ignoredKeys, serializerReadOnly(serializer)...)
	ignoredKeys = append(ignoredKeys, vs.ReadOnlyRequestFields...)
	ignoredKeys = append(ignoredKeys, vs.getOperationOnlyFields()...)

	// PUT replaces the record, so it must carry every required writable
	// field; omitted optional fields are reset below. PATCH remains partial.
	if action == "update" {
		if missing := missingRequiredFields(instance, data, ignoredKeys, false); len(missing) > 0 {
			vs.handleException(w, r, exceptions.NewValidationError(missing))
			return
		}
		if err := resetOmittedWritableFields(instance, data, ignoredKeys); err != nil {
			vs.handleException(w, r, validationErrorForPopulate(err))
			return
		}
	}

	// Populate from data, ignoring primary-key fields
	if err := populateFromMap(instance, data, ignoredKeys...); err != nil {
		vs.handleException(w, r, validationErrorForPopulate(err))
		return
	}

	// Restore primary key from the object loaded via the URL after populating
	if hasIntPK {
		restorePrimaryKey(instance, origPK, id, pkGoName, pkDBName, pkJSONName)
	} else {
		restorePrimaryKey(instance, origPK, 0, pkGoName, pkDBName, pkJSONName)
	}

	// Validate the populated model before the manager runs business hooks
	// (BeforeUpdate/BeforeSave), so an invalid request fails with 400 without
	// triggering hook side effects.
	if err := validateModelInstance(instance, false); err != nil {
		vs.handleException(w, r, modelValidationException(err))
		return
	}

	if vs.PerformUpdate != nil {
		if err := vs.PerformUpdate(r, instance); err != nil {
			vs.handleException(w, r, persistenceException(err))
			return
		}
	} else {
		store, ok := vs.objectStore(w, r)
		if !ok {
			return
		}
		if err := store.Update(orm.WithModelValidationCompleted(ctx), instance); err != nil {
			vs.handleStoreError(w, r, err, persistenceException)
			return
		}

		if hasIntPK {
			refetched, err := refetchInstance(ctx, store, id)
			if err != nil {
				logRefetchFailure(r, action, id, err)
			} else {
				instance = refetched
			}
		}
	}

	serialized := vs.serializeResponseForAction(instance, action)
	vs.renderWithRenderer(w, r, renderer, http.StatusOK, serialized)
}

func logRefetchFailure(r *http.Request, action string, id int64, err error) {
	logger, ok := gosazhttp.GetLogger(r).(interface {
		Warn(string, ...zap.Field)
	})
	if !ok {
		logger = zap.L()
	}
	logger.Warn("failed to refetch model after committed write",
		zap.String("action", action),
		zap.Int64("id", id),
		zap.Error(err),
	)
}

// PartialUpdate handles PATCH /resource/{id}/ and changes only supplied fields.
func (vs *BaseViewSet) PartialUpdate(w http.ResponseWriter, r *http.Request) {
	vs.update(w, r, "partial_update")
}

// Destroy handles DELETE /resource/{id}/
func (vs *BaseViewSet) Destroy(w http.ResponseWriter, r *http.Request) {
	r, cancel := vs.withTimeout(r)
	defer cancel()
	var ok bool
	if r, ok = vs.resolveVersion(w, r); !ok {
		return
	}
	r = withAction(r, "destroy")
	if !vs.checkRequest(w, r, "destroy") || !vs.allowWrite(w, r) {
		return
	}
	ctx := r.Context()

	qsObj, err := vs.resolveQueryset(r)
	if err != nil {
		vs.handleException(w, r, err)
		return
	}
	instance, _, _, ok := vs.lookupObject(w, r, qsObj)
	if !ok {
		return
	}
	if !vs.allowObject(w, r, instance) {
		return
	}

	if vs.PerformDestroy != nil {
		if err := vs.PerformDestroy(r, instance); err != nil {
			vs.handleException(w, r, persistenceException(err))
			return
		}
	} else {
		store, ok := vs.objectStore(w, r)
		if !ok {
			return
		}
		if err := store.Delete(ctx, instance); err != nil {
			vs.handleStoreError(w, r, err, deleteException)
			return
		}
	}

	w.WriteHeader(http.StatusNoContent)
}

func lookupException(err error) error {
	if gosazerrors.IsNotFound(err) || errors.Is(err, sql.ErrNoRows) {
		return exceptions.NewNotFound("Not found")
	}
	var notFound *exceptions.NotFound
	if errors.As(err, &notFound) {
		return exceptions.NewNotFound("Not found")
	}
	return persistenceException(err)
}

// ViewSetHandler creates an HTTP handler from a viewset restricted to the
// given DRF action names ("list", "retrieve", "create", "update",
// "partial_update", "destroy"). When actions is empty, all actions are allowed.
func ViewSetHandler(vs ViewSet, actions []string) http.HandlerFunc {
	var allowedActions map[string]bool
	if len(actions) > 0 {
		allowedActions = make(map[string]bool, len(actions))
		for _, a := range actions {
			norm := strings.ToLower(strings.TrimSpace(a))
			if norm != "" {
				allowedActions[norm] = true
			}
		}
	}

	isAllowed := func(action string) bool {
		if allowedActions == nil {
			return true
		}
		return allowedActions[action]
	}

	allowedMethods := func(isDetail bool) []string {
		if allowedActions == nil {
			if isDetail {
				return []string{http.MethodGet, http.MethodPut, http.MethodPatch, http.MethodDelete}
			}
			return []string{http.MethodGet, http.MethodPost}
		}
		var methods []string
		if isDetail {
			if allowedActions["retrieve"] {
				methods = append(methods, http.MethodGet)
			}
			if allowedActions["update"] {
				methods = append(methods, http.MethodPut)
			}
			if allowedActions["partial_update"] {
				methods = append(methods, http.MethodPatch)
			}
			if allowedActions["destroy"] {
				methods = append(methods, http.MethodDelete)
			}
		} else {
			if allowedActions["list"] {
				methods = append(methods, http.MethodGet)
			}
			if allowedActions["create"] {
				methods = append(methods, http.MethodPost)
			}
		}
		return methods
	}

	return func(w http.ResponseWriter, r *http.Request) {
		isDetail := gosazhttp.GetParam(r, "id") != ""
		var action string
		switch r.Method {
		case http.MethodGet:
			if isDetail {
				action = "retrieve"
			} else {
				action = "list"
			}
		case http.MethodPost:
			if !isDetail {
				action = "create"
			}
		case http.MethodPut:
			if isDetail {
				action = "update"
			}
		case http.MethodPatch:
			if isDetail {
				action = "partial_update"
			}
		case http.MethodDelete:
			if isDetail {
				action = "destroy"
			}
		}

		if action == "" || !isAllowed(action) {
			allowed := allowedMethods(isDetail)
			if len(allowed) > 0 {
				w.Header().Set("Allow", strings.Join(allowed, ", "))
			}
			apierrors.WriteError(w, r, exceptions.NewMethodNotAllowed(allowed))
			return
		}

		switch action {
		case "retrieve":
			vs.Retrieve(w, r)
		case "list":
			vs.List(w, r)
		case "create":
			vs.Create(w, r)
		case "update":
			vs.Update(w, r)
		case "partial_update":
			vs.PartialUpdate(w, r)
		case "destroy":
			vs.Destroy(w, r)
		}
	}
}

type customRoute struct {
	method  string
	path    string
	handler http.HandlerFunc
}

// ActionConfig describes an extra endpoint on a registered resource.
type ActionConfig struct {
	Methods []string // e.g. http.MethodPost; defaults to GET
	Detail  bool     // true: /{resource}/{id}/{path}; false: /{resource}/{path}
	URLPath string   // defaults to the action name
	// SkipAuth opts out of running the resource ViewSet's authentication,
	// permission, throttle, and versioning checks before the action handler.
	SkipAuth bool
}

type actionRoute struct {
	resource string
	name     string
	cfg      ActionConfig
	handler  http.HandlerFunc
}

func isValidHTTPMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPost,
		http.MethodPut, http.MethodPatch, http.MethodDelete,
		http.MethodConnect, http.MethodOptions, http.MethodTrace:
		return true
	default:
		return false
	}
}

// Router is a router for viewsets (DRF-like)
type Router struct {
	prefix       string
	routes       map[string]ViewSet
	customRoutes []customRoute
	actions      []actionRoute
}

// NewRouter creates a new API router
func NewRouter(prefix string) *Router {
	return &Router{
		prefix:       prefix,
		routes:       make(map[string]ViewSet),
		customRoutes: make([]customRoute, 0),
		actions:      make([]actionRoute, 0),
	}
}

// Register registers a viewset with a resource name. It panics when the
// viewset's configuration cannot serve requests (see
// BaseViewSet.CheckConfiguration), like Action does for an invalid method:
// both are programming errors that must stop startup, not per-request 500s.
func (r *Router) Register(resource string, vs ViewSet) {
	if strings.TrimSpace(resource) == "" {
		panic("api: resource name cannot be empty")
	}
	if _, exists := r.routes[resource]; exists {
		panic(fmt.Sprintf("api: duplicate resource registration: %q", resource))
	}
	if err := checkViewSet(resource, vs); err != nil {
		panic(err.Error())
	}
	r.routes[resource] = vs
}

// Action registers an extra endpoint on a resource.
func (r *Router) Action(resource, name string, cfg ActionConfig, handler http.HandlerFunc) {
	if strings.TrimSpace(resource) == "" {
		panic("api: action resource cannot be empty")
	}
	if strings.TrimSpace(name) == "" {
		panic("api: action name cannot be empty")
	}
	if handler == nil {
		panic(fmt.Sprintf("api: action %q on %q has nil handler", name, resource))
	}
	if len(cfg.Methods) == 0 {
		cfg.Methods = []string{http.MethodGet}
	} else {
		seenMethods := make(map[string]bool, len(cfg.Methods))
		for _, method := range cfg.Methods {
			if !isValidHTTPMethod(method) {
				panic(fmt.Sprintf("unknown HTTP method: %s", method))
			}
			if seenMethods[method] {
				panic(fmt.Sprintf("api: duplicate method %q in action %q on %q", method, name, resource))
			}
			seenMethods[method] = true
		}
	}
	if cfg.URLPath == "" {
		cfg.URLPath = name
	}
	candidate := actionRoute{
		resource: resource,
		name:     name,
		cfg:      cfg,
		handler:  handler,
	}
	for _, newDesc := range r.actionDescriptorsFor(candidate) {
		for _, existing := range r.actions {
			for _, exDesc := range r.actionDescriptorsFor(existing) {
				if exDesc.Method == newDesc.Method && exDesc.Path == newDesc.Path {
					panic(fmt.Sprintf("api: duplicate action route %s %s", newDesc.Method, newDesc.Path))
				}
			}
		}
	}
	r.actions = append(r.actions, candidate)
}

// Get registers a custom GET route on the API router
func (r *Router) Get(path string, handler http.HandlerFunc) {
	r.customRoutes = append(r.customRoutes, customRoute{
		method:  http.MethodGet,
		path:    path,
		handler: handler,
	})
}

// Post registers a custom POST route on the API router
func (r *Router) Post(path string, handler http.HandlerFunc) {
	r.customRoutes = append(r.customRoutes, customRoute{
		method:  http.MethodPost,
		path:    path,
		handler: handler,
	})
}

// Handle registers a custom route with a specific method on the API router
func (r *Router) Handle(method, path string, handler http.HandlerFunc) {
	r.customRoutes = append(r.customRoutes, customRoute{
		method:  method,
		path:    path,
		handler: handler,
	})
}

func (r *Router) registerResourceRoutes(router *gosazhttp.Router, resource string, vs ViewSet) {
	for _, desc := range r.resourceDescriptors(resource, false) {
		var handler http.HandlerFunc
		switch desc.Action {
		case "list":
			handler = withResource(resource, vs.List)
		case "create":
			handler = withResource(resource, vs.Create)
		case "retrieve":
			handler = withResource(resource, vs.Retrieve)
		case "update":
			handler = withResource(resource, vs.Update)
		case "partial_update":
			handler = withResource(resource, vs.PartialUpdate)
		case "destroy":
			handler = withResource(resource, vs.Destroy)
		case "metadata":
			optionsHandler := func(w http.ResponseWriter, r *http.Request) {
				docs.OptionsHandler(w, r, vs, nil)
			}
			if baseVS := extractBaseViewSet(vs); baseVS != nil {
				handler = baseVS.wrapAction(resource, "metadata", optionsHandler)
			} else {
				handler = withResource(resource, optionsHandler)
			}
		default:
			continue
		}
		router.Method(desc.Method, desc.Path, handler)
	}
}

func extractBaseViewSet(vs ViewSet) *BaseViewSet {
	switch v := vs.(type) {
	case *BaseViewSet:
		return v
	}
	if provider, ok := vs.(interface{ BaseViewSet() *BaseViewSet }); ok {
		return provider.BaseViewSet()
	}
	if provider, ok := vs.(interface{ baseViewSet() *BaseViewSet }); ok {
		return provider.baseViewSet()
	}
	return nil
}

func (vs *BaseViewSet) wrapAction(resource, action string, next http.HandlerFunc) http.HandlerFunc {
	return withResource(resource, func(w http.ResponseWriter, r *http.Request) {
		r, cancel := vs.withTimeout(r)
		defer cancel()
		var ok bool
		if r, ok = vs.resolveVersion(w, r); !ok {
			return
		}
		r = withAction(r, action)
		if !vs.checkRequest(w, r, action) {
			return
		}
		next(w, r)
	})
}

func (r *Router) registerActions(router *gosazhttp.Router) {
	for _, act := range r.actions {
		handler := act.handler
		if !act.cfg.SkipAuth {
			if vs, ok := r.routes[act.resource]; ok {
				if baseVS := extractBaseViewSet(vs); baseVS != nil {
					handler = baseVS.wrapAction(act.resource, act.name, handler)
				}
			}
		}
		for _, desc := range r.actionDescriptorsFor(act) {
			router.Method(desc.Method, desc.Path, handler)
		}
	}
}

// RegisterRoutes registers all routes on a chi router. It checks every
// viewset again first, so configuration changed after Register still fails
// at startup, and panics before mounting any route when one is invalid.
func (r *Router) RegisterRoutes(router *gosazhttp.Router) {
	resources := make([]string, 0, len(r.routes))
	for resource := range r.routes {
		resources = append(resources, resource)
	}
	sort.Strings(resources)
	for _, resource := range resources {
		if err := checkViewSet(resource, r.routes[resource]); err != nil {
			panic(err.Error())
		}
	}
	for _, resource := range resources {
		r.registerResourceRoutes(router, resource, r.routes[resource])
	}
	r.registerActions(router)
	for _, cr := range r.customRoutes {
		cleanPath := "/" + strings.TrimPrefix(cr.path, "/")
		fullPath := r.prefix + cleanPath
		router.Method(cr.method, fullPath, cr.handler)
	}
}

// Helper functions for viewset operations

// applyFilters applies only declared, serializable model-field filters. It
// returns a validation error for unknown fields or lookup names.
func applyFilters(qs querySource, r *http.Request, vs *BaseViewSet, model interface{}, filterable []string) (querySource, error) {
	// Get filter parameters from query string
	query := r.URL.Query()

	conditionCount := 0
	for key, values := range query {
		if len(values) == 0 || vs.listControlParameter(key) {
			continue
		}
		conditionCount += len(values)
	}
	if conditionCount > MaxFilterConditions {
		return qs, exceptions.NewAPIException(http.StatusBadRequest, CodeFilterTooComplex, "filter too complex: maximum 20 filter conditions allowed", nil)
	}

	allowedFields := filterable
	if allowedFields == nil {
		allowedFields = FilterableFields(model)
	}
	type filterParam struct {
		expression string
		value      string
	}
	queryKeys := make([]string, 0, len(query))
	for key := range query {
		queryKeys = append(queryKeys, key)
	}
	sort.Strings(queryKeys)

	var filters []filterParam
	for _, key := range queryKeys {
		values := query[key]
		if len(values) == 0 || vs.listControlParameter(key) {
			continue
		}
		fieldName, lookup := parseLookup(key)
		resolvedName, field, ok := resolveQueryField(model, fieldName)
		if !ok || !field.Serialize || !filterNameAllowed(model, fieldName, allowedFields) {
			return qs, filterParameterError(key, "field is not filterable")
		}
		if !filterLookupAllowed(lookup) {
			return qs, filterParameterError(key, "unsupported lookup")
		}
		exprKey := strings.Join([]string{resolvedName, lookup}, "__")
		for _, val := range values {
			filters = append(filters, filterParam{
				expression: exprKey,
				value:      val,
			})
		}
	}

	for _, filter := range filters {
		expr := buildFilterExpr(filter.expression, filter.value)
		if expr == nil {
			continue
		}
		next, err := qs.Filter(expr)
		if err != nil {
			return qs, err
		}
		qs = next
	}

	return qs, nil
}

func buildFilterExpr(rawKey string, rawValue string) orm.Expression {
	field, lookup := parseLookup(rawKey)
	parsed := parseFilterValue(rawValue)

	f := orm.F(field)
	switch lookup {
	case "exact":
		return f.Eq(parsed)
	case "ne":
		return f.Ne(parsed)
	case "gt":
		return f.Gt(parsed)
	case "gte":
		return f.Gte(parsed)
	case "lt":
		return f.Lt(parsed)
	case "lte":
		return f.Lte(parsed)
	case "contains":
		return f.Contains(rawValue)
	case "icontains":
		return f.IContains(rawValue)
	case "startswith":
		return f.StartsWith(rawValue)
	case "istartswith":
		return f.IStartsWith(rawValue)
	case "endswith":
		return f.EndsWith(rawValue)
	case "iendswith":
		return f.IEndsWith(rawValue)
	case "in":
		parts := strings.Split(rawValue, ",")
		args := make([]interface{}, 0, len(parts))
		for _, part := range parts {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			args = append(args, parseFilterValue(part))
		}
		if len(args) == 0 {
			return f.Eq(parsed)
		}
		return f.In(args...)
	case "isnull":
		lower := strings.ToLower(rawValue)
		if lower == "true" || lower == "1" {
			return f.IsNull()
		}
		return f.IsNotNull()
	default:
		return f.Eq(parsed)
	}
}

func parseLookup(key string) (string, string) {
	if strings.Contains(key, "__") {
		parts := strings.SplitN(key, "__", 2)
		return parts[0], parts[1]
	}
	return key, "exact"
}

func parseFilterValue(raw string) interface{} {
	if raw == "" {
		return raw
	}
	// Numbers before booleans: strconv.ParseBool accepts "1" and "0", and
	// PostgreSQL rejects a boolean compared with an integer column such as a
	// foreign key (?project_id=1). A number still matches a boolean column.
	if intVal, err := strconv.ParseInt(raw, 10, 64); err == nil {
		return intVal
	}
	if floatVal, err := strconv.ParseFloat(raw, 64); err == nil {
		return floatVal
	}
	if boolVal, err := strconv.ParseBool(raw); err == nil {
		return boolVal
	}
	return raw
}

func applySearch(qs querySource, r *http.Request, model interface{}, searchable []string) (querySource, error) {
	if r == nil || r.URL == nil || len(searchable) == 0 {
		return qs, nil
	}
	term := strings.TrimSpace(r.URL.Query().Get("search"))
	if term == "" {
		return qs, nil
	}
	exprs := make([]orm.Expression, 0, len(searchable))
	for _, field := range searchable {
		col := field
		if resolved, _, ok := resolveQueryField(model, field); ok {
			col = resolved
		}
		exprs = append(exprs, orm.F(col).IContains(term))
	}
	if len(exprs) == 0 {
		return qs, nil
	}
	var expr orm.Expression
	if len(exprs) == 1 {
		expr = exprs[0]
	} else {
		expr = orm.Or(exprs...)
	}
	return qs.Filter(expr)
}

func orderingFieldAllowed(model interface{}, fieldName string, allowlist []string) bool {
	if len(allowlist) == 0 {
		return true
	}
	for _, candidate := range allowlist {
		clean := strings.TrimPrefix(strings.TrimSpace(candidate), "-")
		if clean == "" {
			continue
		}
		if strings.EqualFold(fieldName, clean) {
			return true
		}
		if _, sf, ok := resolveQueryField(model, clean); ok {
			for _, alias := range resolvedFieldNames(model, sf) {
				if strings.EqualFold(fieldName, alias) {
					return true
				}
			}
		}
	}
	return false
}

func applyOrderingWithAllowlist(qs querySource, r *http.Request, model interface{}, allowlist []string, defaults ...string) (querySource, error) {
	explicitOrdering := r.URL.Query().Get("ordering")
	explicit := explicitOrdering != ""
	ordering := explicitOrdering
	if !explicit {
		ordering = strings.Join(defaults, ",")
		if ordering == "" {
			return qs, nil
		}
	}

	_, hasSchema := model.(schema.Schema)
	rawFields := strings.Split(ordering, ",")
	args := make([]string, 0, len(rawFields)+1)
	hasPK := false
	pkName := primaryKeyOrdering(model)
	for _, field := range rawFields {
		parsed, ok := orm.ParseOrderField(field)
		if !ok {
			if explicit && strings.TrimSpace(field) != "" {
				return qs, exceptions.NewValidationError(map[string][]string{
					"ordering": {fmt.Sprintf("invalid ordering field %q", strings.TrimSpace(field))},
				})
			}
			continue
		}
		descending := !parsed.Ascending
		fieldName := parsed.Field
		if explicit && !orderingFieldAllowed(model, fieldName, allowlist) {
			return qs, exceptions.NewValidationError(map[string][]string{
				"ordering": {fmt.Sprintf("field %q is not orderable", fieldName)},
			})
		}
		if resolvedName, schemaField, ok := resolveQueryField(model, fieldName); ok {
			if schemaField.PrimaryKey || resolvedName == pkName {
				hasPK = true
			}
			if !schemaField.Serialize {
				if explicit {
					return qs, exceptions.NewValidationError(map[string][]string{
						"ordering": {fmt.Sprintf("field %q is not orderable", fieldName)},
					})
				}
				continue
			}
			field = resolvedName
			if descending {
				field = "-" + field
			}
		} else if hasSchema {
			if explicit {
				return qs, exceptions.NewValidationError(map[string][]string{
					"ordering": {fmt.Sprintf("field %q is not orderable", fieldName)},
				})
			}
			continue
		} else {
			if explicit && (!isSafeOrderIdentifier(fieldName) || isHiddenStructField(model, fieldName)) {
				return qs, exceptions.NewValidationError(map[string][]string{
					"ordering": {fmt.Sprintf("field %q is not orderable", fieldName)},
				})
			}
			if fieldName == pkName || fieldName == "id" {
				hasPK = true
			}
			field = fieldName
			if descending {
				field = "-" + field
			}
		}
		args = append(args, field)
	}
	if len(args) == 0 { // No fields survived visibility filtering.
		// Internal pagination order may use a hidden key, but never the
		// direction requested for a hidden field. This does not serialize it.
		args = append(args, pkName)
	} else if explicit && !hasPK && pkName != "" {
		// Deterministic ordering: when the requested ordering does not include the primary key, append the primary key as a tiebreak.
		args = append(args, pkName)
	}
	return qs.OrderBy(args...)
}

func isSafeOrderIdentifier(name string) bool {
	if name == "" {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		isAlpha := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'
		isDigit := c >= '0' && c <= '9'
		if i == 0 && !isAlpha {
			return false
		}
		if !isAlpha && !isDigit {
			return false
		}
	}
	return true
}

func isHiddenStructField(model interface{}, name string) bool {
	if model == nil || name == "" {
		return false
	}
	rt := reflect.TypeOf(model)
	for rt != nil && rt.Kind() == reflect.Ptr {
		rt = rt.Elem()
	}
	if rt == nil || rt.Kind() != reflect.Struct {
		return false
	}
	for i := 0; i < rt.NumField(); i++ {
		f := rt.Field(i)
		if f.Tag.Get("json") == "-" && (strings.EqualFold(f.Name, name) || strings.EqualFold(f.Tag.Get("db"), name)) {
			return true
		}
	}
	return false
}

func defaultOrdering(model interface{}) []string {
	if ordering := orm.DefaultModelOrderBy(model); len(ordering) > 0 {
		return ordering
	}
	return []string{primaryKeyOrdering(model)}
}

func primaryKeyOrdering(model interface{}) string {
	s, ok := model.(schema.Schema)
	if !ok {
		return "id"
	}
	for _, field := range schema.FieldsOf(s) {
		if field.PrimaryKey {
			if field.DBColumn != "" {
				return field.DBColumn
			}
			if resolved, ok := schema.ResolveField(model, field); ok && resolved.DBTag != "" && resolved.DBTag != "-" {
				return resolved.DBTag
			}
			if field.Name != "" {
				return field.Name
			}
		}
	}
	return "id"
}

func resolveQueryField(model interface{}, name string) (string, schema.Field, bool) {
	s, ok := model.(schema.Schema)
	if !ok {
		return "", schema.Field{}, false
	}
	for _, field := range schema.FieldsOf(s) {
		for _, alias := range resolvedFieldNames(model, field) {
			if !strings.EqualFold(alias, name) {
				continue
			}
			column := field.DBColumn
			if column == "" {
				if resolved, found := schema.ResolveField(model, field); found && resolved.DBTag != "" && resolved.DBTag != "-" {
					column = resolved.DBTag
				}
			}
			if column == "" {
				column = field.Name
			}
			return column, field, true
		}
	}
	return "", schema.Field{}, false
}

// fieldError describes a single request-field conversion failure.
type fieldError struct {
	Field   string
	Message string
}

func (e *fieldError) Error() string {
	return fmt.Sprintf("invalid value for field %q: %s", e.Field, e.Message)
}

// validateModelInstance runs the model's own validation (Clean method,
// schema Clean hook, Validate method) in the same order as orm.Manager, so
// the API request path can reject invalid payloads before business hooks run.
func validateModelInstance(instance interface{}, creating bool) error {
	if validatable, ok := instance.(interface{ Clean() error }); ok {
		if err := validatable.Clean(); err != nil {
			return fmt.Errorf("validation failed: %w", err)
		}
	}
	if s, ok := instance.(schema.Schema); ok {
		if hooks := s.Hooks(); hooks != nil && hooks.Clean != nil {
			if err := hooks.Clean(instance); err != nil {
				return fmt.Errorf("schema validation failed: %w", err)
			}
		}
	}
	if validatable, ok := instance.(interface{ Validate() error }); ok {
		if err := validatable.Validate(); err != nil {
			return fmt.Errorf("model validation failed: %w", err)
		}
	}
	if s, ok := instance.(schema.Schema); ok {
		fields := schema.FieldsOf(s)
		if err := validation.ValidateModelWithSchema(validation.NewValidator(), instance, orm.ValidationFields(instance, fields, creating)); err != nil {
			return schemaModelValidationError(instance, fields, err)
		}
	}
	return nil
}

func schemaModelValidationError(instance interface{}, fields []schema.Field, err error) error {
	message := err.Error()
	schemaName := ""
	if idx := strings.Index(message, ":"); idx >= 0 {
		schemaName = strings.TrimSpace(message[:idx])
		message = strings.TrimSpace(message[idx+1:])
	}
	fieldName := schemaName
	for _, field := range fields {
		if field.Name != schemaName && field.DBColumn != schemaName {
			continue
		}
		if resolved, ok := schema.ResolveField(instance, field); ok && resolved.JSONName != "" && resolved.JSONName != "-" {
			fieldName = resolved.JSONName
		}
		break
	}
	if fieldName == "" {
		fieldName = "non_field_errors"
	}
	return gosazerrors.NewInvalidInputError(fieldName, message)
}

// modelValidationException converts a validateModelInstance failure into a
// 400 validation exception. Structured validation errors keep their field
// detail via persistenceException; anything else becomes a non-field error.
func modelValidationException(err error) error {
	var validationErrs *validation.ValidationErrors
	if errors.As(err, &validationErrs) {
		return persistenceException(err)
	}
	var validationErr *validation.ValidationError
	if errors.As(err, &validationErr) {
		return persistenceException(err)
	}
	var invalidInput *gosazerrors.InvalidInputError
	if errors.As(err, &invalidInput) {
		return persistenceException(err)
	}
	return exceptions.NewValidationError(map[string][]string{"non_field_errors": {err.Error()}})
}

// validationErrorForPopulate converts a populateFromMap failure into a 400
// validation exception so the ErrorWriter (or the default RFC 7807 writer)
// renders it instead of leaking anything verbatim.
func validationErrorForPopulate(err error) error {
	if fe, ok := err.(*fieldError); ok {
		return exceptions.NewValidationError(map[string][]string{fe.Field: {fe.Message}})
	}
	return exceptions.NewValidationError(map[string][]string{"non_field_errors": {err.Error()}})
}

// populateFromMap populates a model instance from a map, optionally ignoring specified keys.
// Data keys match exactly: a field's request key (its json name, or its Go
// name under json:",omitempty") first, then its schema aliases. Ignored keys
// match any of the field's names case-insensitively. A field hidden from JSON
// is written only when the schema declares it write-only (see
// requestField.writable). A value that cannot be converted to the field type
// returns a *fieldError; nothing is silently dropped.
func populateFromMap(instance interface{}, data map[string]interface{}, ignoredKeys ...string) error {
	instanceValue := reflect.ValueOf(instance)
	if instanceValue.Kind() == reflect.Ptr {
		instanceValue = instanceValue.Elem()
	}

	if instanceValue.Kind() != reflect.Struct {
		return nil
	}

	ignored := make(map[string]bool, len(ignoredKeys))
	for _, k := range ignoredKeys {
		ignored[strings.ToLower(k)] = true
	}
	schemaFields := schemaFieldsByRequestName(instance)

	var applyToStruct func(target reflect.Value) error
	applyToStruct = func(target reflect.Value) error {
		targetType := target.Type()
		for i := 0; i < targetType.NumField(); i++ {
			field := targetType.Field(i)
			if !field.IsExported() {
				continue
			}
			fieldValue := target.Field(i)

			if field.Anonymous {
				switch fieldValue.Kind() {
				case reflect.Struct:
					if err := applyToStruct(fieldValue); err != nil {
						return err
					}
				case reflect.Ptr:
					if fieldValue.IsNil() {
						continue
					}
					if fieldValue.Elem().Kind() == reflect.Struct {
						if err := applyToStruct(fieldValue.Elem()); err != nil {
							return err
						}
					}
				}
				continue
			}

			reqField := newRequestField(schemaFields, field)
			if !reqField.writable() || reqField.ignoredBy(instance, ignored) {
				continue
			}
			// A hidden field has no request key of its own and is reached
			// only through its schema aliases.
			requestKey, value, valueExists := reqField.lookup(instance, data)
			if valueExists {
				if fieldValue.CanSet() {
					if err := setFieldValue(fieldValue, value, reqField.schema); err != nil {
						return &fieldError{Field: requestKey, Message: err.Error()}
					}
				}
			}
		}
		return nil
	}

	return applyToStruct(instanceValue)
}

func schemaFieldsByRequestName(instance interface{}) map[string]*schema.Field {
	modelSchema, ok := instance.(schema.Schema)
	if !ok {
		return nil
	}
	fields := schema.FieldsOf(modelSchema)
	result := make(map[string]*schema.Field, len(fields)*3)
	for i := range fields {
		field := &fields[i]
		for _, name := range resolvedFieldNames(instance, *field) {
			result[strings.ToLower(name)] = field
		}
	}
	return result
}

// missingRequiredFields returns a validation error, keyed by request name,
// for each required, editable schema field without a default that
// populateFromMap would write but data does not supply. It uses the same
// rules as populateFromMap: a field needs a struct field that request input
// may write (see requestField.writable), a field named by ignoredKeys
// (case-insensitively) is not writable, and data keys match exactly. On create,
// null does not satisfy a required value; PUT retains scalar-null semantics.
func missingRequiredFields(instance interface{}, data map[string]interface{}, ignoredKeys []string, creating bool) map[string][]string {
	ignored := make(map[string]bool, len(ignoredKeys))
	for _, key := range ignoredKeys {
		ignored[strings.ToLower(key)] = true
	}
	missing := map[string][]string{}
	walkRequestFields(instance, func(field requestField) {
		f := field.schema
		// A field with a default is optional, as it is on create.
		if f == nil || !f.Required || !f.Editable || f.Default != nil || isRequestReadOnly(*f) {
			return
		}
		// INSERT can defer a required DBDefault to the database; an existing
		// row on PUT must still receive every required writable field.
		if creating && f.DBDefault != "" {
			return
		}
		if !field.writable() || field.ignoredBy(instance, ignored) {
			return
		}
		if _, value, ok := field.lookup(instance, data); ok && (!creating || value != nil) {
			return
		}
		requestName := field.key
		if requestName == "" {
			requestName = f.Name
		}
		missing[requestName] = []string{"is required"}
	})
	return missing
}

func schemaFieldForStructField(fields map[string]*schema.Field, field reflect.StructField, jsonName, dbName string) *schema.Field {
	for _, name := range []string{jsonName, dbName, field.Name} {
		if schemaField := fields[strings.ToLower(name)]; schemaField != nil {
			return schemaField
		}
	}
	return nil
}

func applySchemaDefaults(model interface{}, data map[string]interface{}) {
	if data == nil {
		return
	}
	modelSchema, ok := model.(schema.Schema)
	if !ok {
		return
	}
	for _, field := range schema.FieldsOf(modelSchema) {
		// A database function default is left for the database to fill.
		if field.Default == nil || schema.IsDatabaseFunctionDefault(field.Default) {
			continue
		}
		resolved, _ := schema.ResolveField(model, field)
		requestName := resolved.JSONName
		if requestName == "" || requestName == "-" {
			requestName = field.Name
		}
		present := false
		for _, name := range resolvedFieldNames(model, field) {
			if name == "" {
				continue
			}
			if _, exists := data[name]; exists {
				present = true
				break
			}
		}
		if !present {
			data[requestName] = field.Default
		}
	}
}

// getSchemaPrimaryKeyField returns the primary key field from the model's schema if available.
// Returns the Go struct field name, db column name, and json tag name.
// When no schema is available it returns empty strings and callers fall back
// to the "id"/"ID"/"Id" variants.
func (vs *BaseViewSet) getSchemaPrimaryKeyField() (goName, dbName, jsonName string) {
	if vs.Model == nil {
		return "", "", ""
	}
	// Check if model implements schema.Schema
	modelSchema, ok := vs.Model.(schema.Schema)
	if !ok {
		return "", "", ""
	}
	var primaryKey *schema.Field
	for _, f := range schema.FieldsOf(modelSchema) {
		if f.PrimaryKey {
			field := f
			primaryKey = &field
			break
		}
	}
	if primaryKey == nil {
		return "", "", ""
	}
	resolved, found := schema.ResolveField(vs.Model, *primaryKey)
	if !found {
		dbName := primaryKey.DBColumn
		if dbName == "" {
			dbName = primaryKey.Name
		}
		return "", dbName, primaryKey.Name
	}
	dbName = resolved.DBColumn
	if dbName == "" || dbName == "-" {
		dbName = resolved.DBTag
	}
	if dbName == "" || dbName == "-" {
		dbName = resolved.SchemaName
	}
	jsonName = resolved.JSONName
	if jsonName == "" || jsonName == "-" {
		jsonName = resolved.SchemaName
	}
	return resolved.GoName, dbName, jsonName
}

// getPrimaryKeyValue reads the current primary key value from instance, preferring
// the schema primary key field names and falling back to "ID"/"Id"/"id".
func getPrimaryKeyValue(instance interface{}, pkGoName, pkDBName, pkJSONName string) interface{} {
	if modelSchema, ok := instance.(schema.Schema); ok {
		for _, field := range schema.FieldsOf(modelSchema) {
			if !field.PrimaryKey {
				continue
			}
			if resolved, found := schema.ResolveField(instance, field); found {
				if value, exists := concreteFieldValue(reflect.ValueOf(instance), resolved.StructField.Index); exists && value.CanInterface() {
					return value.Interface()
				}
			}
			break
		}
	}
	if modelWithID, ok := instance.(interface{ GetID() int64 }); ok {
		return modelWithID.GetID()
	}
	v := reflect.ValueOf(instance)
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return nil
	}
	if fv, ok := findPrimaryKeyField(v, []string{pkGoName, pkDBName, pkJSONName}); ok {
		return fv.Interface()
	}
	if pkGoName == "" && pkDBName == "" && pkJSONName == "" {
		if fv, ok := findPrimaryKeyField(v, []string{"ID", "Id", "id"}); ok {
			return fv.Interface()
		}
	}
	return nil
}

func primaryKeyInt64(instance interface{}, pkGoName, pkDBName, pkJSONName string) (int64, bool) {
	value := getPrimaryKeyValue(instance, pkGoName, pkDBName, pkJSONName)
	if value == nil {
		return 0, false
	}
	rv := reflect.ValueOf(value)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int(), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if rv.Uint() > math.MaxInt64 {
			return 0, false
		}
		return int64(rv.Uint()), true
	default:
		return 0, false
	}
}

// refetchInstance reads the row with primary key id back from store after a
// write, so the response shows database defaults and triggers.
func refetchInstance(ctx context.Context, store objectStore, id int64) (any, error) {
	instance, err := store.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if instance == nil {
		return nil, errors.New("Get returned a nil instance")
	}
	return instance, nil
}

func isNilReflectValue(value reflect.Value) bool {
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

// restorePrimaryKey restores the primary key value on instance from the original value or urlID.
// Schema primary key field names take precedence; "ID"/"Id"/"id" are only used
// as a fallback when no schema primary key is known. A body value for the
// primary key never changes which row is written.
func restorePrimaryKey(instance interface{}, origPK interface{}, urlID int64, pkGoName, pkDBName, pkJSONName string) {
	if instance == nil {
		return
	}
	hasSchemaPK := pkGoName != "" || pkDBName != "" || pkJSONName != ""
	if !hasSchemaPK {
		if m, ok := instance.(interface{ SetID(int64) }); ok {
			if origInt, ok := origPK.(int64); ok && origInt != 0 {
				m.SetID(origInt)
			} else {
				m.SetID(urlID)
			}
			return
		}
	}
	v := reflect.ValueOf(instance)
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return
	}

	setField := func(f reflect.Value) bool {
		if !f.CanSet() {
			return false
		}
		if origPK != nil {
			origVal := reflect.ValueOf(origPK)
			if origVal.IsValid() && origVal.Type().AssignableTo(f.Type()) {
				f.Set(origVal)
				return true
			}
		}
		if isIntKind(f.Kind()) {
			if f.Kind() >= reflect.Uint && f.Kind() <= reflect.Uint64 {
				f.SetUint(uint64(urlID))
			} else {
				f.SetInt(urlID)
			}
			return true
		}
		return false
	}
	if modelSchema, ok := instance.(schema.Schema); ok {
		for _, field := range schema.FieldsOf(modelSchema) {
			if !field.PrimaryKey {
				continue
			}
			if resolved, found := schema.ResolveField(instance, field); found {
				if value, exists := concreteFieldValue(reflect.ValueOf(instance), resolved.StructField.Index); exists && setField(value) {
					return
				}
			}
			break
		}
	}
	if modelWithID, ok := instance.(interface{ SetID(int64) }); ok {
		if original, ok := origPK.(int64); ok && original != 0 {
			modelWithID.SetID(original)
		} else {
			modelWithID.SetID(urlID)
		}
		return
	}

	// Prefer the schema primary key when known.
	if pkGoName != "" || pkDBName != "" || pkJSONName != "" {
		if f, ok := findPrimaryKeyField(v, []string{pkGoName, pkDBName, pkJSONName}); ok {
			if setField(f) {
				return
			}
		}
	}

	for _, name := range []string{"ID", "Id", "id"} {
		f := v.FieldByName(name)
		if f.IsValid() {
			if setField(f) {
				return
			}
		}
	}

	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		tag := field.Tag.Get("json")
		parts := strings.Split(tag, ",")
		if len(parts) > 0 && strings.EqualFold(parts[0], "id") {
			f := v.Field(i)
			if f.IsValid() {
				if setField(f) {
					return
				}
			}
		}
	}
}

func concreteFieldValue(value reflect.Value, index []int) (reflect.Value, bool) {
	for value.IsValid() && value.Kind() == reflect.Ptr {
		if value.IsNil() {
			return reflect.Value{}, false
		}
		value = value.Elem()
	}
	for _, fieldIndex := range index {
		for value.IsValid() && value.Kind() == reflect.Ptr {
			if value.IsNil() {
				return reflect.Value{}, false
			}
			value = value.Elem()
		}
		if !value.IsValid() || value.Kind() != reflect.Struct {
			return reflect.Value{}, false
		}
		value = value.Field(fieldIndex)
	}
	return value, value.IsValid()
}

// findPrimaryKeyField locates the settable struct field matching any of the given
// names (Go field name case-insensitively, or exact json/db tag match),
// searching into embedded structs.
func findPrimaryKeyField(v reflect.Value, names []string) (reflect.Value, bool) {
	clean := make([]string, 0, len(names))
	lowered := make(map[string]bool)
	for _, n := range names {
		if n == "" {
			continue
		}
		clean = append(clean, n)
		lowered[strings.ToLower(n)] = true
	}
	if len(clean) == 0 {
		return reflect.Value{}, false
	}
	// Fast path: direct Go field name lookup.
	for _, n := range clean {
		if f := v.FieldByName(n); f.IsValid() {
			return f, true
		}
	}
	t := v.Type()
	var search func(rv reflect.Value, rt reflect.Type) (reflect.Value, bool)
	search = func(rv reflect.Value, rt reflect.Type) (reflect.Value, bool) {
		for i := 0; i < rt.NumField(); i++ {
			sf := rt.Field(i)
			if !sf.IsExported() {
				continue
			}
			fv := rv.Field(i)
			if sf.Anonymous {
				ft := sf.Type
				fvv := fv
				if ft.Kind() == reflect.Ptr {
					if fvv.IsNil() {
						continue
					}
					fvv = fvv.Elem()
					ft = ft.Elem()
				}
				if ft.Kind() == reflect.Struct {
					if res, ok := search(fvv, ft); ok {
						return res, true
					}
				}
				continue
			}
			jsonTag := strings.Split(sf.Tag.Get("json"), ",")[0]
			dbTag := strings.Split(sf.Tag.Get("db"), ",")[0]
			if lowered[strings.ToLower(sf.Name)] {
				return fv, true
			}
			for _, n := range clean {
				if jsonTag != "" && jsonTag != "-" && n == jsonTag {
					return fv, true
				}
				if dbTag != "" && n == dbTag {
					return fv, true
				}
			}
		}
		return reflect.Value{}, false
	}
	return search(v, t)
}

func isIntKind(k reflect.Kind) bool {
	return (k >= reflect.Int && k <= reflect.Int64) || (k >= reflect.Uint && k <= reflect.Uint64)
}

// setFieldValue sets a field value from interface{}. It supports the Go types
// codegen emits (float32/float64 for Float/Decimal, []byte for JSON/Bytes)
// plus re-marshaling for map, slice, struct and interface fields. JSON numbers
// arrive as float64 (or json.Number) and numeric strings are accepted for
// numeric fields. An incompatible value returns an error; it is never dropped
// silently.
func setFieldValue(field reflect.Value, value interface{}, schemaField ...*schema.Field) error {
	if !field.CanSet() {
		return nil
	}
	var fieldSchema *schema.Field
	if len(schemaField) > 0 {
		fieldSchema = schemaField[0]
	}
	if fieldSchema != nil && fieldSchema.Type == schema.TypeCustom {
		return customfields.SetJSONValue(field, value)
	}

	if fieldSchema != nil && fieldSchema.Type == schema.TypeJSON {
		encoded, err := json.Marshal(value)
		if err != nil {
			return fmt.Errorf("invalid JSON value: %w", err)
		}
		if field.Kind() == reflect.Slice && field.Type().Elem().Kind() == reflect.Uint8 {
			field.SetBytes(encoded)
			return nil
		}
		if field.Kind() == reflect.Ptr && field.Type().Elem().Kind() == reflect.Slice && field.Type().Elem().Elem().Kind() == reflect.Uint8 {
			if value == nil {
				field.SetZero()
				return nil
			}
			ptr := reflect.New(field.Type().Elem())
			ptr.Elem().SetBytes(encoded)
			field.Set(ptr)
			return nil
		}
		decoded := reflect.New(field.Type())
		if err := json.Unmarshal(encoded, decoded.Interface()); err != nil {
			return fmt.Errorf("invalid JSON value for %s: %w", field.Type(), err)
		}
		field.Set(decoded.Elem())
		return nil
	}

	fieldType := field.Type()
	if (value == nil || value == "") && (fieldType == reflect.TypeFor[time.Time]() || fieldType == reflect.TypeFor[*time.Time]()) {
		if fieldSchema != nil && fieldSchema.Required {
			return errors.New("is required")
		}
		if field.Kind() == reflect.Ptr {
			field.SetZero()
			return nil
		}
	}

	if value == nil {
		switch field.Kind() {
		case reflect.Ptr, reflect.Interface, reflect.Slice, reflect.Map:
			field.Set(reflect.Zero(field.Type()))
		}
		return nil
	}

	// []byte fields (codegen JSON/Bytes): accept a base64 string like
	// encoding/json does, or an array of byte values.
	if fieldType.Kind() == reflect.Slice && fieldType.Elem().Kind() == reflect.Uint8 {
		strictByteArray := fieldSchema != nil && fieldSchema.Type == schema.TypeBytes
		return setBytesField(field, value, strictByteArray)
	}

	switch field.Kind() {
	case reflect.String:
		s, ok := value.(string)
		if !ok {
			return fmt.Errorf("expected string, got %T", value)
		}
		field.SetString(s)
		return nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return setIntField(field, value)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return setUintField(field, value)
	case reflect.Float32, reflect.Float64:
		return setFloatField(field, value)
	case reflect.Bool:
		b, ok := value.(bool)
		if !ok {
			return fmt.Errorf("expected boolean, got %T", value)
		}
		field.SetBool(b)
		return nil
	case reflect.Ptr:
		elem := reflect.New(fieldType.Elem())
		if err := setFieldValue(elem.Elem(), value, fieldSchema); err != nil {
			return err
		}
		field.Set(elem)
		return nil
	case reflect.Slice, reflect.Map:
		return setCompositeField(field, value)
	case reflect.Struct:
		if fieldType == reflect.TypeOf(time.Time{}) {
			return setTimeField(field, value, fieldSchema)
		}
		return setCompositeField(field, value)
	case reflect.Interface:
		valueValue := reflect.ValueOf(value)
		if valueValue.Type().AssignableTo(fieldType) {
			field.Set(valueValue)
			return nil
		}
		if valueValue.Type().Implements(fieldType) {
			field.Set(valueValue)
			return nil
		}
		return setCompositeField(field, value)
	default:
		valueValue := reflect.ValueOf(value)
		if valueValue.Type().AssignableTo(fieldType) {
			field.Set(valueValue)
			return nil
		}
		return fmt.Errorf("cannot assign %T to %s", value, fieldType)
	}
}

// setFloatField assigns JSON numbers (float64 or json.Number), numeric strings
// and integers to float32/float64 fields.
func setFloatField(field reflect.Value, value interface{}) error {
	bitSize := 64
	if field.Kind() == reflect.Float32 {
		bitSize = 32
	}
	f, err := parseFloatValue(value, bitSize)
	if err != nil {
		return err
	}
	field.SetFloat(f)
	return nil
}

func parseFloatValue(value interface{}, bitSize int) (float64, error) {
	switch v := value.(type) {
	case float64:
		if bitSize == 32 {
			if _, err := strconv.ParseFloat(strconv.FormatFloat(v, 'g', -1, 64), 32); err != nil {
				return 0, fmt.Errorf("value %v out of range for float32", v)
			}
		}
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, fmt.Errorf("invalid numeric value %v", v)
		}
		return v, nil
	case float32:
		return float64(v), nil
	case json.Number:
		f, err := strconv.ParseFloat(strings.TrimSpace(v.String()), bitSize)
		if err != nil {
			return 0, fmt.Errorf("invalid numeric value %q", v.String())
		}
		return f, nil
	case string:
		s := strings.TrimSpace(v)
		if s == "" {
			return 0, fmt.Errorf("empty string is not a number")
		}
		f, err := strconv.ParseFloat(s, bitSize)
		if err != nil {
			return 0, fmt.Errorf("invalid numeric value %q", v)
		}
		return f, nil
	case int:
		return float64(v), nil
	case int8:
		return float64(v), nil
	case int16:
		return float64(v), nil
	case int32:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case uint:
		return float64(v), nil
	case uint8:
		return float64(v), nil
	case uint16:
		return float64(v), nil
	case uint32:
		return float64(v), nil
	case uint64:
		return float64(v), nil
	default:
		rv := reflect.ValueOf(value)
		switch rv.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return float64(rv.Int()), nil
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return float64(rv.Uint()), nil
		case reflect.Float32, reflect.Float64:
			return parseFloatValue(rv.Float(), bitSize)
		}
		return 0, fmt.Errorf("expected number, got %T", value)
	}
}

// setIntField assigns JSON numbers, integers, json.Number values and numeric
// strings to signed integer fields.
func setIntField(field reflect.Value, value interface{}) error {
	var n int64
	switch v := value.(type) {
	case float64:
		var err error
		n, err = integralFloatToInt64(v)
		if err != nil {
			return err
		}
	case float32:
		var err error
		n, err = integralFloatToInt64(float64(v))
		if err != nil {
			return err
		}
	case int:
		n = int64(v)
	case int8:
		n = int64(v)
	case int16:
		n = int64(v)
	case int32:
		n = int64(v)
	case int64:
		n = v
	case uint:
		var err error
		n, err = unsignedToInt64(uint64(v))
		if err != nil {
			return err
		}
	case uint8:
		n = int64(v)
	case uint16:
		n = int64(v)
	case uint32:
		n = int64(v)
	case uint64:
		var err error
		n, err = unsignedToInt64(v)
		if err != nil {
			return err
		}
	case json.Number:
		parsed, err := parseIntegralInt64(v.String())
		if err != nil {
			return fmt.Errorf("invalid integer value %q", v.String())
		}
		n = parsed
	case string:
		parsed, err := parseIntegralInt64(v)
		if err != nil {
			return fmt.Errorf("invalid integer value %q", v)
		}
		n = parsed
	default:
		rv := reflect.ValueOf(value)
		switch rv.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			n = rv.Int()
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			var err error
			n, err = unsignedToInt64(rv.Uint())
			if err != nil {
				return err
			}
		case reflect.Float32, reflect.Float64:
			var err error
			n, err = integralFloatToInt64(rv.Float())
			if err != nil {
				return err
			}
		default:
			return fmt.Errorf("expected integer, got %T", value)
		}
	}
	if field.OverflowInt(n) {
		return fmt.Errorf("value %d out of range for %s", n, field.Type())
	}
	field.SetInt(n)
	return nil
}

func unsignedToInt64(value uint64) (int64, error) {
	if value > math.MaxInt64 {
		return 0, fmt.Errorf("value %d out of range for signed integer", value)
	}
	return int64(value), nil
}

func parseIntegralInt64(value string) (int64, error) {
	rational, ok := new(big.Rat).SetString(strings.TrimSpace(value))
	if !ok || !rational.IsInt() || !rational.Num().IsInt64() {
		return 0, fmt.Errorf("not an integer")
	}
	return rational.Num().Int64(), nil
}

func integralFloatToInt64(value float64) (int64, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) || math.Trunc(value) != value {
		return 0, fmt.Errorf("non-integral value %v invalid for integer field", value)
	}
	formatted := strconv.FormatFloat(value, 'f', -1, 64)
	return parseIntegralInt64(formatted)
}

// setUintField assigns JSON numbers, integers, json.Number values and numeric
// strings to unsigned integer fields.
func setUintField(field reflect.Value, value interface{}) error {
	var n uint64
	switch v := value.(type) {
	case float64:
		var err error
		n, err = integralFloatToUint64(v)
		if err != nil {
			return err
		}
	case float32:
		var err error
		n, err = integralFloatToUint64(float64(v))
		if err != nil {
			return err
		}
	case int:
		if v < 0 {
			return fmt.Errorf("negative value %d invalid for %s", v, field.Type())
		}
		n = uint64(v)
	case int8:
		if v < 0 {
			return fmt.Errorf("negative value %d invalid for %s", v, field.Type())
		}
		n = uint64(v)
	case int16:
		if v < 0 {
			return fmt.Errorf("negative value %d invalid for %s", v, field.Type())
		}
		n = uint64(v)
	case int32:
		if v < 0 {
			return fmt.Errorf("negative value %d invalid for %s", v, field.Type())
		}
		n = uint64(v)
	case int64:
		if v < 0 {
			return fmt.Errorf("negative value %d invalid for %s", v, field.Type())
		}
		n = uint64(v)
	case uint:
		n = uint64(v)
	case uint8:
		n = uint64(v)
	case uint16:
		n = uint64(v)
	case uint32:
		n = uint64(v)
	case uint64:
		n = v
	case json.Number:
		parsed, err := parseIntegralUint64(v.String())
		if err != nil {
			return fmt.Errorf("invalid unsigned integer value %q", v.String())
		}
		n = parsed
	case string:
		parsed, err := parseIntegralUint64(v)
		if err != nil {
			return fmt.Errorf("invalid unsigned integer value %q", v)
		}
		n = parsed
	default:
		rv := reflect.ValueOf(value)
		switch rv.Kind() {
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			n = rv.Uint()
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if rv.Int() < 0 {
				return fmt.Errorf("negative value %d invalid for %s", rv.Int(), field.Type())
			}
			n = uint64(rv.Int())
		case reflect.Float32, reflect.Float64:
			var err error
			n, err = integralFloatToUint64(rv.Float())
			if err != nil {
				return err
			}
		default:
			return fmt.Errorf("expected unsigned integer, got %T", value)
		}
	}
	if field.OverflowUint(n) {
		return fmt.Errorf("value %d out of range for %s", n, field.Type())
	}
	field.SetUint(n)
	return nil
}

func parseIntegralUint64(value string) (uint64, error) {
	rational, ok := new(big.Rat).SetString(strings.TrimSpace(value))
	if !ok || !rational.IsInt() || rational.Sign() < 0 || !rational.Num().IsUint64() {
		return 0, fmt.Errorf("not an unsigned integer")
	}
	return rational.Num().Uint64(), nil
}

func integralFloatToUint64(value float64) (uint64, error) {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || math.Trunc(value) != value {
		return 0, fmt.Errorf("non-integral value %v invalid for unsigned integer field", value)
	}
	formatted := strconv.FormatFloat(value, 'f', -1, 64)
	return parseIntegralUint64(formatted)
}

// setBytesField assigns a base64 string (like encoding/json does for []byte),
// a byte array, or another []uint8 value to a []byte field.
func setBytesField(field reflect.Value, value interface{}, strictByteArray bool) error {
	switch v := value.(type) {
	case string:
		decoded, err := base64.StdEncoding.DecodeString(v)
		if err != nil {
			return fmt.Errorf("invalid base64 string: %v", err)
		}
		field.SetBytes(decoded)
		return nil
	case []byte:
		field.SetBytes(v)
		return nil
	case []interface{}:
		b := make([]byte, len(v))
		for i, e := range v {
			n, ok := byteValue(e)
			if !ok {
				if !strictByteArray {
					encoded, err := json.Marshal(v)
					if err != nil {
						return fmt.Errorf("invalid JSON array: %w", err)
					}
					field.SetBytes(encoded)
					return nil
				}
				return fmt.Errorf("element %d must be an integer between 0 and 255", i)
			}
			b[i] = n
		}
		field.SetBytes(b)
		return nil
	case map[string]interface{}:
		if strictByteArray {
			return fmt.Errorf("expected base64 string or byte array, got %T", value)
		}
		encoded, err := json.Marshal(v)
		if err != nil {
			return fmt.Errorf("invalid JSON object: %w", err)
		}
		field.SetBytes(encoded)
		return nil
	default:
		rv := reflect.ValueOf(value)
		if rv.Kind() == reflect.Slice && rv.Type().Elem().Kind() == reflect.Uint8 {
			field.SetBytes(rv.Bytes())
			return nil
		}
		return fmt.Errorf("expected base64 string, got %T", value)
	}
}

func byteValue(value interface{}) (byte, bool) {
	switch v := value.(type) {
	case float64:
		if v < 0 || v > 255 || v != float64(int(v)) {
			return 0, false
		}
		return byte(int(v)), true
	case int:
		if v < 0 || v > 255 {
			return 0, false
		}
		return byte(v), true
	case json.Number:
		n, err := parseIntegralUint64(v.String())
		if err != nil || n > 255 {
			return 0, false
		}
		return byte(n), true
	default:
		rv := reflect.ValueOf(value)
		switch rv.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if n := rv.Int(); n >= 0 && n <= 255 {
				return byte(n), true
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			if n := rv.Uint(); n <= 255 {
				return byte(n), true
			}
		case reflect.Float32, reflect.Float64:
			if f := rv.Float(); f >= 0 && f <= 255 && f == float64(int(f)) {
				return byte(int(f)), true
			}
		}
		return 0, false
	}
}

// setCompositeField assigns decoded JSON values (maps, slices, structs) to map,
// slice, struct or compatible fields by re-marshaling through encoding/json.
func setCompositeField(field reflect.Value, value interface{}) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("cannot encode value for %s: %v", field.Type(), err)
	}
	target := reflect.New(field.Type())
	if err := json.Unmarshal(raw, target.Interface()); err != nil {
		return fmt.Errorf("cannot decode value into %s: %v", field.Type(), err)
	}
	field.Set(target.Elem())
	return nil
}

// setTimeField assigns date/time strings to time.Time fields.
func setTimeField(field reflect.Value, value interface{}, schemaField *schema.Field) error {
	str, ok := value.(string)
	if !ok {
		return fmt.Errorf("expected date/time string, got %T", value)
	}
	if str == "" {
		field.Set(reflect.ValueOf(time.Time{}))
		return nil
	}
	layouts := []string{time.RFC3339, "2006-01-02"}
	if schemaField != nil {
		switch schemaField.Type {
		case schema.TypeDate:
			layouts = []string{"2006-01-02"}
		case schema.TypeDateTime:
			layouts = []string{time.RFC3339}
		}
	}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, str); err == nil {
			field.Set(reflect.ValueOf(parsed))
			return nil
		}
	}
	return fmt.Errorf("invalid date/time value %q", str)
}
