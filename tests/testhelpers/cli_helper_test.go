package testhelpers

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestResolveSazCommandUsesExplicitBinary(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "saz")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("write fake binary: %v", err)
	}
	t.Setenv(SazBinEnv, bin)

	got, args, err := resolveSazCommand([]string{"version", "--short"})
	if err != nil {
		t.Fatalf("resolveSazCommand() error = %v", err)
	}
	if got != bin {
		t.Fatalf("resolveSazCommand() path = %q, want %q", got, bin)
	}
	if strings.Join(args, " ") != "version --short" {
		t.Fatalf("resolveSazCommand() args = %v, want [version --short]", args)
	}
}

func TestResolveSazCommandExplicitBinaryErrors(t *testing.T) {
	t.Run("missing", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "does-not-exist")
		t.Setenv(SazBinEnv, missing)

		_, _, err := resolveSazCommand(nil)
		if err == nil {
			t.Fatal("resolveSazCommand() error = nil, want error")
		}
		if !strings.Contains(err.Error(), SazBinEnv) || !strings.Contains(err.Error(), missing) {
			t.Fatalf("resolveSazCommand() error = %q, want it to mention %s and %q", err, SazBinEnv, missing)
		}
	})

	t.Run("directory", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv(SazBinEnv, dir)

		_, _, err := resolveSazCommand(nil)
		if err == nil {
			t.Fatal("resolveSazCommand() error = nil, want error")
		}
		if !strings.Contains(err.Error(), SazBinEnv) || !strings.Contains(err.Error(), "directory") {
			t.Fatalf("resolveSazCommand() error = %q, want it to mention %s and directory", err, SazBinEnv)
		}
	})
}

func TestResolveSazCommandIgnoresSazOnPath(t *testing.T) {
	dir := t.TempDir()
	fake := filepath.Join(dir, "saz")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("write fake binary: %v", err)
	}
	t.Setenv(SazBinEnv, "")
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	got, _, err := resolveSazCommand(nil)
	if err != nil {
		t.Fatalf("resolveSazCommand() error = %v", err)
	}
	if got == fake {
		t.Fatalf("resolveSazCommand() returned saz from PATH %q; want built binary", got)
	}
	info, err := os.Stat(got)
	if err != nil {
		t.Fatalf("stat built binary %q: %v", got, err)
	}
	if !info.Mode().IsRegular() {
		t.Fatalf("built binary %q is not a regular file", got)
	}
}

func TestResolveSazCommandMakesRelativeExplicitBinaryAbsolute(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "saz")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("write fake binary: %v", err)
	}
	t.Chdir(dir)
	t.Setenv(SazBinEnv, "."+string(filepath.Separator)+"saz")

	got, _, err := resolveSazCommand(nil)
	if err != nil {
		t.Fatalf("resolveSazCommand() error = %v", err)
	}
	want, err := filepath.Abs(bin)
	if err != nil {
		t.Fatalf("filepath.Abs(%q): %v", bin, err)
	}
	if got != want {
		t.Fatalf("resolveSazCommand() path = %q, want absolute %q", got, want)
	}
}

func TestRunCLIRelativeExplicitBinaryWithDifferentWorkdir(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake saz binary is a shell script")
	}

	binDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(binDir, "saz"), []byte("#!/bin/sh\necho relative-ok\n"), 0o755); err != nil {
		t.Fatalf("write fake binary: %v", err)
	}
	// A saz on PATH must never win over the override, even when the override is
	// a bare name that exists in the current directory.
	pathDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(pathDir, "saz"), []byte("#!/bin/sh\necho path-saz\n"), 0o755); err != nil {
		t.Fatalf("write PATH decoy: %v", err)
	}
	workdir := t.TempDir()
	t.Chdir(binDir)
	t.Setenv(SazBinEnv, "saz")
	t.Setenv("PATH", pathDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	out, _, err := RunCLI(context.Background(), workdir, nil, nil, 10*time.Second)
	if err != nil {
		t.Fatalf("RunCLI() error = %v, output = %q", err, out)
	}
	if !strings.Contains(out, "relative-ok") {
		t.Fatalf("RunCLI() output = %q, want the override binary from the test directory, not PATH", out)
	}
}
