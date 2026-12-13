package generation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gosaz-dev/gosaz/cli/core"
)

// generate scans the requested models directory and writes gen.go next to them.
func TestGenerateWritesModelCodeNextToModels(t *testing.T) {
	root := t.TempDir()
	models := filepath.Join(root, "custom_models")
	if err := os.Mkdir(models, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(models, "models.go"), []byte(testModelSource), 0600); err != nil {
		t.Fatal(err)
	}
	command := NewGenerateCommand()
	def := command.Definition()
	if err := def.ParseFlags([]string{"--models", models}); err != nil {
		t.Fatal(err)
	}
	if err := command.Execute(&core.Context{Cmd: def}, nil); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(models, "gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "Product") {
		t.Fatal("generated code does not contain Product")
	}
	apiData, err := os.ReadFile(filepath.Join(models, "api.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(apiData), "RegisterAPIRoutes") {
		t.Fatal("generated API code does not contain RegisterAPIRoutes")
	}
}
