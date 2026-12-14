package errors

import (
	"bytes"
	"context"
	"crypto/sha256"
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
	StatusCode int
	Headers    http.Header
	Body       []byte
	Timestamp  time.Time
}

// ErrIdempotencyMiss indicates an absent or expired response.
var ErrIdempotencyMiss = errors.New("idempotency key not found")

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

// hashKey hashes an idempotency key
func hashKey(key string) string {
	hash := sha256.Sum256([]byte(key))
	return hex.EncodeToString(hash[:])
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
	done     chan struct{}
	response *CachedResponse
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
			key := hashKey(fmt.Sprintf("%s\x00%s\x00%x\x00%s\x00%s", r.Method, r.URL.RequestURI(), sha256.Sum256(body), idempotencyCallerScope(r), extracted.Key))
			flight := &idempotencyFlight{done: make(chan struct{})}
			if actual, loaded := flights.LoadOrStore(key, flight); loaded {
				active := actual.(*idempotencyFlight)
				select {
				case <-r.Context().Done():
					return
				case <-active.done:
					if active.response == nil {
						WriteError(w, r, fmt.Errorf("idempotent request did not complete"))
						return
					}
					replayResponse(w, r, active.response)
					return
				}
			}
			defer func() {
				// Delete first so retries awakened by close can own a fresh flight.
				flights.Delete(key)
				close(flight.done)
			}()

			cached, err := store.Get(key)
			if err != nil && !errors.Is(err, ErrIdempotencyMiss) {
				WriteError(w, r, fmt.Errorf("read idempotency response: %w", err))
				return
			}
			if cached != nil {
				flight.response = cached
				replayResponse(w, r, cached)
				return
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
			flight.response = &CachedResponse{StatusCode: status, Headers: headers, Body: rec.body.Bytes(), Timestamp: time.Now()}
			if status < 500 {
				if err := store.Set(key, flight.response, ttl); err != nil {
					// The mutation has already completed and its response is committed.
					log.Printf("failed to persist idempotency response: %v", err)
				}
			}
		})
	}
}

func idempotencyCallerScope(r *http.Request) string {
	if scope := strings.TrimSpace(IdempotencyScopeFromContext(r.Context())); scope != "" {
		return "scope:" + scope
	}
	var parts []string
	if auth := strings.TrimSpace(r.Header.Get("Authorization")); auth != "" {
		parts = append(parts, "auth:"+auth)
	}
	if apiKey := strings.TrimSpace(r.Header.Get("X-API-Key")); apiKey != "" {
		parts = append(parts, "apikey:"+apiKey)
	}
	if sessionKey := strings.TrimSpace(r.Header.Get("X-Session-Key")); sessionKey != "" {
		parts = append(parts, "session:"+sessionKey)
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
