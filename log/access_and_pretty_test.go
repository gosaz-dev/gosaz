package log

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	apierrors "github.com/gosaz-dev/gosaz/api/errors"
	gosazerrors "github.com/gosaz-dev/gosaz/errors"
	"github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestMiddleware_SkipPathsAndQuietAndOptInFields(t *testing.T) {
	t.Run("skip_paths omits <400 but logs 4xx and 5xx", func(t *testing.T) {
		obsCore, logs := observer.New(zapcore.DebugLevel)
		cfg := DefaultLoggingConfig(true)
		cfg.Access.SkipPaths = []string{"/static/", "/admin/assets/", "/health"}
		logger := NewLoggerWithCoreAndConfig(obsCore, cfg)

		handler := Middleware(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/static/app.js", "/admin/assets/index.js", "/health", "/health/live", "/statistics":
				w.WriteHeader(http.StatusOK)
			case "/static/missing.js":
				w.WriteHeader(http.StatusNotFound)
			case "/health/ready":
				w.WriteHeader(http.StatusServiceUnavailable)
			}
		}))

		for _, path := range []string{
			"/static/app.js",
			"/admin/assets/index.js",
			"/health",
			"/health/live",
			"/statistics",
			"/static/missing.js",
			"/health/ready",
		} {
			handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
		}

		entries := logs.All()
		require.Len(t, entries, 3)
		assert.Equal(t, "/statistics", entries[0].ContextMap()["path"])
		assert.Equal(t, zapcore.InfoLevel, entries[0].Level)

		assert.Equal(t, "/static/missing.js", entries[1].ContextMap()["path"])
		assert.Equal(t, zapcore.WarnLevel, entries[1].Level)

		assert.Equal(t, "/health/ready", entries[2].ContextMap()["path"])
		assert.Equal(t, zapcore.ErrorLevel, entries[2].Level)
	})

	t.Run("quiet logs 2xx/3xx at Debug while keeping 4xx Warn and 5xx Error", func(t *testing.T) {
		obsCore, logs := observer.New(zapcore.DebugLevel)
		cfg := DefaultLoggingConfig(true)
		cfg.Access.Quiet = true
		logger := NewLoggerWithCoreAndConfig(obsCore, cfg)

		handler := Middleware(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/ok":
				w.WriteHeader(http.StatusOK)
			case "/redirect":
				w.WriteHeader(http.StatusFound)
			case "/bad":
				w.WriteHeader(http.StatusBadRequest)
			case "/err":
				w.WriteHeader(http.StatusInternalServerError)
			}
		}))

		for _, path := range []string{"/ok", "/redirect", "/bad", "/err"} {
			handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
		}

		entries := logs.All()
		require.Len(t, entries, 4)
		assert.Equal(t, zapcore.DebugLevel, entries[0].Level)
		assert.Equal(t, zapcore.DebugLevel, entries[1].Level)
		assert.Equal(t, zapcore.WarnLevel, entries[2].Level)
		assert.Equal(t, zapcore.ErrorLevel, entries[3].Level)
	})

	t.Run("opt-in fields appear in compact console mode", func(t *testing.T) {
		obsCore, logs := observer.New(zapcore.DebugLevel)
		cfg := DefaultLoggingConfig(true)
		cfg.Access.Fields = []string{"bytes", "ip", "user_agent"}
		logger := NewLoggerWithCoreAndConfig(obsCore, cfg)

		handler := Middleware(logger)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("hello"))
		}))

		req := httptest.NewRequest(http.MethodGet, "/api/items", nil)
		req.RemoteAddr = "127.0.0.1:43210"
		req.Header.Set("User-Agent", "GosazTest/1.0")
		handler.ServeHTTP(httptest.NewRecorder(), req)

		entries := logs.All()
		require.Len(t, entries, 1)
		ctx := entries[0].ContextMap()
		assert.Equal(t, int64(5), ctx["bytes"])
		assert.Equal(t, "127.0.0.1:43210", ctx["ip"])
		assert.Equal(t, "GosazTest/1.0", ctx["user_agent"])
		assert.False(t, entries[0].Caller.Defined, "access log should not carry middleware caller")
	})

	t.Run("invalid access field fails validation loudly", func(t *testing.T) {
		cfg := DefaultLoggingConfig(true)
		cfg.Access.Fields = []string{"bytes", "not_a_field"}
		err := cfg.Validate()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "not_a_field")
	})
}

func TestMiddleware_RequestScopedLoggerCarriesRequestIDWithoutDuplicates(t *testing.T) {
	var buf bytes.Buffer
	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()),
		zapcore.AddSync(&buf),
		zapcore.DebugLevel,
	)
	cfg := DefaultLoggingConfig(false)
	logger := NewLoggerWithCoreAndConfig(core, cfg)

	handler := apierrors.DefaultRequestIDMiddleware()(
		Middleware(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reqLog := FromContext(r.Context())
			require.NotNil(t, reqLog)
			// Calling WithRequestID again must not duplicate request_id.
			reqLog.WithRequestID("req-scoped-42").Info("inside handler", zap.Int("items", 3))
			w.WriteHeader(http.StatusOK)
		})),
	)

	req := httptest.NewRequest(http.MethodGet, "/api/orders", nil)
	req.Header.Set(apierrors.RequestIDHeader, "req-scoped-42")
	handler.ServeHTTP(httptest.NewRecorder(), req)

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	require.Len(t, lines, 2)
	assert.Contains(t, lines[0], `"msg":"inside handler"`)
	assert.Equal(t, 1, strings.Count(lines[0], `"request_id":"req-scoped-42"`))
	assert.Contains(t, lines[1], `"msg":"HTTP request"`)
	assert.Equal(t, 1, strings.Count(lines[1], `"request_id":"req-scoped-42"`))
}

func TestConsoleEncoder_PrettyHTTPAccessAndDiagnostics(t *testing.T) {
	t.Run("colored dev access log with 500 error block", func(t *testing.T) {
		var buf bytes.Buffer
		enc := NewConsoleEncoder(DevelopmentConfig{Colored: true, Caller: true, OneLine: true})
		core := zapcore.NewCore(enc, zapcore.AddSync(&buf), zapcore.DebugLevel)
		cfg := DefaultLoggingConfig(true)
		logger := NewLoggerWithCoreAndConfig(core, cfg)

		handler := apierrors.DefaultRequestIDMiddleware()(
			Middleware(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				apierrors.RecordRequestError(r.Context(), gosazerrors.WithStack(errors.New("no such table: examples2")))
				w.WriteHeader(http.StatusInternalServerError)
			})),
		)

		req := httptest.NewRequest(http.MethodGet, "/admin/api/examples2?page=1", nil)
		req.Header.Set(apierrors.RequestIDHeader, "req-pretty-500")
		handler.ServeHTTP(httptest.NewRecorder(), req)

		out := buf.String()
		firstLine, _, _ := strings.Cut(out, "\n")
		assert.Contains(t, out, "\033[") // ANSI colors active
		assert.Contains(t, firstLine, "GET")
		assert.Contains(t, firstLine, "/admin/api/examples2")
		assert.Contains(t, firstLine, "?page=1")
		assert.Contains(t, firstLine, "500")
		assert.Contains(t, firstLine, "req=")
		assert.Contains(t, firstLine, "req-pretty-500")
		assert.NotContains(t, firstLine, "middleware.go", "access log header must not include middleware caller")
		assert.Contains(t, out, "error:")
		assert.Contains(t, out, "no such table: examples2")
		assert.Contains(t, out, "at")
		assert.Contains(t, out, "access_and_pretty_test.go")
		assert.Contains(t, out, "stack:")
	})

	t.Run("uncolored access log has no ANSI escapes and summarizes postgres errors", func(t *testing.T) {
		var buf bytes.Buffer
		enc := NewConsoleEncoder(DevelopmentConfig{Colored: false, Caller: true, OneLine: true})
		core := zapcore.NewCore(enc, zapcore.AddSync(&buf), zapcore.DebugLevel)
		cfg := DefaultLoggingConfig(true)
		logger := NewLoggerWithCoreAndConfig(core, cfg)

		handler := Middleware(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			pgErr := &pq.Error{Code: "42P01", Table: "orders"}
			apierrors.RecordRequestError(r.Context(), gosazerrors.WithStack(pgErr))
			w.WriteHeader(http.StatusInternalServerError)
		}))

		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/admin/api/orders", nil))

		out := buf.String()
		assert.NotContains(t, out, "\033[")
		assert.Contains(t, out, "POST")
		assert.Contains(t, out, "/admin/api/orders")
		assert.Contains(t, out, "error: postgres 42P01 (undefined_table) table=orders")
	})

	t.Run("multiline panic stack renders as indented block", func(t *testing.T) {
		var buf bytes.Buffer
		enc := NewConsoleEncoder(DevelopmentConfig{Colored: false, Caller: false, OneLine: true})
		core := zapcore.NewCore(enc, zapcore.AddSync(&buf), zapcore.DebugLevel)
		logger := zap.New(core)

		logger.Error("Panic recovered",
			zap.String("panic", "kaboom"),
			zap.String("method", "GET"),
			zap.String("path", "/boom"),
			zap.String("stack", "goroutine 1 [running]:\nmain.boom()\n\tmain.go:12"),
		)

		out := buf.String()
		assert.Contains(t, out, "Panic recovered | panic=kaboom method=GET path=/boom\n  stack:\n    goroutine 1 [running]:\n    main.boom()\n      main.go:12\n")
	})
}
