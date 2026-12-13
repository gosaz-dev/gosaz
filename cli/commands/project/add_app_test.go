package project

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gosaz-dev/gosaz/cli/templates"
	"github.com/stretchr/testify/require"
)

func captureOutput(t *testing.T, fn func() error) (stdout, stderr string, err error) {
	t.Helper()

	origStdout, origStderr := os.Stdout, os.Stderr
	outR, outW, pipeErr := os.Pipe()
	require.NoError(t, pipeErr)
	errR, errW, pipeErr := os.Pipe()
	require.NoError(t, pipeErr)

	os.Stdout, os.Stderr = outW, errW
	t.Cleanup(func() {
		os.Stdout, os.Stderr = origStdout, origStderr
	})

	runErr := fn()

	_ = outW.Close()
	_ = errW.Close()
	os.Stdout, os.Stderr = origStdout, origStderr

	var outBuf, errBuf bytes.Buffer
	_, _ = io.Copy(&outBuf, outR)
	_, _ = io.Copy(&errBuf, errR)
	_ = outR.Close()
	_ = errR.Close()

	return outBuf.String(), errBuf.String(), runErr
}

func runGoInProject(t *testing.T, projectPath string, args ...string) {
	t.Helper()
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go toolchain not on PATH")
	}
	cmd := exec.Command(goBin, args...)
	cmd.Dir = projectPath
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod -buildvcs=false", "GOPROXY=off", "GOWORK=off")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "go %v failed:\n%s", args, out)
}

func setupBuildableProject(t *testing.T, moduleName string) string {
	t.Helper()
	root := repoRoot(t)
	goSum, err := os.ReadFile(filepath.Join(root, "go.sum"))
	require.NoError(t, err)

	projectPath := filepath.Join(t.TempDir(), moduleName)
	require.NoError(t, createProjectStructure(projectPath, moduleName, templates.TemplateSimple, "sqlite", false))
	require.NoError(t, os.WriteFile(filepath.Join(projectPath, "go.sum"), goSum, 0o644))
	runGoInProject(t, projectPath, "mod", "edit", "-replace", "github.com/gosaz-dev/gosaz="+root)
	return projectPath
}

func TestAddAppExampleGeneratesCodeAndBuildsImmediately(t *testing.T) {
	projectPath := filepath.Join(t.TempDir(), "buildcheck")
	if testing.Short() {
		require.NoError(t, createProjectStructure(projectPath, "buildcheck", templates.TemplateSimple, "sqlite", false))
	} else {
		projectPath = setupBuildableProject(t, "buildcheck")
	}

	originalWD, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Chdir(originalWD) })
	require.NoError(t, os.Chdir(projectPath))

	stdout, _, err := captureOutput(t, func() error {
		return NewAddAppCommand().Execute(addAppCommandContext(t, true), []string{"blog"})
	})
	require.NoError(t, err)

	genPath := filepath.Join(projectPath, "app", "blog", "gen.go")
	genBytes, err := os.ReadFile(genPath)
	require.NoError(t, err, "expected gen.go to be generated immediately")
	require.Contains(t, string(genBytes), "type ExampleGenerated struct")

	apiPath := filepath.Join(projectPath, "app", "blog", "api.go")
	apiBytes, err := os.ReadFile(apiPath)
	require.NoError(t, err, "expected api.go to be generated immediately")
	require.Contains(t, string(apiBytes), `apiRouter.Register("blog-examples", NewExampleViewSet())`)

	routesPath := filepath.Join(projectPath, "app", "routes_gen.go")
	routesBytes, err := os.ReadFile(routesPath)
	require.NoError(t, err, "expected app/routes_gen.go to be synced")
	require.Contains(t, string(routesBytes), `"buildcheck/app/blog"`)
	require.Contains(t, string(routesBytes), "blog.RegisterAPIRoutes(router)")

	require.Contains(t, stdout, "Files: models.go, admin.go, api.go, gen.go")
	wantNextSteps := strings.Join([]string{
		"Next steps:",
		"  1. Run: saz makemigrations",
		"  2. Run: saz migrate up",
	}, "\n")
	require.Contains(t, stdout, wantNextSteps)
	require.NotContains(t, stdout, "saz generate")

	if !testing.Short() {
		runGoInProject(t, projectPath, "build", "./...")
		runGoInProject(t, projectPath, "vet", "./...")
	}
}

func TestAddAppExampleCoexistsAcrossApps(t *testing.T) {
	projectPath := filepath.Join(t.TempDir(), "coexist")
	if testing.Short() {
		require.NoError(t, createProjectStructure(projectPath, "coexist", templates.TemplateSimple, "sqlite", false))
	} else {
		projectPath = setupBuildableProject(t, "coexist")
	}

	originalWD, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Chdir(originalWD) })
	require.NoError(t, os.Chdir(projectPath))

	for _, appName := range []string{"blog", "shop"} {
		require.NoError(t, NewAddAppCommand().Execute(addAppCommandContext(t, true), []string{appName}))
	}

	blogModels, err := os.ReadFile(filepath.Join(projectPath, "app", "blog", "models.go"))
	require.NoError(t, err)
	shopModels, err := os.ReadFile(filepath.Join(projectPath, "app", "shop", "models.go"))
	require.NoError(t, err)

	require.Contains(t, string(blogModels), `TableName:         "blog_examples"`)
	require.Contains(t, string(blogModels), `VerboseName:       "Example"`)
	require.Contains(t, string(blogModels), `VerboseNamePlural: "Examples"`)
	require.Contains(t, string(shopModels), `TableName:         "shop_examples"`)
	require.Contains(t, string(shopModels), `VerboseName:       "Example"`)
	require.Contains(t, string(shopModels), `VerboseNamePlural: "Examples"`)

	if !testing.Short() {
		coexistTest := `package main

import (
	"testing"

	_ "coexist/app/blog"
	_ "coexist/app/shop"
)

func TestExampleAppsRegisterWithoutCollision(t *testing.T) {}
`
		require.NoError(t, os.WriteFile(filepath.Join(projectPath, "cmd", "server", "coexist_test.go"), []byte(coexistTest), 0o600))
		runGoInProject(t, projectPath, "test", "./...")
	}
}

func TestAddAppBlankNextSteps(t *testing.T) {
	projectPath := filepath.Join(t.TempDir(), "blankapp")
	require.NoError(t, createProjectStructure(projectPath, "blankapp", templates.TemplateSimple, "sqlite", false))

	originalWD, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Chdir(originalWD) })
	require.NoError(t, os.Chdir(projectPath))

	stdout, _, err := captureOutput(t, func() error {
		return NewAddAppCommand().Execute(addAppCommandContext(t, false), []string{"catalog"})
	})
	require.NoError(t, err)

	require.Contains(t, stdout, "Files: models.go, admin.go\n")
	wantNextSteps := strings.Join([]string{
		"Next steps:",
		"  1. Add a model: saz add model <Name> --app catalog --field name:string:required",
		"  2. Run: saz generate, then saz makemigrations",
	}, "\n")
	require.Contains(t, stdout, wantNextSteps)
}

func TestAddAppExampleGenerateFailureKeepsAppAndWarns(t *testing.T) {
	projectPath := filepath.Join(t.TempDir(), "genfail")
	require.NoError(t, createProjectStructure(projectPath, "genfail", templates.TemplateSimple, "sqlite", false))

	originalWD, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Chdir(originalWD) })
	require.NoError(t, os.Chdir(projectPath))

	sentinel := errors.New("boom")
	origGenerate := runAppGenerate
	runAppGenerate = func(string) error { return sentinel }
	t.Cleanup(func() { runAppGenerate = origGenerate })

	_, stderr, err := captureOutput(t, func() error {
		return NewAddAppCommand().Execute(addAppCommandContext(t, true), []string{"blog"})
	})
	require.Error(t, err)
	require.ErrorIs(t, err, sentinel)
	require.Contains(t, err.Error(), "generate code for app blog")

	appPath := filepath.Join(projectPath, "app", "blog")
	_, statErr := os.Stat(filepath.Join(appPath, "models.go"))
	require.NoError(t, statErr, "models.go should remain after generation failure")
	_, statErr = os.Stat(filepath.Join(appPath, "admin.go"))
	require.NoError(t, statErr, "admin.go should remain after generation failure")

	require.Contains(t, stderr, "warning: code generation failed: boom")
	require.Contains(t, stderr, "saz generate blog")
}
