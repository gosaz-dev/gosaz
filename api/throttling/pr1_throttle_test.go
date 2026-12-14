package throttling

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gosaz-dev/gosaz/api/authentication"
	"github.com/gosaz-dev/gosaz/identity/principal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnonRateThrottle_SkipsAuthenticatedRequestsAndHonorsScope(t *testing.T) {
	store := newFakeStore(1, time.Minute)
	throttle := NewAnonRateThrottleWithStore("1/min", store)

	// Anonymous request consumes the 1/min slot.
	anonReq1 := httptest.NewRequest(http.MethodGet, "/", nil)
	anonReq1.RemoteAddr = "192.0.2.10:1234"
	allowed, _, err := throttle.AllowRequest(anonReq1, nil)
	require.NoError(t, err)
	assert.True(t, allowed)

	// Second anonymous request from same IP is throttled.
	anonReq2 := httptest.NewRequest(http.MethodGet, "/", nil)
	anonReq2.RemoteAddr = "192.0.2.10:1234"
	allowed, _, err = throttle.AllowRequest(anonReq2, nil)
	require.NoError(t, err)
	assert.False(t, allowed)

	// Authenticated request (principal) is skipped by AnonRateThrottle.
	authPrincipalReq := httptest.NewRequest(http.MethodGet, "/", nil)
	authPrincipalReq.RemoteAddr = "192.0.2.10:1234"
	authPrincipalReq = authPrincipalReq.WithContext(principal.WithPrincipal(authPrincipalReq.Context(), principal.Principal{
		Kind: principal.KindUser,
		ID:   "42",
	}))
	allowed, _, err = throttle.AllowRequest(authPrincipalReq, nil)
	require.NoError(t, err)
	assert.True(t, allowed)

	// Authenticated request (legacy user) is also skipped.
	authLegacyReq := httptest.NewRequest(http.MethodGet, "/", nil)
	authLegacyReq.RemoteAddr = "192.0.2.10:1234"
	authentication.SetUserOnRequest(authLegacyReq, struct{ ID int64 }{ID: 7})
	allowed, _, err = throttle.AllowRequest(authLegacyReq, nil)
	require.NoError(t, err)
	assert.True(t, allowed)

	// Custom scope uses a distinct bucket on the same store.
	customThrottle := NewAnonRateThrottleWithStore("1/min", store)
	customThrottle.Scope = "search_anon"
	allowed, _, err = customThrottle.AllowRequest(anonReq2, nil)
	require.NoError(t, err)
	assert.True(t, allowed)
}

func TestUserRateThrottle_PrincipalFallbackAndCustomScope(t *testing.T) {
	store := newFakeStore(1, time.Minute)
	throttle := NewUserRateThrottleWithStore("1/min", store)

	// Principal user ID takes precedence.
	reqP1 := httptest.NewRequest(http.MethodGet, "/", nil)
	reqP1.RemoteAddr = "192.0.2.10:1234"
	reqP1 = reqP1.WithContext(principal.WithPrincipal(reqP1.Context(), principal.Principal{
		Kind: principal.KindUser,
		ID:   "user-99",
	}))
	assert.Equal(t, "user-99", throttle.GetScope(reqP1, nil))

	allowed, _, err := throttle.AllowRequest(reqP1, nil)
	require.NoError(t, err)
	assert.True(t, allowed)
	allowed, _, err = throttle.AllowRequest(reqP1, nil)
	require.NoError(t, err)
	assert.False(t, allowed)

	// Different custom scope has an isolated bucket on the same store.
	scoped := NewUserRateThrottleWithStore("1/min", store)
	scoped.Scope = "uploads"
	allowed, _, err = scoped.AllowRequest(reqP1, nil)
	require.NoError(t, err)
	assert.True(t, allowed)

	// User without extractable ID falls back to client IP instead of colliding in "".
	reqNoID1 := httptest.NewRequest(http.MethodGet, "/", nil)
	reqNoID1.RemoteAddr = "192.0.2.50:1111"
	authentication.SetUserOnRequest(reqNoID1, struct{ Name string }{Name: "anon-a"})

	reqNoID2 := httptest.NewRequest(http.MethodGet, "/", nil)
	reqNoID2.RemoteAddr = "192.0.2.51:1111"
	authentication.SetUserOnRequest(reqNoID2, struct{ Name string }{Name: "anon-b"})

	assert.Equal(t, "192.0.2.50", throttle.GetScope(reqNoID1, nil))
	assert.Equal(t, "192.0.2.51", throttle.GetScope(reqNoID2, nil))
	assert.Equal(t, "", throttle.GetScope(nil, nil))
}
