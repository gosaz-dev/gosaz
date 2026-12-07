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

	cleanPath := filepath.Clean(path)
	dir := filepath.Dir(cleanPath)
	base := filepath.Base(cleanPath)

	tmpFile, err := os.CreateTemp(dir, "."+base+".tmp-*")
	if err != nil {
		return fmt.Errorf("failed to create temp file for %s: %w", base, err)
	}
	tmpPath := tmpFile.Name()
	defer func() {
		if tmpFile != nil {
			_ = tmpFile.Close()
			_ = os.Remove(tmpPath)
		}
	}()

	if err := tmpFile.Chmod(perm); err != nil {
		return fmt.Errorf("failed to set permissions on %s: %w", base, err)
	}
	if _, err := tmpFile.Write(formatted); err != nil {
		return fmt.Errorf("failed to write %s: %w", base, err)
	}
	if err := tmpFile.Sync(); err != nil {
		return fmt.Errorf("failed to sync %s: %w", base, err)
	}
	if err := tmpFile.Close(); err != nil {
		return fmt.Errorf("failed to close %s: %w", base, err)
	}
	tmpFile = nil

	if err := os.Rename(tmpPath, cleanPath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("failed to replace %s: %w", base, err)
	}
	return nil
}
