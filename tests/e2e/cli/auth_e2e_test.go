package cli

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/gosaz-dev/gosaz/tests/testhelpers"
)

// TestAuthEndToEndAdminLogin exercises the full new -> tidy -> auth -> build ->
// (makemigrations) -> migrate up -> createsuperuser -> server -> POST /admin/api/login
// flow in both default and --custom modes on SQLite.
func TestAuthEndToEndAdminLogin(t *testing.T) {
	for _, tc := range []struct {
		name   string
		custom bool
	}{
		{name: "default", custom: false},
		{name: "custom", custom: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
			defer cancel()

			workdir, cleanup := testhelpers.TempWorkdir(t, "gosaz-e2e-auth-"+tc.name+"-")
			defer cleanup()

			projectDir := filepath.Join(workdir, "authdemo")
			stdout, stderr, err := testhelpers.RunCLI(ctx, workdir, nil, []string{
				"new", "authdemo",
				"--path", projectDir,
				"--template", "simple",
				"--database", "sqlite",
				"--docker=false",
				"--skip-tidy",
			}, 30*time.Second)
			require.NoError(t, err, "saz new failed:\nstdout: %s\nstderr: %s", stdout, stderr)

			require.NoError(t, patchGeneratedProject(projectDir))

			authArgs := []string{"auth"}
			if tc.custom {
				authArgs = append(authArgs, "--custom")
			}
			stdout, stderr, err = testhelpers.RunCLI(ctx, projectDir, nil, authArgs, 30*time.Second)
			require.NoError(t, err, "saz %v failed:\nstdout: %s\nstderr: %s", authArgs, stdout, stderr)

			// Re-run go mod tidy after auth adds identity/useradmin imports.
			tidy := exec.CommandContext(ctx, "go", "mod", "tidy")
			tidy.Dir = projectDir
			if out, err := tidy.CombinedOutput(); err != nil {
				require.NoError(t, err, "go mod tidy after saz auth failed:\n%s", out)
			}

			// The project must compile right after `saz auth` / `saz auth --custom`.
			binPath := filepath.Join(projectDir, "bin", "server")
			build := exec.CommandContext(ctx, "go", "build", "-o", binPath, "./cmd/server")
			build.Dir = projectDir
			if out, err := build.CombinedOutput(); err != nil {
				require.NoError(t, err, "go build ./cmd/server failed:\n%s", out)
			}

			if tc.custom {
				stdout, stderr, err = testhelpers.RunCLI(ctx, projectDir, nil, []string{"makemigrations"}, 30*time.Second)
				require.NoError(t, err, "saz makemigrations failed:\nstdout: %s\nstderr: %s", stdout, stderr)

				entries, err := os.ReadDir(filepath.Join(projectDir, "migrations"))
				require.NoError(t, err)
				var sqlContent string
				for _, e := range entries {
					if strings.HasSuffix(e.Name(), ".sql") {
						b, err := os.ReadFile(filepath.Join(projectDir, "migrations", e.Name()))
						require.NoError(t, err)
						sqlContent += string(b)
					}
				}
				require.Contains(t, strings.ToUpper(sqlContent), "ALTER TABLE")
				require.Contains(t, strings.ToLower(sqlContent), "display_name")
				require.NotContains(t, strings.ToUpper(sqlContent), "CREATE TABLE USERS")
			}

			stdout, stderr, err = testhelpers.RunCLI(ctx, projectDir, nil, []string{"migrate", "up"}, 30*time.Second)
			require.NoError(t, err, "saz migrate up failed:\nstdout: %s\nstderr: %s", stdout, stderr)

			// Create a superuser via `saz createsuperuser` reading stdin.
			cliPath, err := testhelpers.SazBinary()
			require.NoError(t, err)
			createCmd := exec.CommandContext(ctx, cliPath, "createsuperuser")
			createCmd.Dir = projectDir
			createCmd.Stdin = strings.NewReader("owner\nowner@example.invalid\nStrongPass123!\nStrongPass123!\n")
			if out, err := createCmd.CombinedOutput(); err != nil {
				require.NoError(t, err, "saz createsuperuser failed:\n%s", out)
			}

			if tc.custom {
				// Confirm the extra column exists on the migrated users table.
				dbConn, err := sql.Open("sqlite3", filepath.Join(projectDir, "gosaz.db"))
				require.NoError(t, err)
				defer dbConn.Close()
				var displayName sql.NullString
				require.NoError(t, dbConn.QueryRow(`SELECT display_name FROM users WHERE username = ?`, "owner").Scan(&displayName))
			}

			port := randomPort(t)
			updateServerPort(t, filepath.Join(projectDir, "config", "config.yaml"), port)

			// Start the compiled server WITHOUT env bootstrap admin credentials so
			// login must authenticate against the database superuser.
			serverCmd := exec.CommandContext(ctx, binPath)
			serverCmd.Dir = projectDir
			serverCmd.WaitDelay = 10 * time.Second
			serverCmd.Env = stripAdminEnv(os.Environ())
			var serverLogs bytes.Buffer
			serverCmd.Stdout = &serverLogs
			serverCmd.Stderr = &serverLogs
			require.NoError(t, serverCmd.Start())
			t.Cleanup(func() {
				shutdownServer(t, serverCmd, &serverLogs)
			})
			waitForHealthy(t, port)

			adminClient := &journeyClient{
				t:          t,
				base:       fmt.Sprintf("http://127.0.0.1:%s/admin/api", port),
				authScheme: "Bearer",
			}

			// Wrong password is rejected.
			status, body := adminClient.do(http.MethodPost, "/login", "", map[string]any{
				"username": "owner",
				"password": "WrongPassword123!",
			})
			require.Equal(t, http.StatusUnauthorized, status, "wrong password response: %v", body)

			// Superuser created by `saz createsuperuser` logs in with 200 OK.
			status, body = adminClient.do(http.MethodPost, "/login", "", map[string]any{
				"username": "owner",
				"password": "StrongPass123!",
			})
			require.Equal(t, http.StatusOK, status, "admin login failed: %v\nserver logs:\n%s", body, serverLogs.String())
			token, ok := body["token"].(string)
			require.True(t, ok && token != "", "admin login returned no token: %v", body)

			// Registered UserAdmin serves the users list without leaking password hashes.
			status, body = adminClient.do(http.MethodGet, "/users/", token, nil)
			require.Equal(t, http.StatusOK, status, "admin users list failed: %v", body)
			assert.EqualValues(t, 1, body["count"])
			rawList := fmt.Sprintf("%v", body)
			assert.Contains(t, rawList, "owner")
			assert.NotContains(t, rawList, "$2a$")
		})
	}
}

func stripAdminEnv(env []string) []string {
	out := make([]string, 0, len(env))
	for _, kv := range env {
		if strings.HasPrefix(kv, "GOSAZ_ADMIN_USERNAME=") || strings.HasPrefix(kv, "GOSAZ_ADMIN_PASSWORD=") {
			continue
		}
		out = append(out, kv)
	}
	return out
}
