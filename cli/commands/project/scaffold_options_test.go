package project

import (
	"bytes"
	"go/format"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/spf13/cobra"
)

func scaffoldProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/sample\n\ngo 1.26\n"), 0600); err != nil {
		t.Fatal(err)
	}
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(old) })
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	return root
}

func scaffoldRun(t *testing.T, c interface {
	Definition() *cobra.Command
	Execute(*core.Context, []string) error
}, flags []string, args ...string) string {
	t.Helper()
	cmd := c.Definition()
	if err := cmd.ParseFlags(flags); err != nil {
		t.Fatal(err)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	runErr := c.Execute(&core.Context{Cmd: cmd}, args)
	w.Close()
	os.Stdout = old
	out, readErr := io.ReadAll(r)
	r.Close()
	if readErr != nil {
		t.Fatal(readErr)
	}
	if runErr != nil {
		t.Fatalf("command failed: %v; output: %s", runErr, out)
	}
	return string(out)
}

func scaffoldApp(t *testing.T) string {
	t.Helper()
	root := scaffoldProject(t)
	scaffoldRun(t, NewAddAppCommand(), nil, "blog")
	return root
}

func readScaffold(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestAddAppCreatesSourceFiles(t *testing.T) {
	root := scaffoldApp(t)
	for _, name := range []string{"models.go", "admin.go"} {
		if _, err := os.Stat(filepath.Join(root, "app", "blog", name)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "app", "blog", "api.go")); !os.IsNotExist(err) {
		t.Fatalf("expected add app not to create stub api.go, got err=%v", err)
	}
}

func TestAddAppCreatesSourceFilesWithPrivatePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not preserve Unix file permissions")
	}

	root := scaffoldApp(t)
	for _, name := range []string{"models.go", "admin.go"} {
		info, err := os.Stat(filepath.Join(root, "app", "blog", name))
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != 0600 {
			t.Errorf("%s mode = %04o, want 0600", name, got)
		}
	}
}

func TestAddAppExampleIncludesModel(t *testing.T) {
	root := scaffoldProject(t)
	scaffoldRun(t, NewAddAppCommand(), []string{"--example"}, "blog")
	if !strings.Contains(readScaffold(t, filepath.Join(root, "app", "blog", "models.go")), "type Example struct") {
		t.Fatal("example model missing")
	}
}

func TestAddGroupsScaffoldingCommands(t *testing.T) {
	group := NewAddGroup()
	if group.Definition().Use != "add" {
		t.Fatal("wrong group")
	}
	want := map[string]bool{"app": false, "model": false}
	for _, command := range group.Commands() {
		name := strings.Fields(command.Definition().Use)[0]
		if _, ok := want[name]; !ok {
			t.Fatalf("unexpected command %s", name)
		}
		want[name] = true
	}
	for name, found := range want {
		if !found {
			t.Fatalf("missing %s", name)
		}
	}
}

func TestNewUsesSelectedProjectLocation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chosen")
	scaffoldRun(t, NewNewCommand(), []string{"--path", path, "--template", "simple", "--database", "sqlite", "--docker=false"}, "sample")
	if _, err := os.Stat(filepath.Join(path, "go.mod")); err != nil {
		t.Fatal(err)
	}
}

func TestAddModelSelectsAppInPreview(t *testing.T) {
	scaffoldApp(t)
	out := scaffoldRun(t, NewAddModelCommand(), []string{"--app", "blog", "--field", "title:string:required", "--dry-run"}, "Post")
	if !strings.Contains(out, "model Post in app blog") {
		t.Fatal(out)
	}
}

func TestAddModelSelectsTableNameInPreview(t *testing.T) {
	scaffoldApp(t)
	out := scaffoldRun(t, NewAddModelCommand(), []string{"--app", "blog", "--table", "articles", "--field", "title:string:required", "--dry-run"}, "Post")
	if !strings.Contains(out, "Table name: articles") {
		t.Fatal(out)
	}
}

func TestAddModelDryRunPreviewsWithoutWriting(t *testing.T) {
	root := scaffoldApp(t)
	path := filepath.Join(root, "app", "blog", "models.go")
	before := readScaffold(t, path)
	out := scaffoldRun(t, NewAddModelCommand(), []string{"--app", "blog", "--field", "title:string:required", "--dry-run"}, "Post")
	if !strings.Contains(out, "would create model") || readScaffold(t, path) != before {
		t.Fatal("preview missing or model written")
	}
}

func TestScaffoldedGoFilesAreGofmtClean(t *testing.T) {
	root := scaffoldProject(t)
	scaffoldRun(t, NewAddAppCommand(), []string{"--example"}, "blog")
	scaffoldRun(t, NewAddModelCommand(), []string{"--app", "blog", "--field", "title:string:required"}, "Post")

	for _, name := range []string{"models.go", "admin.go"} {
		path := filepath.Join(root, "app", "blog", name)
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		want, err := format.Source(got)
		if err != nil {
			t.Fatalf("format %s: %v\n%s", name, err, got)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s is not gofmt-formatted:\ngot:\n%s\nwant:\n%s", name, got, want)
		}
	}
}
