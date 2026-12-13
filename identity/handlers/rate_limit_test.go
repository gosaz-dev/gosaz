package handlers

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gosaz-dev/gosaz/identity/models"
	"github.com/gosaz-dev/gosaz/identity/service"
	"github.com/stretchr/testify/require"
)

type rateLimitedAuthService struct {
	service.AuthService
}

func (rateLimitedAuthService) Authenticate(context.Context, *service.AuthenticateRequest) (*models.User, error) {
	return nil, service.ErrRateLimited
}

func TestAuthHandlerLoginReturns429OnRateLimit(t *testing.T) {
	h := NewAuthHandler(rateLimitedAuthService{}, nil, nil)
	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(`{"username":"alice","password":"secret"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.Login(rec, req)
	require.Equal(t, http.StatusTooManyRequests, rec.Code)
}
