package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/gosaz-dev/gosaz/api/authentication"
	"github.com/gosaz-dev/gosaz/api/core"
	"github.com/gosaz-dev/gosaz/api/permissions"
	"github.com/gosaz-dev/gosaz/identity/principal"
	"github.com/gosaz-dev/gosaz/orm"
	"github.com/gosaz-dev/gosaz/schema"
	gosazhttp "github.com/gosaz-dev/gosaz/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStructToMap_SerializesPointerPrimitives(t *testing.T) {
	str := "hello"
	num := int64(42)
	flag := true
	type sample struct {
		Name         *string `json:"name"`
		Count        *int64  `json:"count"`
		Active       *bool   `json:"active"`
		Missing      *string `json:"missing"`
		OmitNull     *string `json:"omit_null,omitempty"`
		OmitemptyKey *string `json:"omitempty_flag"`
	}

	m := structToMap(reflect.ValueOf(&sample{Name: &str, Count: &num, Active: &flag}).Elem(), &sample{Name: &str, Count: &num, Active: &flag}, nil)
	assert.Equal(t, "hello", m["name"])
	assert.Equal(t, int64(42), m["count"])
	assert.Equal(t, true, m["active"])
	val, exists := m["missing"]
	assert.True(t, exists)
	assert.Nil(t, val)
	_, omitExists := m["omit_null"]
	assert.False(t, omitExists)
	flagVal, flagExists := m["omitempty_flag"]
	assert.True(t, flagExists)
	assert.Nil(t, flagVal)
}

func TestNewPagination_ZeroOrNegativePageSizeDoesNotPanic(t *testing.T) {
	assert.NotPanics(t, func() {
		p := NewPagination(0, 0, 10)
		assert.Equal(t, 1, p.Page)
		assert.Equal(t, 1, p.PageSize)
		assert.Equal(t, 10, p.TotalPages)
	})
	assert.NotPanics(t, func() {
		p := NewPagination(1, -5, 0)
		assert.Equal(t, 1, p.PageSize)
		assert.Equal(t, 0, p.TotalPages)
		assert.False(t, p.HasNext)
	})
}

func TestBaseViewSet_UpdateBlocksOperationOnlyFieldsWithRFC7807(t *testing.T) {
	mgr := &fakeOpOnlyManager{
		items: map[int64]*opOnlyItem{
			1: {ID: 1, Title: "Original", Status: "pending"},
		},
	}
	vs := NewBaseViewSet(func() Serializer { return NewBaseSerializer(nil) }, mgr, &opOnlyItem{})
	vs.OperationOnlyFields = []string{"status"}
	vs.Authentication = []authentication.Authentication{}
	vs.Permissions = []permissions.Permission{}

	// POST allows initial assignment of operation-only fields on creation.
	createReq := httptest.NewRequest(http.MethodPost, "/api/items/", bytes.NewBufferString(`{"title":"New","status":"pending"}`))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	vs.Create(createRec, createReq)
	assert.Equal(t, http.StatusCreated, createRec.Code)

	// PATCH and PUT block operation-only fields with RFC 7807 403 operation_only_field.
	router := NewRouter("/api")
	router.Register("items", vs)
	handler := gosazhttp.NewRouter()
	router.RegisterRoutes(handler)

	patchReq := httptest.NewRequest(http.MethodPatch, "/api/items/1", bytes.NewBufferString(`{"status":"approved"}`))
	patchReq.Header.Set("Content-Type", "application/json")
	patchRec := httptest.NewRecorder()
	handler.ServeHTTP(patchRec, patchReq)

	assert.Equal(t, http.StatusForbidden, patchRec.Code)
	assert.Contains(t, patchRec.Header().Get("Content-Type"), "application/problem+json")
	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(patchRec.Body.Bytes(), &body))
	assert.Equal(t, "operation_only_field", body["code"])
}

type countingDenyPermission struct {
	permCalls   atomic.Int32
	objCalls    atomic.Int32
	allowPerm   bool
	allowObject bool
}

func (p *countingDenyPermission) HasPermission(*http.Request, permissions.ViewSet) bool {
	p.permCalls.Add(1)
	return p.allowPerm
}

func (p *countingDenyPermission) HasObjectPermission(*http.Request, permissions.ViewSet, interface{}) bool {
	p.objCalls.Add(1)
	return p.allowObject
}

func (*countingDenyPermission) GetMessage() string { return "denied once" }
func (*countingDenyPermission) GetCode() string    { return "denied_once" }

func TestBaseViewSet_PermissionsEvaluatedOnceAndUpdateChecksObjectBeforeBody(t *testing.T) {
	t.Run("HasPermission evaluated once on denial", func(t *testing.T) {
		perm := &countingDenyPermission{allowPerm: false}
		vs := createRouterTestViewSet()
		vs.Permissions = []permissions.Permission{perm}

		rec := httptest.NewRecorder()
		vs.List(rec, httptest.NewRequest(http.MethodGet, "/items/", nil))
		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.Equal(t, int32(1), perm.permCalls.Load())
	})

	t.Run("Update checks object permission before body validation and calls HasObjectPermission once", func(t *testing.T) {
		perm := &countingDenyPermission{allowPerm: true, allowObject: false}
		mgr := &fakeOpOnlyManager{
			items: map[int64]*opOnlyItem{
				1: {ID: 1, Title: "Owned by someone else", Status: "pending"},
			},
		}
		vs := NewBaseViewSet(func() Serializer { return NewBaseSerializer(nil) }, mgr, &opOnlyItem{})
		vs.Authentication = []authentication.Authentication{}
		vs.Permissions = []permissions.Permission{perm}

		router := NewRouter("/api")
		router.Register("items", vs)
		handler := gosazhttp.NewRouter()
		router.RegisterRoutes(handler)

		// Malformed JSON body must STILL return 403 because object lookup + permission runs first.
		req := httptest.NewRequest(http.MethodPatch, "/api/items/1", bytes.NewBufferString(`{bad-json`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.Equal(t, int32(1), perm.objCalls.Load())
	})
}

type multiFilterQuerySet struct {
	exprs []orm.Expression
}

func (*multiFilterQuerySet) Count(context.Context) (int64, error) { return 0, nil }
func (*multiFilterQuerySet) All(context.Context) ([]*orderingTestModel, error) {
	return nil, nil
}
func (q *multiFilterQuerySet) Offset(int) interface{}             { return q }
func (q *multiFilterQuerySet) Limit(int) interface{}              { return q }
func (q *multiFilterQuerySet) OrderBy(...interface{}) interface{} { return q }
func (q *multiFilterQuerySet) Filter(expr interface{}) interface{} {
	if e, ok := expr.(orm.Expression); ok {
		q.exprs = append(q.exprs, e)
	}
	return q
}

func TestBaseViewSet_ApplyFiltersAppliesAllRepeatedValues(t *testing.T) {
	qs := &multiFilterQuerySet{}
	vs := NewBaseViewSet(func() Serializer { return NewBaseSerializer(nil) }, qs, &orderingTestModel{})

	rec := httptest.NewRecorder()
	vs.List(rec, httptest.NewRequest(http.MethodGet, "/items/?name__icontains=foo&name__icontains=bar", nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Len(t, qs.exprs, 2)
}

func TestRouter_MultipleActionsSameNameDistinctPathsAndOptionsAuth(t *testing.T) {
	router := NewRouter("/api")
	perm := &countingDenyPermission{allowPerm: false}
	vs := createRouterTestViewSet()
	vs.Permissions = []permissions.Permission{perm}
	router.Register("items", vs)

	// Two actions sharing the same name with different URL paths and SkipAuth=true must each mount their own handler.
	router.Action("items", "sync", ActionConfig{Methods: []string{http.MethodPost}, URLPath: "sync-a", SkipAuth: true}, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("handler-a"))
	})
	router.Action("items", "sync", ActionConfig{Methods: []string{http.MethodPost}, URLPath: "sync-b", SkipAuth: true}, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("handler-b"))
	})

	handler := gosazhttp.NewRouter()
	router.RegisterRoutes(handler)

	recA := httptest.NewRecorder()
	handler.ServeHTTP(recA, httptest.NewRequest(http.MethodPost, "/api/items/sync-a", nil))
	assert.Equal(t, http.StatusOK, recA.Code)
	assert.Equal(t, "handler-a", recA.Body.String())

	recB := httptest.NewRecorder()
	handler.ServeHTTP(recB, httptest.NewRequest(http.MethodPost, "/api/items/sync-b", nil))
	assert.Equal(t, http.StatusOK, recB.Code)
	assert.Equal(t, "handler-b", recB.Body.String())

	// OPTIONS enforces ViewSet permissions (403 here).
	optRec := httptest.NewRecorder()
	handler.ServeHTTP(optRec, httptest.NewRequest(http.MethodOptions, "/api/items/", nil))
	assert.Equal(t, http.StatusForbidden, optRec.Code)
}

func TestAuthenticationMiddleware_SetsWWWAuthenticateOnFailure(t *testing.T) {
	basic := authentication.NewBasicAuthentication(func(string, string) (interface{}, error) {
		return nil, nil
	})
	mw := AuthenticationMiddleware([]authentication.Authentication{basic})
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("next should not be called")
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/items", nil)
	req.SetBasicAuth("alice", "wrong")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Equal(t, `Basic realm="api"`, rec.Header().Get("WWW-Authenticate"))
	assert.Contains(t, rec.Header().Get("Content-Type"), "application/problem+json")
}

func TestBaseViewSet_RFC7807OnInvalidIDAndValidationErrors(t *testing.T) {
	vs := createRouterTestViewSet()
	router := NewRouter("/api")
	router.Register("items", vs)
	handler := gosazhttp.NewRouter()
	router.RegisterRoutes(handler)

	// Invalid ID
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/items/not-a-number", nil))
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Contains(t, rec.Header().Get("Content-Type"), "application/problem+json")

	// Invalid JSON on Create
	badJSONReq := httptest.NewRequest(http.MethodPost, "/api/items/", bytes.NewBufferString(`{`))
	badJSONReq.Header.Set("Content-Type", "application/json")
	badJSONRec := httptest.NewRecorder()
	handler.ServeHTTP(badJSONRec, badJSONReq)
	assert.Equal(t, http.StatusBadRequest, badJSONRec.Code)
	assert.Contains(t, badJSONRec.Header().Get("Content-Type"), "application/problem+json")

	// 413 Request Entity Too Large
	oversized := bytes.Repeat([]byte("a"), MaxRequestBodySize+64)
	bigReq := httptest.NewRequest(http.MethodPost, "/api/items/", bytes.NewReader(oversized))
	bigReq.Header.Set("Content-Type", "application/json")
	bigRec := httptest.NewRecorder()
	handler.ServeHTTP(bigRec, bigReq)
	assert.Equal(t, http.StatusRequestEntityTooLarge, bigRec.Code)
	assert.Contains(t, bigRec.Header().Get("Content-Type"), "application/problem+json")
}

type embeddedViewSet struct {
	*BaseViewSet
}

func TestEmbeddedBaseViewSet_EnforcesAuthOnCustomActionsAndOptions(t *testing.T) {
	perm := &countingDenyPermission{allowPerm: false}
	base := createRouterTestViewSet()
	base.Permissions = []permissions.Permission{perm}
	embedded := &embeddedViewSet{BaseViewSet: base}

	router := NewRouter("/api")
	router.Register("items", embedded)
	router.Action("items", "secret_action", ActionConfig{Methods: []string{http.MethodPost}}, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := gosazhttp.NewRouter()
	router.RegisterRoutes(handler)

	actRec := httptest.NewRecorder()
	handler.ServeHTTP(actRec, httptest.NewRequest(http.MethodPost, "/api/items/secret_action", nil))
	assert.Equal(t, http.StatusForbidden, actRec.Code)

	optRec := httptest.NewRecorder()
	handler.ServeHTTP(optRec, httptest.NewRequest(http.MethodOptions, "/api/items/", nil))
	assert.Equal(t, http.StatusForbidden, optRec.Code)
}

func TestOperationOnly_AliasBlockedAndPutPreservesOmittedField(t *testing.T) {
	mgr := &fakeOpOnlyManager{
		items: map[int64]*opOnlyItem{
			1: {ID: 1, Title: "Original", Status: "approved"},
		},
	}
	vs := NewBaseViewSet(func() Serializer { return NewBaseSerializer(nil) }, mgr, &opOnlyItem{})
	vs.OperationOnlyFields = []string{"status"}
	vs.Authentication = []authentication.Authentication{}
	vs.Permissions = []permissions.Permission{}

	router := NewRouter("/api")
	router.Register("items", vs)
	handler := gosazhttp.NewRouter()
	router.RegisterRoutes(handler)

	// Go struct alias "Status" must be blocked on PATCH and PUT.
	aliasPatchReq := httptest.NewRequest(http.MethodPatch, "/api/items/1", bytes.NewBufferString(`{"Status":"hacked"}`))
	aliasPatchReq.Header.Set("Content-Type", "application/json")
	aliasPatchRec := httptest.NewRecorder()
	handler.ServeHTTP(aliasPatchRec, aliasPatchReq)
	assert.Equal(t, http.StatusForbidden, aliasPatchRec.Code)
	assert.Equal(t, "approved", mgr.items[1].Status)

	aliasPutReq := httptest.NewRequest(http.MethodPut, "/api/items/1", bytes.NewBufferString(`{"title":"Updated","Status":"hacked"}`))
	aliasPutReq.Header.Set("Content-Type", "application/json")
	aliasPutRec := httptest.NewRecorder()
	handler.ServeHTTP(aliasPutRec, aliasPutReq)
	assert.Equal(t, http.StatusForbidden, aliasPutRec.Code)
	assert.Equal(t, "approved", mgr.items[1].Status)

	// PUT omitting operation-only field must succeed and preserve existing Status.
	putReq := httptest.NewRequest(http.MethodPut, "/api/items/1", bytes.NewBufferString(`{"title":"Updated"}`))
	putReq.Header.Set("Content-Type", "application/json")
	putRec := httptest.NewRecorder()
	handler.ServeHTTP(putRec, putReq)
	assert.Equal(t, http.StatusOK, putRec.Code, putRec.Body.String())
	assert.Equal(t, "Updated", mgr.items[1].Title)
	assert.Equal(t, "approved", mgr.items[1].Status)
}

func TestSessionCSRF_Returns403WithoutWWWAuthenticate(t *testing.T) {
	sessionMgr := func(r *http.Request) (interface{}, error) { return "alice", nil }
	sessAuth := authentication.NewSessionAuthentication(sessionLookupFunc(sessionMgr))
	basicAuth := authentication.NewBasicAuthentication(func(string, string) (interface{}, error) { return nil, nil })

	// AuthenticationMiddleware path
	mw := AuthenticationMiddleware([]authentication.Authentication{sessAuth, basicAuth})
	mwHandler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("next should not run on CSRF failure")
	}))
	req := httptest.NewRequest(http.MethodPost, "https://app.example.com/api/items", nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	req.Header.Set("Origin", "https://evil.example.com")
	rec := httptest.NewRecorder()
	mwHandler.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusForbidden, rec.Code)
	assert.Empty(t, rec.Header().Get("WWW-Authenticate"))

	// BaseViewSet path
	vs := createRouterTestViewSet()
	vs.Authentication = []authentication.Authentication{sessAuth, basicAuth}
	vs.Permissions = []permissions.Permission{}
	vsRec := httptest.NewRecorder()
	vsReq := httptest.NewRequest(http.MethodPost, "https://app.example.com/api/items/", bytes.NewBufferString(`{}`))
	vsReq.Header.Set("Content-Type", "application/json")
	vsReq.Header.Set("Sec-Fetch-Site", "cross-site")
	vsReq.Header.Set("Origin", "https://evil.example.com")
	vs.Create(vsRec, vsReq)
	assert.Equal(t, http.StatusForbidden, vsRec.Code)
	assert.Empty(t, vsRec.Header().Get("WWW-Authenticate"))
}

type sessionLookupFunc func(*http.Request) (interface{}, error)

func (f sessionLookupFunc) GetUser(r *http.Request) (interface{}, error) { return f(r) }

func TestCoreWithUser_PreservesPrincipal(t *testing.T) {
	p := principal.Principal{Kind: principal.KindUser, ID: "42"}
	ctx := core.WithUser(context.Background(), p)
	got, ok := core.PrincipalFromContext(ctx)
	require.True(t, ok)
	assert.Equal(t, principal.KindUser, got.Kind)
	assert.Equal(t, "42", got.ID)

	// Existing non-anonymous context principal is preserved when legacy user struct is attached.
	ctx2 := core.WithPrincipal(context.Background(), p)
	ctx2 = core.WithUser(ctx2, struct{ Name string }{Name: "custom"})
	got2, ok := core.PrincipalFromContext(ctx2)
	require.True(t, ok)
	assert.Equal(t, principal.KindUser, got2.Kind)
	assert.Equal(t, "42", got2.ID)
}

func TestViewSetConfig_ConcurrentGetViewSetRaceFree(t *testing.T) {
	cfg := &ViewSetConfig[routerTestModel]{
		Model:      &routerTestModel{},
		Queryset:   &routerTestQueryset{items: []*routerTestModel{{ID: 1}}},
		Serializer: newRouterTestSerializer(),
	}
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rec := httptest.NewRecorder()
			cfg.List(rec, httptest.NewRequest(http.MethodGet, "/items/", nil))
			assert.Equal(t, http.StatusOK, rec.Code)
		}()
	}
	wg.Wait()
}

var _ schema.Schema = (*orderingTestModel)(nil)
