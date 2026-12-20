package errors

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	gosazdb "github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/stores"
	_ "github.com/mattn/go-sqlite3"
)

func newSQLiteIdempotencyStore(t *testing.T) *DatabaseStore {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(8)
	t.Cleanup(func() { db.Close() })
	store, err := NewDatabaseStore(db, "sqlite")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.EnsureSchema(context.Background()); err != nil {
		t.Fatal(err)
	}
	return store
}

func TestDatabaseStoreClaimAndReplay(t *testing.T) {
	store := newSQLiteIdempotencyStore(t)
	won, err := store.Claim("key", time.Minute)
	if err != nil || !won {
		t.Fatalf("Claim = %v, %v", won, err)
	}
	won, err = store.Claim("key", time.Minute)
	if err != nil || won {
		t.Fatalf("duplicate Claim = %v, %v", won, err)
	}
	response := &CachedResponse{StatusCode: 201, Headers: http.Header{"X": {"y"}}, Body: []byte("ok"), Timestamp: time.Now()}
	if err := store.Set("key", response, time.Minute); err != nil {
		t.Fatal(err)
	}
	got, err := store.Get("key")
	if err != nil {
		t.Fatal(err)
	}
	if got.StatusCode != response.StatusCode || string(got.Body) != "ok" || got.Headers.Get("X") != "y" {
		t.Fatalf("replay mismatch: %#v", got)
	}
}

func TestDatabaseStoreConcurrentClaim(t *testing.T) {
	store := newSQLiteIdempotencyStore(t)
	var wins atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			won, err := store.Claim("shared", time.Minute)
			if err != nil {
				t.Errorf("Claim: %v", err)
				return
			}
			if won {
				wins.Add(1)
			}
		}()
	}
	wg.Wait()
	if wins.Load() != 1 {
		t.Fatalf("successful claims = %d, want 1", wins.Load())
	}
}

func TestDatabaseStoreReclaimsExpiredClaim(t *testing.T) {
	store := newSQLiteIdempotencyStore(t)
	won, err := store.Claim("key", -time.Second)
	if err != nil || !won {
		t.Fatalf("initial Claim = %v, %v", won, err)
	}
	won, err = store.Claim("key", time.Minute)
	if err != nil || !won {
		t.Fatalf("reclaim = %v, %v", won, err)
	}
}

func TestDatabaseStoreGetReturnsExpiredCleanupError(t *testing.T) {
	store := newSQLiteIdempotencyStore(t)
	if _, err := store.Claim("key", -time.Second); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.Exec(`CREATE TRIGGER reject_expired_delete BEFORE DELETE ON "idempotency_keys" BEGIN SELECT RAISE(ABORT, 'delete rejected'); END`); err != nil {
		t.Fatal(err)
	}

	response, err := store.Get("key")
	if response != nil || err == nil || !strings.Contains(err.Error(), "delete expired idempotency key") || !strings.Contains(err.Error(), "delete rejected") {
		t.Fatalf("Get = (%v, %v), want wrapped expired-key deletion error", response, err)
	}
}

func TestDatabaseStoreFrameworkMigrationsSQLite(t *testing.T) {
	database, err := gosazdb.NewDBWithDriver("sqlite3", "file:"+t.Name()+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })

	if err := stores.Migrate(context.Background(), database); err != nil {
		t.Fatalf("stores.Migrate: %v", err)
	}

	// Create store from *gosazdb.DB without calling EnsureSchema
	store, err := NewDatabaseStore(database, "")
	if err != nil {
		t.Fatalf("NewDatabaseStore: %v", err)
	}

	key := "test-migrated-key"
	resp := &CachedResponse{
		StatusCode: 200,
		Headers:    http.Header{"Content-Type": {"application/json"}},
		Body:       []byte(`{"status":"ok"}`),
		Timestamp:  time.Now(),
	}

	if err := store.Set(key, resp, 10*time.Minute); err != nil {
		t.Fatalf("Set: %v", err)
	}

	got, err := store.Get(key)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.StatusCode != 200 || string(got.Body) != `{"status":"ok"}` {
		t.Fatalf("unexpected cached response: %#v", got)
	}

	if err := store.Delete(key); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	if _, err := store.Get(key); err == nil {
		t.Fatalf("expected error getting deleted key")
	}
}

func TestDatabaseStoreReadsLegacyHeaders(t *testing.T) {
	store := newSQLiteIdempotencyStore(t)
	_, err := store.db.Exec(`INSERT INTO idempotency_keys VALUES (?, ?, ?)`, "legacy", `{"StatusCode":201,"Headers":{"Content-Type":"application/json"}}`, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	response, err := store.Get("legacy")
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 201 || response.Headers.Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected legacy response: %+v", response)
	}
}

func TestIdempotencyDatabaseStore_MismatchCrossInstanceInFlightAnd5xxRelease(t *testing.T) {
	store := newSQLiteIdempotencyStore(t)

	// Two separate middleware instances sharing the same DatabaseStore simulate
	// horizontal scaling across multiple backend replicas.
	var calls atomic.Int32
	handlerA := IdempotencyMiddleware(store, "", time.Minute, 0)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"order_id":` + string(rune('0'+n)) + `}`))
	}))
	handlerB := IdempotencyMiddleware(store, "", time.Minute, 0)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusCreated)
	}))

	// 1. First request on instance A persists response + fingerprint.
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/checkout", strings.NewReader(`{"sku":"A"}`))
	req1.Header.Set("Idempotency-Key", "checkout-key-1")
	rec1 := httptest.NewRecorder()
	handlerA.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusCreated {
		t.Fatalf("req1 status = %d, want 201", rec1.Code)
	}

	// 2. Identical retry on instance B replays persisted response without calling handler.
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/checkout", strings.NewReader(`{"sku":"A"}`))
	req2.Header.Set("Idempotency-Key", "checkout-key-1")
	rec2 := httptest.NewRecorder()
	handlerB.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusCreated || rec2.Body.String() != rec1.Body.String() {
		t.Fatalf("req2 = %d %q, want 201 %q", rec2.Code, rec2.Body.String(), rec1.Body.String())
	}
	if calls.Load() != 1 {
		t.Fatalf("calls = %d, want 1", calls.Load())
	}

	// 3. Reusing the same key on instance B with a different payload returns 422 Problem Details.
	req3 := httptest.NewRequest(http.MethodPost, "/api/v1/checkout", strings.NewReader(`{"sku":"B"}`))
	req3.Header.Set("Idempotency-Key", "checkout-key-1")
	rec3 := httptest.NewRecorder()
	handlerB.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusUnprocessableEntity {
		t.Fatalf("req3 status = %d, want 422, body=%s", rec3.Code, rec3.Body.String())
	}
	var problem Problem
	if err := json.Unmarshal(rec3.Body.Bytes(), &problem); err != nil {
		t.Fatalf("decode problem: %v", err)
	}
	if problem.Code != CodeIdempotencyConflict {
		t.Fatalf("problem.Code = %q, want %q", problem.Code, CodeIdempotencyConflict)
	}
	if calls.Load() != 1 {
		t.Fatalf("calls after mismatch = %d, want 1", calls.Load())
	}

	// 4. Concurrent cross-instance in-flight request returns 409 Conflict.
	started := make(chan struct{})
	release := make(chan struct{})
	slowA := IdempotencyMiddleware(store, "", time.Minute, 0)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/checkout", strings.NewReader(`{"sku":"C"}`))
		req.Header.Set("Idempotency-Key", "in-flight-key")
		slowA.ServeHTTP(httptest.NewRecorder(), req)
	}()
	<-started

	inFlightReq := httptest.NewRequest(http.MethodPost, "/api/v1/checkout", strings.NewReader(`{"sku":"C"}`))
	inFlightReq.Header.Set("Idempotency-Key", "in-flight-key")
	inFlightRec := httptest.NewRecorder()
	handlerB.ServeHTTP(inFlightRec, inFlightReq)
	if inFlightRec.Code != http.StatusConflict {
		t.Fatalf("in-flight status = %d, want 409, body=%s", inFlightRec.Code, inFlightRec.Body.String())
	}
	var inFlightProblem Problem
	if err := json.Unmarshal(inFlightRec.Body.Bytes(), &inFlightProblem); err != nil {
		t.Fatalf("decode in-flight problem: %v", err)
	}
	if inFlightProblem.Code != CodeIdempotencyInFlight {
		t.Fatalf("in-flight code = %q, want %q", inFlightProblem.Code, CodeIdempotencyInFlight)
	}
	close(release)
	wg.Wait()

	// 5. A 500 failure releases the database claim so a retry succeeds cleanly.
	var failCalls atomic.Int32
	flaky := IdempotencyMiddleware(store, "", time.Minute, 0)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if failCalls.Add(1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
	}))
	failReq1 := httptest.NewRequest(http.MethodPost, "/api/v1/checkout", strings.NewReader(`{"sku":"D"}`))
	failReq1.Header.Set("Idempotency-Key", "flaky-key")
	failRec1 := httptest.NewRecorder()
	flaky.ServeHTTP(failRec1, failReq1)
	if failRec1.Code != http.StatusInternalServerError {
		t.Fatalf("failRec1 = %d, want 500", failRec1.Code)
	}

	failReq2 := httptest.NewRequest(http.MethodPost, "/api/v1/checkout", strings.NewReader(`{"sku":"D"}`))
	failReq2.Header.Set("Idempotency-Key", "flaky-key")
	failRec2 := httptest.NewRecorder()
	flaky.ServeHTTP(failRec2, failReq2)
	if failRec2.Code != http.StatusCreated {
		t.Fatalf("failRec2 = %d, want 201 after 500 claim release", failRec2.Code)
	}

	// Verify DatabaseStore.Get returns ErrIdempotencyInFlight on an active claim.
	won, err := store.Claim("raw-claim", time.Minute)
	if err != nil || !won {
		t.Fatalf("Claim = %v, %v", won, err)
	}
	if _, err := store.Get("raw-claim"); !errors.Is(err, ErrIdempotencyInFlight) {
		t.Fatalf("Get(raw-claim) err = %v, want ErrIdempotencyInFlight", err)
	}
}
