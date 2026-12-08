package testhelpers

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

// RunCLI runs the saz CLI with given arguments and returns stdout, stderr, and exit error
func RunCLI(ctx context.Context, workdir string, env map[string]string, args []string, timeout time.Duration) (string, string, error) {
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmdPath, cmdArgs, err := resolveSazCommand(args)
	if err != nil {
		return "", "", err
	}
	cmd := exec.CommandContext(ctx, cmdPath, cmdArgs...)
	cmd.Dir = workdir

	// Set environment
	cmd.Env = os.Environ()
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}

	// Capture output
	output, err := cmd.CombinedOutput()
	return string(output), "", err
}

// SazBinEnv names an environment variable that overrides the saz binary used
// by CLI end-to-end tests. When set, it must point at an existing regular file.
const SazBinEnv = "GOSAZ_TEST_SAZ_BIN"

// explicitSazBinary reports the binary configured through SazBinEnv, if any.
// It is deliberately separate from resolveSazCommand so the override can be
// tested without triggering a build. The returned path is absolute: RunCLI
// runs the command with a different working directory, so a relative override
// would otherwise resolve against the wrong directory or be looked up on PATH.
func explicitSazBinary() (path string, ok bool, err error) {
	raw := os.Getenv(SazBinEnv)
	if raw == "" {
		return "", false, nil
	}
	path, err = filepath.Abs(raw)
	if err != nil {
		return "", false, fmt.Errorf("%s=%q: %w", SazBinEnv, raw, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", false, fmt.Errorf("%s=%q: %w", SazBinEnv, path, err)
	}
	if !info.Mode().IsRegular() {
		if info.IsDir() {
			return "", false, fmt.Errorf("%s=%q: is a directory", SazBinEnv, path)
		}
		return "", false, fmt.Errorf("%s=%q: not a regular file", SazBinEnv, path)
	}
	return path, true, nil
}

var (
	sazCmdOnce sync.Once
	sazCmdPath string
	sazCmdErr  error
)

func resolveSazCommand(args []string) (string, []string, error) {
	if path, ok, err := explicitSazBinary(); err != nil {
		return "", nil, err
	} else if ok {
		return path, args, nil
	}

	sazCmdOnce.Do(func() {
		repoDir := repoRoot()
		binName := "saz"
		if runtime.GOOS == "windows" {
			binName += ".exe"
		}
		tmpDir, err := os.MkdirTemp("", "saz-cli-")
		if err != nil {
			sazCmdErr = err
			return
		}
		sazCmdPath = filepath.Join(tmpDir, binName)

		buildCmd := exec.Command("go", "build", "-o", sazCmdPath, "./cmd/saz")
		buildCmd.Dir = repoDir
		buildCmd.Env = os.Environ()
		output, err := buildCmd.CombinedOutput()
		if err != nil {
			sazCmdErr = fmt.Errorf("failed to build saz CLI: %w: %s", err, string(output))
		}
	})
	if sazCmdErr != nil {
		return "", nil, sazCmdErr
	}

	return sazCmdPath, args, nil
}

// SazBinary returns the saz CLI binary that RunCLI executes: the binary named
// by SazBinEnv when set, otherwise a binary built once from this working tree.
// Callers that must invoke the CLI as a long-running process (for example the
// runserver journey) should use this instead of building ./cmd/saz themselves.
func SazBinary() (string, error) {
	path, _, err := resolveSazCommand(nil)
	return path, err
}

func repoRoot() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "."
	}
	return filepath.Dir(filepath.Dir(filepath.Dir(file)))
}
