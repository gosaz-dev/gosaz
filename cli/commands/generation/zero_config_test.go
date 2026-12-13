package generation

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/gosaz-dev/gosaz/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func makeProjectWithApps(t *testing.T, apps map[string]string) string {
	t.Helper()
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/testapp\n\ngo 1.26\n"), 0o600))
	for rel, src := range apps {
		dir := filepath.Join(root, "app", filepath.FromSlash(rel))
		require.NoError(t, os.MkdirAll(dir, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "models.go"), []byte(src), 0o600))
	}
	return root
}

func runGenCmd(t *testing.T, cfg *config.Config, flagArgs []string, posArgs []string) (stdout, stderr string, err error) {
	t.Helper()
	cmd := NewGenerateCommand()
	def := cmd.Definition()
	var outBuf, errBuf bytes.Buffer
	def.SetOut(&outBuf)
	def.SetErr(&errBuf)
	require.NoError(t, def.ParseFlags(flagArgs))
	err = cmd.Execute(&core.Context{Cmd: def, Config: cfg}, posArgs)
	return outBuf.String(), errBuf.String(), err
}

func TestGenerateZeroConfigRecursiveAndRoutesGen(t *testing.T) {
	blogSrc := `package blog
import "github.com/gosaz-dev/gosaz/schema"
type Post struct { PostGenerated }
func (Post) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("title", schema.Required()),
	}
}
`
	catalogSrc := `package catalog
import "github.com/gosaz-dev/gosaz/schema"
type Item struct { ItemGenerated }
func (Item) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("sku", schema.Required()),
	}
}
`
	emptySrc := `package plain
// No models yet.
`
	root := makeProjectWithApps(t, map[string]string{
		"blog":         blogSrc,
		"shop/catalog": catalogSrc,
		"plain":        emptySrc,
	})

	origWD, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Chdir(origWD) })
	require.NoError(t, os.Chdir(root))

	stdout, _, err := runGenCmd(t, nil, nil, nil)
	require.NoError(t, err)
	assert.NotContains(t, stdout, "No schema definitions found")
	assert.Contains(t, stdout, "blog: gen.go created, api.go created")
	assert.Contains(t, stdout, "shop/catalog: gen.go created, api.go created")

	assert.FileExists(t, filepath.Join(root, "app", "blog", "gen.go"))
	assert.FileExists(t, filepath.Join(root, "app", "blog", "api.go"))
	assert.FileExists(t, filepath.Join(root, "app", "shop", "catalog", "gen.go"))
	assert.FileExists(t, filepath.Join(root, "app", "shop", "catalog", "api.go"))
	assert.NoFileExists(t, filepath.Join(root, "app", "plain", "gen.go"))

	routesBytes, err := os.ReadFile(filepath.Join(root, "app", "routes_gen.go"))
	require.NoError(t, err)
	routes := string(routesBytes)
	assert.Contains(t, routes, `"example.com/testapp/app/blog"`)
	assert.Contains(t, routes, `"example.com/testapp/app/shop/catalog"`)
	assert.Contains(t, routes, "blog.RegisterAPIRoutes(router)")
	assert.Contains(t, routes, "catalog.RegisterAPIRoutes(router)")
	assert.NotContains(t, routes, "plain")
}

func TestGenerateFilterByAppAndModelOnlyTouchesTarget(t *testing.T) {
	blogSrc := `package blog
import "github.com/gosaz-dev/gosaz/schema"
type Post struct { PostGenerated }
func (Post) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("title", schema.Required()),
	}
}
`
	shopSrc := `package shop
import "github.com/gosaz-dev/gosaz/schema"
type Order struct { OrderGenerated }
func (Order) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("code", schema.Required()),
	}
}
`
	root := makeProjectWithApps(t, map[string]string{
		"blog": blogSrc,
		"shop": shopSrc,
	})

	origWD, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Chdir(origWD) })
	require.NoError(t, os.Chdir(root))

	// Filter to blog only: shop and routes_gen.go must remain untouched.
	_, _, err = runGenCmd(t, nil, nil, []string{"blog"})
	require.NoError(t, err)
	assert.FileExists(t, filepath.Join(root, "app", "blog", "gen.go"))
	assert.FileExists(t, filepath.Join(root, "app", "blog", "api.go"))
	assert.NoFileExists(t, filepath.Join(root, "app", "shop", "gen.go"))
	assert.NoFileExists(t, filepath.Join(root, "app", "routes_gen.go"))

	// Filter by app.Model works when model exists and errors when missing.
	_, _, err = runGenCmd(t, nil, nil, []string{"blog.Post"})
	require.NoError(t, err)
	_, _, err = runGenCmd(t, nil, nil, []string{"blog.DoesNotExist"})
	require.ErrorContains(t, err, `model "DoesNotExist" not found in app "blog"`)
	_, _, err = runGenCmd(t, nil, nil, []string{"missingapp"})
	require.ErrorContains(t, err, `app "missingapp" not found`)
}

func TestGenerateCheckDryRunAndIdempotency(t *testing.T) {
	blogSrc := `package blog
import "github.com/gosaz-dev/gosaz/schema"
type Post struct { PostGenerated }
func (Post) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("title", schema.Required()),
	}
}
`
	root := makeProjectWithApps(t, map[string]string{"blog": blogSrc})

	origWD, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Chdir(origWD) })
	require.NoError(t, os.Chdir(root))

	// Dry run reports planned changes without writing files.
	dryOut, _, err := runGenCmd(t, nil, []string{"--dry-run"}, nil)
	require.NoError(t, err)
	assert.Contains(t, dryOut, "would create")
	assert.NoFileExists(t, filepath.Join(root, "app", "blog", "gen.go"))

	// Check fails before generation.
	_, _, err = runGenCmd(t, nil, []string{"--check"}, nil)
	require.ErrorContains(t, err, "out of date")
	assert.NoFileExists(t, filepath.Join(root, "app", "blog", "gen.go"))

	// Generate writes files.
	_, _, err = runGenCmd(t, nil, nil, nil)
	require.NoError(t, err)

	// Rewind mtime to prove second run does not rewrite unchanged files.
	genPath := filepath.Join(root, "app", "blog", "gen.go")
	routesPath := filepath.Join(root, "app", "routes_gen.go")
	past := time.Now().Add(-3 * time.Minute).Truncate(time.Second)
	require.NoError(t, os.Chtimes(genPath, past, past))
	require.NoError(t, os.Chtimes(routesPath, past, past))

	out2, _, err := runGenCmd(t, nil, nil, nil)
	require.NoError(t, err)
	assert.Contains(t, out2, "blog: gen.go unchanged, api.go unchanged")
	genInfo, err := os.Stat(genPath)
	require.NoError(t, err)
	assert.True(t, genInfo.ModTime().Equal(past))
	routesInfo, err := os.Stat(routesPath)
	require.NoError(t, err)
	assert.True(t, routesInfo.ModTime().Equal(past))

	// --check passes when up to date.
	checkOut, _, err := runGenCmd(t, nil, []string{"--check"}, nil)
	require.NoError(t, err)
	assert.Contains(t, checkOut, "up to date")

	// Edit a model field -> --check exits with error without writing.
	edited := `package blog
import "github.com/gosaz-dev/gosaz/schema"
type Post struct { PostGenerated }
func (Post) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("title", schema.Required()),
		schema.StringField("slug", schema.Optional()),
	}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(root, "app", "blog", "models.go"), []byte(edited), 0o600))
	_, _, err = runGenCmd(t, nil, []string{"--check"}, nil)
	require.ErrorContains(t, err, "out of date")
	require.ErrorContains(t, err, "gen.go")
}

func TestGenerateUsesAppsDirFromConfig(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/customroot\n\ngo 1.26\n"), 0o600))
	modDir := filepath.Join(root, "modules", "notes")
	require.NoError(t, os.MkdirAll(modDir, 0o755))
	src := `package notes
import "github.com/gosaz-dev/gosaz/schema"
type Note struct { NoteGenerated }
func (Note) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("body", schema.Required()),
	}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(modDir, "models.go"), []byte(src), 0o600))

	cfg := config.NewConfig()
	cfg.Viper.Set("apps.dir", filepath.Join(root, "modules"))

	_, _, err := runGenCmd(t, cfg, nil, nil)
	require.NoError(t, err)
	assert.FileExists(t, filepath.Join(modDir, "gen.go"))
	assert.FileExists(t, filepath.Join(modDir, "api.go"))
	assert.FileExists(t, filepath.Join(root, "modules", "routes_gen.go"))
}

func TestGenerateMetaAPIOptOutExcludesFromRoutesGen(t *testing.T) {
	internalSrc := `package secret
import "github.com/gosaz-dev/gosaz/schema"
type AuditEntry struct { AuditEntryGenerated }
func (AuditEntry) Fields() []schema.Field {
	return []schema.Field{
		schema.UUIDField("id", schema.Primary()),
		schema.StringField("event", schema.Required()),
	}
}
func (AuditEntry) Meta() schema.Meta {
	return schema.Meta{TableName: "audit_entries", API: false}
}
`
	root := makeProjectWithApps(t, map[string]string{"secret": internalSrc})
	origWD, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Chdir(origWD) })
	require.NoError(t, os.Chdir(root))

	_, _, err = runGenCmd(t, nil, nil, nil)
	require.NoError(t, err)
	assert.FileExists(t, filepath.Join(root, "app", "secret", "gen.go"))
	assert.NoFileExists(t, filepath.Join(root, "app", "secret", "api.go"))

	routesBytes, err := os.ReadFile(filepath.Join(root, "app", "routes_gen.go"))
	require.NoError(t, err)
	assert.NotContains(t, string(routesBytes), "secret")
}
