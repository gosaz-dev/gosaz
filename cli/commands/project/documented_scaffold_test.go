package project

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/gosaz-dev/gosaz/config"
	"github.com/spf13/viper"
)

func newDocumentedProjectWithTemplate(t *testing.T, template string, docker bool) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sample")
	cmd := NewNewCommand().Definition()
	for name, value := range map[string]string{"path": path, "template": template, "database": "sqlite", "docker": map[bool]string{true: "true", false: "false"}[docker]} {
		if err := cmd.Flags().Set(name, value); err != nil {
			t.Fatal(err)
		}
	}
	if err := NewNewCommand().Execute(&core.Context{Cmd: cmd}, []string{"sample"}); err != nil {
		t.Fatal(err)
	}
	return path
}

func newDocumentedProject(t *testing.T, docker bool) string {
	t.Helper()
	return newDocumentedProjectWithTemplate(t, "simple", docker)
}

// Explicit flags create a SQLite simple project without Docker files.
func TestNewSQLiteSimpleProjectWithoutDocker(t *testing.T) {
	path := newDocumentedProject(t, false)
	if _, err := os.Stat(filepath.Join(path, "go.mod")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(path, ".gosaz")); !os.IsNotExist(err) {
		t.Fatalf("unexpected .gosaz directory: %v", err)
	}
	if _, err := os.Stat(filepath.Join(path, "Dockerfile")); !os.IsNotExist(err) {
		t.Fatalf("unexpected Dockerfile: %v", err)
	}
	v := viper.New()
	v.SetConfigFile(filepath.Join(path, "config", "config.yaml"))
	if err := v.ReadInConfig(); err != nil {
		t.Fatal(err)
	}
	if got := v.GetString("database.driver"); got != "sqlite3" {
		t.Fatalf("driver = %q", got)
	}
}

func TestNewProjectUsesPrivateConfigPermissions(t *testing.T) {
	path := newDocumentedProject(t, false)

	if _, err := os.Stat(filepath.Join(path, ".gosaz")); !os.IsNotExist(err) {
		t.Fatalf("unexpected .gosaz directory: %v", err)
	}

	configInfo, err := os.Stat(filepath.Join(path, "config", "config.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if got := configInfo.Mode().Perm(); got != 0600 {
		t.Fatalf("config/config.yaml mode = %04o, want 0600", got)
	}
}

func TestNewProjectGeneratedDirectoriesAreUsed(t *testing.T) {
	for _, tpl := range []string{"simple", "advanced"} {
		t.Run(tpl, func(t *testing.T) {
			path := newDocumentedProjectWithTemplate(t, tpl, false)

			for _, removed := range []string{"templates", "domain", "infra", "pkg", ".gosaz"} {
				if _, err := os.Stat(filepath.Join(path, removed)); !os.IsNotExist(err) {
					t.Fatalf("unexpected %s in %s template: %v", removed, tpl, err)
				}
			}

			gitkeepInfo, err := os.Stat(filepath.Join(path, "static", ".gitkeep"))
			if err != nil {
				t.Fatalf("missing static/.gitkeep: %v", err)
			}
			if gitkeepInfo.IsDir() {
				t.Fatalf("static/.gitkeep is a directory, want file")
			}

			var dirs []string
			dirHasFile := map[string]bool{}
			err = filepath.WalkDir(path, func(p string, d fs.DirEntry, walkErr error) error {
				if walkErr != nil {
					return walkErr
				}
				if d.IsDir() {
					dirs = append(dirs, p)
					return nil
				}
				for cur := filepath.Dir(p); ; cur = filepath.Dir(cur) {
					dirHasFile[cur] = true
					if cur == path {
						break
					}
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, dir := range dirs {
				if !dirHasFile[dir] {
					rel, _ := filepath.Rel(path, dir)
					t.Errorf("generated directory %q contains no files", rel)
				}
			}

			rawConfig, err := os.ReadFile(filepath.Join(path, "config", "config.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(rawConfig), "static_files_path: ./static") {
				t.Fatalf("config/config.yaml missing static_files_path: ./static:\n%s", rawConfig)
			}

			cfg := config.NewConfig()
			cfg.SetConfigFile(filepath.Join(path, "config", "config.yaml"))
			if err := cfg.ReadInConfig(); err != nil {
				t.Fatal(err)
			}
			settings := config.LoadSettings(cfg)
			if settings.Server.StaticFilesPath != "./static" {
				t.Fatalf("Server.StaticFilesPath = %q, want %q", settings.Server.StaticFilesPath, "./static")
			}
		})
	}
}

// The example option writes a real Example model into the new app.
func TestAddAppExampleWritesModel(t *testing.T) {
	path := newDocumentedProject(t, false)
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(old) })
	if err := os.Chdir(path); err != nil {
		t.Fatal(err)
	}
	cmd := NewAddAppCommand().Definition()
	if err := cmd.Flags().Set("example", "true"); err != nil {
		t.Fatal(err)
	}
	if err := NewAddAppCommand().Execute(&core.Context{Cmd: cmd}, []string{"blog"}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(path, "app", "blog", "models.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "type Example struct") || !strings.Contains(string(data), "func (Example) Fields()") {
		t.Fatalf("missing example model in %s", data)
	}
}

// The scaffolded server uses the documented default listener.
func TestNewProjectDefaultsToLocalhostPort8000(t *testing.T) {
	path := newDocumentedProject(t, false)
	v := viper.New()
	v.SetConfigFile(filepath.Join(path, "config", "config.yaml"))
	if err := v.ReadInConfig(); err != nil {
		t.Fatal(err)
	}
	if got := v.GetString("server.host"); got != "localhost" {
		t.Fatalf("host = %q", got)
	}
	if got := v.GetString("server.port"); got != "8000" {
		t.Fatalf("port = %q", got)
	}
}

// The Docker option writes both entry point files.
func TestNewDockerProjectWritesDockerFiles(t *testing.T) {
	path := newDocumentedProject(t, true)
	for _, name := range []string{"Dockerfile", "compose.yaml"} {
		if _, err := os.Stat(filepath.Join(path, name)); err != nil {
			t.Fatal(err)
		}
	}
}
