package generator

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestGeneratedAPIRegistersAndRejectsUnknownFields compiles generated API
// code in its own module and serves it: the generated viewset must pass the
// router's configuration check with the generated orm.Manager, and it must
// reject an unknown request key before touching the database.
func TestGeneratedAPIRegistersAndRejectsUnknownFields(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a generated module")
	}
	gosazPath, err := filepath.Abs("..")
	require.NoError(t, err)
	moduleDir := t.TempDir()
	pkgDir := filepath.Join(moduleDir, "catalog")
	require.NoError(t, os.MkdirAll(pkgDir, 0o755))

	require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "go.mod"), []byte(
		"module example.com/apiruntime\n\ngo 1.23\n\nrequire github.com/gosaz-dev/gosaz v0.0.0\n\nreplace github.com/gosaz-dev/gosaz => "+gosazPath+"\n"), 0o644))

	require.NoError(t, os.WriteFile(filepath.Join(pkgDir, "models.go"), []byte(`package catalog

import "github.com/gosaz-dev/gosaz/schema"

type Product struct {
	schema.BaseSchema
	ID        int64  `+"`json:\"id\" db:\"id\"`"+`
	Name      string `+"`json:\"name\" db:\"name\"`"+`
	CreatedAt string `+"`json:\"created_at\" db:\"created_at\"`"+`
	Token     string `+"`json:\"-\" db:\"token_hash\"`"+`
}

func (Product) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("name", schema.Required()),
		schema.StringField("created_at", schema.Editable(false)),
		{Name: "token", DBColumn: "token_hash", Type: schema.TypeString, Editable: true, Serialize: false},
	}
}
`), 0o644))

	gen := NewGenerator(pkgDir, pkgDir)
	gen.SetGenerateAPI(true)
	require.NoError(t, gen.Generate())

	require.NoError(t, os.WriteFile(filepath.Join(pkgDir, "api_runtime_test.go"), []byte(`package catalog

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gosaz-dev/gosaz/api"
	"github.com/gosaz-dev/gosaz/api/docs"
	gosazhttp "github.com/gosaz-dev/gosaz/server"
)

func TestGeneratedAPI(t *testing.T) {
	router := gosazhttp.NewRouter()
	RegisterAPIRoutes(router)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/products/", strings.NewReader(`+"`"+`{"name":"x","bogus":"typo","id":7,"created_at":"now"}`+"`"+`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "bogus") {
		t.Fatalf("unknown key: got %d %s", rec.Code, rec.Body.String())
	}
	filtered := httptest.NewRecorder()
	router.ServeHTTP(filtered, httptest.NewRequest(http.MethodGet, "/api/v1/products/?token__startswith=secret", nil))
	if filtered.Code != http.StatusBadRequest || !strings.Contains(filtered.Body.String(), "invalid filter") {
		t.Fatalf("hidden filter: got %d %s", filtered.Code, filtered.Body.String())
	}
	for _, echoed := range []string{"\"id\"", "created_at", "\"name\""} {
		if strings.Contains(rec.Body.String(), echoed) {
			t.Fatalf("known key %s reported as unknown: %s", echoed, rec.Body.String())
		}
	}

	customAPIRouter := api.NewRouter("/api/v2")
	RegisterAPIRoutesOn(customAPIRouter)
	spec := docs.NewOpenAPIGenerator("Catalog", "2.0.0").WithRoutes(customAPIRouter.DocsRoutes()).Generate()
	if spec.Paths["/api/v2/products/"] == nil || spec.Paths["/api/v2/products/"].Get == nil {
		t.Fatalf("expected /api/v2/products/ GET in OpenAPI paths, got %+v", spec.Paths)
	}
	if spec.Components.Schemas["products"] == nil || spec.Components.Schemas["products"].Properties["name"] == nil {
		t.Fatalf("expected populated products schema, got %+v", spec.Components.Schemas)
	}
}
`), 0o644))

	cmd := exec.Command("go", "test", "-mod=mod", "./...")
	cmd.Dir = moduleDir
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "generated API module failed:\n%s", output)
}

func TestGeneratedReadOnlyViewSet(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a generated module")
	}
	gosazPath, err := filepath.Abs("..")
	require.NoError(t, err)
	moduleDir := t.TempDir()
	pkgDir := filepath.Join(moduleDir, "webshops")
	require.NoError(t, os.MkdirAll(pkgDir, 0o755))

	require.NoError(t, os.WriteFile(filepath.Join(moduleDir, "go.mod"), []byte(
		"module example.com/readonlyapi\n\ngo 1.23\n\nrequire github.com/gosaz-dev/gosaz v0.0.0\n\nreplace github.com/gosaz-dev/gosaz => "+gosazPath+"\n"), 0o644))

	require.NoError(t, os.WriteFile(filepath.Join(pkgDir, "models.go"), []byte(`package webshops

import "github.com/gosaz-dev/gosaz/schema"

type Webshop struct {
	schema.BaseSchema
	ID   int64  `+"`json:\"id\" db:\"id\"`"+`
	Name string `+"`json:\"name\" db:\"name\"`"+`
}

func (Webshop) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("name", schema.Required()),
	}
}
`), 0o644))

	gen := NewGenerator(pkgDir, pkgDir)
	gen.SetGenerateAPI(true)
	require.NoError(t, gen.Generate())

	require.NoError(t, os.WriteFile(filepath.Join(pkgDir, "readonly_runtime_test.go"), []byte(`package webshops

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gosaz-dev/gosaz/api"
	"github.com/gosaz-dev/gosaz/api/authentication"
	"github.com/gosaz-dev/gosaz/api/permissions"
	gosazhttp "github.com/gosaz-dev/gosaz/server"
)

func TestGeneratedViewSetReadOnlyFieldAndResponses(t *testing.T) {
	router := gosazhttp.NewRouter()
	viewset := NewWebshopViewSet()
	viewset.ReadOnly = true
	viewset.Authentication = []authentication.Authentication{}
	viewset.Permissions = []permissions.Permission{}

	apiRouter := api.NewRouter("/api/v1")
	apiRouter.Register("webshops", viewset)
	apiRouter.RegisterRoutes(router)

	for _, tc := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodPost, "/api/v1/webshops/", `+"`"+`{"name":"shop"}`+"`"+`},
		{http.MethodPut, "/api/v1/webshops/1", `+"`"+`{"name":"shop"}`+"`"+`},
		{http.MethodPatch, "/api/v1/webshops/1", `+"`"+`{"name":"shop"}`+"`"+`},
		{http.MethodDelete, "/api/v1/webshops/1", ""},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		if tc.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s %s: got %d, want 405 (%s)", tc.method, tc.path, rec.Code, rec.Body.String())
		}
		if allow := rec.Header().Get("Allow"); allow != http.MethodGet {
			t.Fatalf("%s %s: Allow header = %q, want %q", tc.method, tc.path, allow, http.MethodGet)
		}
	}
}
`), 0o644))

	cmd := exec.Command("go", "test", "-mod=mod", "./...")
	cmd.Dir = moduleDir
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "readonly generated API module failed:\n%s", output)
}
