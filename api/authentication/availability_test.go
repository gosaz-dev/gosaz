package authentication

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

type sessionLookupFunc func(*http.Request) (interface{}, error)

func (f sessionLookupFunc) GetUser(r *http.Request) (interface{}, error) { return f(r) }

func TestSessionAuthenticationUsesSessionUser(t *testing.T) {
	user := &struct{ Name string }{"alice"}
	a := NewSessionAuthentication(sessionLookupFunc(func(r *http.Request) (interface{}, error) {
		if _, err := r.Cookie("session"); err != nil {
			t.Fatal(err)
		}
		return user, nil
	}))
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(&http.Cookie{Name: "session", Value: "valid"})
	result, err := a.Authenticate(r)
	if err != nil || result == nil || result.User != user {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}

func TestBasicAuthenticationUsesDecodedCredentials(t *testing.T) {
	a := NewBasicAuthentication(func(name, password string) (interface{}, error) {
		if name != "alice" || password != "secret" {
			t.Fatalf("credentials=%q:%q", name, password)
		}
		return "alice", nil
	})
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.SetBasicAuth("alice", "secret")
	result, err := a.Authenticate(r)
	if err != nil || result == nil || result.User != "alice" {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}

func TestAPIKeyAuthenticationUsesHeaderAndOptInQueryKey(t *testing.T) {
	a := NewAPIKeyAuthentication(func(key string) (interface{}, error) { return key, nil })

	// Header takes precedence and works by default.
	r := httptest.NewRequest(http.MethodGet, "/?api_key=query-key", nil)
	r.Header.Set("X-API-Key", "header-key")
	result, err := a.Authenticate(r)
	if err != nil || result == nil || result.User != "header-key" {
		t.Fatalf("header auth result=%+v err=%v", result, err)
	}

	// Query parameter is ignored by default (AllowQueryParam == false).
	qReq := httptest.NewRequest(http.MethodGet, "/?api_key=query-key", nil)
	result, err = a.Authenticate(qReq)
	if err != nil || result != nil {
		t.Fatalf("expected query param ignored by default, got result=%+v err=%v", result, err)
	}

	// Query parameter works when explicitly opted in.
	a.AllowQueryParam = true
	result, err = a.Authenticate(qReq)
	if err != nil || result == nil || result.User != "query-key" {
		t.Fatalf("opt-in query auth result=%+v err=%v", result, err)
	}
}
