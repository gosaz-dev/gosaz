package api

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/gosaz-dev/gosaz/api/authentication"
	"github.com/gosaz-dev/gosaz/api/docs"
	"github.com/gosaz-dev/gosaz/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type openAPIDocsModel struct {
	schema.BaseSchema
	ID          int64     `json:"id" db:"id"`
	Title       string    `json:"title" db:"title"`
	SecretToken string    `json:"secret_token" db:"secret_token"`
	InternalKey string    `json:"internal_key" db:"internal_key"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

func (openAPIDocsModel) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("title", schema.Required()),
		schema.StringField("secret_token", schema.Required(), schema.WriteOnly()),
		schema.StringField("internal_key", schema.Optional()),
		schema.DateTimeField("created_at", schema.AutoNowAdd()),
	}
}

func (openAPIDocsModel) Meta() schema.Meta {
	return schema.Meta{TableName: "openapi_docs_models"}
}

type openAPIDocsQueryset struct{}

func (*openAPIDocsQueryset) All(context.Context) ([]*openAPIDocsModel, error) { return nil, nil }
func (*openAPIDocsQueryset) Count(context.Context) (int64, error)             { return 0, nil }
func (q *openAPIDocsQueryset) Offset(int) *openAPIDocsQueryset                { return q }
func (q *openAPIDocsQueryset) Limit(int) *openAPIDocsQueryset                 { return q }
func (*openAPIDocsQueryset) Create(context.Context, interface{}) error        { return nil }
func (*openAPIDocsQueryset) Update(context.Context, interface{}) error        { return nil }
func (*openAPIDocsQueryset) Delete(context.Context, interface{}) error        { return nil }
func (*openAPIDocsQueryset) Get(context.Context, int64) (*openAPIDocsModel, error) {
	return nil, nil
}

func newOpenAPIDocsSerializer() Serializer {
	bs := NewBaseSerializer(nil)
	bs.AddComputedField("display", func(obj interface{}) interface{} {
		if m, ok := obj.(*openAPIDocsModel); ok {
			return m.Title
		}
		return ""
	})
	return bs
}

func TestRouter_ReadOnlyOmitsWriteDescriptors(t *testing.T) {
	roVS := NewBaseViewSet(newOpenAPIDocsSerializer, &openAPIDocsQueryset{}, &openAPIDocsModel{})
	roVS.ReadOnly = true

	router := NewRouter("/api/v1")
	router.Register("catalog", roVS)

	descs := router.Routes()
	var got []string
	for _, d := range descs {
		got = append(got, d.Method+":"+d.Action)
	}
	assert.Equal(t, []string{"GET:list", "GET:retrieve", "OPTIONS:metadata"}, got)
}

func TestRouter_DocsRoutes_IntrospectsFieldsSecurityAndQueryParams(t *testing.T) {
	vs := NewBaseViewSet(newOpenAPIDocsSerializer, &openAPIDocsQueryset{}, &openAPIDocsModel{})
	vs.ExcludeResponseFields = []string{"internal_key"}
	vs.ReadOnlyRequestFields = []string{"internal_key"}
	vs.Searchable = []string{"title"}
	vs.Ordering = []string{"id", "title"}
	vs.Filterable = []string{"title"}
	vs.Pagination = PaginationPageNumber
	vs.Authentication = []authentication.Authentication{
		authentication.NewJWTAuthentication([]byte("secret-key-at-least-32-bytes-long"), nil),
		authentication.NewAPIKeyAuthentication(nil),
	}

	router := NewRouter("/api/v1")
	router.Register("items", vs)
	router.Action("items", "public_health", ActionConfig{
		Methods:  []string{http.MethodGet},
		SkipAuth: true,
	}, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	routes := router.DocsRoutes()
	require.NotEmpty(t, routes)

	var listRoute, healthRoute *docs.Route
	for i := range routes {
		if routes[i].Action == "list" {
			listRoute = &routes[i]
		}
		if routes[i].Action == "public_health" {
			healthRoute = &routes[i]
		}
	}
	require.NotNil(t, listRoute)
	require.NotNil(t, healthRoute)

	assert.Equal(t, []string{"bearerAuth", "apiKeyAuth"}, listRoute.Security)
	assert.Empty(t, healthRoute.Security, "SkipAuth actions should not advertise security requirements")

	var paramNames []string
	for _, p := range listRoute.QueryParams {
		paramNames = append(paramNames, p.Name)
	}
	assert.Equal(t, []string{"page", "page_size", "search", "ordering", "format", "title"}, paramNames)

	gen := docs.NewOpenAPIGenerator("Test API", "1.0.0").WithRoutes(routes)
	gen.BaseURL = "https://api.example.com"
	spec := gen.Generate()

	require.Contains(t, spec.Components.SecuritySchemes, "bearerAuth")
	require.Contains(t, spec.Components.SecuritySchemes, "apiKeyAuth")
	assert.Equal(t, "X-API-Key", spec.Components.SecuritySchemes["apiKeyAuth"].Name)

	respSchema := spec.Components.Schemas["items"]
	require.NotNil(t, respSchema)
	assert.Contains(t, respSchema.Properties, "id")
	assert.True(t, respSchema.Properties["id"].ReadOnly)
	assert.Contains(t, respSchema.Properties, "title")
	assert.Contains(t, respSchema.Properties, "display")
	assert.True(t, respSchema.Properties["display"].ReadOnly)
	assert.Equal(t, "date-time", respSchema.Properties["created_at"].Format)
	assert.NotContains(t, respSchema.Properties, "secret_token")
	assert.NotContains(t, respSchema.Properties, "internal_key")

	inputSchema := spec.Components.Schemas["itemsInput"]
	require.NotNil(t, inputSchema)
	assert.Contains(t, inputSchema.Properties, "title")
	assert.Contains(t, inputSchema.Properties, "secret_token")
	assert.True(t, inputSchema.Properties["secret_token"].WriteOnly)
	assert.NotContains(t, inputSchema.Properties, "id")
	assert.NotContains(t, inputSchema.Properties, "internal_key")
	assert.ElementsMatch(t, []string{"title", "secret_token"}, inputSchema.Required)
}
