package generator

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMetaAPIOptOutSkipsValidationAndAPIFile(t *testing.T) {
	dir := t.TempDir()
	src := `package audit

import "github.com/gosaz-dev/gosaz/schema"

type Event struct {
	EventGenerated
}

func (Event) Fields() []schema.Field {
	return []schema.Field{
		schema.UUIDField("id", schema.Primary()),
		schema.StringField("action", schema.Required()),
	}
}

func (Event) Meta() schema.Meta {
	return schema.Meta{
		TableName: "audit_events",
		API:       false,
	}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "models.go"), []byte(src), 0o600))

	gen := NewGenerator(dir, dir).SetNonRecursive(true).SetGenerateAPI(true)
	res, err := gen.GenerateWithOptions(GenerateOptions{})
	require.NoError(t, err)
	require.Len(t, res.Models, 1)
	assert.False(t, res.Models[0].APIEnabled())
	assert.False(t, res.HasAPIRoutes)
	assert.FileExists(t, filepath.Join(dir, "gen.go"))
	assert.NoFileExists(t, filepath.Join(dir, "api.go"))
}

func TestGenerateSkipsUnchangedFilesWithoutMtimeChurn(t *testing.T) {
	dir := t.TempDir()
	src := `package catalog

import "github.com/gosaz-dev/gosaz/schema"

type Item struct {
	ItemGenerated
}

func (Item) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("title", schema.Required()),
	}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "models.go"), []byte(src), 0o600))

	res1, err := NewGenerator(dir, dir).SetNonRecursive(true).SetGenerateAPI(true).GenerateWithOptions(GenerateOptions{})
	require.NoError(t, err)
	require.Len(t, res1.Files, 2)
	assert.Equal(t, FileCreated, res1.Files[0].Status)
	assert.Equal(t, FileCreated, res1.Files[1].Status)

	genPath := filepath.Join(dir, "gen.go")
	past := time.Now().Add(-2 * time.Minute).Truncate(time.Second)
	require.NoError(t, os.Chtimes(genPath, past, past))

	res2, err := NewGenerator(dir, dir).SetNonRecursive(true).SetGenerateAPI(true).GenerateWithOptions(GenerateOptions{})
	require.NoError(t, err)
	for _, f := range res2.Files {
		assert.Equal(t, FileUnchanged, f.Status, "expected %s unchanged on second run", f.Path)
	}
	info, err := os.Stat(genPath)
	require.NoError(t, err)
	assert.True(t, info.ModTime().Equal(past), "mtime should not change when content is identical")
}

func TestSyncAppRoutesDeterministicAndNestedAliases(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/demo\n\ngo 1.26\n"), 0o600))

	appsRoot := filepath.Join(root, "app")
	for _, rel := range []string{"blog", "v1/catalog", "v2/catalog", "internal_only"} {
		dir := filepath.Join(appsRoot, rel)
		require.NoError(t, os.MkdirAll(dir, 0o755))
		pkg := filepath.Base(rel)
		if rel == "internal_only" {
			require.NoError(t, os.WriteFile(filepath.Join(dir, "models.go"), []byte("package "+pkg+"\n"), 0o600))
			continue
		}
		apiSrc := "package " + pkg + "\n\nimport gosazhttp \"github.com/gosaz-dev/gosaz/server\"\n\nfunc RegisterAPIRoutes(router *gosazhttp.Router) {}\n"
		require.NoError(t, os.WriteFile(filepath.Join(dir, "api.go"), []byte(apiSrc), 0o600))
	}

	res, err := SyncAppRoutes(appsRoot, nil, false)
	require.NoError(t, err)
	assert.Equal(t, FileCreated, res.Status)

	contentBytes, err := os.ReadFile(filepath.Join(appsRoot, "routes_gen.go"))
	require.NoError(t, err)
	content := string(contentBytes)
	assert.Contains(t, content, generatedHeader)
	assert.Contains(t, content, `"example.com/demo/app/blog"`)
	assert.Contains(t, content, `"example.com/demo/app/v1/catalog"`)
	assert.Contains(t, content, `v2_catalog "example.com/demo/app/v2/catalog"`)
	assert.NotContains(t, content, "internal_only")
	assert.Contains(t, content, "blog.RegisterAPIRoutes(router)")
	assert.Contains(t, content, "catalog.RegisterAPIRoutes(router)")
	assert.Contains(t, content, "v2_catalog.RegisterAPIRoutes(router)")

	// Second call is unchanged.
	res2, err := SyncAppRoutes(appsRoot, nil, false)
	require.NoError(t, err)
	assert.Equal(t, FileUnchanged, res2.Status)
}

func TestSyncAppRoutes_EmitsRegisterAllOnWhenPresent(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/demo\n\ngo 1.24\n"), 0o600))

	appsRoot := filepath.Join(root, "app")
	blogDir := filepath.Join(appsRoot, "blog")
	require.NoError(t, os.MkdirAll(blogDir, 0o755))
	apiSrc := `package blog

import (
	"github.com/gosaz-dev/gosaz/api"
	gosazhttp "github.com/gosaz-dev/gosaz/server"
)

func RegisterAPIRoutesOn(apiRouter *api.Router) {}
func RegisterAPIRoutes(router *gosazhttp.Router) {}
`
	require.NoError(t, os.WriteFile(filepath.Join(blogDir, "api.go"), []byte(apiSrc), 0o600))

	res, err := SyncAppRoutes(appsRoot, nil, false)
	require.NoError(t, err)
	assert.Equal(t, FileCreated, res.Status)

	contentBytes, err := os.ReadFile(filepath.Join(appsRoot, "routes_gen.go"))
	require.NoError(t, err)
	content := string(contentBytes)
	assert.Contains(t, content, "func RegisterAll(router *server.Router)")
	assert.Contains(t, content, "blog.RegisterAPIRoutes(router)")
	assert.Contains(t, content, "func RegisterAllOn(apiRouter *api.Router)")
	assert.Contains(t, content, "blog.RegisterAPIRoutesOn(apiRouter)")
}

func TestAPIResourceNamePrefixedTablesAvoidCollision(t *testing.T) {
	blogModel := apiModel{ModelDefinition: &ModelDefinition{
		Package: "blog",
		Name:    "Example",
		Meta:    MetaDefinition{TableName: "blog_examples"},
	}}
	shopModel := apiModel{ModelDefinition: &ModelDefinition{
		Package: "shop",
		Name:    "Example",
		Meta:    MetaDefinition{TableName: "shop_examples"},
	}}
	regularModel := apiModel{ModelDefinition: &ModelDefinition{
		Package: "catalog",
		Name:    "Product",
		Meta:    MetaDefinition{TableName: "test_products"},
	}}

	assert.Equal(t, "blog-examples", apiResourceName(blogModel))
	assert.Equal(t, "shop-examples", apiResourceName(shopModel))
	assert.Equal(t, "products", apiResourceName(regularModel))
}

func TestSanitizeGoIdentNeverStartsWithDigit(t *testing.T) {
	assert.Equal(t, "app_2026_blog", sanitizeGoIdent("2026/blog", "app"))
	assert.Equal(t, "app_1", sanitizeGoIdent("_1", "app"))
	assert.Equal(t, "app", sanitizeGoIdent("___", "app"))
	assert.Equal(t, "app", sanitizeGoIdent("type", "app"))
}
