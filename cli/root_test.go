package cli

import (
	"bytes"
	"database/sql"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestRootCommandScaffoldsWithoutPrompts runs `saz new` with every choice
// given as a flag, then `saz add app`, the way scripts and CI invoke them.
func TestRootCommandScaffoldsWithoutPrompts(t *testing.T) {
	root := BuildRootCommand()
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)

	workdir := t.TempDir()
	t.Chdir(workdir)

	// --docker=false must skip the Docker prompt; with no terminal the prompt fails.
	root.SetArgs([]string{"new", "myapp", "--template", "simple", "--database", "sqlite", "--docker=false", "--skip-tidy"})
	require.NoError(t, root.Execute())
	require.NoFileExists(t, filepath.Join(workdir, "myapp", "Dockerfile"))

	// `add app` must run its handler, not print help and exit 0.
	t.Chdir(filepath.Join(workdir, "myapp"))
	root.SetArgs([]string{"add", "app", "blog"})
	require.NoError(t, root.Execute())
	for _, name := range []string{"models.go", "admin.go"} {
		_, err := os.Stat(filepath.Join(workdir, "myapp", "app", "blog", name))
		require.NoError(t, err)
	}
	require.NoFileExists(t, filepath.Join(workdir, "myapp", "app", "blog", "api.go"))
}

func TestRootShellListsProjectModelsAndDatabaseConfig(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.MkdirAll("app/stock", 0o755))
	require.NoError(t, os.WriteFile("app/stock/models.go", []byte(`package stock
import "github.com/gosaz-dev/gosaz/schema"
type Warehouse struct{ schema.BaseSchema }
func (Warehouse) Fields() []schema.Field {
	return []schema.Field{schema.StringField("name")}
}
func (Warehouse) Meta() schema.Meta { return schema.Meta{TableName: "warehouses"} }
`), 0o644))
	t.Setenv("GOSAZ_DATABASE_DRIVER", "postgres")
	t.Setenv("GOSAZ_DATABASE_NAME", "inventory")
	t.Setenv("GOSAZ_DATABASE_HOST", "db.example")
	t.Setenv("GOSAZ_DATABASE_PORT", "5433")
	t.Setenv("GOSAZ_DATABASE_PASSWORD", "private-password")

	root := BuildRootCommand()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetIn(strings.NewReader("models\ndbinfo\nquit\n"))
	root.SetArgs([]string{"shell"})
	require.NoError(t, root.Execute())
	require.Contains(t, out.String(), "stock.Warehouse (warehouses)")
	require.Contains(t, out.String(), "Driver: postgres")
	require.Contains(t, out.String(), "Database: inventory")
	require.Contains(t, out.String(), "Host: db.example")
	require.Contains(t, out.String(), "Port: 5433")
	require.NotContains(t, out.String(), "private-password")
}

func TestRootMigrateToAppliesOnlyThroughTarget(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "app.db")
	t.Setenv("GOSAZ_DATABASE_DRIVER", "sqlite")
	t.Setenv("GOSAZ_DATABASE_NAME", dbPath)
	migrations := filepath.Join(dir, "sql")
	require.NoError(t, os.Mkdir(migrations, 0o755))
	for name, query := range map[string]string{
		"000001_stock.sql":  "CREATE TABLE stock (id INTEGER PRIMARY KEY);",
		"000002_orders.sql": "CREATE TABLE orders (id INTEGER PRIMARY KEY);",
		"000003_remove.sql": "DROP TABLE stock;",
	} {
		require.NoError(t, os.WriteFile(filepath.Join(migrations, name), []byte(query), 0o644))
	}
	run := func(args ...string) error {
		root := BuildRootCommand()
		root.SetOut(io.Discard)
		root.SetErr(io.Discard)
		root.SetArgs(append([]string{"migrate", "to", "--path", migrations}, args...))
		return root.Execute()
	}

	require.ErrorContains(t, run(), "accepts 1 arg")
	require.ErrorContains(t, run("bad"), "invalid version")
	require.ErrorContains(t, run("99"), "99")
	require.NoError(t, run("1"))
	require.NoError(t, run("1"))

	conn, err := sql.Open("sqlite3", dbPath)
	require.NoError(t, err)
	defer conn.Close()
	hasTable := func(name string) bool {
		var count int
		require.NoError(t, conn.QueryRow("SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?", name).Scan(&count))
		return count == 1
	}
	require.True(t, hasTable("stock"))
	require.False(t, hasTable("orders"))
	require.ErrorContains(t, run("3"), "--allow-destructive")
	require.False(t, hasTable("orders"), "preflight must reject before applying any pending migrations")
	require.NoError(t, run("2"))
	require.True(t, hasTable("orders"))
	require.ErrorContains(t, run("1"), "below current version")
	require.NoError(t, run("3", "--allow-destructive"))
	require.False(t, hasTable("stock"))
}
