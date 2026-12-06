package project

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/gosaz-dev/gosaz/cli/commands/generation"
	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/stretchr/testify/require"
)

// countUserObjectsDecls counts top-level `UserObjects` var declarations in dir.
func countUserObjectsDecls(t *testing.T, dir string) int {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	count := 0
	fset := token.NewFileSet()
	for _, entry := range entries {
		if entry.IsDir() || len(entry.Name()) < 4 || entry.Name()[len(entry.Name())-3:] != ".go" {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, entry.Name()), nil, 0)
		require.NoError(t, err)
		for _, decl := range f.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.VAR {
				continue
			}
			for _, spec := range gen.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for _, name := range vs.Names {
					if name.Name == "UserObjects" {
						count++
					}
				}
			}
		}
	}
	return count
}

// TestAuthScaffoldGenerateProducesCompilablePackage ensures the documented
// workflow `saz auth` + `saz generate --models app --output app` leaves a
// compilable package with exactly one UserObjects declaration owned by the
// generated code.
func TestAuthScaffoldGenerateProducesCompilablePackage(t *testing.T) {
	gosazPath, err := filepath.Abs("../../..")
	require.NoError(t, err)
	projectPath := t.TempDir()
	require.NoError(t, os.WriteFile(
		filepath.Join(projectPath, "go.mod"),
		[]byte("module example.com/authregen\n\ngo 1.23\n\nrequire github.com/gosaz-dev/gosaz v0.0.0\n\nreplace github.com/gosaz-dev/gosaz => "+gosazPath+"\n"),
		0644,
	))

	originalWD, err := os.Getwd()
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.Chdir(originalWD) })
	require.NoError(t, os.Chdir(projectPath))
	require.NoError(t, NewAuthCommand().Execute(&core.Context{}, nil))

	appPath := filepath.Join(projectPath, "app", "auth")
	command := generation.NewGenerateCommand().Definition()
	require.NoError(t, command.Flags().Set("models", "app"))
	require.NoError(t, command.Flags().Set("output", "app"))
	require.NoError(t, command.Flags().Set("api", "true"))
	require.NoError(t, command.Flags().Set("strict", "true"))
	require.NoError(t, generation.NewGenerateCommand().Execute(&core.Context{Cmd: command}, nil))

	require.Equal(t, 1, countUserObjectsDecls(t, appPath),
		"expected exactly one UserObjects declaration after generation")
	require.NoFileExists(t, filepath.Join(appPath, "api_gen.go"))
	apiSource, err := os.ReadFile(filepath.Join(appPath, "api.go"))
	require.NoError(t, err)
	require.Contains(t, string(apiSource), "func RegisterAuthAPI(")

	cmd := exec.Command("go", "build", "-mod=mod", "./...")
	cmd.Dir = projectPath
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "scaffolded auth app does not compile after generation:\n%s", output)
}
