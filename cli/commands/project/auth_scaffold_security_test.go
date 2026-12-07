package project

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/gosaz-dev/gosaz/cli/core"
	codegen "github.com/gosaz-dev/gosaz/codegen"
	"github.com/stretchr/testify/require"
)

func TestAuthScaffoldBuildsAsExternalModule(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping external scaffold build in short mode")
	}

	gosazPath, err := filepath.Abs("../../..")
	require.NoError(t, err)
	projectPath := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(projectPath, "go.mod"), []byte("module example.com/authscaffold\n\ngo 1.23\n\nrequire github.com/gosaz-dev/gosaz v0.0.0\n\nreplace github.com/gosaz-dev/gosaz => "+gosazPath+"\n"), 0644))

	originalWD, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Chdir(originalWD) })
	require.NoError(t, os.Chdir(projectPath))
	require.NoError(t, NewAuthCommand().Execute(&core.Context{}, nil))

	// UserObjects is owned by the generated code, so generation must run
	// before the scaffold compiles.
	appPath := filepath.Join(projectPath, "app", "auth")
	require.NoError(t, codegen.NewGenerator(appPath, appPath).Generate())

	cmd := exec.Command("go", "build", "-mod=mod", "./...")
	cmd.Dir = projectPath
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "generated auth scaffold did not build:\n%s", output)
}

func TestWireAuthAPIUsesDatabaseAndConfiguredSigningKey(t *testing.T) {
	projectPath := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(projectPath, "go.mod"), []byte("module example.com/project\n\ngo 1.23\n"), 0644))
	mainCode := `package main

import (
	stdlog "log"
	"github.com/gosaz-dev/gosaz/server"
)

func configure() {
	srv.RegisterRoutes(func(router *server.Router) {
		if settings.Admin.Enabled {
			router.Mount(settings.Admin.Path, adminSite.Handler())
		}
	})
}
`
	mainPath := serverMainPath(projectPath)
	require.NoError(t, os.MkdirAll(filepath.Dir(mainPath), 0755))
	require.NoError(t, os.WriteFile(mainPath, []byte(mainCode), 0644))

	require.NoError(t, wireAuthAPI(projectPath))
	updated, err := os.ReadFile(mainPath)
	require.NoError(t, err)
	content := string(updated)
	require.Contains(t, content, `"example.com/project/app/auth"`)
	require.NotContains(t, content, ".SetDB(")
	require.Contains(t, content, "auth.RegisterAuthAPIWithSecuritySettings(router, settings.Security)")
}
