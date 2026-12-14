package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gosaz-dev/gosaz/api/authentication"
	"github.com/gosaz-dev/gosaz/api/parsers"
	"github.com/gosaz-dev/gosaz/api/permissions"
	"github.com/gosaz-dev/gosaz/api/renderers"
	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/orm"
	"github.com/gosaz-dev/gosaz/schema"
	gosazhttp "github.com/gosaz-dev/gosaz/server"
	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type pr2Article struct {
	schema.BaseSchema
	ID       int64  `db:"id" json:"id"`
	Slug     string `db:"slug" json:"slug"`
	Title    string `db:"title" json:"title"`
	Body     string `db:"body" json:"body"`
	TenantID int64  `db:"tenant_id" json:"tenant_id"`
	Secret   string `db:"secret" json:"secret"`
}

func (pr2Article) Meta() schema.Meta {
	return schema.Meta{TableName: "pr2_articles"}
}

func (pr2Article) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("slug", schema.Required()),
		schema.StringField("title", schema.Required()),
		schema.StringField("body"),
		schema.Int64Field("tenant_id"),
		{Name: "secret", DBColumn: "secret", Type: schema.TypeString, Editable: true, Serialize: false},
	}
}

func setupPR2ArticleDB(t *testing.T) (*db.DB, *orm.Manager[pr2Article]) {
	t.Helper()
	database, err := db.NewDBWithDriver("sqlite3", filepath.Join(t.TempDir(), "pr2.sqlite"), db.WithMaxOpenConns(1))
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	_, err = database.Exec(`CREATE TABLE pr2_articles (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		slug TEXT NOT NULL,
		title TEXT NOT NULL,
		body TEXT NOT NULL DEFAULT '',
		tenant_id INTEGER NOT NULL DEFAULT 1,
		secret TEXT NOT NULL DEFAULT ''
	)`)
	require.NoError(t, err)

	mgr, err := orm.NewManagerWithDB[pr2Article]("pr2_articles", database)
	require.NoError(t, err)
	return database, mgr
}

func TestViewSetConfig_TypedFieldFeatures_SQLite(t *testing.T) {
	_, mgr := setupPR2ArticleDB(t)
	ctx := context.Background()
	require.NoError(t, mgr.Create(ctx, &pr2Article{Slug: "go-generics", Title: "Go Generics", Body: "Deep dive", TenantID: 1, Secret: "s1"}))
	require.NoError(t, mgr.Create(ctx, &pr2Article{Slug: "rest-api", Title: "REST API", Body: "Searchable text", TenantID: 1, Secret: "s2"}))
	require.NoError(t, mgr.Create(ctx, &pr2Article{Slug: "other-tenant", Title: "Hidden Tenant", Body: "Secret tenant", TenantID: 2, Secret: "s3"}))

	ser := NewBaseSerializer(nil).
		AddComputedField("summary", func(obj interface{}) interface{} {
			a := obj.(*pr2Article)
			return a.Title + " (" + a.Slug + ")"
		}).
		AddFieldValidator("title", func(v interface{}) error {
			s, _ := v.(string)
			if strings.Contains(strings.ToLower(s), "forbidden") {
				return errors.New("title cannot contain forbidden")
			}
			return nil
		})

	slugField := orm.NewModelField[pr2Article, string]("slug", "pr2_articles")
	titleField := orm.NewModelField[pr2Article, string]("title", "pr2_articles")
	bodyField := orm.NewModelField[pr2Article, string]("body", "pr2_articles")
	idField := orm.NewModelField[pr2Article, int64]("id", "pr2_articles")

	cfg := &ViewSetConfig[pr2Article]{
		Model:        &pr2Article{},
		Queryset:     mgr,
		Serializer:   ser,
		ListFields:   []Field[pr2Article]{idField, slugField, titleField, Computed[pr2Article]("summary")},
		DetailFields: []Field[pr2Article]{idField, slugField, titleField, bodyField, Computed[pr2Article]("summary")},
		Searchable:   []Field[pr2Article]{titleField, bodyField},
		Ordering:     []Field[pr2Article]{titleField, Desc(idField)},
		LookupField:  slugField,
		GetQueryset: func(r *http.Request, base interface{}) (interface{}, error) {
			return mgr.QuerySet().Filter(orm.F("tenant_id").Eq(int64(1))), nil
		},
	}

	router := NewRouter("/api")
	router.Register("articles", cfg)
	handler := gosazhttp.NewRouter()
	router.RegisterRoutes(handler)

	// 1. List uses ListFields (no body), scopes to TenantID=1 via GetQueryset, and supports ?search= + ?ordering=
	listReq := httptest.NewRequest(http.MethodGet, "/api/articles/?search=searchable&ordering=title", nil)
	listRec := httptest.NewRecorder()
	handler.ServeHTTP(listRec, listReq)
	require.Equal(t, http.StatusOK, listRec.Code, listRec.Body.String())

	var listBody struct {
		Count   int                      `json:"count"`
		Results []map[string]interface{} `json:"results"`
	}
	require.NoError(t, json.Unmarshal(listRec.Body.Bytes(), &listBody))
	require.Equal(t, 1, listBody.Count)
	require.Len(t, listBody.Results, 1)
	assert.Equal(t, "REST API", listBody.Results[0]["title"])
	assert.Equal(t, "REST API (rest-api)", listBody.Results[0]["summary"])
	assert.NotContains(t, listBody.Results[0], "body", "ListFields must exclude body on list")
	assert.NotContains(t, listBody.Results[0], "secret")

	// 2. Disallowed ordering field returns 400
	badOrderRec := httptest.NewRecorder()
	handler.ServeHTTP(badOrderRec, httptest.NewRequest(http.MethodGet, "/api/articles/?ordering=slug", nil))
	assert.Equal(t, http.StatusBadRequest, badOrderRec.Code)

	// 3. Retrieve by LookupField "slug" uses DetailFields (includes body) and respects GetQueryset tenant scope
	detailRec := httptest.NewRecorder()
	handler.ServeHTTP(detailRec, httptest.NewRequest(http.MethodGet, "/api/articles/go-generics", nil))
	require.Equal(t, http.StatusOK, detailRec.Code, detailRec.Body.String())
	var detailMap map[string]interface{}
	require.NoError(t, json.Unmarshal(detailRec.Body.Bytes(), &detailMap))
	assert.Equal(t, "Deep dive", detailMap["body"])
	assert.Equal(t, "Go Generics (go-generics)", detailMap["summary"])

	// Tenant 2 record must 404 under Tenant 1 GetQueryset
	otherTenantRec := httptest.NewRecorder()
	handler.ServeHTTP(otherTenantRec, httptest.NewRequest(http.MethodGet, "/api/articles/other-tenant", nil))
	assert.Equal(t, http.StatusNotFound, otherTenantRec.Code)

	// 4. Custom BaseSerializer field validator rejects invalid Create with 400 RFC 7807
	badCreateReq := httptest.NewRequest(http.MethodPost, "/api/articles/", strings.NewReader(`{"slug":"bad","title":"Forbidden Title"}`))
	badCreateReq.Header.Set("Content-Type", "application/json")
	badCreateRec := httptest.NewRecorder()
	handler.ServeHTTP(badCreateRec, badCreateReq)
	assert.Equal(t, http.StatusBadRequest, badCreateRec.Code)
	assert.Contains(t, badCreateRec.Body.String(), "title cannot contain forbidden")

	// 5. PATCH by slug works
	patchReq := httptest.NewRequest(http.MethodPatch, "/api/articles/go-generics", strings.NewReader(`{"title":"Updated Generics"}`))
	patchReq.Header.Set("Content-Type", "application/json")
	patchRec := httptest.NewRecorder()
	handler.ServeHTTP(patchRec, patchReq)
	require.Equal(t, http.StatusOK, patchRec.Code, patchRec.Body.String())
	assert.Contains(t, patchRec.Body.String(), "Updated Generics")

	// 6. PUT and DELETE by slug respect LookupField + GetQueryset
	putReq := httptest.NewRequest(http.MethodPut, "/api/articles/go-generics", strings.NewReader(`{"slug":"go-generics","title":"Replaced Generics","body":"New body","tenant_id":1}`))
	putReq.Header.Set("Content-Type", "application/json")
	putRec := httptest.NewRecorder()
	handler.ServeHTTP(putRec, putReq)
	require.Equal(t, http.StatusOK, putRec.Code, putRec.Body.String())
	assert.Contains(t, putRec.Body.String(), "New body")

	delRec := httptest.NewRecorder()
	handler.ServeHTTP(delRec, httptest.NewRequest(http.MethodDelete, "/api/articles/go-generics", nil))
	assert.Equal(t, http.StatusNoContent, delRec.Code)

	// Deleting tenant-2 record via tenant-1 scoped ViewSet returns 404
	delOtherRec := httptest.NewRecorder()
	handler.ServeHTTP(delOtherRec, httptest.NewRequest(http.MethodDelete, "/api/articles/other-tenant", nil))
	assert.Equal(t, http.StatusNotFound, delOtherRec.Code)
}

func TestBaseSerializer_ZeroValueAddValidatorAndOverflowPagination(t *testing.T) {
	// Zero-value BaseSerializer must not panic when AddValidator fails.
	s := &BaseSerializer{}
	s.AddValidator(func(ser *BaseSerializer) error {
		return errors.New("object validation failed")
	})
	assert.Error(t, s.Validate())

	// BuildLimitOffsetResponse must not overflow on math.MaxInt-scale offset.
	req := httptest.NewRequest(http.MethodGet, "/api/items/?limit=10&offset=9223372036854775800", nil)
	resp := BuildLimitOffsetResponse(req, []string{}, 5, 10, 9223372036854775800)
	assert.Nil(t, resp.Next)
}

type pr2OwnedDoc struct {
	schema.BaseSchema
	ID     int64 `db:"id" json:"id"`
	UserID int64 `db:"user_id" json:"user_id"`
}

func (pr2OwnedDoc) Meta() schema.Meta { return schema.Meta{TableName: "pr2_owned_docs"} }
func (pr2OwnedDoc) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.Int64Field("user_id"),
	}
}

func TestViewSet_IsOwnerAndCombinatorsIntegration(t *testing.T) {
	database, err := db.NewDBWithDriver("sqlite3", filepath.Join(t.TempDir(), "pr2_owner.sqlite"), db.WithMaxOpenConns(1))
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })
	_, err = database.Exec(`CREATE TABLE pr2_owned_docs (id INTEGER PRIMARY KEY AUTOINCREMENT, user_id INTEGER NOT NULL)`)
	require.NoError(t, err)

	mgr, err := orm.NewManagerWithDB[pr2OwnedDoc]("pr2_owned_docs", database)
	require.NoError(t, err)
	require.NoError(t, mgr.Create(context.Background(), &pr2OwnedDoc{UserID: 7}))
	require.NoError(t, mgr.Create(context.Background(), &pr2OwnedDoc{UserID: 8}))

	vs := NewBaseViewSet(func() Serializer { return NewBaseSerializer(nil) }, mgr, &pr2OwnedDoc{})
	vs.Authentication = []authentication.Authentication{
		authentication.NewTokenAuthentication(func(tok string) (interface{}, error) {
			if tok == "u7" {
				return &struct{ ID int64 }{ID: 7}, nil
			}
			return &struct{ ID int64 }{ID: 8}, nil
		}),
	}
	vs.Permissions = []permissions.Permission{
		permissions.And(permissions.NewIsAuthenticated(), permissions.NewIsOwner("user_id")),
	}
	vs.Pagination = PaginationLimitOffset

	router := NewRouter("/api")
	router.Register("docs", vs)
	handler := gosazhttp.NewRouter()
	router.RegisterRoutes(handler)

	// Unauthenticated GET is denied (401 with Token WWW-Authenticate)
	unauthRec := httptest.NewRecorder()
	handler.ServeHTTP(unauthRec, httptest.NewRequest(http.MethodGet, "/api/docs/", nil))
	assert.Equal(t, http.StatusUnauthorized, unauthRec.Code)

	// Authenticated user 7 sees only their own record in List and 403 on user 8's Retrieve
	listReq := httptest.NewRequest(http.MethodGet, "/api/docs/", nil)
	listReq.Header.Set("Authorization", "Token u7")
	listRec := httptest.NewRecorder()
	handler.ServeHTTP(listRec, listReq)
	require.Equal(t, http.StatusOK, listRec.Code, listRec.Body.String())
	var body PaginatedResponse
	require.NoError(t, json.Unmarshal(listRec.Body.Bytes(), &body))
	assert.Equal(t, 1, body.Count)

	otherReq := httptest.NewRequest(http.MethodGet, "/api/docs/2", nil)
	otherReq.Header.Set("Authorization", "Token u7")
	otherRec := httptest.NewRecorder()
	handler.ServeHTTP(otherRec, otherReq)
	assert.Equal(t, http.StatusForbidden, otherRec.Code)
}

func TestPagination_LimitOffsetAndUnsupportedCursor(t *testing.T) {
	_, mgr := setupPR2ArticleDB(t)
	ctx := context.Background()
	for i := 1; i <= 5; i++ {
		require.NoError(t, mgr.Create(ctx, &pr2Article{Slug: "s", Title: "Item"}))
	}

	vs := NewBaseViewSet(func() Serializer { return NewBaseSerializer(nil) }, mgr, &pr2Article{})
	router := NewRouter("/api")
	router.Register("articles", vs)
	handler := gosazhttp.NewRouter()
	router.RegisterRoutes(handler)

	// LimitOffset auto-selected when ?limit= & ?offset= are present
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/articles/?limit=2&offset=2", nil))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var body PaginatedResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, 5, body.Count)
	require.NotNil(t, body.Next)
	require.NotNil(t, body.Previous)
	assert.Contains(t, *body.Next, "limit=2")
	assert.Contains(t, *body.Next, "offset=4")
	assert.Contains(t, *body.Previous, "offset=0")

	// Unsupported ?cursor= returns 400
	curRec := httptest.NewRecorder()
	handler.ServeHTTP(curRec, httptest.NewRequest(http.MethodGet, "/api/articles/?cursor=abc", nil))
	assert.Equal(t, http.StatusBadRequest, curRec.Code)
	assert.Contains(t, curRec.Body.String(), "cursor")
}

type nonORMStore struct {
	mu    sync.Mutex
	items []*pr2Article
}

func (s *nonORMStore) Count(context.Context) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return int64(len(s.items)), nil
}

func (s *nonORMStore) All(context.Context) ([]*pr2Article, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]*pr2Article(nil), s.items...), nil
}

func (s *nonORMStore) Filter(orm.Expression) *nonORMStore { return s }
func (s *nonORMStore) OrderBy(...string) *nonORMStore     { return s }
func (s *nonORMStore) Offset(int) *nonORMStore            { return s }
func (s *nonORMStore) Limit(int) *nonORMStore             { return s }

func TestBaseViewSet_PerformHooksNonORM(t *testing.T) {
	store := &nonORMStore{
		items: []*pr2Article{{ID: 1, Slug: "initial", Title: "Initial"}},
	}
	var created, updated, deleted bool
	vs := NewBaseViewSet(func() Serializer { return NewBaseSerializer(nil) }, store, &pr2Article{})
	vs.PerformCreate = func(_ *http.Request, inst interface{}) error {
		created = true
		a := inst.(*pr2Article)
		a.ID = 2
		store.mu.Lock()
		store.items = append(store.items, a)
		store.mu.Unlock()
		return nil
	}
	vs.PerformUpdate = func(_ *http.Request, inst interface{}) error {
		updated = true
		return nil
	}
	vs.PerformDestroy = func(_ *http.Request, inst interface{}) error {
		deleted = true
		return nil
	}

	router := NewRouter("/api")
	router.Register("articles", vs)
	handler := gosazhttp.NewRouter()
	router.RegisterRoutes(handler)

	// Create
	cReq := httptest.NewRequest(http.MethodPost, "/api/articles/", bytes.NewBufferString(`{"slug":"two","title":"Two"}`))
	cReq.Header.Set("Content-Type", "application/json")
	cRec := httptest.NewRecorder()
	handler.ServeHTTP(cRec, cReq)
	require.Equal(t, http.StatusCreated, cRec.Code, cRec.Body.String())
	assert.True(t, created)

	// Patch (object resolved via GetQueryset / Filter+All)
	uReq := httptest.NewRequest(http.MethodPatch, "/api/articles/1", bytes.NewBufferString(`{"title":"Updated"}`))
	uReq.Header.Set("Content-Type", "application/json")
	uRec := httptest.NewRecorder()
	handler.ServeHTTP(uRec, uReq)
	require.Equal(t, http.StatusOK, uRec.Code, uRec.Body.String())
	assert.True(t, updated)

	// Delete
	dRec := httptest.NewRecorder()
	handler.ServeHTTP(dRec, httptest.NewRequest(http.MethodDelete, "/api/articles/1", nil))
	require.Equal(t, http.StatusNoContent, dRec.Code)
	assert.True(t, deleted)
}

func TestSettings_ThrottleRatesDefaultFormatAndTimeout(t *testing.T) {
	orig := GetSettings()
	defer SetSettings(orig)

	s := DefaultSettings()
	s.DefaultFormat = "csv"
	s.RequestTimeout = 25 * time.Millisecond
	s.ThrottleRates = map[string]string{"anon": "1/min"}
	SetSettings(s)

	cn := NewContentNegotiator([]renderers.Renderer{renderers.NewJSONRenderer(), renderers.NewCSVRenderer()}, nil)
	selected := cn.SelectRenderer(httptest.NewRequest(http.MethodGet, "/items/", nil))
	require.NotNil(t, selected)
	assert.Equal(t, "csv", selected.Format())

	throttles := DefaultThrottlesFromSettings()
	require.Len(t, throttles, 1)

	vs := createRouterTestViewSet()
	vs.Renderers = []renderers.Renderer{renderers.NewJSONRenderer()}
	vs.Parsers = []parsers.Parser{parsers.NewJSONParser()}
	vs.Authentication = []authentication.Authentication{}
	vs.Permissions = []permissions.Permission{}
	var hasDeadline bool
	vs.GetQueryset = func(r *http.Request, base interface{}) (interface{}, error) {
		_, hasDeadline = r.Context().Deadline()
		return base, nil
	}

	req1 := httptest.NewRequest(http.MethodGet, "/items/", nil)
	req1.RemoteAddr = "198.51.100.10:1234"
	rec1 := httptest.NewRecorder()
	vs.List(rec1, req1)
	assert.Equal(t, http.StatusOK, rec1.Code)
	assert.True(t, hasDeadline, "Settings.RequestTimeout must attach a deadline to request context")

	req2 := httptest.NewRequest(http.MethodGet, "/items/", nil)
	req2.RemoteAddr = "198.51.100.10:1234"
	rec2 := httptest.NewRecorder()
	vs.List(rec2, req2)
	assert.Equal(t, http.StatusTooManyRequests, rec2.Code)
}

func TestStartupValidation_FieldListsPerPageAndRouterDuplicates(t *testing.T) {
	_, mgr := setupPR2ArticleDB(t)

	t.Run("unknown field in ListFields fails CheckConfiguration", func(t *testing.T) {
		vs := NewBaseViewSet(func() Serializer { return NewBaseSerializer(nil) }, mgr, &pr2Article{})
		vs.ListFields = []string{"nonexistent_field"}
		err := vs.CheckConfiguration()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "ListFields")
	})

	t.Run("non-serializable field in Filterable/Searchable/Ordering fails CheckConfiguration", func(t *testing.T) {
		vs := NewBaseViewSet(func() Serializer { return NewBaseSerializer(nil) }, mgr, &pr2Article{})
		vs.Filterable = []string{"secret"}
		vs.Searchable = []string{"secret"}
		vs.Ordering = []string{"-secret"}
		err := vs.CheckConfiguration()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "Filterable")
		assert.Contains(t, err.Error(), "Searchable")
		assert.Contains(t, err.Error(), "Ordering")
	})

	t.Run("invalid PerPage fails CheckConfiguration", func(t *testing.T) {
		vs := NewBaseViewSet(func() Serializer { return NewBaseSerializer(nil) }, mgr, &pr2Article{})
		vs.PerPage = -1
		assert.Error(t, vs.CheckConfiguration())

		vs.PerPage = 10000
		assert.Error(t, vs.CheckConfiguration())
	})

	t.Run("Router.Register panics on duplicate resource", func(t *testing.T) {
		r := NewRouter("/api")
		r.Register("articles", NewBaseViewSet(func() Serializer { return NewBaseSerializer(nil) }, mgr, &pr2Article{}))
		assert.Panics(t, func() {
			r.Register("articles", NewBaseViewSet(func() Serializer { return NewBaseSerializer(nil) }, mgr, &pr2Article{}))
		})
	})

	t.Run("Router.Action panics on nil handler and duplicate route", func(t *testing.T) {
		r := NewRouter("/api")
		assert.Panics(t, func() {
			r.Action("articles", "publish", ActionConfig{}, nil)
		})
		r.Action("articles", "publish", ActionConfig{Methods: []string{http.MethodPost}}, func(http.ResponseWriter, *http.Request) {})
		assert.Panics(t, func() {
			r.Action("articles", "publish", ActionConfig{Methods: []string{http.MethodPost}}, func(http.ResponseWriter, *http.Request) {})
		})
	})
}
