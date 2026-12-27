// Command clidocs generates docs-site/docs/reference/cli.md from the saz Cobra
// command tree. Run from the repository root:
//
//	go run ./internal/tools/clidocs
//	go run ./internal/tools/clidocs -check
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/gosaz-dev/gosaz/cli"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const defaultOutPath = "docs-site/docs/reference/cli.md"

func main() {
	outPath := flag.String("out", defaultOutPath, "output markdown file path")
	check := flag.Bool("check", false, "exit 1 if the file on disk differs from generated output")
	flag.Parse()

	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "clidocs: unexpected positional arguments")
		os.Exit(2)
	}

	generated := Generate(cli.BuildRootCommand())

	if *check {
		existing, err := os.ReadFile(*outPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "clidocs: read %s: %v\n", *outPath, err)
			os.Exit(1)
		}
		if !bytes.Equal(existing, generated) {
			fmt.Fprintf(os.Stderr, "clidocs: %s is out of date; run `go run ./internal/tools/clidocs` to regenerate\n", *outPath)
			os.Exit(1)
		}
		return
	}

	if err := os.MkdirAll(filepath.Dir(*outPath), 0o750); err != nil {
		fmt.Fprintf(os.Stderr, "clidocs: create parent dir: %v\n", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*outPath, generated, 0o600); err != nil {
		fmt.Fprintf(os.Stderr, "clidocs: write %s: %v\n", *outPath, err)
		os.Exit(1)
	}
}

// Generate renders the full Markdown CLI reference for root and its visible
// subcommands in deterministic order.
func Generate(root *cobra.Command) []byte {
	var buf bytes.Buffer
	buf.WriteString("---\n")
	buf.WriteString("title: saz CLI command and flag reference\n")
	buf.WriteString("sidebar_label: CLI reference\n")
	buf.WriteString("description: Generated reference of every saz CLI command, subcommand, and flag for Gosaz scaffolding, codegen, database migrations, and server checks.\n")
	buf.WriteString("keywords: [saz cli reference, gosaz cli flags, saz makemigrations, saz generate]\n")
	buf.WriteString("---\n\n")
	buf.WriteString("# CLI reference\n\n")
	buf.WriteString("This file is generated from `cli.BuildRootCommand()`. Regenerate it with `go run ./internal/tools/clidocs`.\n")

	writeCommand(&buf, root, 0)
	return buf.Bytes()
}

func writeCommand(buf *bytes.Buffer, cmd *cobra.Command, depth int) {
	if cmd == nil || cmd.Hidden {
		return
	}

	level := "##"
	if depth >= 2 {
		level = "###"
	}
	fmt.Fprintf(buf, "\n%s `%s`\n", level, cmd.CommandPath())

	short := strings.TrimSpace(cmd.Short)
	long := strings.TrimSpace(cmd.Long)

	if short != "" {
		fmt.Fprintf(buf, "\n%s\n", escapeMDXText(short))
	}
	if long != "" && long != short {
		fmt.Fprintf(buf, "\n%s\n", escapeMDXText(long))
	}
	if len(cmd.Aliases) > 0 {
		aliases := make([]string, len(cmd.Aliases))
		copy(aliases, cmd.Aliases)
		sort.Strings(aliases)
		for i, a := range aliases {
			aliases[i] = "`" + a + "`"
		}
		fmt.Fprintf(buf, "\nAliases: %s\n", strings.Join(aliases, ", "))
	}

	fmt.Fprintf(buf, "\n```text\n%s\n```\n", cmd.UseLine())

	flags := collectFlags(cmd)
	if len(flags) > 0 {
		buf.WriteString("\n| Name | Shorthand | Type | Default | Usage |\n")
		buf.WriteString("| --- | --- | --- | --- | --- |\n")
		for _, f := range flags {
			shorthand := ""
			if f.Shorthand != "" {
				shorthand = "`-" + f.Shorthand + "`"
			}
			defVal := ""
			if f.DefValue != "" {
				defVal = "`" + escapeInlineCode(f.DefValue) + "`"
			}
			fmt.Fprintf(buf, "| `--%s` | %s | `%s` | %s | %s |\n",
				escapeTableCell(f.Name),
				shorthand,
				escapeTableCell(f.Value.Type()),
				escapeTableCell(defVal),
				escapeTableCell(escapeMDXText(f.Usage)),
			)
		}
	}

	children := visibleChildren(cmd)
	for _, child := range children {
		writeCommand(buf, child, depth+1)
	}
}

func collectFlags(cmd *cobra.Command) []*pflag.Flag {
	var flags []*pflag.Flag
	cmd.NonInheritedFlags().VisitAll(func(f *pflag.Flag) {
		if f.Hidden || f.Name == "help" {
			return
		}
		flags = append(flags, f)
	})
	sort.Slice(flags, func(i, j int) bool {
		return flags[i].Name < flags[j].Name
	})
	return flags
}

func visibleChildren(cmd *cobra.Command) []*cobra.Command {
	raw := cmd.Commands()
	children := make([]*cobra.Command, 0, len(raw))
	for _, c := range raw {
		if c.Hidden || c.Name() == "help" {
			continue
		}
		children = append(children, c)
	}
	sort.Slice(children, func(i, j int) bool {
		return children[i].Name() < children[j].Name()
	})
	return children
}

func escapeTableCell(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "|", `\|`)
	return strings.TrimSpace(s)
}

func escapeInlineCode(s string) string {
	return strings.ReplaceAll(s, "`", "'")
}

var mdxDirectiveColonRe = regexp.MustCompile(`:([A-Za-z])`)

// escapeMDXText escapes characters that MDX v3 parses as JSX tags, expressions,
// or Markdown directives outside of fenced code blocks.
func escapeMDXText(s string) string {
	r := strings.NewReplacer(
		"<", "&lt;",
		">", "&gt;",
		"{", `\{`,
		"}", `\}`,
	)
	return mdxDirectiveColonRe.ReplaceAllString(r.Replace(s), `\:$1`)
}
