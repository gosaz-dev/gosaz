package handlers

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/gosaz-dev/gosaz/api/core"
	"github.com/gosaz-dev/gosaz/identity/backends"
	"github.com/gosaz-dev/gosaz/identity/models"
	"github.com/gosaz-dev/gosaz/identity/serializers"
	"github.com/gosaz-dev/gosaz/identity/service"
	"github.com/gosaz-dev/gosaz/netutil"
	gosazhttp "github.com/gosaz-dev/gosaz/server"
)

// AuthHandler handles authentication endpoints
type AuthHandler struct {
	authService     service.AuthService
	userService     service.UserService
	backendRegistry backends.BackendRegistry
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(
	authService service.AuthService,
	userService service.UserService,
	backendRegistry backends.BackendRegistry,
) *AuthHandler {
	return &AuthHandler{
		authService:     authService,
		userService:     userService,
		backendRegistry: backendRegistry,
	}
}

// Register handles POST /auth/register
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse request
	var data map[string]interface{}
	if err := gosazhttp.GetJSON(r, &data); err != nil {
		gosazhttp.SendError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	// Deserialize and validate
	serializer := serializers.NewRegisterSerializer(data)
	if err := serializer.Validate(); err != nil {
		gosazhttp.SendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"errors": serializer.Errors(),
		})
		return
	}

	// Register user
	req := &service.RegisterRequest{
		Username: serializer.GetUsername(),
		Email:    serializer.GetEmail(),
		Password: serializer.GetPassword(),
	}

	user, err := h.userService.Register(ctx, req)
	if err != nil {
		sendServiceError(w, r, err,
			publicServiceError{service.ErrEmailExists, http.StatusConflict, "email already exists"},
			publicServiceError{service.ErrUsernameExists, http.StatusConflict, "username already exists"})
		return
	}

	// Serialize response
	response := serializers.FromUser(user).ToJSONMap()
	gosazhttp.SendJSON(w, http.StatusCreated, response)
}

// Login handles POST /auth/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse request
	var data map[string]interface{}
	if err := gosazhttp.GetJSON(r, &data); err != nil {
		gosazhttp.SendError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	// Deserialize and validate
	serializer := serializers.NewLoginSerializer(data)
	if err := serializer.Validate(); err != nil {
		gosazhttp.SendJSON(w, http.StatusBadRequest, map[string]interface{}{
			"errors": serializer.Errors(),
		})
		return
	}

	clientIP := netutil.ClientIP(r, netutil.TrustedProxies())

	// Authenticate
	req := &service.AuthenticateRequest{
		UsernameOrEmail: serializer.GetUsernameOrEmail(),
		Password:        serializer.GetPassword(),
		RememberMe:      serializer.GetRememberMe(),
		IPAddress:       clientIP,
		UserAgent:       r.UserAgent(),
	}

	user, err := h.authService.Authenticate(ctx, req)
	if err != nil {
		if errors.Is(err, service.ErrRateLimited) {
			secs := 1
			var rlErr *service.RateLimitError
			if errors.As(err, &rlErr) && rlErr.RetryAfter > 0 {
				if rounded := int(math.Ceil(rlErr.RetryAfter.Seconds())); rounded > secs {
					secs = rounded
				}
			}
			w.Header().Set("Retry-After", strconv.Itoa(secs))
		}
		sendServiceError(w, r, err,
			publicServiceError{service.ErrRateLimited, http.StatusTooManyRequests, "too many login attempts, please try again later"},
			publicServiceError{service.ErrInvalidCredentials, http.StatusUnauthorized, "invalid credentials"},
			publicServiceError{service.ErrUserInactive, http.StatusForbidden, "user account is inactive"},
			publicServiceError{service.ErrUserLocked, http.StatusForbidden, "user account is locked"})
		return
	}

	// Create session
	sessionReq := &service.CreateSessionRequest{
		UserID:     user.ID,
		IPAddress:  clientIP,
		UserAgent:  r.UserAgent(),
		RememberMe: serializer.GetRememberMe(),
	}

	session, err := h.authService.CreateSession(ctx, user.ID, sessionReq)
	if err != nil {
		_ = gosazhttp.SendErrorWithRequest(w, r, http.StatusInternalServerError, "Failed to create session", err)
		return
	}

	// Serialize response
	response := serializers.FromUser(user).ToJSONMap()
	response["session_key"] = session.SessionKey
	gosazhttp.SendJSON(w, http.StatusOK, response)
}

// Logout handles POST /auth/logout
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	sessionKey := extractLogoutSessionKey(r)
	if sessionKey == "" {
		gosazhttp.SendError(w, http.StatusBadRequest, "Session key required")
		return
	}
	session, err := h.authService.GetSession(ctx, sessionKey)
	if err != nil {
		sendServiceError(w, r, err)
		return
	}
	if !authorizeUser(w, r, session.UserID, accessSelf) {
		return
	}

	// Logout
	if err := h.authService.Logout(ctx, sessionKey); err != nil {
		sendServiceError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func extractLogoutSessionKey(r *http.Request) string {
	if key := strings.TrimSpace(r.Header.Get("X-Session-Key")); key != "" {
		return key
	}
	if authHeader := strings.TrimSpace(r.Header.Get("Authorization")); authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
			if token := strings.TrimSpace(parts[1]); token != "" {
				return token
			}
		}
	}
	var data map[string]interface{}
	if err := gosazhttp.GetJSON(r, &data); err == nil {
		if key, ok := data["session_key"].(string); ok {
			if trimmed := strings.TrimSpace(key); trimmed != "" {
				return trimmed
			}
		}
	}
	if isSafeHTTPMethod(r.Method) || gosazhttp.CSRFChecked(r) {
		if cookie, err := r.Cookie("session_key"); err == nil {
			if trimmed := strings.TrimSpace(cookie.Value); trimmed != "" {
				return trimmed
			}
		}
	}
	return ""
}

func isSafeHTTPMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace:
		return true
	default:
		return false
	}
}

// Me handles GET /auth/me
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Get user from context (set by middleware)
	user, ok := GetUserFromContext(ctx)
	if !ok {
		gosazhttp.SendError(w, http.StatusUnauthorized, "Not authenticated")
		return
	}
	if !authorizeUser(w, r, user.ID, accessSelf) {
		return
	}

	// Serialize response
	response := serializers.FromUser(user).ToJSONMap()
	gosazhttp.SendJSON(w, http.StatusOK, response)
}

// GetUserFromContext retrieves user from context
// This will be set by authentication middleware
func GetUserFromContext(ctx context.Context) (*models.User, bool) {
	user, ok := core.UserFromContext(ctx)
	if !ok {
		return nil, false
	}
	currentUser, ok := user.(*models.User)
	return currentUser, ok
}
