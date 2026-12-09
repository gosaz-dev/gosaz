package admin

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sitePreflight(t *testing.T, handler http.Handler, origin, requestMethod string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodOptions, "/api/login", nil)
	req.Header.Set("Origin", origin)
	req.Header.Set("Access-Control-Request-Method", requestMethod)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

// TestSiteCORS_DefaultIsSameOriginOnly guards the default: without an
// allow-list the site's REST router must not answer cross-origin preflights.
func TestSiteCORS_DefaultIsSameOriginOnly(t *testing.T) {
	handler := NewSite("test").Handler()
	rec := sitePreflight(t, handler, "https://evil.example", "GET")
	assert.Empty(t, rec.Header().Get("Access-Control-Allow-Origin"))
	assert.Empty(t, rec.Header().Get("Access-Control-Allow-Credentials"))
}

// TestSiteSetCORSAllowedOrigins_ReachesRouter verifies the Site setter
// configures the router built by Site.Handler().
func TestSiteSetCORSAllowedOrigins_ReachesRouter(t *testing.T) {
	handler := NewSite("test").SetCORSAllowedOrigins("https://admin.example.com").Handler()

	allowed := sitePreflight(t, handler, "https://admin.example.com", "GET")
	require.Equal(t, http.StatusOK, allowed.Code)
	assert.Equal(t, "https://admin.example.com", allowed.Header().Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "true", allowed.Header().Get("Access-Control-Allow-Credentials"))

	evil := sitePreflight(t, handler, "https://evil.example", "GET")
	assert.Empty(t, evil.Header().Get("Access-Control-Allow-Origin"))
}

func TestSiteSetCORSAllowedOrigins_PanicsOnInvalidOrigin(t *testing.T) {
	for _, bad := range []string{"*", "admin.example.com", "https://x/"} {
		t.Run(bad, func(t *testing.T) {
			assert.Panics(t, func() {
				NewSite("test").SetCORSAllowedOrigins(bad)
			})
		})
	}
}

func TestSiteSetCORSAllowedOrigins_StoresACopy(t *testing.T) {
	site := NewSite("test")
	origins := []string{"https://admin.example.com"}
	site.SetCORSAllowedOrigins(origins...)
	origins[0] = "mutated"
	assert.Equal(t, []string{"https://admin.example.com"}, site.corsAllowedOrigins)
}
