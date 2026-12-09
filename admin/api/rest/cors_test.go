package rest

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/gosaz-dev/gosaz/admin/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newCORSTestRoot(t *testing.T, origins ...string) *chi.Mux {
	t.Helper()
	router := NewRouter(core.NewRegistry())
	if len(origins) > 0 {
		router.SetCORSAllowedOrigins(origins)
	}
	root := chi.NewRouter()
	router.RegisterRoutes(root)
	return root
}

func corsRequest(method, path, origin string) *http.Request {
	req := httptest.NewRequest(method, path, nil)
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	return req
}

func corsPreflight(path, origin, requestMethod string) *http.Request {
	req := httptest.NewRequest(http.MethodOptions, path, nil)
	req.Header.Set("Origin", origin)
	req.Header.Set("Access-Control-Request-Method", requestMethod)
	return req
}

func TestRouterCORS_DefaultsAreSameOriginOnly(t *testing.T) {
	root := newCORSTestRoot(t)

	cases := []struct {
		name string
		req  *http.Request
	}{
		{name: "preflight OPTIONS", req: corsPreflight("/api/login", "https://evil.example", "GET")},
		{name: "GET with Origin", req: corsRequest(http.MethodGet, "/api/login", "https://evil.example")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			root.ServeHTTP(rec, tc.req)
			assert.Empty(t, rec.Header().Get("Access-Control-Allow-Origin"),
				"unexpected Access-Control-Allow-Origin: %q", rec.Header().Get("Access-Control-Allow-Origin"))
			assert.Empty(t, rec.Header().Get("Access-Control-Allow-Credentials"))
		})
	}
}

func TestRouterCORS_AllowedOriginsEchoed(t *testing.T) {
	root := newCORSTestRoot(t, "https://admin.example.com")

	allowed := httptest.NewRecorder()
	root.ServeHTTP(allowed, corsPreflight("/api/login", "https://admin.example.com", "GET"))
	require.Equal(t, http.StatusOK, allowed.Code)
	assert.Equal(t, "https://admin.example.com", allowed.Header().Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "true", allowed.Header().Get("Access-Control-Allow-Credentials"))

	evil := httptest.NewRecorder()
	root.ServeHTTP(evil, corsPreflight("/api/login", "https://evil.example", "GET"))
	assert.Empty(t, evil.Header().Get("Access-Control-Allow-Origin"),
		"unexpected Access-Control-Allow-Origin: %q", evil.Header().Get("Access-Control-Allow-Origin"))
	assert.Empty(t, evil.Header().Get("Access-Control-Allow-Credentials"))
}

func TestRouterSetCORSAllowedOrigins_PanicsOnInvalidOrigin(t *testing.T) {
	for _, bad := range []string{"*", "admin.example.com", "ftp://x", "https://x/"} {
		t.Run(bad, func(t *testing.T) {
			assert.Panics(t, func() {
				NewRouter(core.NewRegistry()).SetCORSAllowedOrigins([]string{bad})
			})
		})
	}
}

func TestValidateCORSOrigins(t *testing.T) {
	cases := []struct {
		origin string
		valid  bool
	}{
		{"*", false},
		{"admin.example.com", false},
		{"ftp://x", false},
		{"https://x/path", false},
		{"https://x/", false},
		{"https://x?a=1", false},
		{"https://x#frag", false},
		{"http://localhost:5173", true},
		{"https://admin.example.com", true},
	}
	for _, tc := range cases {
		t.Run(tc.origin, func(t *testing.T) {
			err := ValidateCORSOrigins([]string{tc.origin})
			if tc.valid {
				require.NoError(t, err, "origin %q should be valid", tc.origin)
			} else {
				require.Error(t, err, "origin %q should be rejected", tc.origin)
				assert.Contains(t, err.Error(), tc.origin, "error should name the bad origin")
			}
		})
	}

	// A valid list passes, and an empty list is the same-origin default.
	require.NoError(t, ValidateCORSOrigins([]string{"http://localhost:5173", "https://admin.example.com"}))
	require.NoError(t, ValidateCORSOrigins(nil))
}
