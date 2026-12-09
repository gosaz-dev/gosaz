package project

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/stretchr/testify/require"
)

// TestMain stubs dependency resolution so unit tests never reach the network.
// Individual tests replace runGoModTidy to observe the call or fail it.
func TestMain(m *testing.M) {
	runGoModTidy = func(context.Context, string) error { return nil }
	os.Exit(m.Run())
}

// stubGoModTidy replaces the tidy hook for one test and restores it afterwards.
func stubGoModTidy(t *testing.T, stub func(context.Context, string) error) {
	t.Helper()
	old := runGoModTidy
	runGoModTidy = stub
	t.Cleanup(func() { runGoModTidy = old })
}

func TestNewRunsGoModTidyInProjectDir(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sample")
	called := false
	var gotDir string
	stubGoModTidy(t, func(_ context.Context, dir string) error {
		called = true
		gotDir = dir
		return nil
	})

	scaffoldRun(t, NewNewCommand(), []string{
		"--path", path, "--template", "simple", "--database", "sqlite", "--docker=false",
	}, "sample")

	require.True(t, called, "saz new must run go mod tidy")
	require.Equal(t, path, gotDir)

	// The normal next steps do not repeat tidy and name the initial migration.
	out := scaffoldRun(t, NewNewCommand(), []string{
		"--path", filepath.Join(t.TempDir(), "sample2"), "--template", "simple", "--database", "sqlite", "--docker=false",
	}, "sample2")
	require.NotContains(t, out, "go mod tidy")
	require.Contains(t, out, "saz makemigrations")
	require.NotContains(t, out, "--auto")
}

func TestNewSkipTidyDoesNotRunGoModTidy(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sample")
	called := false
	stubGoModTidy(t, func(context.Context, string) error {
		called = true
		return nil
	})

	out := scaffoldRun(t, NewNewCommand(), []string{
		"--path", path, "--template", "simple", "--database", "sqlite", "--docker=false", "--skip-tidy",
	}, "sample")

	require.False(t, called, "--skip-tidy must not run go mod tidy")
	require.Contains(t, out, "go mod tidy")
	require.Contains(t, out, "saz makemigrations")
	require.NotContains(t, out, "--auto")

	// Skipped tidy is the first step after cd.
	cd := strings.Index(out, "cd "+path)
	tidy := strings.Index(out, "go mod tidy")
	generate := strings.Index(out, "saz generate")
	require.GreaterOrEqual(t, cd, 0)
	require.Greater(t, tidy, cd)
	require.Greater(t, generate, tidy)
}

func TestNewTidyFailureKeepsProjectAndReturnsError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sample")
	stubGoModTidy(t, func(context.Context, string) error {
		return errors.New("missing go.sum entry; to add it run go mod tidy")
	})

	cmd := NewNewCommand().Definition()
	require.NoError(t, cmd.ParseFlags([]string{
		"--path", path, "--template", "simple", "--database", "sqlite", "--docker=false",
	}))

	r, w, err := os.Pipe()
	require.NoError(t, err)
	oldStderr := os.Stderr
	os.Stderr = w
	runErr := NewNewCommand().Execute(&core.Context{Cmd: cmd}, []string{"sample"})
	w.Close()
	os.Stderr = oldStderr
	stderr, readErr := io.ReadAll(r)
	r.Close()
	require.NoError(t, readErr)

	require.Error(t, runErr)
	require.Contains(t, runErr.Error(), "dependencies could not be resolved")
	require.Contains(t, string(stderr), "missing go.sum entry")
	require.Contains(t, string(stderr), "cd "+path+" && go mod tidy")

	// A failed tidy leaves the project in place for the user to fix.
	require.DirExists(t, path)
	require.FileExists(t, filepath.Join(path, "go.mod"))
}
