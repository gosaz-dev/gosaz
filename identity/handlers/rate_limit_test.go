package handlers

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gosaz-dev/gosaz/identity/models"
	"github.com/gosaz-dev/gosaz/identity/service"
	gosazhttp "github.com/gosaz-dev/gosaz/server"
	"github.com/stretchr/testify/require"
)

type rateLimitedAuthService struct {
	service.AuthService
	err error
}

func (s rateLimitedAuthService) Authenticate(context.Context, *service.AuthenticateRequest) (*models.User, error) {
	if s.err != nil {
		return nil, s.err
	}
	return nil, service.ErrRateLimited
}

func TestAuthHandlerLoginReturns429OnRateLimit(t *testing.T) {
	h := NewAuthHandler(rateLimitedAuthService{}, nil, nil)
	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(`{"username":"alice","password":"secret"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.Login(rec, req)
	require.Equal(t, http.StatusTooManyRequests, rec.Code)
	require.Equal(t, "1", rec.Header().Get("Retry-After"))
}

func TestAuthHandlerLoginSetsRetryAfterFromRateLimitError(t *testing.T) {
	h := NewAuthHandler(rateLimitedAuthService{
		err: &service.RateLimitError{RetryAfter: 41200 * time.Millisecond},
	}, nil, nil)
	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(`{"username":"alice","password":"secret"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.Login(rec, req)
	require.Equal(t, http.StatusTooManyRequests, rec.Code)
	require.Equal(t, "42", rec.Header().Get("Retry-After"))
}

func TestLogoutSupportsBearerToken(t *testing.T) {
	s := &authorizationAuth{sessions: map[string]*models.UserSession{"bearer-tok": {UserID: 1}}}
	h := NewAuthHandler(s, nil, nil)
	r, w := authorizationRequest(http.MethodPost, "/auth/logout", "", &models.User{ID: 1})
	r.Header.Set("Authorization", "Bearer bearer-tok")

	h.Logout(w, r)
	require.Equal(t, http.StatusNoContent, w.Code)
	require.NotContains(t, s.sessions, "bearer-tok")
}

func TestLogoutIgnoresNonBearerAuthorization(t *testing.T) {
	s := &authorizationAuth{sessions: map[string]*models.UserSession{"basic-tok": {UserID: 1}}}
	h := NewAuthHandler(s, nil, nil)
	r, w := authorizationRequest(http.MethodPost, "/auth/logout", "", &models.User{ID: 1})
	r.Header.Set("Authorization", "Basic basic-tok")

	h.Logout(w, r)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Contains(t, s.sessions, "basic-tok")
}

func TestLogoutBearerCannotRevokeAnotherUsersSession(t *testing.T) {
	s := &authorizationAuth{sessions: map[string]*models.UserSession{"other-tok": {UserID: 2}}}
	h := NewAuthHandler(s, nil, nil)
	r, w := authorizationRequest(http.MethodPost, "/auth/logout", "", &models.User{ID: 1})
	r.Header.Set("Authorization", "Bearer other-tok")

	h.Logout(w, r)
	require.Equal(t, http.StatusForbidden, w.Code)
	require.Contains(t, s.sessions, "other-tok")
}

func TestLogoutSessionCookieRequiresCSRFCheckOnPost(t *testing.T) {
	s := &authorizationAuth{sessions: map[string]*models.UserSession{"cookie-tok": {UserID: 1}}}
	h := NewAuthHandler(s, nil, nil)

	// Without CSRFChecked, cookie must be ignored on POST.
	r, w := authorizationRequest(http.MethodPost, "/auth/logout", "", &models.User{ID: 1})
	r.AddCookie(&http.Cookie{Name: "session_key", Value: "cookie-tok"})
	h.Logout(w, r)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Contains(t, s.sessions, "cookie-tok")

	// With CSRF middleware marking the request checked, cookie logs out cleanly.
	r2, w2 := authorizationRequest(http.MethodPost, "/auth/logout", "", &models.User{ID: 1})
	r2.Header.Set("Sec-Fetch-Site", "same-origin")
	r2.AddCookie(&http.Cookie{Name: "session_key", Value: "cookie-tok"})
	csrf := gosazhttp.NewCSRF()
	csrf.Middleware()(http.HandlerFunc(h.Logout)).ServeHTTP(w2, r2)
	require.Equal(t, http.StatusNoContent, w2.Code)
	require.NotContains(t, s.sessions, "cookie-tok")
}
