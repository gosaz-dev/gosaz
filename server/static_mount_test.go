package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gosaz-dev/gosaz/config"
	"github.com/gosaz-dev/gosaz/stores/storestest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Regression for #618: server.static_files_url selects the prefix that
// server.static_files_path is mounted at.
func TestNewServerMountsStaticFilesAtConfiguredURL(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.txt"), []byte("static content"), 0o600))

	newServer := func(t *testing.T, staticURL string) *Server {
		t.Helper()
		srv, err := NewServer(config.NewConfig(), &config.Settings{
			Server: config.ServerSettings{
				StaticFilesPath: dir,
				StaticFilesURL:  staticURL,
			},
		}, nil, WithDatabase(storestest.OpenMemory(t)))
		require.NoError(t, err)
		return srv
	}

	get := func(srv *Server, path string) int {
		t.Helper()
		w := httptest.NewRecorder()
		srv.Handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		return w.Code
	}

	t.Run("configured url", func(t *testing.T) {
		srv := newServer(t, "/assets")
		assert.Equal(t, http.StatusOK, get(srv, "/assets/a.txt"))
		assert.Equal(t, http.StatusNotFound, get(srv, "/static/a.txt"))
	})

	t.Run("default url", func(t *testing.T) {
		srv := newServer(t, "")
		assert.Equal(t, http.StatusOK, get(srv, "/static/a.txt"))
	})

	t.Run("trailing slash is trimmed", func(t *testing.T) {
		srv := newServer(t, " /assets/ ")
		assert.Equal(t, http.StatusOK, get(srv, "/assets/a.txt"))
	})

	t.Run("missing leading slash is an error", func(t *testing.T) {
		_, err := NewServer(config.NewConfig(), &config.Settings{
			Server: config.ServerSettings{StaticFilesPath: dir, StaticFilesURL: "assets"},
		}, nil)
		require.Error(t, err)
		assert.Contains(t, err.Error(), `server.static_files_url "assets" must start with "/"`)
	})

	t.Run("root is an error", func(t *testing.T) {
		_, err := NewServer(config.NewConfig(), &config.Settings{
			Server: config.ServerSettings{StaticFilesPath: dir, StaticFilesURL: "/"},
		}, nil)
		require.Error(t, err)
		assert.Contains(t, err.Error(), `server.static_files_url "/"`)
	})

	// Regression for #654: route metacharacters let chi panic or produce a
	// prefix that staticFilePath never matches, so they must be rejected.
	t.Run("route metacharacters are errors", func(t *testing.T) {
		tests := []struct {
			name      string
			staticURL string
		}{
			{name: "wildcard", staticURL: "/assets/*"},
			{name: "param", staticURL: "/assets/{v}"},
			{name: "unclosed param", staticURL: "/assets/{bad"},
			{name: "query", staticURL: "/a?b"},
			{name: "fragment", staticURL: "/a#b"},
			{name: "space", staticURL: "/a b"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				assert.NotPanics(t, func() {
					_, err := NewServer(config.NewConfig(), &config.Settings{
						Server: config.ServerSettings{StaticFilesPath: dir, StaticFilesURL: tt.staticURL},
					}, nil)
					require.Error(t, err)
					assert.Contains(t, err.Error(), "server.static_files_url")
					assert.Contains(t, err.Error(), "must be a literal path prefix")
				})
			})
		}
	})
}
