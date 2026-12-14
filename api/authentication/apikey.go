package authentication

import (
	"errors"
	"net/http"
)

// ErrInvalidAPIKey is returned when a supplied API key is not recognized.
var ErrInvalidAPIKey = errors.New("invalid API key")

// APIKeyAuthentication authenticates requests using API keys.
// By default keys are read only from HeaderName ("X-API-Key"); set
// AllowQueryParam to true to also accept QueryParamName in the URL query string.
type APIKeyAuthentication struct {
	// HeaderName is the header name for API key (default: "X-API-Key")
	HeaderName string
	// QueryParamName is the query parameter name (default: "api_key")
	QueryParamName string
	// AllowQueryParam opts into accepting API keys via URL query parameters.
	// Disabled by default to avoid leaking secrets in server logs and referers.
	AllowQueryParam bool
	// KeyLookup is a function that looks up a user by API key.
	// Should return (user, nil) if key is valid, (nil, nil) if not found, (nil, error) if error.
	// An unknown key (nil, nil) is rejected with ErrInvalidAPIKey.
	KeyLookup func(key string) (interface{}, error)
}

// NewAPIKeyAuthentication creates a new API key authentication instance
func NewAPIKeyAuthentication(keyLookup func(key string) (interface{}, error)) *APIKeyAuthentication {
	return &APIKeyAuthentication{
		HeaderName:     "X-API-Key",
		QueryParamName: "api_key",
		KeyLookup:      keyLookup,
	}
}

// Authenticate attempts to authenticate using API key
func (a *APIKeyAuthentication) Authenticate(r *http.Request) (*AuthResult, error) {
	var apiKey string

	// Try header first
	if a.HeaderName != "" {
		apiKey = r.Header.Get(a.HeaderName)
	}

	// Fall back to query parameter only when explicitly enabled
	if apiKey == "" && a.AllowQueryParam && a.QueryParamName != "" && r.URL != nil {
		apiKey = r.URL.Query().Get(a.QueryParamName)
	}

	if apiKey == "" {
		return nil, nil
	}

	// Lookup user by API key
	if a.KeyLookup == nil {
		return nil, ErrInvalidAPIKey
	}

	user, err := a.KeyLookup(apiKey)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, ErrInvalidAPIKey
	}
	if err := validateAccountState(user); err != nil {
		return nil, err
	}

	return NewAuthResult(user, apiKey), nil
}

// AuthenticateHeader returns empty string (API keys don't use WWW-Authenticate)
func (a *APIKeyAuthentication) AuthenticateHeader(r *http.Request) string {
	return ""
}
