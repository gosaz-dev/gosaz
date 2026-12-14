package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gosaz-dev/gosaz/api/permissions"
	"github.com/gosaz-dev/gosaz/api/renderers"
	"github.com/gosaz-dev/gosaz/api/versioning"
	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/orm"
	"github.com/gosaz-dev/gosaz/schema"
	gosazhttp "github.com/gosaz-dev/gosaz/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type versionCapturePermission struct {
	captured *string
}

func (p versionCapturePermission) HasPermission(r *http.Request, _ permissions.ViewSet) bool {
	*p.captured = RequestVersion(r)
	return true
}

func (p versionCapturePermission) HasObjectPermission(_ *http.Request, _ permissions.ViewSet, _ interface{}) bool {
	return true
}

func (p versionCapturePermission) GetMessage() string {
	return "permission denied"
}

func (p versionCapturePermission) GetCode() string {
	return "permission_denied"
}

type failingVersionScheme struct{}

func (failingVersionScheme) DetermineVersion(*http.Request) (string, error) {
	return "", errors.New("unsupported version")
}

type verTestItem struct {
	schema.BaseSchema
	ID   int64  `json:"id" db:"id"`
	Name string `json:"name" db:"name" validate:"required"`
}

func (verTestItem) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("name", schema.Required()),
	}
}

type verTestSerializer struct{ *BaseSerializer }

func newVerTestSerializer() Serializer {
	return &verTestSerializer{BaseSerializer: NewBaseSerializer(make(map[string]interface{}))}
}

func setupVersionedViewSet(t *testing.T, scheme versioning.Version, prefix string) (*gosazhttp.Router, *string) {
	t.Helper()
	database, err := db.NewDBWithDriver("sqlite3", filepath.Join(t.TempDir(), "ver.sqlite"), db.WithMaxOpenConns(1))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, database.Close()) })

	_, err = database.Exec(`CREATE TABLE ver_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL
	)`)
	require.NoError(t, err)

	manager, err := orm.NewManagerWithDB[verTestItem]("ver_items", database)
	require.NoError(t, err)
	require.NoError(t, manager.Create(t.Context(), &verTestItem{Name: "Item1"}))

	var captured string
	cfg := &ViewSetConfig[verTestItem]{
		Model:       &verTestItem{},
		Queryset:    manager,
		Serializer:  newVerTestSerializer(),
		Versioning:  scheme,
		Permissions: []permissions.Permission{versionCapturePermission{captured: &captured}},
	}
	router := NewRouter(prefix)
	router.Register("items", cfg)
	handler := gosazhttp.NewRouter()
	router.RegisterRoutes(handler)
	return handler, &captured
}

func TestBaseViewSet_VersioningStrategies(t *testing.T) {
	t.Run("header versioning", func(t *testing.T) {
		handler, captured := setupVersionedViewSet(t, versioning.NewHeaderVersioning(), "/api")
		req := httptest.NewRequest(http.MethodGet, "/api/items/", nil)
		req.Header.Set("Accept", "application/json; version=2.0")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, "2.0", *captured)
	})

	t.Run("query param versioning", func(t *testing.T) {
		handler, captured := setupVersionedViewSet(t, versioning.NewQueryParameterVersioning(), "/api")
		req := httptest.NewRequest(http.MethodGet, "/api/items/?version=3", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, "3", *captured)
	})

	t.Run("URL path versioning", func(t *testing.T) {
		handler, captured := setupVersionedViewSet(t, versioning.NewURLPathVersioning(), "/api/v1")
		req := httptest.NewRequest(http.MethodGet, "/api/v1/items/", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, "1", *captured)
	})

	t.Run("invalid version returns 404 problem response", func(t *testing.T) {
		handler, _ := setupVersionedViewSet(t, failingVersionScheme{}, "/api")
		req := httptest.NewRequest(http.MethodGet, "/api/items/", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Header().Get("Content-Type"), "application/problem+json")
	})

	t.Run("unconfigured versioning leaves RequestVersion empty", func(t *testing.T) {
		handler, captured := setupVersionedViewSet(t, nil, "/api")
		*captured = "non-empty"
		req := httptest.NewRequest(http.MethodGet, "/api/items/", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, "", *captured)
	})
}

type versionedFieldItem struct {
	schema.BaseSchema
	ID      int64  `json:"id" db:"id"`
	Name    string `json:"name" db:"name" validate:"required"`
	Version string `json:"version" db:"version"`
}

func (versionedFieldItem) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("name", schema.Required()),
		schema.StringField("version"),
	}
}

func setupVersionFieldViewSet(t *testing.T, scheme versioning.Version) (*gosazhttp.Router, *string) {
	t.Helper()
	database, err := db.NewDBWithDriver("sqlite3", filepath.Join(t.TempDir(), "ver_field.sqlite"), db.WithMaxOpenConns(1))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, database.Close()) })

	_, err = database.Exec(`CREATE TABLE ver_field_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		version TEXT NOT NULL
	)`)
	require.NoError(t, err)

	manager, err := orm.NewManagerWithDB[versionedFieldItem]("ver_field_items", database)
	require.NoError(t, err)
	require.NoError(t, manager.Create(t.Context(), &versionedFieldItem{Name: "Alpha", Version: "1.0"}))
	require.NoError(t, manager.Create(t.Context(), &versionedFieldItem{Name: "Beta", Version: "2.0"}))

	var captured string
	cfg := &ViewSetConfig[versionedFieldItem]{
		Model:       &versionedFieldItem{},
		Queryset:    manager,
		Serializer:  newVerTestSerializer(),
		Filterable:  []Field[versionedFieldItem]{Name[versionedFieldItem]("name"), Name[versionedFieldItem]("version")},
		Versioning:  scheme,
		Permissions: []permissions.Permission{versionCapturePermission{captured: &captured}},
	}
	router := NewRouter("/api")
	router.Register("items", cfg)
	handler := gosazhttp.NewRouter()
	router.RegisterRoutes(handler)
	return handler, &captured
}

func TestBaseViewSet_VersionControlParameterFollowsVersioningConfig(t *testing.T) {
	t.Run("no query versioning filters filterable version field", func(t *testing.T) {
		handler, _ := setupVersionFieldViewSet(t, nil)
		req := httptest.NewRequest(http.MethodGet, "/api/items/?version=2.0", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var body struct {
			Count   int                      `json:"count"`
			Results []map[string]interface{} `json:"results"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, 1, body.Count)
		require.Len(t, body.Results, 1)
		assert.Equal(t, "Beta", body.Results[0]["name"])
		assert.Equal(t, "2.0", body.Results[0]["version"])
	})

	t.Run("custom query versioning param is accepted as control parameter", func(t *testing.T) {
		handler, captured := setupVersionedViewSet(t, &versioning.QueryParameterVersioning{VersionParam: "api_version"}, "/api")
		req := httptest.NewRequest(http.MethodGet, "/api/items/?api_version=2", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, "2", *captured)
	})

	t.Run("custom query versioning param still allows filtering on version field", func(t *testing.T) {
		handler, captured := setupVersionFieldViewSet(t, &versioning.QueryParameterVersioning{VersionParam: "api_version"})
		req := httptest.NewRequest(http.MethodGet, "/api/items/?api_version=2&version=2.0", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, "2", *captured)
		var body struct {
			Count   int                      `json:"count"`
			Results []map[string]interface{} `json:"results"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, 1, body.Count)
		require.Len(t, body.Results, 1)
		assert.Equal(t, "Beta", body.Results[0]["name"])
	})

	t.Run("default query versioning keeps version as control parameter", func(t *testing.T) {
		handler, captured := setupVersionedViewSet(t, versioning.NewQueryParameterVersioning(), "/api")
		req := httptest.NewRequest(http.MethodGet, "/api/items/?version=1", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, "1", *captured)
	})

	t.Run("zero-value query versioning defaults to version control parameter", func(t *testing.T) {
		handler, captured := setupVersionedViewSet(t, &versioning.QueryParameterVersioning{}, "/api")
		req := httptest.NewRequest(http.MethodGet, "/api/items/?version=1", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, "1", *captured)
	})

	t.Run("header versioning allows filtering filterable version field", func(t *testing.T) {
		handler, captured := setupVersionFieldViewSet(t, versioning.NewHeaderVersioning())
		req := httptest.NewRequest(http.MethodGet, "/api/items/?version=2.0", nil)
		req.Header.Set("Accept", "application/json; version=3")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, "3", *captured)
		var body struct {
			Count   int                      `json:"count"`
			Results []map[string]interface{} `json:"results"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, 1, body.Count)
		require.Len(t, body.Results, 1)
		assert.Equal(t, "Beta", body.Results[0]["name"])
	})

	t.Run("format control parameter follows active renderers", func(t *testing.T) {
		defaultVS := &BaseViewSet{}
		assert.True(t, defaultVS.listControlParameter("format"))

		noRendererVS := &BaseViewSet{Renderers: []renderers.Renderer{}}
		assert.False(t, noRendererVS.listControlParameter("format"))
	})
}
