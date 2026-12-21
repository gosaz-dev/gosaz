package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	apierrors "github.com/gosaz-dev/gosaz/api/errors"
	"github.com/gosaz-dev/gosaz/config"
	"github.com/gosaz-dev/gosaz/log"
	"github.com/gosaz-dev/gosaz/stores/storestest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestRecovererLogsPanicToZapAndIncludesRequestID(t *testing.T) {
	obsCore, logs := observer.New(zapcore.DebugLevel)
	logger := log.NewLoggerWithCore(obsCore)

	handler := RequestIDMiddleware()(
		RecovererWithLogger(logger)(
			http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				panic("kaboom")
			}),
		),
	)

	req := httptest.NewRequest(http.MethodGet, "/boom", nil)
	req.Header.Set(apierrors.RequestIDHeader, "req-panic-42")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	var body apierrors.Problem
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "req-panic-42", body.RequestID)
	assert.Equal(t, "An internal error occurred", body.Detail)

	entries := logs.All()
	require.Len(t, entries, 1)
	assert.Equal(t, zapcore.ErrorLevel, entries[0].Level)
	assert.Equal(t, "Panic recovered", entries[0].Message)
	ctx := entries[0].ContextMap()
	assert.Equal(t, "kaboom", ctx["panic"])
	assert.Equal(t, "req-panic-42", ctx["request_id"])
	assert.Contains(t, ctx["stack"], "TestRecovererLogsPanicToZapAndIncludesRequestID")
}

func TestServerSingleAccessLogWithRealErrorAndDebugVsProdFields(t *testing.T) {
	for _, debugMode := range []bool{true, false} {
		name := "production"
		if debugMode {
			name = "debug"
		}
		t.Run(name, func(t *testing.T) {
			obsCore, logs := observer.New(zapcore.DebugLevel)
			cfg := log.DefaultLoggingConfig(debugMode)
			if debugMode {
				cfg.Format = log.FormatConsole
			} else {
				cfg.Format = log.FormatJSON
			}
			logger := log.NewLoggerWithCoreAndConfig(obsCore, cfg)

			settings := config.LoadSettings(config.NewConfig())
			settings.App.Debug = debugMode
			settings.App.Env = "development"
			srv, err := NewServer(config.NewConfig(), settings, logger, WithDatabase(storestest.OpenMemory(t)))
			require.NoError(t, err)

			srv.RegisterRoutes(func(r *Router) {
				r.Get("/fail", func(w http.ResponseWriter, req *http.Request) {
					apierrors.WriteError(w, req, errors.New("no such table: examples2"))
				})
			})

			req := httptest.NewRequest(http.MethodGet, "/fail", nil)
			req.Header.Set(apierrors.RequestIDHeader, "req-debug-7")
			rec := httptest.NewRecorder()
			srv.router.ServeHTTP(rec, req)

			require.Equal(t, http.StatusInternalServerError, rec.Code)

			// Exactly ONE access log line carrying the real error, and NO middleware stack.
			entries := logs.All()
			require.Len(t, entries, 1, "expected exactly 1 log entry, got %d", len(entries))
			assert.Equal(t, zapcore.ErrorLevel, entries[0].Level)
			assert.Empty(t, entries[0].Stack, "access log must never carry middleware stack trace")
			ctx := entries[0].ContextMap()
			assert.Equal(t, "no such table: examples2", ctx["error"])
			assert.Equal(t, "req-debug-7", ctx["request_id"])
			assert.NotEmpty(t, ctx["origin"])
			if debugMode {
				assert.NotContains(t, ctx, "user_agent")
				assert.NotContains(t, ctx, "ip")
				assert.NotEmpty(t, ctx["error_stack"])
			} else {
				assert.Contains(t, ctx, "ip")
				assert.Contains(t, ctx, "user_agent")
				assert.NotContains(t, ctx, "error_stack")
			}

			var body apierrors.Problem
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			assert.Equal(t, "req-debug-7", body.RequestID)
		})
	}
}

func TestRecovererInsideLogMiddlewareDoesNotDuplicateRequestID(t *testing.T) {
	obsCore, logs := observer.New(zapcore.DebugLevel)
	logger := log.NewLoggerWithCore(obsCore)

	handler := RequestIDMiddleware()(
		log.Middleware(logger)(
			RecovererWithLogger(nil)(
				http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
					panic("boom-inside")
				}),
			),
		),
	)

	req := httptest.NewRequest(http.MethodGet, "/panic-inner", nil)
	req.Header.Set(apierrors.RequestIDHeader, "req-once-77")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	require.Equal(t, http.StatusInternalServerError, rec.Code)

	entries := logs.FilterMessage("Panic recovered").All()
	require.Len(t, entries, 1)
	reqIDCount := 0
	for _, f := range entries[0].Context {
		if f.Key == "request_id" {
			reqIDCount++
			assert.Equal(t, "req-once-77", f.String)
		}
	}
	assert.Equal(t, 1, reqIDCount, "request_id must appear exactly once on Panic recovered log")
}
