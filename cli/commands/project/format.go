package project

import (
	"fmt"
	"go/format"
	"os"
	"path/filepath"
)

func writeFormattedGoFile(path string, src []byte, perm os.FileMode) error {
	formatted, err := format.Source(src)
	if err != nil {
		return fmt.Errorf("failed to format %s: %w", filepath.Base(path), err)
	}
	return os.WriteFile(filepath.Clean(path), formatted, perm)
}
