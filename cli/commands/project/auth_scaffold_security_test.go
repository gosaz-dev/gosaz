package project

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/gosaz-dev/gosaz/cli/templates"
	"github.com/stretchr/testify/require"
)

func TestAuthScaffoldBuildsAsExternalModule(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping external scaffold build in short mode")
	}

	gosazPath, err := filepath.Abs("../../..")
	require.NoError(t, err)

	for _, tc := range []struct {
		name   string
		custom bool
	}{
		{name: "default", custom: false},
		{name: "custom", custom: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			projectPath := filepath.Join(t.TempDir(), "authbuild")
			require.NoError(t, createProjectStructure(projectPath, "example.com/authbuild", templates.TemplateSimple, "sqlite", false))

			goModPath := filepath.Join(projectPath, "go.mod")
			goModBytes, err := os.ReadFile(goModPath)
			require.NoError(t, err)
			goMod := string(goModBytes) + "\nreplace github.com/gosaz-dev/gosaz => " + gosazPath + "\n"
			require.NoError(t, os.WriteFile(goModPath, []byte(goMod), 0600))

			originalWD, err := os.Getwd()
			require.NoError(t, err)
			t.Cleanup(func() { _ = os.Chdir(originalWD) })
			require.NoError(t, os.Chdir(projectPath))

			require.NoError(t, runAuthCommand(t, tc.custom))

			cmd := exec.Command("go", "build", "-mod=mod", "./...")
			cmd.Dir = projectPath
			output, err := cmd.CombinedOutput()
			require.NoError(t, err, "saz auth (%s) project did not build:\n%s", tc.name, output)
		})
	}
}
