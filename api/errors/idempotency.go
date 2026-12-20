package errors

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"strings"
	"sync"
	"time"
)

const defaultIdempotencyMaxBodyBytes int64 = 1 << 20 // 1 MiB

type idempotencyScopeKey struct{}

// WithIdempotencyScope binds an authenticated caller scope to ctx so
// IdempotencyMiddleware isolates cached responses per caller.
func WithIdempotencyScope(ctx context.Context, scope string) context.Context {
	if scope == "" {
		return ctx
	}
	return context.WithValue(ctx, idempotencyScopeKey{}, scope)
}

// IdempotencyScopeFromContext returns the caller scope bound to ctx, if any.
func IdempotencyScopeFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	scope, _ := ctx.Value(idempotencyScopeKey{}).(string)
	return scope
}

// CachedResponse represents a cached response for idempotency
type CachedResponse struct {
	StatusCode         int
	Headers            http.Header
	Body               []byte
	Timestamp          time.Time
	RequestFingerprint string `json:"request_fingerprint,omitempty"`
}

// ErrIdempotencyMiss indicates an absent or expired response.
var ErrIdempotencyMiss = errors.New("idempotency key not found")

// ErrIdempotencyInFlight indicates another instance currently holds an active
// claim on the idempotency key and has not stored a final response yet.
var ErrIdempotencyInFlight = errors.New("idempotency request in progress")

// IdempotencyStore is the interface for idempotency key storage
type IdempotencyStore interface {
	// Get returns ErrIdempotencyMiss or (nil, nil) for a cache miss.
	Get(key string) (*CachedResponse, error)
	Set(key string, response *CachedResponse, ttl time.Duration) error
	Delete(key string) error
}

// IdempotencyKey extracts and validates idempotency keys
type IdempotencyKey struct {
	Key   string
	Valid bool
}

// ExtractIdempotencyKey extracts the idempotency key from a request
func ExtractIdempotencyKey(headerName, key string) *IdempotencyKey {
	if key == "" {
		return &IdempotencyKey{Valid: false}
	}

	// Validate key format (should be a valid string, not too long)
	if len(key) > 255 {
		return &IdempotencyKey{Valid: false}
	}

	// Hash the key for storage (optional, for security)
	hashedKey := hashKey(key)

	return &IdempotencyKey{
		Key:   hashedKey,
		Valid: true,
	}
}

var idempotencyHashDomain = []byte("gosaz:idempotency:v1")

// hashKey hashes an idempotency key with a fixed domain separator.
func hashKey(key string) string {
	mac := hmac.New(sha256.New, idempotencyHashDomain)
	_, _ = mac.Write([]byte(key))
	return hex.EncodeToString(mac.Sum(nil))
}

// ValidateNestingDepth checks the depth of nested JSON objects and arrays
func ValidateNestingDepth(key string, currentDepth, maxDepth int) error {
	if currentDepth > maxDepth {
		return fmt.Errorf("JSON nesting depth exceeded: %d > %d", currentDepth, maxDepth)
	}
	return nil
}

type idempotencyRecorder struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
}

func (r *idempotencyRecorder) WriteHeader(code int) {
	if r.status != 0 {
		return
	}
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *idempotencyRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	r.body.Write(b)
	return r.ResponseWriter.Write(b)
}

type idempotencyFlight struct {
	done        chan struct{}
	fingerprint string
	response    *CachedResponse
}

type idempotencyClaimer interface {
	Claim(key string, ttl time.Duration) (bool, error)
}

func requestFingerprint(rawQuery string, body []byte) string {
	h := sha256.New()
	_, _ = fmt.Fprintf(h, "%d:%s:", len(rawQuery), rawQuery)
	_, _ = h.Write(body)
	return hex.EncodeToString(h.Sum(nil))
}

func fingerprintsMatch(stored, current string) bool {
	if stored == "" {
		return true
	}
	return subtle.ConstantTimeCompare([]byte(stored), []byte(current)) == 1
}

func writeIdempotencyMismatch(w http.ResponseWriter, r *http.Request) {
	WriteError(w, r, NewProblem(
		ErrorTypeConflict,
		CodeIdempotencyConflict,
		http.StatusUnprocessableEntity,
		"Idempotency key conflict",
		"The idempotency key was already used with a different request payload",
	))
}

func writeIdempotencyInFlight(w http.ResponseWriter, r *http.Request) {
	WriteError(w, r, NewProblem(
		ErrorTypeConflict,
		CodeIdempotencyInFlight,
		http.StatusConflict,
		"Idempotency request in progress",
		"A request with this idempotency key is currently being processed",
	))
}

func validateJSONDepth(body []byte, contentType string, limit int) error {
	if limit <= 0 {
		return nil
	}
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		mediaType = strings.ToLower(strings.TrimSpace(contentType))
	} else {
		mediaType = strings.ToLower(mediaType)
	}
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return nil
	}
	if mediaType == "" {
		if trimmed[0] != '{' && trimmed[0] != '[' {
			return nil
		}
	} else if mediaType != "application/json" && !strings.HasSuffix(mediaType, "+json") {
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	depth := 0
	for {
		token, err := dec.Token()
		if err == io.EOF {
			if depth != 0 {
				return io.ErrUnexpectedEOF
			}
			return nil
		}
		if err != nil {
			return err
		}
		switch token {
		case json.Delim('{'), json.Delim('['):
			depth++
			if err := ValidateNestingDepth("", depth, limit); err != nil {
				return err
			}
		case json.Delim('}'), json.Delim(']'):
			depth--
		}
	}
}

func replayResponse(w http.ResponseWriter, r *http.Request, cached *CachedResponse) {
	for name, values := range cached.Headers {
		if strings.EqualFold(name, "Set-Cookie") || strings.EqualFold(name, RequestIDHeader) || strings.EqualFold(name, requestIDPolicy(r).header) {
			continue
		}
		w.Header()[http.CanonicalHeaderKey(name)] = append([]string(nil), values...)
	}
	status := cached.StatusCode
	if status == 0 {
		status = http.StatusOK
	}
	w.WriteHeader(status)
	_, _ = w.Write(cached.Body)
}

// IdempotencyMiddleware caches and replays responses for state-changing requests
// that carry an idempotency key header.
func IdempotencyMiddleware(store IdempotencyStore, headerName string, ttl time.Duration, maxNestingDepth int) func(http.Handler) http.Handler {
	if store == nil {
		store = NewInMemoryStore()
	}
	if headerName == "" {
		headerName = "Idempotency-Key"
	}
	if ttl <= 0 {
		ttl = time.Hour
	}

	var flights sync.Map // scoped key -> *idempotencyFlight
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			default:
				next.ServeHTTP(w, r)
				return
			}

			rawKey := r.Header.Get(headerName)
			if rawKey == "" {
				next.ServeHTTP(w, r)
				return
			}

			extracted := ExtractIdempotencyKey(headerName, rawKey)
			if !extracted.Valid {
				WriteError(w, r, NewProblem(
					ErrorTypeValidation,
					CodeValidationError,
					http.StatusBadRequest,
					"Invalid idempotency key",
					"The provided idempotency key is invalid or exceeds 255 characters",
				))
				return
			}

			var body []byte
			if r.Body != nil {
				limited := http.MaxBytesReader(w, r.Body, defaultIdempotencyMaxBodyBytes)
				var err error
				body, err = io.ReadAll(limited)
				r.Body.Close()
				if err != nil {
					status := http.StatusBadRequest
					var tooLarge *http.MaxBytesError
					if errors.As(err, &tooLarge) {
						status = http.StatusRequestEntityTooLarge
					}
					WriteError(w, r, NewProblem(ErrorTypeBadRequest, CodeValidationError, status, http.StatusText(status), "Could not read request body"))
					return
				}
				r.Body = io.NopCloser(bytes.NewReader(body))
			}
			if err := validateJSONDepth(body, r.Header.Get("Content-Type"), maxNestingDepth); err != nil {
				WriteError(w, r, NewProblem(ErrorTypeValidation, CodeValidationError, http.StatusBadRequest, "Invalid JSON body", err.Error()))
				return
			}
			key := hashKey(fmt.Sprintf("%s\x00%s\x00%s\x00%s", r.Method, r.URL.Path, idempotencyCallerScope(r), extracted.Key))
			fingerprint := requestFingerprint(r.URL.RawQuery, body)

			// Fast path: check persisted store before creating a flight so
			// mismatched retries cannot contend with or poison active flights.
			if handled := serveStoredIdempotency(w, r, store, key, fingerprint, nil); handled {
				return
			}

			flight := &idempotencyFlight{done: make(chan struct{}), fingerprint: fingerprint}
			if actual, loaded := flights.LoadOrStore(key, flight); loaded {
				active := actual.(*idempotencyFlight)
				if !fingerprintsMatch(active.fingerprint, fingerprint) {
					writeIdempotencyMismatch(w, r)
					return
				}
				select {
				case <-r.Context().Done():
					return
				case <-active.done:
					if active.response == nil {
						WriteError(w, r, fmt.Errorf("idempotent request did not complete"))
						return
					}
					if !fingerprintsMatch(active.response.RequestFingerprint, fingerprint) {
						writeIdempotencyMismatch(w, r)
						return
					}
					replayResponse(w, r, active.response)
					return
				}
			}

			claimed := false
			persisted := false
			defer func() {
				if claimed && !persisted {
					if delErr := store.Delete(key); delErr != nil {
						log.Printf("failed to release idempotency claim: %v", delErr)
					}
				}
				// Delete first so retries awakened by close can own a fresh flight.
				flights.Delete(key)
				close(flight.done)
			}()

			if handled := serveStoredIdempotency(w, r, store, key, fingerprint, flight); handled {
				return
			}

			if claimer, ok := store.(idempotencyClaimer); ok {
				won, err := claimer.Claim(key, ttl)
				if err != nil {
					WriteError(w, r, fmt.Errorf("claim idempotency key: %w", err))
					return
				}
				if !won {
					if handled := serveStoredIdempotency(w, r, store, key, fingerprint, flight); handled {
						return
					}
					writeIdempotencyInFlight(w, r)
					return
				}
				claimed = true
			}

			rec := &idempotencyRecorder{ResponseWriter: w}
			next.ServeHTTP(rec, r)
			status := rec.status
			if status == 0 {
				status = http.StatusOK
			}
			headers := w.Header().Clone()
			headers.Del("Set-Cookie")
			headers.Del(RequestIDHeader)
			headers.Del(requestIDPolicy(r).header)
			flight.response = &CachedResponse{
				StatusCode:         status,
				Headers:            headers,
				Body:               rec.body.Bytes(),
				Timestamp:          time.Now(),
				RequestFingerprint: fingerprint,
			}
			if status < 500 {
				if err := store.Set(key, flight.response, ttl); err != nil {
					// The mutation has already completed and its response is committed.
					log.Printf("failed to persist idempotency response: %v", err)
				} else {
					persisted = true
				}
			}
		})
	}
}

func serveStoredIdempotency(w http.ResponseWriter, r *http.Request, store IdempotencyStore, key, fingerprint string, flight *idempotencyFlight) bool {
	cached, err := store.Get(key)
	if err != nil {
		if errors.Is(err, ErrIdempotencyMiss) {
			return false
		}
		if errors.Is(err, ErrIdempotencyInFlight) {
			writeIdempotencyInFlight(w, r)
			return true
		}
		WriteError(w, r, fmt.Errorf("read idempotency response: %w", err))
		return true
	}
	if cached == nil {
		return false
	}
	if flight != nil {
		flight.response = cached
	}
	if !fingerprintsMatch(cached.RequestFingerprint, fingerprint) {
		writeIdempotencyMismatch(w, r)
		return true
	}
	replayResponse(w, r, cached)
	return true
}

func idempotencyCallerScope(r *http.Request) string {
	if scope := strings.TrimSpace(IdempotencyScopeFromContext(r.Context())); scope != "" {
		return "scope:" + scope
	}
	var parts []string
	for _, headerName := range []string{"Authorization", "X-API-Key", "X-Session-Key"} {
		if val := strings.TrimSpace(r.Header.Get(headerName)); val != "" {
			parts = append(parts, headerName+":"+val)
		}
	}
	if cookies := r.Header.Values("Cookie"); len(cookies) > 0 {
		var nonEmpty []string
		for _, c := range cookies {
			if trimmed := strings.TrimSpace(c); trimmed != "" {
				nonEmpty = append(nonEmpty, trimmed)
			}
		}
		if len(nonEmpty) > 0 {
			parts = append(parts, "cookie:"+strings.Join(nonEmpty, "; "))
		}
	}
	if len(parts) == 0 {
		return "anon"
	}
	return strings.Join(parts, "\x00")
}
