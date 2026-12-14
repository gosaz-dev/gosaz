package authentication

import (
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gosaz-dev/gosaz/api/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBasicAuthentication_RejectsInvalidAndEmptyCredentials(t *testing.T) {
	auth := NewBasicAuthentication(func(username, password string) (interface{}, error) {
		if username == "alice" && password == "secret" {
			return "alice", nil
		}
		return nil, nil
	})

	cases := []struct {
		name   string
		header string
	}{
		{"bare Basic without space", "Basic"},
		{"empty credentials after Basic", "Basic "},
		{"empty username", "Basic " + base64.StdEncoding.EncodeToString([]byte(":secret"))},
		{"empty password", "Basic " + base64.StdEncoding.EncodeToString([]byte("alice:"))},
		{"wrong password returns nil user", "Basic " + base64.StdEncoding.EncodeToString([]byte("alice:wrong"))},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Authorization", tc.header)
			res, err := auth.Authenticate(req)
			assert.Nil(t, res)
			require.Error(t, err)
			assert.ErrorIs(t, err, ErrInvalidCredentials)
		})
	}
}

func TestAPIKeyAuthentication_RejectsUnknownAndNilLookup(t *testing.T) {
	auth := NewAPIKeyAuthentication(func(key string) (interface{}, error) {
		if key == "good-key" {
			return "user-1", nil
		}
		return nil, nil
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-API-Key", "bad-key")
	res, err := auth.Authenticate(req)
	assert.Nil(t, res)
	assert.ErrorIs(t, err, ErrInvalidAPIKey)

	nilLookup := NewAPIKeyAuthentication(nil)
	res, err = nilLookup.Authenticate(req)
	assert.Nil(t, res)
	assert.ErrorIs(t, err, ErrInvalidAPIKey)
}

func TestJWTAuthentication_RejectsUnknownUserFromLookup(t *testing.T) {
	auth := NewJWTAuthentication([]byte("super-secret-signing-key"), func(claims JWTClaims) (interface{}, error) {
		return nil, nil
	})
	tok, err := auth.SignToken(JWTClaims{"sub": "missing-user"})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	res, err := auth.Authenticate(req)
	assert.Nil(t, res)
	assert.ErrorIs(t, err, ErrInvalidToken)
}

func TestTokenAuthentication_RejectsEmptyTokenAndNilLookup(t *testing.T) {
	auth := NewTokenAuthentication(func(string) (interface{}, error) { return "u", nil })
	for _, header := range []string{"Token", "Token "} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Authorization", header)
		res, err := auth.Authenticate(req)
		assert.Nil(t, res)
		assert.ErrorIs(t, err, ErrInvalidToken, header)
	}

	nilLookup := NewTokenAuthentication(nil)
	req2 := httptest.NewRequest(http.MethodGet, "/", nil)
	req2.Header.Set("Authorization", "Token abc")
	res, err := nilLookup.Authenticate(req2)
	assert.Nil(t, res)
	assert.ErrorIs(t, err, ErrInvalidToken)
}

func TestSessionAuthentication_CSRFProtection(t *testing.T) {
	sessionMgr := sessionLookupFunc(func(*http.Request) (interface{}, error) {
		return "alice", nil
	})

	t.Run("blocks cross-site unsafe request by default", func(t *testing.T) {
		auth := NewSessionAuthentication(sessionMgr)
		req := httptest.NewRequest(http.MethodPost, "https://app.example.com/api/items", nil)
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		req.Header.Set("Origin", "https://evil.example.com")

		res, err := auth.Authenticate(req)
		assert.Nil(t, res)
		assert.ErrorIs(t, err, ErrCSRFCheckFailed)
	})

	t.Run("allows safe GET even with cross-site header", func(t *testing.T) {
		auth := NewSessionAuthentication(sessionMgr)
		req := httptest.NewRequest(http.MethodGet, "https://app.example.com/api/items", nil)
		req.Header.Set("Sec-Fetch-Site", "cross-site")

		res, err := auth.Authenticate(req)
		require.NoError(t, err)
		require.NotNil(t, res)
		assert.Equal(t, "alice", res.User)
	})

	t.Run("allows same-origin unsafe request", func(t *testing.T) {
		auth := NewSessionAuthentication(sessionMgr)
		req := httptest.NewRequest(http.MethodPost, "https://app.example.com/api/items", nil)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.Header.Set("Origin", "https://app.example.com")

		res, err := auth.Authenticate(req)
		require.NoError(t, err)
		require.NotNil(t, res)
	})

	t.Run("allows trusted origin configured on SessionAuthentication", func(t *testing.T) {
		auth := NewSessionAuthentication(sessionMgr)
		require.NoError(t, auth.AddTrustedOrigin("https://partner.example.com"))
		req := httptest.NewRequest(http.MethodPost, "https://app.example.com/api/items", nil)
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		req.Header.Set("Origin", "https://partner.example.com")

		res, err := auth.Authenticate(req)
		require.NoError(t, err)
		require.NotNil(t, res)
	})

	t.Run("honors CSRFChecked context marker from server.CSRF middleware", func(t *testing.T) {
		auth := NewSessionAuthentication(sessionMgr)
		req := httptest.NewRequest(http.MethodPost, "https://app.example.com/api/items", nil)
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		req = req.WithContext(core.WithCSRFChecked(req.Context()))

		res, err := auth.Authenticate(req)
		require.NoError(t, err)
		require.NotNil(t, res)
	})

	t.Run("custom CSRFValidator overrides default check", func(t *testing.T) {
		auth := NewSessionAuthentication(sessionMgr)
		auth.CSRFValidator = func(r *http.Request) error {
			if r.Header.Get("X-CSRF-Token") != "valid" {
				return errors.New("missing token")
			}
			return nil
		}

		badReq := httptest.NewRequest(http.MethodPost, "https://app.example.com/api/items", nil)
		_, err := auth.Authenticate(badReq)
		assert.ErrorIs(t, err, ErrCSRFCheckFailed)

		goodReq := httptest.NewRequest(http.MethodPost, "https://app.example.com/api/items", nil)
		goodReq.Header.Set("X-CSRF-Token", "valid")
		res, err := auth.Authenticate(goodReq)
		require.NoError(t, err)
		require.NotNil(t, res)
	})
}
