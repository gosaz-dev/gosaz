package errors

import (
	"encoding/json"
	stderrors "errors"
	"net/http"
	"net/http/httptest"
	"testing"

	gosazerrors "github.com/gosaz-dev/gosaz/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func originHelperError() error {
	return gosazerrors.WithStack(stderrors.New("db query failed"))
}

func TestHandlerUsesErrorCapturedStackAndRecordsOnRecorder(t *testing.T) {
	obsCore, logs := observer.New(zapcore.DebugLevel)
	cfg := DefaultHandlerConfig()
	cfg.Logger = zap.New(obsCore)
	cfg.IncludeStackTrace = true
	cfg.IncludeInternalDetails = true
	h := NewHandler(cfg)

	req := httptest.NewRequest(http.MethodGet, "/items", nil)
	ctx := WithErrorRecorder(req.Context())
	ctx = WithRequestID(ctx, "req-123")
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	h.HandleError(rec, req, originHelperError())

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	// When an error recorder is active (log.Middleware), Handler records the
	// error on context instead of writing a duplicate log entry.
	assert.Equal(t, 0, logs.Len(), "Handler must not duplicate 5xx logs when request error recorder is active")

	recorded := RecordedRequestError(req.Context())
	require.NotNil(t, recorded)
	assert.Equal(t, "db query failed", recorded.Error())
	assert.Contains(t, gosazerrors.Origin(recorded), "originHelperError")

	var body Problem
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.Equal(t, "req-123", body.RequestID)
	stack, _ := body.Meta["stack_trace"].(string)
	assert.Contains(t, stack, "originHelperError", "stack_trace should reflect the error origin")
}
