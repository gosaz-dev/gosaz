package schema

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestRuntimeUsesFieldsOf guards against calling .Fields() directly on a
// schema.Schema value in runtime packages instead of schema.FieldsOf(...).
// Direct .Fields() drops base fields on models that set Meta().Extends.
func TestRuntimeUsesFieldsOf(t *testing.T) {
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("expected go.mod at repo root %q: %v", root, err)
	}

	dirs := []string{
		"schema",
		"orm",
		"admin",
		"api",
		"internal/customfields",
		"validate",
	}

	// Explicit allowlist of non-model .Fields() calls (e.g. serializer
	// field-whitelist interfaces) and FieldsOf's own implementation, keyed by
	// "<slash-rel-path>:<expr>".
	allowlist := map[string]bool{
		"api/serializer_fields.go:p.Fields()": true,
		"schema/extends.go:s.Fields()":        true,
	}
	matchedAllowlist := map[string]bool{}

	fset := token.NewFileSet()
	var violations []string

	for _, dir := range dirs {
		absDir := filepath.Join(root, dir)
		err := filepath.WalkDir(absDir, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() {
				if d.Name() == "node_modules" || d.Name() == "dist" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
				return nil
			}

			file, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				return err
			}

			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			relSlash := filepath.ToSlash(rel)

			ast.Inspect(file, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || len(call.Args) != 0 {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "Fields" {
					return true
				}

				var buf bytes.Buffer
				if err := format.Node(&buf, fset, call); err != nil {
					t.Errorf("format call at %s: %v", fset.Position(call.Pos()), err)
					return true
				}
				expr := buf.String()
				key := relSlash + ":" + expr
				if allowlist[key] {
					matchedAllowlist[key] = true
					return true
				}

				pos := fset.Position(call.Pos())
				violations = append(violations, relSlash+":"+strconv.Itoa(pos.Line)+": "+expr)
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", dir, err)
		}
	}

	if len(violations) > 0 {
		t.Fatalf("direct .Fields() calls found in runtime packages; use schema.FieldsOf(...) for schema.Schema values (or allowlist non-schema calls):\n  %s",
			strings.Join(violations, "\n  "))
	}

	for key := range allowlist {
		if !matchedAllowlist[key] {
			t.Errorf("stale allowlist entry %q no longer matches any call", key)
		}
	}
}
