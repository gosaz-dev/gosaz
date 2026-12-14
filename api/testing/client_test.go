package testing

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAPIClient_BaseURL(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		path    string
		wantURL string
	}{
		{
			name:    "empty BaseURL keeps path unchanged",
			baseURL: "",
			path:    "/items/",
			wantURL: "/items/",
		},
		{
			name:    "relative BaseURL with leading slash path",
			baseURL: "/api/v1",
			path:    "/items/",
			wantURL: "/api/v1/items/",
		},
		{
			name:    "relative BaseURL with trailing slash normalized",
			baseURL: "/api/v1/",
			path:    "/items/",
			wantURL: "/api/v1/items/",
		},
		{
			name:    "relative BaseURL with relative path",
			baseURL: "/api/v1",
			path:    "items/",
			wantURL: "/api/v1/items/",
		},
		{
			name:    "relative BaseURL with query-only path",
			baseURL: "/api/v1",
			path:    "?page=2",
			wantURL: "/api/v1?page=2",
		},
		{
			name:    "relative BaseURL with empty path",
			baseURL: "/api/v1",
			path:    "",
			wantURL: "/api/v1/",
		},
		{
			name:    "full URL BaseURL",
			baseURL: "http://example.com/api/v1",
			path:    "/items/",
			wantURL: "http://example.com/api/v1/items/",
		},
		{
			name:    "absolute path overrides BaseURL",
			baseURL: "/api/v1",
			path:    "https://other.example.com/health",
			wantURL: "https://other.example.com/health",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotURL string
			client := NewAPIClient(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotURL = r.URL.String()
				w.WriteHeader(http.StatusOK)
			}))
			client.BaseURL = tc.baseURL

			resp := client.Get(tc.path)
			assert.NoError(t, resp.Error)
			assert.Equal(t, http.StatusOK, resp.StatusCode)
			assert.Equal(t, tc.wantURL, gotURL)
		})
	}
}
