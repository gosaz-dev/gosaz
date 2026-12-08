package rest

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/gosaz-dev/gosaz/admin/core"
	"github.com/stretchr/testify/assert"
)

// TestRegisterRoutesDoesNotInstallCHIStdlibLogger guards against a second,
// unstructured request log from chi's standard-library logger. chi's
// DefaultLogger binds its own log.Logger at init time, so log.SetOutput does
// not capture it; substitute the package logger with a buffer-backed one for
// the duration of route registration instead.
func TestRegisterRoutesDoesNotInstallCHIStdlibLogger(t *testing.T) {
	buf := &bytes.Buffer{}
	original := middleware.DefaultLogger
	middleware.DefaultLogger = middleware.RequestLogger(&middleware.DefaultLogFormatter{
		Logger:  log.New(buf, "", 0),
		NoColor: true,
	})
	t.Cleanup(func() { middleware.DefaultLogger = original })

	router := NewRouter(core.NewRegistry())
	root := chi.NewRouter()
	router.RegisterRoutes(root)

	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	root.ServeHTTP(httptest.NewRecorder(), req)

	assert.Empty(t, buf.String(), "admin routes must not write chi's standard-library request log")
}
