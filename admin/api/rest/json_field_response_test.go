package rest

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/gosaz-dev/gosaz/admin/core"
	apicore "github.com/gosaz-dev/gosaz/api/core"
	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/identity/models"
	"github.com/gosaz-dev/gosaz/orm"
	"github.com/gosaz-dev/gosaz/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type restJSONItem struct {
	schema.BaseSchema
	ID         int64       `db:"id" json:"id"`
	Name       string      `db:"name" json:"name"`
	Attributes schema.JSON `db:"attributes" json:"attributes"`
	Blob       []byte      `db:"blob" json:"blob"`
}

func (restJSONItem) Meta() schema.Meta { return schema.Meta{TableName: "rest_json_items"} }

func (restJSONItem) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("name", schema.Required()),
		schema.JSONField("attributes", schema.Optional()),
		schema.BytesField("blob", schema.Optional()),
	}
}

type restLegacyBytesJSONItem struct {
	schema.BaseSchema
	ID         int64  `db:"id" json:"id"`
	Attributes []byte `db:"attributes" json:"attributes"`
	Blob       []byte `db:"blob" json:"blob"`
}

func (restLegacyBytesJSONItem) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.JSONField("attributes", schema.Optional()),
		schema.BytesField("blob", schema.Optional()),
	}
}

func TestAdminResponse_JSONFieldSerializesRawJSONAndBytesStaysBase64(t *testing.T) {
	t.Run("schema.JSON", func(t *testing.T) {
		safe, err := redactAdminObject(&restJSONItem{
			ID:         1,
			Name:       "Camera",
			Attributes: schema.JSON(`{"warranty":"2 years"}`),
			Blob:       []byte("hello"),
		}, nil)
		require.NoError(t, err)

		raw, err := json.Marshal(safe)
		require.NoError(t, err)
		assert.JSONEq(t, `{"id":1,"name":"Camera","attributes":{"warranty":"2 years"},"blob":"aGVsbG8="}`, string(raw))
	})

	t.Run("legacy []byte TypeJSON", func(t *testing.T) {
		safe, err := redactAdminObject(&restLegacyBytesJSONItem{
			ID:         2,
			Attributes: []byte(`{"warranty":"2 years"}`),
			Blob:       []byte("hello"),
		}, nil)
		require.NoError(t, err)

		raw, err := json.Marshal(safe)
		require.NoError(t, err)
		assert.JSONEq(t, `{"id":2,"attributes":{"warranty":"2 years"},"blob":"aGVsbG8="}`, string(raw))
	})
}

func TestAdminREST_JSONFieldCRUDAndExport(t *testing.T) {
	database, err := db.NewDB(filepath.Join(t.TempDir(), "rest_json.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	_, err = database.Exec(`CREATE TABLE rest_json_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		attributes TEXT,
		blob BLOB
	)`)
	require.NoError(t, err)

	manager, err := orm.NewManagerWithDB[restJSONItem]("rest_json_items", database)
	require.NoError(t, err)
	adminObj, err := core.NewAdmin[restJSONItem](restJSONItem{}, manager, &core.Config[restJSONItem]{
		ListDisplay: []core.Field[restJSONItem]{
			core.Name[restJSONItem]("id"),
			core.Name[restJSONItem]("name"),
			core.Name[restJSONItem]("attributes"),
		},
	})
	require.NoError(t, err)

	registry := core.NewRegistry()
	require.NoError(t, registry.Register(adminObj))
	router := NewRouter(registry)

	mux := chi.NewRouter()
	mux.Post("/items", router.handleCreate(adminObj))
	mux.Get("/items", router.handleList(adminObj))
	mux.Get("/items/{id}", router.handleDetail(adminObj))
	mux.Patch("/items/{id}", router.handleUpdate(adminObj))
	mux.Get("/items/export", router.handleExport(adminObj))

	superuser := &models.User{ID: 1, Username: "admin", IsActive: true, IsStaff: true, IsSuperuser: true}
	withAdmin := func(req *http.Request) *http.Request {
		return req.WithContext(apicore.WithUser(req.Context(), superuser))
	}

	// POST create with structured JSON object.
	createReq := withAdmin(httptest.NewRequest(http.MethodPost, "/items",
		bytes.NewBufferString(`{"name":"Laptop","attributes":{"warranty":"2 years","cores":8}}`)))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	mux.ServeHTTP(createRec, createReq)
	require.Equal(t, http.StatusCreated, createRec.Code, createRec.Body.String())

	var created map[string]any
	require.NoError(t, json.Unmarshal(createRec.Body.Bytes(), &created))
	assert.Equal(t, map[string]any{"warranty": "2 years", "cores": float64(8)}, created["attributes"])

	// GET detail returns structured JSON.
	detailReq := withAdmin(httptest.NewRequest(http.MethodGet, "/items/1", nil))
	detailRec := httptest.NewRecorder()
	mux.ServeHTTP(detailRec, detailReq)
	require.Equal(t, http.StatusOK, detailRec.Code, detailRec.Body.String())

	var detail map[string]any
	require.NoError(t, json.Unmarshal(detailRec.Body.Bytes(), &detail))
	assert.Equal(t, map[string]any{"warranty": "2 years", "cores": float64(8)}, detail["attributes"])

	// GET list returns structured JSON.
	listReq := withAdmin(httptest.NewRequest(http.MethodGet, "/items", nil))
	listRec := httptest.NewRecorder()
	mux.ServeHTTP(listRec, listReq)
	require.Equal(t, http.StatusOK, listRec.Code, listRec.Body.String())

	var listBody struct {
		Results []map[string]any `json:"results"`
	}
	require.NoError(t, json.Unmarshal(listRec.Body.Bytes(), &listBody))
	require.Len(t, listBody.Results, 1)
	assert.Equal(t, map[string]any{"warranty": "2 years", "cores": float64(8)}, listBody.Results[0]["attributes"])

	// PATCH updates structured JSON cleanly.
	patchReq := withAdmin(httptest.NewRequest(http.MethodPatch, "/items/1",
		bytes.NewBufferString(`{"attributes":{"warranty":"3 years"}}`)))
	patchReq.Header.Set("Content-Type", "application/json")
	patchRec := httptest.NewRecorder()
	mux.ServeHTTP(patchRec, patchReq)
	require.Equal(t, http.StatusOK, patchRec.Code, patchRec.Body.String())

	var patched map[string]any
	require.NoError(t, json.Unmarshal(patchRec.Body.Bytes(), &patched))
	assert.Equal(t, map[string]any{"warranty": "3 years"}, patched["attributes"])

	// JSON export returns structured JSON, not base64.
	jsonExportReq := withAdmin(httptest.NewRequest(http.MethodGet, "/items/export?format=json", nil))
	jsonExportRec := httptest.NewRecorder()
	mux.ServeHTTP(jsonExportRec, jsonExportReq)
	require.Equal(t, http.StatusOK, jsonExportRec.Code, jsonExportRec.Body.String())

	var exported []map[string]any
	require.NoError(t, json.Unmarshal(jsonExportRec.Body.Bytes(), &exported))
	require.Len(t, exported, 1)
	assert.Equal(t, map[string]any{"warranty": "3 years"}, exported[0]["attributes"])

	// CSV export emits valid JSON string rather than Go map formatting or base64.
	csvExportReq := withAdmin(httptest.NewRequest(http.MethodGet, "/items/export?format=csv", nil))
	csvExportRec := httptest.NewRecorder()
	mux.ServeHTTP(csvExportRec, csvExportReq)
	require.Equal(t, http.StatusOK, csvExportRec.Code, csvExportRec.Body.String())

	rows, err := csv.NewReader(strings.NewReader(csvExportRec.Body.String())).ReadAll()
	require.NoError(t, err)
	require.Len(t, rows, 2)
	assert.JSONEq(t, `{"warranty":"3 years"}`, rows[1][2])
}
