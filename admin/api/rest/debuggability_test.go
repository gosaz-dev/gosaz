package rest

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gosaz-dev/gosaz/admin/core"
	apierrors "github.com/gosaz-dev/gosaz/api/errors"
	"github.com/gosaz-dev/gosaz/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestAdminList500LogsRealErrorAndProtectsProductionResponses(t *testing.T) {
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

			admin := &mockAdmin{
				modelName: "examples2",
				listErr:   errors.New("no such table: examples2"),
			}
			router := NewRouter(core.NewRegistry())

			handler := apierrors.DefaultRequestIDMiddleware()(
				func(next http.Handler) http.Handler {
					return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						next.ServeHTTP(w, r.WithContext(apierrors.WithDebugMode(r.Context(), debugMode)))
					})
				}(
					log.Middleware(logger)(router.handleList(admin)),
				),
			)

			req := httptest.NewRequest(http.MethodGet, "/admin/api/examples2", nil)
			req.Header.Set(apierrors.RequestIDHeader, "req-admin-99")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			require.Equal(t, http.StatusInternalServerError, rec.Code)

			// Single log line with real error and error-site origin; NO middleware stack.
			entries := logs.All()
			require.Len(t, entries, 1)
			assert.Equal(t, zapcore.ErrorLevel, entries[0].Level)
			assert.Empty(t, entries[0].Stack)
			ctx := entries[0].ContextMap()
			assert.Equal(t, "no such table: examples2", ctx["error"])
			assert.Equal(t, "req-admin-99", ctx["request_id"])
			assert.Contains(t, ctx["origin"], "crud_read_handlers.go")

			var resp core.ErrorResponse
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
			assert.Equal(t, "req-admin-99", resp.RequestID)
			assert.Equal(t, "list_failed", resp.Error.Code)
			if debugMode {
				assert.Equal(t, "no such table: examples2", resp.Error.Message)
				assert.NotEmpty(t, resp.Error.Details["stack"])
			} else {
				assert.Equal(t, "Failed to list objects", resp.Error.Message)
				assert.NotContains(t, rec.Body.String(), "no such table")
			}
		})
	}
}
