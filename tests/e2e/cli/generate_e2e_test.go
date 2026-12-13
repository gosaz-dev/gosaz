package cli

import (
	"context"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gosaz-dev/gosaz/tests/testhelpers"
)

// TestGenerateZeroConfigAndDualExampleAPIs verifies the acceptance criteria
// for #635 and #634 with the built saz binary:
//  1. Fresh project with auth + two example apps + nested app/shop/catalog
//     generates cleanly with plain `saz generate`, builds, migrates (no DROP),
//     starts without panic, and serves all generated APIs.
//  2. `saz generate blog` touches only files under app/blog.
//  3. Running `saz generate` twice makes no changes on the second run;
//     `saz generate --check` exits 0, then exits non-zero after editing a model.
func TestGenerateZeroConfigAndDualExampleAPIs(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()

	workdir, cleanup := testhelpers.TempWorkdir(t, "gosaz-e2e-gen-")
	defer cleanup()

	projectDir := filepath.Join(workdir, "storefront")
	runSaz := func(dir string, args ...string) (string, error) {
		out, _, err := testhelpers.RunCLI(ctx, dir, nil, args, 60*time.Second)
		return out, err
	}

	out, err := runSaz(workdir, "new", "storefront", "--path", projectDir, "--template", "simple", "--database", "sqlite", "--docker=false", "--skip-tidy")
	require.NoError(t, err, "saz new: %s", out)
	require.NoError(t, patchGeneratedProject(projectDir))

	// Enable auth and add two example apps (blog and shop).
	out, err = runSaz(projectDir, "auth", "--custom")
	require.NoError(t, err, "saz auth --custom: %s", out)
	out, err = runSaz(projectDir, "add", "app", "blog", "--example")
	require.NoError(t, err, "saz add app blog --example: %s", out)
	out, err = runSaz(projectDir, "add", "app", "shop", "--example")
	require.NoError(t, err, "saz add app shop --example: %s", out)

	// Add a nested app at app/shop/catalog/models.go (acceptance #4).
	catalogDir := filepath.Join(projectDir, "app", "shop", "catalog")
	require.NoError(t, os.MkdirAll(catalogDir, 0o755))
	catalogSrc := `package catalog

import "github.com/gosaz-dev/gosaz/schema"

type Item struct {
	ItemGenerated
}

func (Item) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("sku", schema.Required(), schema.MaxLength(64)),
	}
}

func (Item) Meta() schema.Meta {
	return schema.Meta{
		TableName: "catalog_items",
	}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(catalogDir, "models.go"), []byte(catalogSrc), 0o600))

	// Plain `saz generate` finds all apps including nested shop/catalog and updates routes_gen.go.
	out, err = runSaz(projectDir, "generate")
	require.NoError(t, err, "saz generate: %s", out)
	require.FileExists(t, filepath.Join(catalogDir, "gen.go"))
	require.FileExists(t, filepath.Join(catalogDir, "api.go"))
	require.NoFileExists(t, filepath.Join(projectDir, "app", "auth", "api.go"), "custom auth User opts out of auto API")

	// Second run is a no-op and --check passes.
	genPath := filepath.Join(projectDir, "app", "blog", "gen.go")
	shopGenPath := filepath.Join(projectDir, "app", "shop", "gen.go")
	past := time.Now().Add(-2 * time.Minute).Truncate(time.Second)
	require.NoError(t, os.Chtimes(genPath, past, past))
	require.NoError(t, os.Chtimes(shopGenPath, past, past))

	out, err = runSaz(projectDir, "generate")
	require.NoError(t, err, "second saz generate: %s", out)
	assert.Contains(t, out, "unchanged")
	genInfo, err := os.Stat(genPath)
	require.NoError(t, err)
	assert.True(t, genInfo.ModTime().Equal(past), "second run must not touch unchanged gen.go")

	out, err = runSaz(projectDir, "generate", "--check")
	require.NoError(t, err, "saz generate --check: %s", out)

	// Build, migrate (no DROP TABLE), and verify all mounted REST APIs return 200.
	for _, goArgs := range [][]string{{"mod", "tidy"}, {"build", "./..."}} {
		cmd := exec.CommandContext(ctx, "go", goArgs...)
		cmd.Dir = projectDir
		cmd.Env = append(os.Environ(), "GOFLAGS=-buildvcs=false")
		goOut, goErr := cmd.CombinedOutput()
		require.NoError(t, goErr, "go %v: %s", goArgs, goOut)
	}

	out, err = runSaz(projectDir, "makemigrations")
	require.NoError(t, err, "saz makemigrations: %s", out)
	migFiles, err := filepath.Glob(filepath.Join(projectDir, "migrations", "*.sql"))
	require.NoError(t, err)
	require.NotEmpty(t, migFiles)
	for _, mf := range migFiles {
		sqlBytes, readErr := os.ReadFile(mf)
		require.NoError(t, readErr)
		assert.NotContains(t, string(sqlBytes), "DROP TABLE", "initial migration must not drop tables")
	}

	out, err = runSaz(projectDir, "migrate", "up")
	require.NoError(t, err, "saz migrate up: %s", out)

	port := randomPort(t)
	updateServerPort(t, filepath.Join(projectDir, "config", "config.yaml"), port)
	serverCmd, logs := startServer(t, ctx, projectDir)
	t.Cleanup(func() { shutdownServer(t, serverCmd, logs) })
	waitForHealthy(t, port)

	client := &journeyClient{t: t, base: "http://127.0.0.1:" + port + "/api/v1"}
	for _, endpoint := range []string{"/blog-examples/", "/shop-examples/", "/catalog-items/"} {
		status, body := client.do(http.MethodGet, endpoint, "", nil)
		require.Equal(t, http.StatusOK, status, "GET %s failed: %v\nlogs:\n%s", endpoint, body, logs.String())
	}

	// Edit a model field: --check fails, and `saz generate blog` touches only app/blog.
	blogModelsPath := filepath.Join(projectDir, "app", "blog", "models.go")
	blogBytes, err := os.ReadFile(blogModelsPath)
	require.NoError(t, err)
	updatedBlog := string(blogBytes)
	updatedBlog = replaceOnce(t, updatedBlog,
		`schema.BoolField("is_active", schema.Default(true)),`,
		`schema.BoolField("is_active", schema.Default(true)),`+"\n\t\t"+`schema.StringField("summary", schema.Optional()),`,
	)
	require.NoError(t, os.WriteFile(blogModelsPath, []byte(updatedBlog), 0o600))

	_, err = runSaz(projectDir, "generate", "--check")
	require.Error(t, err, "saz generate --check must fail after editing blog model")

	out, err = runSaz(projectDir, "generate", "blog")
	require.NoError(t, err, "saz generate blog: %s", out)
	assert.Contains(t, out, "blog: gen.go updated")
	shopInfo, err := os.Stat(shopGenPath)
	require.NoError(t, err)
	assert.True(t, shopInfo.ModTime().Equal(past), "saz generate blog must not touch app/shop")

	out, err = runSaz(projectDir, "generate", "--check")
	require.NoError(t, err, "saz generate --check after regenerating blog: %s", out)
}

func replaceOnce(t *testing.T, src, oldStr, newStr string) string {
	t.Helper()
	require.Contains(t, src, oldStr)
	return strings.Replace(src, oldStr, newStr, 1)
}
