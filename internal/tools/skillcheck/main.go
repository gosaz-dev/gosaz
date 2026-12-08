// Command skillcheck validates agent skill metadata and companion files under
// skills/* and .agents/skills/gosaz. Run from the repository root:
//
//	go run ./internal/tools/skillcheck -root .
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	root := flag.String("root", ".", "repository root to check (contains skills/, .agents/skills/gosaz/, cli/core/version.go)")
	flag.Parse()
	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "skillcheck: unexpected positional arguments")
		os.Exit(2)
	}
	code, err := run(*root, os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	os.Exit(code)
}
