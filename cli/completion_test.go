package cli

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func runCompletion(t *testing.T, args ...string) string {
	t.Helper()
	root := BuildRootCommand()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(io.Discard)
	root.SetArgs(append([]string{"__complete"}, args...))
	require.NoError(t, root.Execute())
	return out.String()
}

func completionLines(out string) []string {
	trimmed := strings.TrimRight(out, "\r\n")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "\n")
}

func TestNewFlagValueCompletions(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected []string
	}{
		{
			name:     "database flag",
			args:     []string{"new", "demo", "--database", ""},
			expected: []string{"postgres", "sqlite"},
		},
		{
			name:     "template flag",
			args:     []string{"new", "demo", "--template", ""},
			expected: []string{"simple", "advanced"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			lines := completionLines(runCompletion(t, tc.args...))
			for _, want := range tc.expected {
				require.Contains(t, lines, want)
			}
			require.Contains(t, lines, ":4")
		})
	}
}

func TestDirectoryFlagCompletions(t *testing.T) {
	tests := []struct {
		name string
		cmd  []string
		flag string
	}{
		{name: "new --path", cmd: []string{"new", "demo"}, flag: "path"},
		{name: "generate --models", cmd: []string{"generate"}, flag: "models"},
		{name: "generate --output", cmd: []string{"generate"}, flag: "output"},
		{name: "check --path", cmd: []string{"check"}, flag: "path"},
		{name: "makemigrations --path", cmd: []string{"makemigrations"}, flag: "path"},
		{name: "makemigrations --models", cmd: []string{"makemigrations"}, flag: "models"},
		{name: "migrate makemigrations --path", cmd: []string{"migrate", "makemigrations"}, flag: "path"},
		{name: "migrate makemigrations --models", cmd: []string{"migrate", "makemigrations"}, flag: "models"},
		{name: "migrate up --path", cmd: []string{"migrate", "up"}, flag: "path"},
		{name: "migrate to --path", cmd: []string{"migrate", "to"}, flag: "path"},
		{name: "migrate rollback --path", cmd: []string{"migrate", "rollback"}, flag: "path"},
		{name: "migrate status --path", cmd: []string{"migrate", "status"}, flag: "path"},
		{name: "migrate recover --path", cmd: []string{"migrate", "recover"}, flag: "path"},
		{name: "migrate baseline --path", cmd: []string{"migrate", "baseline"}, flag: "path"},
		{name: "migrate lint --path", cmd: []string{"migrate", "lint"}, flag: "path"},
		{name: "migrate force --path", cmd: []string{"migrate", "force"}, flag: "path"},
		{name: "migrate show --path", cmd: []string{"migrate", "show"}, flag: "path"},
		{name: "migrate show --models", cmd: []string{"migrate", "show"}, flag: "models"},
		{name: "migrate fake --path", cmd: []string{"migrate", "fake"}, flag: "path"},
		{name: "migrate squash --path", cmd: []string{"migrate", "squash"}, flag: "path"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{}, tc.cmd...)
			args = append(args, "--"+tc.flag, "")
			lines := completionLines(runCompletion(t, args...))
			require.Contains(t, lines, ":16")
		})
	}
}

func TestCompletionHelpIncludesInstallInstructions(t *testing.T) {
	root := BuildRootCommand()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(io.Discard)
	root.SetArgs([]string{"completion", "--help"})
	require.NoError(t, root.Execute())
	require.Contains(t, out.String(), "source <(saz completion bash)")
}
