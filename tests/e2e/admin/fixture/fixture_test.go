package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gosaz-dev/gosaz/config"
	"github.com/gosaz-dev/gosaz/db"
	gosazlog "github.com/gosaz-dev/gosaz/log"
	"github.com/stretchr/testify/require"
)

func TestFixtureServerEndToEnd(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "fixture.sqlite")
	t.Setenv("GOSAZ_ADMIN_USERNAME", "e2e-operator")
	t.Setenv("GOSAZ_ADMIN_PASSWORD", "e2e-secret-pass")

	cfg := config.NewConfig()
	cfg.Set("database.driver", "sqlite3")
	cfg.Set("database.name", dbPath)
	cfg.Set("admin.path", "/ops/admin")
	settings := config.LoadSettings(cfg)

	logger, err := gosazlog.NewLoggerFromSettings(settings.Logging)
	require.NoError(t, err)
	defer func() { _ = logger.Sync() }()

	database, err := db.NewDBFromConfig(cfg)
	require.NoError(t, err)
	defer database.Close()

	srv, err := buildServer(ctx, cfg, settings, logger, database)
	require.NoError(t, err)

	ts := httptest.NewServer(srv.Handler)
	defer ts.Close()

	doJSON := func(method, path, token string, body any) (*http.Response, map[string]any) {
		var buf bytes.Buffer
		if body != nil {
			require.NoError(t, json.NewEncoder(&buf).Encode(body))
		}
		req, err := http.NewRequest(method, ts.URL+path, &buf)
		require.NoError(t, err)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := ts.Client().Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		var out map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return resp, out
	}

	// Health check
	resp, err := ts.Client().Get(ts.URL + "/health")
	require.NoError(t, err)
	resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	// Bare admin prefix redirects to trailing slash
	noRedirectClient := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	redirResp, err := noRedirectClient.Get(ts.URL + "/ops/admin")
	require.NoError(t, err)
	redirResp.Body.Close()
	require.Equal(t, http.StatusPermanentRedirect, redirResp.StatusCode)
	require.Equal(t, "/ops/admin/", redirResp.Header.Get("Location"))

	// Login
	loginResp, loginBody := doJSON(http.MethodPost, "/ops/admin/api/login", "", map[string]string{
		"username": "e2e-operator",
		"password": "e2e-secret-pass",
	})
	require.Equal(t, http.StatusOK, loginResp.StatusCode)
	token, _ := loginBody["token"].(string)
	require.NotEmpty(t, token)

	// Payment metadata has delete: false
	payMetaResp, payMeta := doJSON(http.MethodGet, "/ops/admin/api/meta/payments", token, nil)
	require.Equal(t, http.StatusOK, payMetaResp.StatusCode)
	perms, _ := payMeta["permissions"].(map[string]any)
	require.Equal(t, true, perms["view"])
	require.Equal(t, false, perms["delete"])

	// Cart converted protection + activate action
	c1Resp, c1 := doJSON(http.MethodPost, "/ops/admin/api/carts", token, map[string]any{
		"session_token": "tok-a", "status": "abandoned",
	})
	require.Equal(t, http.StatusCreated, c1Resp.StatusCode)
	c2Resp, c2 := doJSON(http.MethodPost, "/ops/admin/api/carts", token, map[string]any{
		"session_token": "tok-b", "status": "abandoned",
	})
	require.Equal(t, http.StatusCreated, c2Resp.StatusCode)

	patchResp, _ := doJSON(http.MethodPatch, "/ops/admin/api/carts/"+jsonNumber(c2["id"]), token, map[string]any{
		"status": "converted",
	})
	require.Equal(t, http.StatusOK, patchResp.StatusCode)

	deniedResp, _ := doJSON(http.MethodPatch, "/ops/admin/api/carts/"+jsonNumber(c2["id"]), token, map[string]any{
		"session_token": "hijacked",
	})
	require.Equal(t, http.StatusForbidden, deniedResp.StatusCode)

	actResp, _ := doJSON(http.MethodPost, "/ops/admin/api/carts/action/activate", token, map[string]any{
		"ids": []any{c1["id"], c2["id"]},
	})
	require.Equal(t, http.StatusMultiStatus, actResp.StatusCode)

	// Reports plugin page
	pluginResp, _ := doJSON(http.MethodGet, "/ops/admin/api/plugins/reports/pages/overview", token, nil)
	require.Equal(t, http.StatusOK, pluginResp.StatusCode)
}

func jsonNumber(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
