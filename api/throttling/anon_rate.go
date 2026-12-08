package throttling

import (
	"net/http"
	"time"

	"github.com/gosaz-dev/gosaz/netutil"
)

// AnonRateThrottle throttles anonymous requests by client IP.
type AnonRateThrottle struct {
	Rate     string
	Scope    string
	store    Store // set by WithStore; nil uses the default factory
	defaults *defaultStore
}

// NewAnonRateThrottle creates a new anonymous rate throttle.
// It panics if rate is invalid; use ValidateRate to check rates that come from configuration.
func NewAnonRateThrottle(rate string) *AnonRateThrottle {
	limit, window, err := parseRate(rate)
	if err != nil {
		panic("throttling: " + err.Error())
	}
	return &AnonRateThrottle{
		Rate:     rate,
		Scope:    "anon",
		defaults: &defaultStore{name: "anon/" + rate, limit: limit, window: window},
	}
}

// NewAnonRateThrottleWithStore creates a new anonymous rate throttle with a custom store.
// It panics if rate is invalid; use ValidateRate to check rates that come from configuration.
func NewAnonRateThrottleWithStore(rate string, store Store) *AnonRateThrottle {
	throttle := NewAnonRateThrottle(rate)
	throttle.store = store
	return throttle
}

// WithStore sets the rate limit store.
func (t *AnonRateThrottle) WithStore(store Store) *AnonRateThrottle {
	t.store = store
	return t
}

// AllowRequest checks whether the anonymous request should be allowed.
func (t *AnonRateThrottle) AllowRequest(r *http.Request, view interface{}) (bool, time.Duration, error) {
	store := t.store
	if store == nil && t.defaults != nil {
		store = t.defaults.get()
	}
	if store == nil {
		return true, 0, nil
	}
	key := "throttle_anon_" + t.GetScope(r, view)
	allowed, retryAfter := allow(store, r, key)
	return allowed, retryAfter, nil
}

// GetScope returns the client IP address for anonymous users.
func (t *AnonRateThrottle) GetScope(r *http.Request, view interface{}) string {
	return getClientIP(r)
}

func getClientIP(r *http.Request) string {
	return netutil.ClientIP(r, netutil.TrustedProxies())
}
