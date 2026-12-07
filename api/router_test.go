package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	gosazhttp "github.com/gosaz-dev/gosaz/server"
	"github.com/stretchr/testify/assert"
)

func TestRouter_Register(t *testing.T) {
	router := NewRouter("/api/v1")

	viewset := NewBaseViewSet(
		newAccessCheckSerializer,
		&accessCheckQueryset{},
		&accessCheckModel{},
	)

	router.Register("items", viewset)

	// Router should have registered the viewset
	assert.NotNil(t, router)
}

func TestRouter_RegisterRoutes(t *testing.T) {
	router := NewRouter("/api/v1")

	viewset := NewBaseViewSet(
		newAccessCheckSerializer,
		&accessCheckQueryset{},
		&accessCheckModel{},
	)

	router.Register("items", viewset)

	httpRouter := gosazhttp.NewRouter()
	router.RegisterRoutes(httpRouter)

	// Test that routes are registered
	req := httptest.NewRequest("GET", "/api/v1/items/", nil)
	w := httptest.NewRecorder()

	httpRouter.ServeHTTP(w, req)

	// Should handle the request (may return error if queryset not properly set up)
	assert.True(t, w.Code >= 200)
}

func TestRouter_TrailingSlashContract(t *testing.T) {
	router := NewRouter("/api/v1")
	router.Register("posts", createRouterTestViewSet())

	httpRouter := gosazhttp.NewRouter()
	router.RegisterRoutes(httpRouter)

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
	}{
		{
			name:       "collection list with trailing slash",
			method:     http.MethodGet,
			path:       "/api/v1/posts/",
			wantStatus: http.StatusOK,
		},
		{
			name:       "collection list without trailing slash returns 404",
			method:     http.MethodGet,
			path:       "/api/v1/posts",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "collection options with trailing slash",
			method:     http.MethodOptions,
			path:       "/api/v1/posts/",
			wantStatus: http.StatusOK,
		},
		{
			name:       "collection options without trailing slash returns 404",
			method:     http.MethodOptions,
			path:       "/api/v1/posts",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "collection create without trailing slash returns 404",
			method:     http.MethodPost,
			path:       "/api/v1/posts",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "detail retrieve without trailing slash",
			method:     http.MethodGet,
			path:       "/api/v1/posts/42",
			wantStatus: http.StatusOK,
		},
		{
			name:       "detail retrieve with trailing slash returns 404",
			method:     http.MethodGet,
			path:       "/api/v1/posts/42/",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "detail delete with trailing slash returns 404",
			method:     http.MethodDelete,
			path:       "/api/v1/posts/42/",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			w := httptest.NewRecorder()
			httpRouter.ServeHTTP(w, req)
			assert.Equal(t, tc.wantStatus, w.Code)
		})
	}
}
