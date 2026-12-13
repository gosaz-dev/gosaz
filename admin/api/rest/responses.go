package rest

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gosaz-dev/gosaz/admin/core"
	apierrors "github.com/gosaz-dev/gosaz/api/errors"
	gosazerrors "github.com/gosaz-dev/gosaz/errors"
	"github.com/gosaz-dev/gosaz/log"
	"go.uber.org/zap"
)

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, code string, message string, details map[string]interface{}) {
	respondErrorReq(w, nil, status, code, message, details)
}

func respondErrorReq(w http.ResponseWriter, req *http.Request, status int, code string, message string, details map[string]interface{}) {
	reqID := ""
	if req != nil {
		reqID = apierrors.GetRequestIDFromRequest(req)
	}
	if reqID == "" {
		reqID = w.Header().Get(apierrors.RequestIDHeader)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(core.ErrorResponse{
		Error: core.ErrorDetail{
			Code:    code,
			Message: message,
			Details: details,
		},
		RequestID: reqID,
	})
}

// respondInternalError records the real underlying error (with a stack captured
// at the handler site if not already attached) so log.Middleware includes it on
// the single access log line. In debug mode, the real error message and stack
// are returned in the JSON body; in production, only publicMessage and
// request_id are returned so database and internal errors never leak.
func respondInternalError(w http.ResponseWriter, req *http.Request, code string, publicMessage string, err error) {
	var wrapped error
	if err != nil {
		wrapped = gosazerrors.WithStackSkip(err, 1)
	}
	debugMode := false
	if req != nil {
		ctx := req.Context()
		debugMode = apierrors.IsDebugMode(ctx)
		if wrapped != nil {
			if apierrors.HasErrorRecorder(ctx) {
				apierrors.RecordRequestError(ctx, wrapped)
			} else if logger := log.FromContext(ctx); logger != nil {
				fields := []zap.Field{
					zap.String("error_code", sanitizeAdminLogString(code)),
					zap.String("method", sanitizeAdminLogString(req.Method)),
					zap.String("path", sanitizeAdminLogString(req.URL.Path)),
				}
				fields = append(fields, apierrors.ErrorLogFields(wrapped)...)
				if origin := gosazerrors.Origin(wrapped); origin != "" {
					fields = append(fields, zap.String("origin", sanitizeAdminLogString(origin)))
				}
				if reqID := apierrors.GetRequestIDFromContext(ctx); reqID != "" {
					fields = append(fields, zap.String("request_id", sanitizeAdminLogString(reqID)))
				}
				logger.Error("Admin internal error", fields...)
			}
		}
	}

	message := publicMessage
	var details map[string]interface{}
	if debugMode && wrapped != nil {
		message = wrapped.Error()
		if stack := gosazerrors.StackTrace(wrapped); stack != "" {
			details = map[string]interface{}{"stack": stack}
		}
	}
	respondErrorReq(w, req, http.StatusInternalServerError, code, message, details)
}

// respondServiceUnavailable records an underlying 503 error (when non-nil) and
// writes a 503 JSON error response including request_id.
func respondServiceUnavailable(w http.ResponseWriter, req *http.Request, code string, message string, err error) {
	if req != nil && err != nil {
		wrapped := gosazerrors.WithStackSkip(err, 1)
		if apierrors.HasErrorRecorder(req.Context()) {
			apierrors.RecordRequestError(req.Context(), wrapped)
		} else if logger := log.FromContext(req.Context()); logger != nil {
			fields := []zap.Field{
				zap.String("error_code", sanitizeAdminLogString(code)),
				zap.String("method", sanitizeAdminLogString(req.Method)),
				zap.String("path", sanitizeAdminLogString(req.URL.Path)),
			}
			fields = append(fields, apierrors.ErrorLogFields(wrapped)...)
			logger.Error("Admin service unavailable", fields...)
		}
	}
	respondErrorReq(w, req, http.StatusServiceUnavailable, code, message, nil)
}

func sanitizeAdminLogString(s string) string {
	s = strings.ReplaceAll(s, "\n", "")
	s = strings.ReplaceAll(s, "\r", "")
	return s
}
