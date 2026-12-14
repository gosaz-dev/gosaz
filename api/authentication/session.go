package authentication

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gosaz-dev/gosaz/api/core"
)

// ErrCSRFCheckFailed is returned when a session-authenticated unsafe request fails CSRF validation.
var ErrCSRFCheckFailed = errors.New("CSRF check failed")

// SessionAuthentication authenticates requests using session cookies.
// Unsafe HTTP methods (POST, PUT, PATCH, DELETE) are protected against
// cross-origin requests by default using net/http.CrossOriginProtection,
// honoring server.CSRF middleware when already verified on the request.
type SessionAuthentication struct {
	// SessionManager is the session manager interface
	// Should have GetUser(r *http.Request) (interface{}, error) method
	SessionManager interface {
		GetUser(r *http.Request) (interface{}, error)
	}
	// DisableCSRF disables the built-in CSRF check on unsafe HTTP methods.
	DisableCSRF bool
	// CSRFValidator optionally replaces the default cross-origin CSRF check.
	CSRFValidator func(r *http.Request) error

	csrf http.CrossOriginProtection
}

// NewSessionAuthentication creates a new session authentication instance
func NewSessionAuthentication(sessionManager interface {
	GetUser(r *http.Request) (interface{}, error)
}) *SessionAuthentication {
	return &SessionAuthentication{
		SessionManager: sessionManager,
	}
}

// AddTrustedOrigin permits cross-origin requests from an exact origin
// of the form scheme://host[:port].
func (a *SessionAuthentication) AddTrustedOrigin(origin string) error {
	return a.csrf.AddTrustedOrigin(origin)
}

func isSafeHTTPMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace:
		return true
	default:
		return false
	}
}

// Authenticate attempts to authenticate using session
func (a *SessionAuthentication) Authenticate(r *http.Request) (*AuthResult, error) {
	if a.SessionManager == nil {
		return nil, nil
	}

	user, err := a.SessionManager.GetUser(r)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, nil
	}
	if err := validateAccountState(user); err != nil {
		return nil, err
	}
	if !a.DisableCSRF && !isSafeHTTPMethod(r.Method) {
		if a.CSRFValidator != nil {
			if err := a.CSRFValidator(r); err != nil {
				return nil, fmt.Errorf("%w: %w", ErrCSRFCheckFailed, err)
			}
		} else if !core.CSRFChecked(r.Context()) {
			if err := a.csrf.Check(r); err != nil {
				return nil, fmt.Errorf("%w: %w", ErrCSRFCheckFailed, err)
			}
		}
	}

	return NewAuthResult(user, nil), nil
}

// AuthenticateHeader returns empty string (sessions don't use WWW-Authenticate)
func (a *SessionAuthentication) AuthenticateHeader(r *http.Request) string {
	return ""
}
