package handlers

import (
	"errors"
	"net/http"

	gosazhttp "github.com/gosaz-dev/gosaz/server"
)

type publicServiceError struct {
	err     error
	status  int
	message string
}

// sendServiceError only exposes explicitly classified errors to clients.
// Unclassified errors are recorded on the request context for structured access
// logging while returning a generic 500 response with request_id.
func sendServiceError(w http.ResponseWriter, r *http.Request, err error, known ...publicServiceError) {
	for _, item := range known {
		if errors.Is(err, item.err) {
			_ = gosazhttp.SendErrorWithRequest(w, r, item.status, item.message, nil)
			return
		}
	}
	_ = gosazhttp.SendErrorWithRequest(w, r, http.StatusInternalServerError, "Internal server error", err)
}
