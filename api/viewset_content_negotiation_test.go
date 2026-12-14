package api

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gosaz-dev/gosaz/api/parsers"
	"github.com/gosaz-dev/gosaz/api/renderers"
	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/orm"
	"github.com/gosaz-dev/gosaz/schema"
	gosazhttp "github.com/gosaz-dev/gosaz/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type cnTestItem struct {
	schema.BaseSchema
	ID     int64  `json:"id" db:"id"`
	Name   string `json:"name" db:"name" validate:"required"`
	Count  int64  `json:"count" db:"count"`
	Active bool   `json:"active" db:"active"`
}

func (cnTestItem) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("name", schema.Required()),
		schema.Int64Field("count"),
		schema.BoolField("active"),
	}
}

type cnTestSerializer struct{ *BaseSerializer }

func newCNTestSerializer() Serializer {
	return &cnTestSerializer{BaseSerializer: NewBaseSerializer(make(map[string]interface{}))}
}

func setupCNViewSet(t *testing.T, perPage int) (*orm.Manager[cnTestItem], *gosazhttp.Router) {
	t.Helper()
	database, err := db.NewDBWithDriver("sqlite3", filepath.Join(t.TempDir(), "cn.sqlite"), db.WithMaxOpenConns(1))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, database.Close()) })

	_, err = database.Exec(`CREATE TABLE cn_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		count INTEGER NOT NULL DEFAULT 0,
		active INTEGER NOT NULL DEFAULT 0
	)`)
	require.NoError(t, err)

	manager, err := orm.NewManagerWithDB[cnTestItem]("cn_items", database)
	require.NoError(t, err)

	cfg := &ViewSetConfig[cnTestItem]{
		Model:      &cnTestItem{},
		Queryset:   manager,
		Serializer: newCNTestSerializer(),
		PerPage:    perPage,
		Parsers: []parsers.Parser{
			parsers.NewJSONParser(),
			parsers.NewFormParser(),
			parsers.NewMultiPartParser(),
		},
		Renderers: []renderers.Renderer{
			renderers.NewJSONRenderer(),
			renderers.NewHTMLRenderer(),
			renderers.NewCSVRenderer(),
		},
	}
	router := NewRouter("/api")
	router.Register("items", cfg)
	handler := gosazhttp.NewRouter()
	router.RegisterRoutes(handler)
	return manager, handler
}

func TestBaseViewSet_RequestParsersAndUnsupportedMediaType(t *testing.T) {
	_, handler := setupCNViewSet(t, 0)

	t.Run("form-urlencoded creates record with int and bool coercion", func(t *testing.T) {
		form := url.Values{}
		form.Set("name", "Widget")
		form.Set("count", "5")
		form.Set("active", "true")

		req := httptest.NewRequest(http.MethodPost, "/api/items/", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
		var body map[string]interface{}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, "Widget", body["name"])
		assert.Equal(t, float64(5), body["count"])
		assert.Equal(t, true, body["active"])
	})

	t.Run("multipart/form-data creates record", func(t *testing.T) {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		require.NoError(t, mw.WriteField("name", "Gadget"))
		require.NoError(t, mw.WriteField("count", "12"))
		require.NoError(t, mw.WriteField("active", "false"))
		require.NoError(t, mw.Close())

		req := httptest.NewRequest(http.MethodPost, "/api/items/", &buf)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
		var body map[string]interface{}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, "Gadget", body["name"])
		assert.Equal(t, float64(12), body["count"])
		assert.Equal(t, false, body["active"])
	})

	t.Run("unsupported Content-Type returns 415 problem response", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/items/", strings.NewReader("plain text"))
		req.Header.Set("Content-Type", "text/plain")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnsupportedMediaType, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Header().Get("Content-Type"), "application/problem+json")
	})
}

func TestBaseViewSet_ResponseRenderersAndNotAcceptable(t *testing.T) {
	manager, handler := setupCNViewSet(t, 0)
	require.NoError(t, manager.Create(t.Context(), &cnTestItem{Name: "Alpha", Count: 3, Active: true}))
	require.NoError(t, manager.Create(t.Context(), &cnTestItem{Name: "Beta", Count: 7, Active: false}))

	t.Run("Accept text/html on list and retrieve", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/items/", nil)
		req.Header.Set("Accept", "text/html")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, "text/html", rec.Header().Get("Content-Type"))
		assert.Contains(t, rec.Body.String(), "<html")
		assert.Contains(t, rec.Body.String(), "Alpha")

		reqDetail := httptest.NewRequest(http.MethodGet, "/api/items/1", nil)
		reqDetail.Header.Set("Accept", "text/html")
		recDetail := httptest.NewRecorder()
		handler.ServeHTTP(recDetail, reqDetail)
		require.Equal(t, http.StatusOK, recDetail.Code, recDetail.Body.String())
		assert.Equal(t, "text/html", recDetail.Header().Get("Content-Type"))
		assert.Contains(t, recDetail.Body.String(), "Alpha")
	})

	t.Run("Accept text/csv and ?format=csv render rows", func(t *testing.T) {
		for _, tc := range []struct {
			url    string
			accept string
		}{
			{url: "/api/items/", accept: "text/csv"},
			{url: "/api/items/?format=csv", accept: "application/json"},
		} {
			req := httptest.NewRequest(http.MethodGet, tc.url, nil)
			req.Header.Set("Accept", tc.accept)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			assert.Equal(t, "text/csv", rec.Header().Get("Content-Type"))
			assert.Contains(t, rec.Body.String(), "Alpha")
			assert.Contains(t, rec.Body.String(), "Beta")
		}
	})

	t.Run("?format=html renders HTML", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/items/1?format=html", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, "text/html", rec.Header().Get("Content-Type"))
		assert.Contains(t, rec.Body.String(), "Alpha")
	})

	t.Run("Accept image/png returns 406 problem response", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/items/", nil)
		req.Header.Set("Accept", "image/png")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusNotAcceptable, rec.Code, rec.Body.String())
		assert.Contains(t, rec.Header().Get("Content-Type"), "application/problem+json")
	})

	t.Run("Accept */* and empty Accept default to JSON", func(t *testing.T) {
		for _, accept := range []string{"", "*/*"} {
			req := httptest.NewRequest(http.MethodGet, "/api/items/", nil)
			if accept != "" {
				req.Header.Set("Accept", accept)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			assert.Contains(t, rec.Header().Get("Content-Type"), "application/json")
		}
	})
}

func TestViewSetConfig_PerPage(t *testing.T) {
	manager, handler := setupCNViewSet(t, 2)
	for _, name := range []string{"One", "Two", "Three", "Four"} {
		require.NoError(t, manager.Create(t.Context(), &cnTestItem{Name: name}))
	}

	req := httptest.NewRequest(http.MethodGet, "/api/items/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var body struct {
		Count   int                      `json:"count"`
		Next    *string                  `json:"next"`
		Results []map[string]interface{} `json:"results"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, 4, body.Count)
	assert.Len(t, body.Results, 2)
	assert.NotNil(t, body.Next)
}

func TestBaseViewSet_NotAcceptablePreventsWrites(t *testing.T) {
	t.Run("Create returns 406 with zero DB mutations", func(t *testing.T) {
		manager, handler := setupCNViewSet(t, 0)

		for _, tc := range []struct {
			name   string
			url    string
			accept string
		}{
			{name: "unacceptable Accept", url: "/api/items/", accept: "image/png"},
			{name: "unknown format query", url: "/api/items/?format=unknown", accept: "application/json"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				req := httptest.NewRequest(http.MethodPost, tc.url, strings.NewReader(`{"name":"ShouldNotPersist","count":1}`))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Accept", tc.accept)
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)

				assert.Equal(t, http.StatusNotAcceptable, rec.Code, rec.Body.String())
				assert.Contains(t, rec.Header().Get("Content-Type"), "application/problem+json")

				count, err := manager.Count(t.Context())
				require.NoError(t, err)
				assert.Equal(t, int64(0), count)
			})
		}
	})

	t.Run("Update and PartialUpdate return 406 without mutating DB", func(t *testing.T) {
		manager, handler := setupCNViewSet(t, 0)
		require.NoError(t, manager.Create(t.Context(), &cnTestItem{Name: "Original", Count: 10, Active: false}))

		for _, tc := range []struct {
			name   string
			method string
			url    string
			accept string
			body   string
		}{
			{
				name:   "PUT unacceptable Accept",
				method: http.MethodPut,
				url:    "/api/items/1",
				accept: "image/png",
				body:   `{"name":"Mutated","count":99,"active":true}`,
			},
			{
				name:   "PUT unknown format",
				method: http.MethodPut,
				url:    "/api/items/1?format=unknown",
				accept: "application/json",
				body:   `{"name":"Mutated","count":99,"active":true}`,
			},
			{
				name:   "PATCH unacceptable Accept",
				method: http.MethodPatch,
				url:    "/api/items/1",
				accept: "image/png",
				body:   `{"name":"Mutated"}`,
			},
			{
				name:   "PATCH unknown format",
				method: http.MethodPatch,
				url:    "/api/items/1?format=unknown",
				accept: "application/json",
				body:   `{"name":"Mutated"}`,
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				req := httptest.NewRequest(tc.method, tc.url, strings.NewReader(tc.body))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Accept", tc.accept)
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)

				assert.Equal(t, http.StatusNotAcceptable, rec.Code, rec.Body.String())
				assert.Contains(t, rec.Header().Get("Content-Type"), "application/problem+json")

				item, err := manager.Get(t.Context(), 1)
				require.NoError(t, err)
				assert.Equal(t, "Original", item.Name)
				assert.Equal(t, int64(10), item.Count)
				assert.False(t, item.Active)
			})
		}
	})
}

func TestBaseViewSet_SingleObjectCSVRendering(t *testing.T) {
	assertSingleCSVRow := func(t *testing.T, body []byte, expectedName string) {
		t.Helper()
		rows, err := csv.NewReader(bytes.NewReader(body)).ReadAll()
		require.NoError(t, err)
		require.Len(t, rows, 2)

		nameCol := -1
		for i, col := range rows[0] {
			if col == "name" {
				nameCol = i
				break
			}
		}
		require.NotEqual(t, -1, nameCol, "missing name header in %v", rows[0])
		assert.Equal(t, expectedName, rows[1][nameCol])
	}

	t.Run("Empty List returns 200 CSV", func(t *testing.T) {
		_, handler := setupCNViewSet(t, 0)
		req := httptest.NewRequest(http.MethodGet, "/api/items/", nil)
		req.Header.Set("Accept", "text/csv")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		assert.Equal(t, "text/csv", rec.Header().Get("Content-Type"))
		assert.Empty(t, rec.Body.String())
	})

	t.Run("Create Retrieve Update PartialUpdate render single-row CSV", func(t *testing.T) {
		_, handler := setupCNViewSet(t, 0)

		createReq := httptest.NewRequest(http.MethodPost, "/api/items/", strings.NewReader(`{"name":"Created","count":1,"active":true}`))
		createReq.Header.Set("Content-Type", "application/json")
		createReq.Header.Set("Accept", "text/csv")
		createRec := httptest.NewRecorder()
		handler.ServeHTTP(createRec, createReq)
		require.Equal(t, http.StatusCreated, createRec.Code, createRec.Body.String())
		assert.Equal(t, "text/csv", createRec.Header().Get("Content-Type"))
		assertSingleCSVRow(t, createRec.Body.Bytes(), "Created")

		retrieveReq := httptest.NewRequest(http.MethodGet, "/api/items/1", nil)
		retrieveReq.Header.Set("Accept", "text/csv")
		retrieveRec := httptest.NewRecorder()
		handler.ServeHTTP(retrieveRec, retrieveReq)
		require.Equal(t, http.StatusOK, retrieveRec.Code, retrieveRec.Body.String())
		assert.Equal(t, "text/csv", retrieveRec.Header().Get("Content-Type"))
		assertSingleCSVRow(t, retrieveRec.Body.Bytes(), "Created")

		updateReq := httptest.NewRequest(http.MethodPut, "/api/items/1?format=csv", strings.NewReader(`{"name":"Updated","count":2,"active":false}`))
		updateReq.Header.Set("Content-Type", "application/json")
		updateRec := httptest.NewRecorder()
		handler.ServeHTTP(updateRec, updateReq)
		require.Equal(t, http.StatusOK, updateRec.Code, updateRec.Body.String())
		assert.Equal(t, "text/csv", updateRec.Header().Get("Content-Type"))
		assertSingleCSVRow(t, updateRec.Body.Bytes(), "Updated")

		patchReq := httptest.NewRequest(http.MethodPatch, "/api/items/1", strings.NewReader(`{"name":"Patched"}`))
		patchReq.Header.Set("Content-Type", "application/json")
		patchReq.Header.Set("Accept", "text/csv")
		patchRec := httptest.NewRecorder()
		handler.ServeHTTP(patchRec, patchReq)
		require.Equal(t, http.StatusOK, patchRec.Code, patchRec.Body.String())
		assert.Equal(t, "text/csv", patchRec.Header().Get("Content-Type"))
		assertSingleCSVRow(t, patchRec.Body.Bytes(), "Patched")
	})
}

func TestNormalizeCSVPayload(t *testing.T) {
	type sampleStruct struct {
		Name string `json:"name"`
	}

	var nilPaginated *PaginatedResponse
	assert.Equal(t, []interface{}{}, normalizeCSVPayload(nilPaginated))
	assert.Equal(t, []interface{}{}, normalizeCSVPayload(&PaginatedResponse{}))
	assert.Equal(t, []interface{}{}, normalizeCSVPayload(PaginatedResponse{}))
	assert.Equal(t, []interface{}{}, normalizeCSVPayload(nil))

	var nilStruct *sampleStruct
	assert.Equal(t, []interface{}{}, normalizeCSVPayload(nilStruct))

	row := sampleStruct{Name: "Alpha"}
	assert.Equal(t, []interface{}{row}, normalizeCSVPayload(row))
	assert.Equal(t, []interface{}{&row}, normalizeCSVPayload(&row))

	slice := []sampleStruct{row}
	assert.Equal(t, slice, normalizeCSVPayload(slice))
	assert.Equal(t, slice, normalizeCSVPayload(&slice))
}

func TestBaseViewSet_NilBodyJSONDoesNotPanic(t *testing.T) {
	manager, handler := setupCNViewSet(t, 0)
	require.NoError(t, manager.Create(t.Context(), &cnTestItem{Name: "Existing", Count: 1}))

	for _, tc := range []struct {
		name        string
		method      string
		url         string
		contentType string
	}{
		{name: "POST with JSON Content-Type and nil body", method: http.MethodPost, url: "/api/items/", contentType: "application/json"},
		{name: "POST with empty Content-Type and nil body", method: http.MethodPost, url: "/api/items/", contentType: ""},
		{name: "PUT with JSON Content-Type and nil body", method: http.MethodPut, url: "/api/items/1", contentType: "application/json"},
		{name: "PATCH with JSON Content-Type and nil body", method: http.MethodPatch, url: "/api/items/1", contentType: "application/json"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.url, nil)
			req.Body = nil
			if tc.contentType != "" {
				req.Header.Set("Content-Type", tc.contentType)
			}
			rec := httptest.NewRecorder()
			assert.NotPanics(t, func() {
				handler.ServeHTTP(rec, req)
			})
			assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
		})
	}
}

type CNEmbeddedBoolFields struct {
	EmbeddedActive bool `json:"embedded_active" db:"embedded_active"`
}

type cnPtrEmbeddedBoolFields struct {
	PtrActive *bool `db:"ptr_active"`
}

type cnBoolCoerceModel struct {
	schema.BaseSchema
	CNEmbeddedBoolFields
	*cnPtrEmbeddedBoolFields
	ID      int64  `json:"id" db:"id"`
	Name    string `json:"name" db:"name" validate:"required"`
	DBFlag  bool   `db:"db_flag"`
	JSONTag bool   `json:"json_flag" db:"json_flag_col"`
}

type cnBoolFormEndToEndModel struct {
	schema.BaseSchema
	CNEmbeddedBoolFields
	ID      int64  `json:"id" db:"id"`
	Name    string `json:"name" db:"name" validate:"required"`
	DBFlag  bool   `db:"db_flag"`
	JSONTag bool   `json:"json_flag" db:"json_flag_col"`
}

func (cnBoolFormEndToEndModel) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("name", schema.Required()),
		schema.BoolField("embedded_active"),
		schema.BoolField("db_flag", schema.WriteOnly()),
		schema.BoolField("json_flag", schema.DBColumn("json_flag_col")),
	}
}

func TestCoerceFormBoolFields_EmbeddedAndDBTags(t *testing.T) {
	data := map[string]interface{}{
		"embedded_active": "true",
		"ptr_active":      "false",
		"db_flag":         "true",
		"json_flag_col":   "1",
		"name":            "true",
	}

	coerceFormBoolFields(&cnBoolCoerceModel{}, data)

	assert.Equal(t, true, data["embedded_active"])
	assert.Equal(t, false, data["ptr_active"])
	assert.Equal(t, true, data["db_flag"])
	assert.Equal(t, true, data["json_flag_col"])
	assert.Equal(t, "true", data["name"])
}

func TestBaseViewSet_FormBoolCoercionEmbeddedAndDBTagEndToEnd(t *testing.T) {
	database, err := db.NewDBWithDriver("sqlite3", filepath.Join(t.TempDir(), "bools.sqlite"), db.WithMaxOpenConns(1))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, database.Close()) })

	_, err = database.Exec(`CREATE TABLE cn_bool_models (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		embedded_active INTEGER NOT NULL DEFAULT 0,
		db_flag INTEGER NOT NULL DEFAULT 0,
		json_flag_col INTEGER NOT NULL DEFAULT 0
	)`)
	require.NoError(t, err)

	manager, err := orm.NewManagerWithDB[cnBoolFormEndToEndModel]("cn_bool_models", database)
	require.NoError(t, err)

	cfg := &ViewSetConfig[cnBoolFormEndToEndModel]{
		Model:      &cnBoolFormEndToEndModel{},
		Queryset:   manager,
		Serializer: newCNTestSerializer(),
		Parsers: []parsers.Parser{
			parsers.NewJSONParser(),
			parsers.NewFormParser(),
		},
	}
	router := NewRouter("/api")
	router.Register("bools", cfg)
	handler := gosazhttp.NewRouter()
	router.RegisterRoutes(handler)

	form := url.Values{}
	form.Set("name", "EmbeddedAndDB")
	form.Set("embedded_active", "true")
	form.Set("db_flag", "true")
	form.Set("json_flag_col", "true")

	req := httptest.NewRequest(http.MethodPost, "/api/bools/", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

	created, err := manager.Get(t.Context(), 1)
	require.NoError(t, err)
	assert.Equal(t, "EmbeddedAndDB", created.Name)
	assert.True(t, created.EmbeddedActive)
	assert.True(t, created.DBFlag)
	assert.True(t, created.JSONTag)

	patchForm := url.Values{}
	patchForm.Set("embedded_active", "false")
	patchForm.Set("db_flag", "false")
	patchForm.Set("json_flag_col", "0")

	patchReq := httptest.NewRequest(http.MethodPatch, "/api/bools/1", strings.NewReader(patchForm.Encode()))
	patchReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	patchRec := httptest.NewRecorder()
	handler.ServeHTTP(patchRec, patchReq)

	require.Equal(t, http.StatusOK, patchRec.Code, patchRec.Body.String())

	updated, err := manager.Get(t.Context(), 1)
	require.NoError(t, err)
	assert.False(t, updated.EmbeddedActive)
	assert.False(t, updated.DBFlag)
	assert.False(t, updated.JSONTag)
}

type envelopeJSONParser struct{}

func (envelopeJSONParser) MediaType() string { return "application/json" }

func (envelopeJSONParser) Parse(r io.Reader, v interface{}) error {
	var envelope struct {
		Data map[string]interface{} `json:"data"`
	}
	dec := json.NewDecoder(r)
	dec.UseNumber()
	if err := dec.Decode(&envelope); err != nil {
		return err
	}
	target, ok := v.(*map[string]interface{})
	if !ok {
		return nil
	}
	*target = envelope.Data
	return nil
}

func TestBaseViewSet_CustomJSONParserUsedOnCreate(t *testing.T) {
	database, err := db.NewDBWithDriver("sqlite3", filepath.Join(t.TempDir(), "custom_json_parser.sqlite"), db.WithMaxOpenConns(1))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, database.Close()) })

	_, err = database.Exec(`CREATE TABLE cn_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		count INTEGER NOT NULL DEFAULT 0,
		active INTEGER NOT NULL DEFAULT 0
	)`)
	require.NoError(t, err)

	manager, err := orm.NewManagerWithDB[cnTestItem]("cn_items", database)
	require.NoError(t, err)

	cfg := &ViewSetConfig[cnTestItem]{
		Model:      &cnTestItem{},
		Queryset:   manager,
		Serializer: newCNTestSerializer(),
		Parsers:    []parsers.Parser{envelopeJSONParser{}},
	}
	router := NewRouter("/api")
	router.Register("items", cfg)
	handler := gosazhttp.NewRouter()
	router.RegisterRoutes(handler)

	t.Run("unwraps data envelope on create", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/items/", strings.NewReader(`{"data":{"name":"Unwrapped","count":7,"active":true}}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
		var body map[string]interface{}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, "Unwrapped", body["name"])
		assert.Equal(t, float64(7), body["count"])
		assert.Equal(t, true, body["active"])
	})

	t.Run("malformed body returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/items/", strings.NewReader(`{"data":`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	})

	t.Run("oversized body returns 413", func(t *testing.T) {
		oversized := `{"data":{"name":"` + strings.Repeat("a", MaxRequestBodySize+1) + `"}}`
		req := httptest.NewRequest(http.MethodPost, "/api/items/", strings.NewReader(oversized))
		req.Header.Set("Content-Type", "application/json")
		req.ContentLength = -1
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code, rec.Body.String())
	})
}

func TestBaseViewSet_MultipleAcceptHeaderLinesNegotiateJSON(t *testing.T) {
	database, err := db.NewDBWithDriver("sqlite3", filepath.Join(t.TempDir(), "multi_accept.sqlite"), db.WithMaxOpenConns(1))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, database.Close()) })

	_, err = database.Exec(`CREATE TABLE cn_items (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		count INTEGER NOT NULL DEFAULT 0,
		active INTEGER NOT NULL DEFAULT 0
	)`)
	require.NoError(t, err)

	manager, err := orm.NewManagerWithDB[cnTestItem]("cn_items", database)
	require.NoError(t, err)
	require.NoError(t, manager.Create(t.Context(), &cnTestItem{Name: "Alpha", Count: 1, Active: true}))

	cfg := &ViewSetConfig[cnTestItem]{
		Model:      &cnTestItem{},
		Queryset:   manager,
		Serializer: newCNTestSerializer(),
		Renderers:  []renderers.Renderer{renderers.NewJSONRenderer()},
	}
	router := NewRouter("/api")
	router.Register("items", cfg)
	handler := gosazhttp.NewRouter()
	router.RegisterRoutes(handler)

	req := httptest.NewRequest(http.MethodGet, "/api/items/", nil)
	req.Header.Add("Accept", "text/xml")
	req.Header.Add("Accept", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	var body struct {
		Count   int                      `json:"count"`
		Results []map[string]interface{} `json:"results"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, 1, body.Count)
	require.Len(t, body.Results, 1)
	assert.Equal(t, "Alpha", body.Results[0]["name"])
}
