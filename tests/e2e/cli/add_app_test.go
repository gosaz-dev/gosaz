package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/gosaz-dev/gosaz/tests/testhelpers"
)

func TestCLIAddModelCompiles(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	workdir := t.TempDir()
	projectDir := filepath.Join(workdir, "todo")
	stdout, _, err := testhelpers.RunCLI(ctx, workdir, nil, []string{
		"new", "todo", "--path", projectDir, "--template", "simple", "--database", "sqlite", "--docker=false", "--skip-tidy",
	}, 30*time.Second)
	require.NoError(t, err, "saz new output: %s", stdout)

	for _, args := range [][]string{
		{"add", "app", "tasks"},
		{"add", "model", "Task", "--app", "tasks", "--field", "title:string:required", "--field", "due_on:time"},
		{"generate", "--models", "./app/tasks", "--output", "./app/tasks"},
	} {
		stdout, _, err := testhelpers.RunCLI(ctx, projectDir, nil, args, 60*time.Second)
		require.NoError(t, err, "saz %v: %s", args, stdout)
	}

	check := "package tasks\n\nvar _ = Task{}.Title\nvar _ = Task{}.DueOn\nvar _ = TaskObjects\n"
	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "app", "tasks", "fields_check.go"), []byte(check), 0600))
	require.NoError(t, patchGeneratedProject(projectDir))
	cmd := exec.CommandContext(ctx, "go", "build", "./...")
	cmd.Dir = projectDir
	cmd.Env = append(os.Environ(), "GOFLAGS=-buildvcs=false")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "go build ./...: %s", out)
}

// TestCLIAddAppExampleCompiles follows the quickstart: the example model that
// `saz add app --example` writes, and the code `saz generate` writes for
// it, must compile against the framework.
func TestCLIAddAppExampleCompiles(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	workdir, cleanup := testhelpers.TempWorkdir(t, "gosaz-e2e-add-app-")
	defer cleanup()

	projectDir := filepath.Join(workdir, "myapp")
	stdout, _, err := testhelpers.RunCLI(ctx, workdir, nil, []string{
		"new", "myapp",
		"--path", projectDir,
		"--template", "simple",
		"--database", "sqlite",
		"--docker=false",
		"--skip-tidy",
	}, 30*time.Second)
	require.NoError(t, err, "saz new output: %s", stdout)
	require.NoError(t, patchGeneratedProject(projectDir))

	stdout, _, err = testhelpers.RunCLI(ctx, projectDir, nil, []string{"add", "app", "blog", "--example"}, 30*time.Second)
	require.NoError(t, err, "saz add app output: %s", stdout)

	stdout, _, err = testhelpers.RunCLI(ctx, projectDir, nil, []string{
		"generate", "--models", "./app/blog", "--output", "./app/blog",
	}, 60*time.Second)
	require.NoError(t, err, "saz generate output: %s", stdout)

	main, err := os.ReadFile(filepath.Join(projectDir, "cmd", "server", "main.go"))
	require.NoError(t, err)
	require.Contains(t, string(main), `_ "myapp/app/blog"`)

	// The model the ORM and the admin work with must carry the generated
	// columns, not only the schema methods.
	check := "package blog\n\nvar _ = Example{}.Name\nvar _ = Example{}.IsActive\nvar _ = ExampleObjects\n"
	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "app", "blog", "example_fields_check.go"), []byte(check), 0o644))

	// The app package is new since patchGeneratedProject ran, so tidy again
	// before building the complete project, including cmd/server.
	for _, args := range [][]string{{"mod", "tidy"}, {"build", "./..."}} {
		cmd := exec.CommandContext(ctx, "go", args...)
		cmd.Dir = projectDir
		cmd.Env = append(os.Environ(), "GOFLAGS=-buildvcs=false")
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "go %v: %s", args, out)
	}

	stdout, _, err = testhelpers.RunCLI(ctx, projectDir, nil, []string{
		"makemigrations", "initial", "--auto", "--models", "./app/blog",
	}, 60*time.Second)
	require.NoError(t, err, "saz makemigrations output: %s", stdout)
	stdout, _, err = testhelpers.RunCLI(ctx, projectDir, nil, []string{"migrate", "up"}, 60*time.Second)
	require.NoError(t, err, "saz migrate up output: %s", stdout)

	port := randomPort(t)
	updateServerPort(t, filepath.Join(projectDir, "config", "config.yaml"), port)
	server, logs := startServer(t, ctx, projectDir)
	t.Cleanup(func() { shutdownServer(t, server, logs) })
	waitForHealthy(t, port)

	admin := &journeyClient{t: t, base: "http://127.0.0.1:" + port + "/admin/api", authScheme: "Bearer"}
	status, body := admin.do("POST", "/login", "", map[string]any{"username": "admin", "password": "secret"})
	require.Equal(t, 200, status, "admin login: %v", body)
	token, ok := body["token"].(string)
	require.True(t, ok && token != "", "admin login returned no token: %v", body)
	status, body = admin.do("GET", "/meta", token, nil)
	require.Equal(t, 200, status, "admin metadata: %v", body)
	models, ok := body["models"].([]any)
	require.True(t, ok, "admin metadata has no models: %v", body)
	for _, raw := range models {
		model, ok := raw.(map[string]any)
		if ok && model["name"] == "examples" {
			return
		}
	}
	require.Fail(t, "example model is absent from /admin/api/meta", "models: %s", strings.TrimSpace(fmt.Sprint(models)))
}
