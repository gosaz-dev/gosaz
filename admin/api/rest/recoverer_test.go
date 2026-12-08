package rest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/gosaz-dev/gosaz/admin/core"
	"github.com/stretchr/testify/require"
)

// panickingAdmin panics while listing objects, standing in for a handler bug
// inside the admin sub-router.
type panickingAdmin struct{ *mockAdmin }

func (panickingAdmin) ListObjects(context.Context, core.ListParams) (*core.PaginatedResponse, error) {
	panic("admin list panic")
}

// TestRegisterRoutes_LeavesPanicsToTheServerMiddleware guards against the admin
// router recovering panics itself. The server mounts ErrorHandler, which logs
// panics with the request id and writes RFC 7807 JSON; an inner chi Recoverer
// would swallow the panic first and emit a plain-text 500.
func TestRegisterRoutes_LeavesPanicsToTheServerMiddleware(t *testing.T) {
	t.Setenv("GOSAZ_ADMIN_USERNAME", "admin")
	t.Setenv("GOSAZ_ADMIN_PASSWORD", "secret")

	registry := core.NewRegistry()
	require.NoError(t, registry.Register(&panickingAdmin{mockAdmin: &mockAdmin{
		modelName:     "products",
		moduleAllowed: true,
		metadata: &core.Metadata{
			VerboseName:       "Product",
			VerboseNamePlural: "Products",
			Group:             "catalog",
			Permissions:       core.PermissionMetadata{View: true},
		},
	}}))

	apiRouter := newTestRouter(registry)

	root := chi.NewRouter()
	var recovered any
	root.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			defer func() {
				if value := recover(); value != nil {
					recovered = value
					w.WriteHeader(http.StatusInternalServerError)
				}
			}()
			next.ServeHTTP(w, req)
		})
	})
	apiRouter.RegisterRoutes(root)

	token, err := apiRouter.tokens.IssueToken(context.Background(), "admin", time.Hour)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/api/products/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	root.ServeHTTP(httptest.NewRecorder(), req)

	require.NotNil(t, recovered, "panic must reach the outer server recoverer")
}
