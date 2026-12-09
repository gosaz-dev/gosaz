package cli

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/require"

	"github.com/gosaz-dev/gosaz/tests/testhelpers"
)

func TestCLIProjectHarness(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	workdir, cleanup := testhelpers.TempWorkdir(t, "gosaz-e2e-project-")
	defer cleanup()

	projectDir := filepath.Join(workdir, "example")
	stdout, _, err := testhelpers.RunCLI(ctx, workdir, nil, []string{
		"new",
		"example",
		"--path",
		projectDir,
		"--template",
		"simple",
		"--database",
		"sqlite",
		"--docker",
		"--skip-tidy",
	}, 30*time.Second)
	require.NoError(t, err, "saz new output: %s", stdout)

	require.NoError(t, patchGeneratedProject(projectDir))

	migrationsDir := filepath.Join(projectDir, "migrations")
	writeMigrationFiles(t, migrationsDir)

	stdout, _, err = testhelpers.RunCLI(ctx, projectDir, nil, []string{"migrate", "up"}, 30*time.Second)
	require.NoError(t, err, "saz migrate output: %s", stdout)

	seedPath := filepath.Join(projectDir, "gosaz.db")
	seedDatabase(t, seedPath)

	port := randomPort(t)
	updateServerPort(t, filepath.Join(projectDir, "config", "config.yaml"), port)

	require.NoError(t, updateMainForAdmin(projectDir))

	serverCmd, serverLogs := startServer(t, ctx, projectDir)
	t.Cleanup(func() {
		shutdownServer(t, serverCmd, serverLogs)
	})
	waitForHealthy(t, port)
	checkAdmin(t, port)

	// saz new sets server.stores: database, so saz migrate up created
	// the framework store tables and the admin token lives in the database.
	stored, err := sql.Open("sqlite3", seedPath)
	require.NoError(t, err)
	defer stored.Close()
	var tokens int
	require.NoError(t, stored.QueryRow(`SELECT count(*) FROM gosaz_admin_tokens`).Scan(&tokens))
	require.Equal(t, 1, tokens, "the admin login token is stored in the database")
}

func patchGeneratedProject(projectDir string) error {
	goModPath := filepath.Join(projectDir, "go.mod")
	content, err := os.ReadFile(goModPath)
	if err != nil {
		return err
	}

	repoRoot, err := repoRoot()
	if err != nil {
		return err
	}

	replaceLine := fmt.Sprintf("\nreplace github.com/gosaz-dev/gosaz => %s\n", repoRoot)
	if strings.Contains(string(content), "replace github.com/gosaz-dev/gosaz =>") {
		return nil
	}
	if err := os.WriteFile(goModPath, append(content, []byte(replaceLine)...), 0644); err != nil {
		return err
	}

	cmd := exec.Command("go", "mod", "tidy")
	cmd.Dir = projectDir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("go mod tidy failed: %s: %w", string(out), err)
	}
	return nil
}

func repoRoot() (string, error) {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("unable to determine current file")
	}
	return filepath.Abs(filepath.Join(filepath.Dir(filename), "..", "..", ".."))
}

const usersMigrationUp = `
CREATE TABLE users (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	username TEXT NOT NULL,
	email TEXT NOT NULL,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
`
const usersMigrationDown = `DROP TABLE users;`

func writeMigrationFiles(t *testing.T, migrationsDir string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(migrationsDir, 0755))

	testhelpers.WriteMigrationFile(t, filepath.Join(migrationsDir, "000001_create_users.sql"), usersMigrationUp, usersMigrationDown)
}

func seedDatabase(t *testing.T, dbPath string) {
	t.Helper()
	db, err := sql.Open("sqlite3", dbPath)
	require.NoError(t, err)
	defer db.Close()

	_, err = db.Exec(`INSERT INTO users (username, email) VALUES (?, ?)`, "admin", "admin@example.com")
	require.NoError(t, err)
}

func randomPort(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer listener.Close()

	addr, ok := listener.Addr().(*net.TCPAddr)
	require.True(t, ok)
	return strconv.Itoa(addr.Port)
}

func updateServerPort(t *testing.T, configPath, port string) {
	t.Helper()
	content, err := os.ReadFile(configPath)
	require.NoError(t, err)

	updated := strings.Replace(string(content), "port: 8000", "port: "+port, 1)
	require.NotEqual(t, string(content), updated)
	require.NoError(t, os.WriteFile(configPath, []byte(updated), 0644))
}

func updateMainForAdmin(projectDir string) error {
	mainPath := filepath.Join(projectDir, "cmd", "server", "main.go")
	mainContent := `package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/gosaz-dev/gosaz/admin"
	"github.com/gosaz-dev/gosaz/config"
	"github.com/gosaz-dev/gosaz/db"
	gosazlog "github.com/gosaz-dev/gosaz/log"
	"github.com/gosaz-dev/gosaz/server"
	stdlog "log"
)

func main() {
	cfg := config.NewConfig()
	settings := config.LoadSettings(cfg)

	logger, err := gosazlog.NewLogger(settings.App.Debug)
	if err != nil {
		stdlog.Fatal(err)
	}
	defer logger.Sync()

	database, err := db.NewDBFromConfig(cfg)
	if err != nil {
		stdlog.Fatal(err)
	}
	defer database.Close()

	// saz new sets server.stores: database, which needs the database.
	srv, err := server.NewServer(cfg, settings, logger, server.WithDatabase(database))
	if err != nil {
		stdlog.Fatal(err)
	}

	srv.RegisterRoutes(func(router *server.Router) {
		router.Get("/", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, "Welcome to example!")
		})

		if settings.Admin.Enabled {
			adminPath := strings.TrimRight(settings.Admin.Path, "/")
			site := admin.DefaultSite.WithUIConfig(admin.UIConfig{Prefix: adminPath})
			site.SetDB(database)
			if err := site.UseDatabaseStores(context.Background()); err != nil {
				stdlog.Fatal(err)
			}
			router.Mount(adminPath, site.Handler())
		}
	})

	fmt.Printf("Starting server on %s:%s\n", settings.Server.Host, settings.Server.Port)
	if err := srv.Start(); err != nil {
		stdlog.Fatal(err)
	}
}
`
	if err := os.WriteFile(mainPath, []byte(mainContent), 0644); err != nil {
		return err
	}
	cmd := exec.Command("go", "mod", "tidy")
	cmd.Dir = projectDir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("go mod tidy failed: %s: %w", string(out), err)
	}
	return nil
}

func startServer(t *testing.T, ctx context.Context, projectDir string) (*exec.Cmd, *bytes.Buffer) {
	t.Helper()
	// Build and run the binary instead of `go run`: signals sent to `go run`
	// do not reach the server it starts, which then outlives the test and
	// holds the output pipe open.
	build := exec.CommandContext(ctx, "go", "build", "-o", filepath.Join("bin", "server"), "./cmd/server")
	build.Dir = projectDir
	out, err := build.CombinedOutput()
	require.NoError(t, err, "go build ./cmd/server:\n%s", out)

	cmd := exec.CommandContext(ctx, filepath.Join(projectDir, "bin", "server"))
	cmd.Dir = projectDir
	cmd.WaitDelay = 10 * time.Second
	cmd.Env = append(os.Environ(),
		"GOSAZ_ADMIN_USERNAME=admin",
		"GOSAZ_ADMIN_PASSWORD=secret",
	)

	var logs bytes.Buffer
	cmd.Stdout = &logs
	cmd.Stderr = &logs

	require.NoError(t, cmd.Start())
	return cmd, &logs
}

func waitForHealthy(t *testing.T, port string) {
	t.Helper()
	url := fmt.Sprintf("http://127.0.0.1:%s/health", port)
	client := &http.Client{Timeout: 2 * time.Second}

	deadline := time.Now().Add(45 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := client.Get(url)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(500 * time.Millisecond)
	}

	require.Fail(t, "server did not become healthy")
}

func checkAdmin(t *testing.T, port string) {
	t.Helper()
	// First login to obtain an admin session token
	loginURL := fmt.Sprintf("http://127.0.0.1:%s/admin/api/login", port)
	loginBody := bytes.NewBufferString(`{"username":"admin","password":"secret"}`)
	loginResp, err := http.Post(loginURL, "application/json", loginBody)
	require.NoError(t, err)
	defer loginResp.Body.Close()
	require.Equal(t, http.StatusOK, loginResp.StatusCode)

	var loginPayload struct {
		Token string `json:"token"`
	}
	require.NoError(t, json.NewDecoder(loginResp.Body).Decode(&loginPayload))
	require.NotEmpty(t, loginPayload.Token)

	// Now check the protected admin config endpoint
	url := fmt.Sprintf("http://127.0.0.1:%s/admin/api/config", port)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+loginPayload.Token)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
}

func shutdownServer(t *testing.T, cmd *exec.Cmd, logs *bytes.Buffer) {
	t.Helper()
	if cmd.Process == nil {
		return
	}

	_ = cmd.Process.Signal(os.Interrupt)
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	// Only the goroutine calls Wait: a second concurrent Wait blocks forever
	// on the output-copying goroutines the first one already collected.
	// http.Server.Shutdown can take about 5s to close a connection that is
	// still new, so allow longer than that before killing.
	select {
	case <-time.After(15 * time.Second):
		t.Logf("server did not exit within 15s of SIGINT; killing it")
		_ = cmd.Process.Kill()
		<-done
	case err := <-done:
		if err != nil && logs != nil {
			t.Logf("server logs:\n%s", logs.String())
		}
	}
}
