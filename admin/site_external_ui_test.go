package admin

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateExternalUIURL(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		wantErr string
	}{
		{
			name: "localhost",
			raw:  "http://localhost:5173",
		},
		{
			name: "ipv4 loopback",
			raw:  "http://127.0.0.1:5173",
		},
		{
			name: "ipv6 loopback",
			raw:  "http://[::1]:5173",
		},
		{
			name:    "empty",
			raw:     "",
			wantErr: `admin UI source "external" needs UIConfig.ExternalURL`,
		},
		{
			name:    "non-http scheme",
			raw:     "ftp://localhost",
			wantErr: `admin UI external URL "ftp://localhost" must use http or https`,
		},
		{
			name:    "remote domain",
			raw:     "http://example.com",
			wantErr: `admin UI external URL "http://example.com" must point to localhost: the external source is for local UI development only`,
		},
		{
			name:    "non-loopback ip",
			raw:     "http://10.0.0.5:5173",
			wantErr: `admin UI external URL "http://10.0.0.5:5173" must point to localhost: the external source is for local UI development only`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, err := validateExternalUIURL(tt.raw)
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Equal(t, tt.wantErr, err.Error())
				assert.Nil(t, u)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, u)
		})
	}
}

func TestSite_Handler_ExternalUIProxy(t *testing.T) {
	var upstreamHits atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upstreamHits.Add(1)
		fmt.Fprint(w, r.URL.Path)
	}))
	defer upstream.Close()

	site := NewSite("test").WithUIConfig(UIConfig{
		Source:      UISourceExternal,
		ExternalURL: upstream.URL,
		Prefix:      "/admin",
	})

	router := chi.NewRouter()
	router.Mount("/admin", site.Handler())

	t.Run("proxies UI paths with full prefix and no admin CSP", func(t *testing.T) {
		for _, path := range []string{"/admin/", "/admin/assets/main.js", "/admin/models/users"} {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			assert.Equal(t, http.StatusOK, rec.Code, "path %s", path)
			assert.Equal(t, path, rec.Body.String(), "path %s", path)
			assert.Empty(t, rec.Header().Get("Content-Security-Policy"), "path %s", path)
		}
	})

	t.Run("serves admin API routes instead of proxying them", func(t *testing.T) {
		before := upstreamHits.Load()

		req := httptest.NewRequest(http.MethodGet, "/admin/api/config", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.Equal(t, before, upstreamHits.Load(), "admin API request must not hit external UI proxy")
	})
}

func TestSite_Handler_ExternalUIPanicsOnInvalidURL(t *testing.T) {
	site := NewSite("test").WithUIConfig(UIConfig{
		Source:      UISourceExternal,
		ExternalURL: "http://example.com",
		Prefix:      "/admin",
	})

	assert.Panics(t, func() {
		site.Handler()
	})
}
