package rest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gosaz-dev/gosaz/admin/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// staticAuthenticator is a LoginAuthenticator that accepts one fixed
// username/password pair.
type staticAuthenticator struct {
	user, password string
}

func (a staticAuthenticator) AuthenticateAdmin(_ context.Context, username, password string) (string, error) {
	if username == a.user && password == a.password {
		return a.user, nil
	}
	return "", ErrInvalidLogin
}

// TestHandleLogin_BootstrapPasswordStrength covers the env-credential
// fallback strength policy: short GOSAZ_ADMIN_PASSWORD values are refused in
// production (HTTP 503 admin_password_weak) but accepted elsewhere with a
// warning; a configured LoginAuthenticator is unaffected by the policy.
func TestHandleLogin_BootstrapPasswordStrength(t *testing.T) {
	longPassword := "S3cure-Bootstrap-Pass"

	tests := []struct {
		name          string
		appEnv        string
		envUsername   string
		envPassword   string
		authenticator LoginAuthenticator
		user          string
		password      string
		wantStatus    int
		wantCode      string
		wantUser      string
	}{
		{
			name:        "production + short env password is refused",
			appEnv:      "production",
			envUsername: "admin",
			envPassword: "short",
			user:        "admin",
			password:    "short",
			wantStatus:  http.StatusServiceUnavailable,
			wantCode:    "admin_password_weak",
		},
		{
			name:        "production + long env password is accepted",
			appEnv:      "production",
			envUsername: "admin",
			envPassword: longPassword,
			user:        "admin",
			password:    longPassword,
			wantStatus:  http.StatusOK,
			wantUser:    "admin",
		},
		{
			name:        "dev + short env password is accepted (warning path does not panic)",
			appEnv:      "development",
			envUsername: "admin",
			envPassword: "short",
			user:        "admin",
			password:    "short",
			wantStatus:  http.StatusOK,
			wantUser:    "admin",
		},
		{
			name:          "production + short env password but authenticator configured: authenticator still used",
			appEnv:        "production",
			envUsername:   "admin",
			envPassword:   "short",
			authenticator: staticAuthenticator{user: "dbadmin", password: "dbpass"},
			user:          "dbadmin",
			password:      "dbpass",
			wantStatus:    http.StatusOK,
			wantUser:      "dbadmin",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("GOSAZ_APP_ENV", tt.appEnv)
			t.Setenv("GOSAZ_ADMIN_USERNAME", tt.envUsername)
			t.Setenv("GOSAZ_ADMIN_PASSWORD", tt.envPassword)

			router := newTestRouter(core.NewRegistry())
			if tt.authenticator != nil {
				router.SetLoginAuthenticator(tt.authenticator)
			}

			req := httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewBufferString(
				fmt.Sprintf(`{"username":%q,"password":%q}`, tt.user, tt.password)))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			router.handleLogin(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code, "response body: %s", rec.Body.String())
			var payload map[string]interface{}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &payload))
			if tt.wantStatus == http.StatusOK {
				user, ok := payload["user"].(map[string]interface{})
				require.True(t, ok, "response has no user object: %s", rec.Body.String())
				assert.Equal(t, tt.wantUser, user["name"])
			} else {
				errPayload, ok := payload["error"].(map[string]interface{})
				require.True(t, ok, "response has no error object: %s", rec.Body.String())
				assert.Equal(t, tt.wantCode, errPayload["code"])
			}
		})
	}
}
