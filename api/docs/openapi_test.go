package docs

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	gosazhttp "github.com/gosaz-dev/gosaz/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Pins the document shown in docs-site/docs/api/openapi.md: only the info
// block is filled; paths and schemas are not generated.
func TestOpenAPIHandlerServesInfoOnlyDocument(t *testing.T) {
	generator := NewOpenAPIGenerator("Shop API", "1.0.0")
	generator.Description = "Catalog and orders"

	rec := httptest.NewRecorder()
	generator.Handler()(rec, httptest.NewRequest(http.MethodGet, "/api/openapi.json", nil))

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.JSONEq(t, `{
		"openapi": "3.0.0",
		"info": {"title": "Shop API", "version": "1.0.0", "description": "Catalog and orders"},
		"paths": {},
		"components": {}
	}`, rec.Body.String())
}

func TestOpenAPIRouteServesGeneratedDocument(t *testing.T) {
	generator := NewOpenAPIGenerator("Shop API", "1.0.0")
	generator.Description = "Catalog and orders"
	router := gosazhttp.NewRouter()
	router.Get("/api/openapi.json", generator.Handler())
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/openapi.json", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	var doc map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &doc))
	require.Equal(t, "3.0.0", doc["openapi"])
	require.Equal(t, map[string]any{"title": "Shop API", "version": "1.0.0", "description": "Catalog and orders"}, doc["info"])
	require.Empty(t, doc["paths"])
	require.Empty(t, doc["components"])
	require.Equal(t, "Shop API", generator.Generate().Info.Title)
}

type stubMetadata struct {
	payload map[string]interface{}
}

func (s stubMetadata) DetermineMetadata(_ *http.Request, _ interface{}) map[string]interface{} {
	return s.payload
}

func TestOptionsHandlerEncodesDefaultMetadata(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/api/items", nil)

	OptionsHandler(rec, req, nil, nil)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"name":"API","description":"REST API"}`, rec.Body.String())
}

func TestOptionsHandlerEncodesCustomMetadata(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/api/items", nil)
	meta := stubMetadata{
		payload: map[string]interface{}{
			"name":    "Items",
			"actions": map[string]interface{}{"POST": map[string]string{"title": "string"}},
		},
	}

	OptionsHandler(rec, req, nil, meta)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"name":"Items","actions":{"POST":{"title":"string"}}}`, rec.Body.String())
}

func TestOptionsHandlerReturns500OnMarshalError(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/api/items", nil)
	meta := stubMetadata{
		payload: map[string]interface{}{
			"bad": func() {},
		},
	}

	OptionsHandler(rec, req, nil, meta)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
}

func TestOpenAPIGenerator_SpecCompliance(t *testing.T) {
	fields := []Field{
		{Name: "id", Type: "integer", ReadOnly: true},
		{Name: "title", Type: "string", Required: true},
		{Name: "created_at", Type: "string", Format: "date-time", ReadOnly: true},
		{Name: "secret_token", Type: "string", WriteOnly: true, Required: true},
		{Name: "internal_flag", Type: "boolean", Hidden: true},
	}

	routes := []Route{
		{
			Method:   http.MethodGet,
			Path:     "/api/v1/items/",
			Resource: "items",
			Action:   "list",
			Fields:   fields,
			Security: []string{"apiKeyAuth"},
			QueryParams: []Parameter{
				{Name: "page", In: "query", Schema: &Schema{Type: "integer"}},
				{Name: "search", In: "query", Schema: &Schema{Type: "string"}},
			},
		},
		{
			Method:   http.MethodPost,
			Path:     "/api/v1/items/",
			Resource: "items",
			Action:   "create",
			Fields:   fields,
			Security: []string{"apiKeyAuth"},
		},
		{
			Method:   http.MethodPatch,
			Path:     "/api/v1/items/{id}",
			Resource: "items",
			Action:   "partial_update",
			Detail:   true,
			Fields:   fields,
			Security: []string{"apiKeyAuth"},
		},
		{
			Method:   http.MethodDelete,
			Path:     "/api/v1/items/{id}",
			Resource: "items",
			Action:   "destroy",
			Detail:   true,
			Fields:   fields,
			Security: []string{"apiKeyAuth"},
		},
		{
			Method:   http.MethodOptions,
			Path:     "/api/v1/items/",
			Resource: "items",
			Action:   "metadata",
			Fields:   fields,
			Security: []string{"apiKeyAuth"},
		},
	}

	gen := NewOpenAPIGenerator("Shop API", "1.0.0").WithRoutes(routes)
	gen.BaseURL = "https://api.example.com"
	spec := gen.Generate()

	// BaseURL populates spec.Servers
	require.Len(t, spec.Servers, 1)
	assert.Equal(t, "https://api.example.com", spec.Servers[0].URL)

	// apiKeyAuth uses X-API-Key header
	apiKeyScheme, ok := spec.Components.SecuritySchemes["apiKeyAuth"]
	require.True(t, ok)
	assert.Equal(t, "apiKey", apiKeyScheme.Type)
	assert.Equal(t, "X-API-Key", apiKeyScheme.Name)
	assert.Equal(t, "header", apiKeyScheme.In)

	// ReadOnly / WriteOnly / Format / Hidden field handling
	respSchema := spec.Components.Schemas["items"]
	require.NotNil(t, respSchema)
	assert.True(t, respSchema.Properties["id"].ReadOnly)
	assert.Equal(t, "date-time", respSchema.Properties["created_at"].Format)
	assert.NotContains(t, respSchema.Properties, "secret_token")
	assert.NotContains(t, respSchema.Properties, "internal_flag")

	inputSchema := spec.Components.Schemas["itemsInput"]
	require.NotNil(t, inputSchema)
	assert.NotContains(t, inputSchema.Properties, "id")
	assert.NotContains(t, inputSchema.Properties, "created_at")
	assert.NotContains(t, inputSchema.Properties, "internal_flag")
	assert.True(t, inputSchema.Properties["secret_token"].WriteOnly)
	assert.ElementsMatch(t, []string{"title", "secret_token"}, inputSchema.Required)

	// PATCH uses PatchInput with no required fields
	patchSchema := spec.Components.Schemas["itemsPatchInput"]
	require.NotNil(t, patchSchema)
	assert.Empty(t, patchSchema.Required)
	assert.Contains(t, patchSchema.Properties, "title")
	assert.Contains(t, patchSchema.Properties, "secret_token")
	assert.NotContains(t, patchSchema.Properties, "id")

	patchOp := spec.Paths["/api/v1/items/{id}"].Patch
	require.NotNil(t, patchOp)
	require.NotNil(t, patchOp.RequestBody)
	assert.Equal(t, "#/components/schemas/itemsPatchInput", patchOp.RequestBody.Content["application/json"].Schema.Ref)

	// 204 No Content has empty Content
	delOp := spec.Paths["/api/v1/items/{id}"].Delete
	require.NotNil(t, delOp)
	resp204 := delOp.Responses["204"]
	require.NotNil(t, resp204)
	assert.Nil(t, resp204.Content)

	// OPTIONS references Metadata schema
	optOp := spec.Paths["/api/v1/items/"].Options
	require.NotNil(t, optOp)
	require.NotNil(t, spec.Components.Schemas["Metadata"])
	assert.Equal(t, "#/components/schemas/Metadata", optOp.Responses["200"].Content["application/json"].Schema.Ref)

	// QueryParams emitted on list GET
	listOp := spec.Paths["/api/v1/items/"].Get
	require.NotNil(t, listOp)
	require.Len(t, listOp.Parameters, 2)
	assert.Equal(t, "page", listOp.Parameters[0].Name)
	assert.Equal(t, "query", listOp.Parameters[0].In)
	assert.Equal(t, "search", listOp.Parameters[1].Name)
}
