package generation

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gosaz-dev/gosaz/cli/core"
)

func TestGenerateWithNoAPIFlagRetainsEarlierAPIFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "models.go"), []byte(testModelSource), 0600); err != nil {
		t.Fatal(err)
	}
	run := func(noAPI bool) {
		cmd := NewGenerateCommand().Definition()
		if err := cmd.Flags().Set("models", dir); err != nil {
			t.Fatal(err)
		}
		if noAPI {
			if err := cmd.Flags().Set("no-api", "true"); err != nil {
				t.Fatal(err)
			}
		}
		if err := NewGenerateCommand().Execute(&core.Context{Cmd: cmd}, nil); err != nil {
			t.Fatal(err)
		}
	}
	run(false)
	before, err := os.ReadFile(filepath.Join(dir, "api.go"))
	if err != nil {
		t.Fatal(err)
	}
	run(true)
	after, err := os.ReadFile(filepath.Join(dir, "api.go"))
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("generation with --no-api changed earlier API output")
	}
}
