package errors

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gosaz-dev/gosaz/api/exceptions"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSanitizer_PreservesValidationTextAndRedactsSecretValues(t *testing.T) {
	s := DefaultSanitizer()

	// Validation messages mentioning sensitive field names must NOT be mangled.
	assert.Equal(t, "Invalid email format", s.SanitizeString("Invalid email format"))
	assert.Equal(t, "Password must be at least 12 characters", s.SanitizeString("Password must be at least 12 characters"))
	assert.Equal(t, "Invalid token header", s.SanitizeString("Invalid token header"))

	// Key-value secrets, auth schemes (including base64 padding), and JSON secrets MUST be redacted.
	assert.Equal(t, "auth failed: password=[REDACTED]", s.SanitizeString("auth failed: password=my-secret-pass"))
	assert.Equal(t, "header Authorization: Bearer [REDACTED]", s.SanitizeString("header Authorization: Bearer eyJhbGciOiJIUzI1NiJ9.abc.def"))
	assert.Equal(t, "header Authorization: Basic [REDACTED]", s.SanitizeString("header Authorization: Basic YWxpY2U6c2VjcmV0MQ=="))
	assert.Equal(t, "header Authorization: Token [REDACTED]", s.SanitizeString("header Authorization: Token tok_abc123=="))
	assert.Equal(t, `{"password": "[REDACTED]"}`, s.SanitizeString(`{"password": "mysecret"}`))
	assert.Equal(t, "token:[REDACTED]", s.SanitizeString("token: tok_live_123456"))

	// SanitizeMap continues to redact sensitive keys.
	sanitized := s.SanitizeMap(map[string]interface{}{
		"password": "secret",
		"email":    "user@example.com",
		"title":    "hello",
	})
	assert.Equal(t, "[REDACTED]", sanitized["password"])
	assert.Equal(t, "[REDACTED]", sanitized["email"])
	assert.Equal(t, "hello", sanitized["title"])
}

func TestIdempotencyMiddleware_CallerScopingAndBodyLimit(t *testing.T) {
	t.Run("isolates cached responses across callers", func(t *testing.T) {
		store := NewInMemoryStore()
		var calls atomic.Int32
		mw := IdempotencyMiddleware(store, "", time.Minute, 0)
		handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n := calls.Add(1)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"call":   n,
				"caller": r.Header.Get("Authorization"),
			})
		}))

		// Caller A sends request with key "same-key"
		reqA1 := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(`{"item":1}`))
		reqA1.Header.Set("Content-Type", "application/json")
		reqA1.Header.Set("Idempotency-Key", "same-key")
		reqA1.Header.Set("Authorization", "Bearer token-A")
		recA1 := httptest.NewRecorder()
		handler.ServeHTTP(recA1, reqA1)
		require.Equal(t, http.StatusCreated, recA1.Code)
		assert.Contains(t, recA1.Body.String(), "Bearer token-A")

		// Caller A retries with same key -> replayed (call count stays 1)
		reqA2 := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(`{"item":1}`))
		reqA2.Header.Set("Content-Type", "application/json")
		reqA2.Header.Set("Idempotency-Key", "same-key")
		reqA2.Header.Set("Authorization", "Bearer token-A")
		recA2 := httptest.NewRecorder()
		handler.ServeHTTP(recA2, reqA2)
		require.Equal(t, http.StatusCreated, recA2.Code)
		assert.Equal(t, int32(1), calls.Load())

		// Caller B uses the SAME key -> MUST NOT receive Caller A's response!
		reqB := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(`{"item":1}`))
		reqB.Header.Set("Content-Type", "application/json")
		reqB.Header.Set("Idempotency-Key", "same-key")
		reqB.Header.Set("Authorization", "Bearer token-B")
		recB := httptest.NewRecorder()
		handler.ServeHTTP(recB, reqB)
		require.Equal(t, http.StatusCreated, recB.Code)
		assert.Equal(t, int32(2), calls.Load())
		assert.Contains(t, recB.Body.String(), "Bearer token-B")
		assert.NotContains(t, recB.Body.String(), "Bearer token-A")
	})

	t.Run("isolates cached responses by context caller scope", func(t *testing.T) {
		store := NewInMemoryStore()
		var calls atomic.Int32
		mw := IdempotencyMiddleware(store, "", time.Minute, 0)
		handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(IdempotencyScopeFromContext(r.Context())))
		}))

		req1 := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(`{}`))
		req1 = req1.WithContext(WithIdempotencyScope(req1.Context(), "user:1"))
		req1.Header.Set("Idempotency-Key", "shared-key")
		rec1 := httptest.NewRecorder()
		handler.ServeHTTP(rec1, req1)

		req2 := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(`{}`))
		req2 = req2.WithContext(WithIdempotencyScope(req2.Context(), "user:2"))
		req2.Header.Set("Idempotency-Key", "shared-key")
		rec2 := httptest.NewRecorder()
		handler.ServeHTTP(rec2, req2)

		// Context-scoped caller keeps stable key across cookie/header rotation on retries.
		req1Retry := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(`{}`))
		req1Retry = req1Retry.WithContext(WithIdempotencyScope(req1Retry.Context(), "user:1"))
		req1Retry.Header.Set("Idempotency-Key", "shared-key")
		req1Retry.Header.Set("Cookie", "prefs=dark")
		rec1Retry := httptest.NewRecorder()
		handler.ServeHTTP(rec1Retry, req1Retry)
		assert.Equal(t, int32(2), calls.Load())
		assert.Equal(t, "user:1", rec1Retry.Body.String())
	})

	t.Run("isolates callers by X-Session-Key and multi-Cookie headers", func(t *testing.T) {
		store := NewInMemoryStore()
		var calls atomic.Int32
		mw := IdempotencyMiddleware(store, "", time.Minute, 0)
		handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n := calls.Add(1)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(r.Header.Get("X-Session-Key") + ":" + strings.Join(r.Header.Values("Cookie"), ";")))
			_ = n
		}))

		s1 := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(`{}`))
		s1.Header.Set("Idempotency-Key", "k1")
		s1.Header.Set("X-Session-Key", "sess-A")
		recS1 := httptest.NewRecorder()
		handler.ServeHTTP(recS1, s1)

		s2 := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(`{}`))
		s2.Header.Set("Idempotency-Key", "k1")
		s2.Header.Set("X-Session-Key", "sess-B")
		recS2 := httptest.NewRecorder()
		handler.ServeHTTP(recS2, s2)
		assert.Equal(t, int32(2), calls.Load())

		c1 := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(`{}`))
		c1.Header.Set("Idempotency-Key", "k2")
		c1.Header.Add("Cookie", "theme=light")
		c1.Header.Add("Cookie", "sid=user-1")
		recC1 := httptest.NewRecorder()
		handler.ServeHTTP(recC1, c1)

		c2 := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(`{}`))
		c2.Header.Set("Idempotency-Key", "k2")
		c2.Header.Add("Cookie", "theme=light")
		c2.Header.Add("Cookie", "sid=user-2")
		recC2 := httptest.NewRecorder()
		handler.ServeHTTP(recC2, c2)
		assert.Equal(t, int32(4), calls.Load())
		assert.Contains(t, recC2.Body.String(), "sid=user-2")
	})

	t.Run("rejects request body exceeding 1 MiB with 413", func(t *testing.T) {
		store := NewInMemoryStore()
		mw := IdempotencyMiddleware(store, "", time.Minute, 0)
		handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Fatal("handler should not be called for oversized body")
		}))

		oversized := bytes.Repeat([]byte("a"), int(defaultIdempotencyMaxBodyBytes)+128)
		req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader(oversized))
		req.Header.Set("Idempotency-Key", "big-body-key")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code)
	})
}

func TestErrorMapper_ThrottledSubSecondCeilsToOneSecond(t *testing.T) {
	mapper := NewErrorMapper(DefaultSanitizer())

	p := mapper.MapError(exceptions.NewThrottled("slow down", 250*time.Millisecond), "/api/items")
	require.Equal(t, http.StatusTooManyRequests, p.Status)
	assert.Equal(t, 1, p.Meta["retry_after_seconds"])

	p2 := mapper.MapError(exceptions.NewThrottled("slow down", 1500*time.Millisecond), "/api/items")
	assert.Equal(t, 2, p2.Meta["retry_after_seconds"])
}
