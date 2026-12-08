package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/gosaz-dev/gosaz/cli"
	"github.com/spf13/cobra"
)

func TestGeneratedCLIDocsUpToDate(t *testing.T) {
	want := Generate(cli.BuildRootCommand())

	refPath := filepath.Join("..", "..", "..", defaultOutPath)
	got, err := os.ReadFile(refPath)
	if err != nil {
		t.Fatalf("read %s: %v (run `go run ./internal/tools/clidocs` from repo root)", refPath, err)
	}

	if !bytes.Equal(got, want) {
		t.Fatalf("%s is out of date; run `go run ./internal/tools/clidocs` from repo root to regenerate", defaultOutPath)
	}
}

func TestGenerateDeterministicAndSkipsHidden(t *testing.T) {
	buildTree := func() *cobra.Command {
		root := &cobra.Command{Use: "saz", Short: "Root"}
		root.AddCommand(&cobra.Command{Use: "beta", Short: "Beta"})
		root.AddCommand(&cobra.Command{Use: "alpha", Short: "Alpha"})
		root.AddCommand(&cobra.Command{Use: "secret", Short: "Secret", Hidden: true})
		return root
	}

	first := Generate(buildTree())
	second := Generate(buildTree())
	if !bytes.Equal(first, second) {
		t.Fatal("Generate output is not deterministic")
	}
	if bytes.Contains(first, []byte("secret")) {
		t.Fatal("Generate included hidden command")
	}
	alphaIdx := bytes.Index(first, []byte("## `saz alpha`"))
	betaIdx := bytes.Index(first, []byte("## `saz beta`"))
	if alphaIdx < 0 || betaIdx < 0 || alphaIdx > betaIdx {
		t.Fatalf("commands not sorted alphabetically: alpha=%d beta=%d", alphaIdx, betaIdx)
	}
}

func TestEscapeMDXDirectivesInFlagUsage(t *testing.T) {
	root := &cobra.Command{Use: "saz", Short: "Root"}
	root.Flags().String("field", "", "Field definition in name:type[:opt,...] format (opts: required; see https://example.com)")

	got := Generate(root)
	want := []byte(`Field definition in name\:type[\:opt,...] format (opts: required; see https://example.com)`)
	if !bytes.Contains(got, want) {
		t.Fatalf("generated output missing escaped directive text %q;\ngot:\n%s", want, got)
	}
}
