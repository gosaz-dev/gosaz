package throttling

import (
	"fmt"
	"net/http"
	"reflect"
	"time"

	"github.com/gosaz-dev/gosaz/api/authentication"
	"github.com/gosaz-dev/gosaz/identity/principal"
)

// UserRateThrottle throttles authenticated user requests.
type UserRateThrottle struct {
	Rate     string
	Scope    string
	store    Store // set by WithStore; nil uses the default factory
	defaults *defaultStore
}

// NewUserRateThrottle creates a new user rate throttle.
// It panics if rate is invalid; use ValidateRate to check rates that come from configuration.
func NewUserRateThrottle(rate string) *UserRateThrottle {
	limit, window, err := parseRate(rate)
	if err != nil {
		panic("throttling: " + err.Error())
	}
	return &UserRateThrottle{
		Rate:     rate,
		Scope:    "user",
		defaults: &defaultStore{name: "user/" + rate, limit: limit, window: window},
	}
}

// NewUserRateThrottleWithStore creates a new user rate throttle with a custom store.
// It panics if rate is invalid; use ValidateRate to check rates that come from configuration.
func NewUserRateThrottleWithStore(rate string, store Store) *UserRateThrottle {
	throttle := NewUserRateThrottle(rate)
	throttle.store = store
	return throttle
}

// WithStore sets the rate limit store.
func (t *UserRateThrottle) WithStore(store Store) *UserRateThrottle {
	t.store = store
	return t
}

// AllowRequest checks whether the authenticated request should be allowed.
func (t *UserRateThrottle) AllowRequest(r *http.Request, view interface{}) (bool, time.Duration, error) {
	store := t.store
	if store == nil && t.defaults != nil {
		store = t.defaults.get()
	}
	if store == nil {
		return true, 0, nil
	}
	scope := t.Scope
	if scope == "" {
		scope = "user"
	}
	key := "throttle_" + scope + "_" + t.GetScope(r, view)
	allowed, retryAfter := allow(store, r, key)
	return allowed, retryAfter, nil
}

// GetScope returns the authenticated user's ID, falling back to client IP
// when the request is unauthenticated or the user has no extractable ID.
func (t *UserRateThrottle) GetScope(r *http.Request, view interface{}) string {
	if r == nil {
		return ""
	}
	if actor, ok := principal.PrincipalFromContext(r.Context()); ok && actor.Kind != principal.KindAnonymous && actor.ID != "" {
		return actor.ID
	}
	user, ok := authentication.GetUserFromRequest(r)
	if !ok {
		return getClientIP(r)
	}
	if id := formatID(getUserID(user)); id != "" {
		return id
	}
	return getClientIP(r)
}

func getUserID(user interface{}) interface{} {
	value := reflect.ValueOf(user)
	if !value.IsValid() || (value.Kind() == reflect.Ptr && value.IsNil()) {
		return nil
	}
	// Generated models expose GetID on a pointer receiver. Dereferencing
	// first discards that method and merges all their throttle counters.
	if method := value.MethodByName("GetID"); method.IsValid() && method.Type().NumIn() == 0 && method.Type().NumOut() == 1 {
		results := method.Call(nil)
		return results[0].Interface()
	}
	if value.Kind() == reflect.Ptr {
		value = value.Elem()
	}
	if value.Kind() == reflect.Struct {
		for _, name := range []string{"ID", "Id"} {
			if field := value.FieldByName(name); field.IsValid() && field.CanInterface() {
				return field.Interface()
			}
		}
	}
	return nil
}

func formatID(id interface{}) string {
	if id == nil {
		return ""
	}
	return fmt.Sprintf("%v", id)
}
