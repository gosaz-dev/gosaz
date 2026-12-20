package errors

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
)

func TestIdempotencyKeyReusesCachedResponse(t *testing.T) {
	key := ExtractIdempotencyKey("Idempotency-Key", "retry-123")
	if !key.Valid || key.Key == "retry-123" {
		t.Fatalf("unexpected key: %+v", key)
	}
	again := ExtractIdempotencyKey("Idempotency-Key", "retry-123")
	if again.Key != key.Key {
		t.Fatal("same request key must map to same store key")
	}
	store := NewInMemoryStore()
	response := &CachedResponse{StatusCode: 201, Body: []byte(`{"id":1}`)}
	if err := store.Set(key.Key, response, time.Minute); err != nil {
		t.Fatal(err)
	}
	replay, err := store.Get(again.Key)
	if err != nil || replay.StatusCode != 201 || !bytes.Equal(replay.Body, response.Body) {
		t.Fatalf("replay = %+v, %v", replay, err)
	}
}

func TestInMemoryStore_ConcurrentExpiredGetHasNoRace(t *testing.T) {
	store := NewInMemoryStore()
	if err := store.Set("expired-key", &CachedResponse{StatusCode: 200}, -time.Second); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := store.Get("expired-key"); err == nil {
				t.Error("expected expired key error")
			}
		}()
	}
	wg.Wait()
	require.NoError(t, store.Set("fresh-key", &CachedResponse{}, time.Minute))
	require.NotContains(t, store.store, "expired-key")
}

func TestConcurrentIdempotency(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls atomic.Int32
		release := make(chan struct{})
		h := IdempotencyMiddleware(nil, "", time.Minute, 0)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n := calls.Add(1)
			<-release
			fmt.Fprint(w, n)
		}))
		for range 8 {
			go func() {
				req := httptest.NewRequest("POST", "/orders", nil)
				req.Header.Set("Idempotency-Key", "same")
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				if rec.Body.String() != "1" {
					t.Errorf("response = %q", rec.Body.String())
				}
			}()
		}
		synctest.Wait()
		close(release)
		synctest.Wait()
		require.EqualValues(t, 1, calls.Load())
	})
}

func TestIdempotencyScopeAndReplay(t *testing.T) {
	calls := 0
	h := RequestIDMiddleware("X-Trace", true)(IdempotencyMiddleware(nil, "", time.Minute, 0)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		w.Header().Add("Link", "first")
		w.Header().Add("Link", "second")
		w.Header().Set("Set-Cookie", "session=original")
		w.WriteHeader(201)
		w.WriteHeader(202)
		fmt.Fprintf(w, "%d %s", calls, body)
	})))

	// Distinct (method, path, caller) tuples are isolated scopes.
	for i, tc := range []struct{ method, url, body, auth string }{
		{"POST", "/a?q=1", "one", "A"},
		{"PUT", "/a?q=1", "one", "A"},
		{"POST", "/b?q=1", "one", "A"},
		{"POST", "/a?q=1", "one", "B"},
	} {
		for attempt := range 2 {
			req := httptest.NewRequest(tc.method, tc.url, strings.NewReader(tc.body))
			req.Header.Set("Idempotency-Key", "same")
			req.Header.Set("Authorization", tc.auth)
			id := fmt.Sprint(i, "-", attempt)
			req.Header.Set("X-Trace", id)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			require.Equal(t, 201, rec.Code)
			require.Equal(t, fmt.Sprintf("%d %s", i+1, tc.body), rec.Body.String())
			require.Equal(t, []string{"first", "second"}, rec.Header().Values("Link"))
			require.Equal(t, id, rec.Header().Get("X-Trace"))
			require.Equal(t, attempt == 0, rec.Header().Get("Set-Cookie") != "")
		}
	}
	require.Equal(t, 4, calls)

	// Reusing the same key on the same (method, path, caller) with a different
	// body or query string MUST fail with 422 Unprocessable Entity (RFC 7807)
	// without executing the handler or clobbering the stored response.
	for _, mismatch := range []struct{ name, url, body string }{
		{"different body", "/a?q=1", "two"},
		{"different query", "/a?q=2", "one"},
	} {
		t.Run(mismatch.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", mismatch.url, strings.NewReader(mismatch.body))
			req.Header.Set("Idempotency-Key", "same")
			req.Header.Set("Authorization", "A")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			require.Equal(t, http.StatusUnprocessableEntity, rec.Code)
			require.Equal(t, "application/problem+json", rec.Header().Get("Content-Type"))
			var problem Problem
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &problem))
			require.Equal(t, http.StatusUnprocessableEntity, problem.Status)
			require.Equal(t, CodeIdempotencyConflict, problem.Code)
			require.Equal(t, 4, calls, "mismatched replay must not invoke handler")
		})
	}

	// Original payload still replays the cached response cleanly.
	replayReq := httptest.NewRequest("POST", "/a?q=1", strings.NewReader("one"))
	replayReq.Header.Set("Idempotency-Key", "same")
	replayReq.Header.Set("Authorization", "A")
	replayRec := httptest.NewRecorder()
	h.ServeHTTP(replayRec, replayReq)
	require.Equal(t, http.StatusCreated, replayRec.Code)
	require.Equal(t, "1 one", replayRec.Body.String())
	require.Equal(t, 4, calls)
}

func TestIdempotencyConcurrentMismatchReturns422WithoutBlocking(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls atomic.Int32
		started := make(chan struct{})
		release := make(chan struct{})
		h := IdempotencyMiddleware(nil, "", time.Minute, 0)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			close(started)
			<-release
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte("order-1"))
		}))

		firstRec := httptest.NewRecorder()
		go func() {
			req := httptest.NewRequest(http.MethodPost, "/checkout", strings.NewReader(`{"item":1}`))
			req.Header.Set("Idempotency-Key", "k-race")
			h.ServeHTTP(firstRec, req)
		}()

		<-started

		// Conflicting payload while first request is still in-flight fails immediately with 422.
		conflictReq := httptest.NewRequest(http.MethodPost, "/checkout", strings.NewReader(`{"item":2}`))
		conflictReq.Header.Set("Idempotency-Key", "k-race")
		conflictRec := httptest.NewRecorder()
		h.ServeHTTP(conflictRec, conflictReq)
		require.Equal(t, http.StatusUnprocessableEntity, conflictRec.Code)
		require.Equal(t, "application/problem+json", conflictRec.Header().Get("Content-Type"))

		close(release)
		synctest.Wait()

		require.Equal(t, http.StatusCreated, firstRec.Code)
		require.Equal(t, "order-1", firstRec.Body.String())
		require.EqualValues(t, 1, calls.Load())
	})
}

func TestIdempotencyMaxNestingDepth(t *testing.T) {
	h := IdempotencyMiddleware(nil, "", time.Minute, 2)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(201) }))
	for body, want := range map[string]int{`{"a":["{"]}`: 201, `{"a":[{}]}`: 400} {
		req := httptest.NewRequest("POST", "/", strings.NewReader(body))
		req.Header.Set("Idempotency-Key", "key")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		require.Equal(t, want, rec.Code)
	}
}

func TestIdempotencyMaxNestingDepthWithContentTypeParams(t *testing.T) {
	h := IdempotencyMiddleware(nil, "", time.Minute, 2)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(201) }))
	contentTypes := []string{
		"application/json ; charset=utf-8",
		"APPLICATION/JSON ; charset=utf-8",
		"application/problem+json ; charset=utf-8",
	}
	for _, ct := range contentTypes {
		t.Run(ct, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/", strings.NewReader(`{"a":[{}]}`))
			req.Header.Set("Idempotency-Key", "key")
			req.Header.Set("Content-Type", ct)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			require.Equal(t, http.StatusBadRequest, rec.Code)
		})
	}
}

type onWriteHeaderRecorder struct {
	*httptest.ResponseRecorder
	onWriteHeader func()
}

func (r *onWriteHeaderRecorder) WriteHeader(code int) {
	if r.onWriteHeader != nil {
		r.onWriteHeader()
	}
	r.ResponseRecorder.WriteHeader(code)
}

func TestIdempotencyRetryAfterFailedFlightStartsFreshAttempt(t *testing.T) {
	for i := range 50 {
		key := fmt.Sprintf("retry-key-%d", i)
		var calls atomic.Int32
		started := make(chan struct{})
		release := make(chan struct{})
		h := IdempotencyMiddleware(nil, "", time.Minute, 0)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				close(started)
				<-release
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusCreated)
		}))

		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := httptest.NewRequest("POST", "/orders", nil)
			req.Header.Set("Idempotency-Key", key)
			h.ServeHTTP(httptest.NewRecorder(), req)
		}()

		<-started
		var retryCode atomic.Int32
		waiterDone := make(chan struct{})
		go func() {
			defer close(waiterDone)
			req := httptest.NewRequest("POST", "/orders", nil)
			req.Header.Set("Idempotency-Key", key)
			rec := &onWriteHeaderRecorder{
				ResponseRecorder: httptest.NewRecorder(),
				onWriteHeader: func() {
					retryReq := httptest.NewRequest("POST", "/orders", nil)
					retryReq.Header.Set("Idempotency-Key", key)
					retryRec := httptest.NewRecorder()
					h.ServeHTTP(retryRec, retryReq)
					retryCode.Store(int32(retryRec.Code))
				},
			}
			h.ServeHTTP(rec, req)
		}()

		// Give the waiter goroutine a moment to attach to the in-flight request.
		time.Sleep(time.Millisecond)
		close(release)
		<-waiterDone
		wg.Wait()

		require.Equal(t, int32(http.StatusCreated), retryCode.Load(), "iteration %d: retry after completed 500 flight should execute a fresh attempt", i)
		require.EqualValues(t, 2, calls.Load(), "iteration %d", i)
	}
}
