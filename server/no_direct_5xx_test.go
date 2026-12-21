package server

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// direct5xxAllowedFiles are the shared error-writing and health-probe files
// permitted to write 5xx HTTP headers directly.
var direct5xxAllowedFiles = map[string]bool{
	"admin/api/rest/responses.go": true,
	"api/errors/handler.go":       true,
	"api/errors/problem.go":       true,
	"server/health.go":            true,
	"server/middleware.go":        true,
}

var direct5xxSkipDirs = map[string]bool{
	".git":            true,
	"docs-site":       true,
	"examples":        true,
	"helper-projects": true,
	"internal":        true,
	"node_modules":    true,
	"testdata":        true,
	"tests":           true,
	"tmp":             true,
}

var http5xxStatusIdents = map[string]bool{
	"StatusInternalServerError":           true,
	"StatusNotImplemented":                true,
	"StatusBadGateway":                    true,
	"StatusServiceUnavailable":            true,
	"StatusGatewayTimeout":                true,
	"StatusHTTPVersionNotSupported":       true,
	"StatusVariantAlsoNegotiates":         true,
	"StatusInsufficientStorage":           true,
	"StatusLoopDetected":                  true,
	"StatusNotExtended":                   true,
	"StatusNetworkAuthenticationRequired": true,
}

func is5xxStatusExpr(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.SelectorExpr:
		if ident, ok := e.X.(*ast.Ident); ok && ident.Name == "http" {
			return http5xxStatusIdents[e.Sel.Name]
		}
	case *ast.BasicLit:
		if e.Kind == token.INT {
			if code, err := strconv.Atoi(e.Value); err == nil && code >= 500 && code <= 599 {
				return true
			}
		}
	}
	return false
}

// TestNoDirect5xxWrites enforces that framework handlers do not bypass
// request error recording and request_id propagation with direct 5xx writes
// (http.Error, raw WriteHeader(5xx), request-less SendError, or request-less
// respondError).
func TestNoDirect5xxWrites(t *testing.T) {
	root, err := os.Getwd()
	require.NoError(t, err)
	for {
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
			break
		}
		parent := filepath.Dir(root)
		if parent == root {
			t.Fatal("could not locate go.mod from working directory")
		}
		root = parent
	}

	fset := token.NewFileSet()
	var violations []string

	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if direct5xxSkipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}

		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if direct5xxAllowedFiles[rel] {
			return nil
		}

		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}

		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			pos := fset.Position(call.Pos())
			loc := fmt.Sprintf("%s:%d", rel, pos.Line)

			switch fn := call.Fun.(type) {
			case *ast.SelectorExpr:
				switch fn.Sel.Name {
				case "Error":
					if ident, ok := fn.X.(*ast.Ident); ok && ident.Name == "http" && len(call.Args) >= 3 && is5xxStatusExpr(call.Args[2]) {
						violations = append(violations, fmt.Sprintf("%s: direct http.Error with 5xx status; use server.SendErrorWithRequest, apierrors.WriteError, or admin respondInternalError/respondServiceUnavailable", loc))
					}
				case "WriteHeader":
					if len(call.Args) >= 1 && is5xxStatusExpr(call.Args[0]) {
						violations = append(violations, fmt.Sprintf("%s: direct WriteHeader with 5xx status; route through server.SendErrorWithRequest, apierrors.WriteError, or admin respondInternalError/respondServiceUnavailable", loc))
					}
				case "SendError":
					if len(call.Args) >= 2 && is5xxStatusExpr(call.Args[1]) {
						violations = append(violations, fmt.Sprintf("%s: request-less SendError with 5xx status; use SendErrorWithRequest(w, r, ..., err)", loc))
					}
				}
			case *ast.Ident:
				switch fn.Name {
				case "SendError":
					if len(call.Args) >= 2 && is5xxStatusExpr(call.Args[1]) {
						violations = append(violations, fmt.Sprintf("%s: request-less SendError with 5xx status; use SendErrorWithRequest(w, r, ..., err)", loc))
					}
				case "respondError":
					if len(call.Args) >= 2 && is5xxStatusExpr(call.Args[1]) {
						violations = append(violations, fmt.Sprintf("%s: request-less respondError with 5xx status; use respondInternalError or respondServiceUnavailable", loc))
					}
				}
			}
			return true
		})
		return nil
	})
	require.NoError(t, err)
	require.Empty(t, violations, "found direct 5xx writes that bypass error recording / request_id:\n%s", strings.Join(violations, "\n"))
}
