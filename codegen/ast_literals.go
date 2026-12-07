package generator

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/constant"
	"go/importer"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func recordConstantValues(fset *token.FileSet, dir, name string, files []*ast.File, values map[ast.Expr]types.TypeAndValue) {
	// Generation may run before imports or embedded generated types are
	// available. Keep the constant results from this package even when other
	// expressions fail to type-check, and let the AST parser handle the DSL.
	config := types.Config{
		Importer: importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
			return openExportData(dir, path)
		}),
		Error: func(error) {},
		Sizes: types.SizesFor("gc", build.Default.GOARCH),
	}
	_, _ = config.Check(name, fset, files, &types.Info{Types: values})
}

func openExportData(dir, path string) (io.ReadCloser, error) {
	if err := checkImportPath(path); err != nil {
		return nil, err
	}
	// Resolve imports in the model's module, including local replacements.
	// #nosec G204 -- path is validated as a Go import path and passed after "--" to `go list`.
	cmd := exec.Command("go", "list", "-export", "-f", "{{.Export}}", "--", path)
	cmd.Dir = dir
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("load export data for %s: %w", path, err)
	}
	return os.Open(strings.TrimSpace(string(output)))
}

func checkImportPath(path string) error {
	if path == "" {
		return fmt.Errorf("invalid import path %q: must not be empty", path)
	}
	if strings.HasPrefix(path, "-") {
		return fmt.Errorf("invalid import path %q: must not start with '-'", path)
	}
	for elem := range strings.SplitSeq(path, "/") {
		if elem == "" {
			return fmt.Errorf("invalid import path %q: empty path element", path)
		}
		if elem[0] == '.' || elem[len(elem)-1] == '.' {
			return fmt.Errorf("invalid import path %q: invalid path element %q", path, elem)
		}
		for i := 0; i < len(elem); i++ {
			c := elem[i]
			if !isImportPathByte(c) {
				return fmt.Errorf("invalid import path %q: disallowed character %q", path, c)
			}
		}
	}
	return nil
}

func isImportPathByte(c byte) bool {
	return ('a' <= c && c <= 'z') ||
		('A' <= c && c <= 'Z') ||
		('0' <= c && c <= '9') ||
		c == '-' || c == '.' || c == '_' || c == '~' || c == '+'
}

func (p *ASTParser) constantValue(expr ast.Expr) constant.Value {
	if value := p.values[expr].Value; value != nil {
		return value
	}
	// The syntactic parser can also consume detached literals.
	switch expr := expr.(type) {
	case *ast.BasicLit:
		return constant.MakeFromLiteral(expr.Value, expr.Kind, 0)
	case *ast.Ident:
		if p.values == nil {
			switch expr.Name {
			case "true":
				return constant.MakeBool(true)
			case "false":
				return constant.MakeBool(false)
			}
		}
	}
	return constant.MakeUnknown()
}

func (p *ASTParser) stringConstant(expr ast.Expr) (string, bool) {
	if value := p.constantValue(expr); value.Kind() == constant.String {
		return constant.StringVal(value), true
	}
	return p.schemaConstantString(expr)
}

func (p *ASTParser) extractStringArg(call *ast.CallExpr) string {
	if len(call.Args) == 0 {
		return ""
	}
	return p.extractStringFromExpr(call.Args[0])
}

func (p *ASTParser) extractIntArg(call *ast.CallExpr) *int {
	if len(call.Args) == 0 {
		return nil
	}
	return p.extractIntFromExpr(call.Args[0])
}

func (p *ASTParser) extractFloatArg(call *ast.CallExpr) *float64 {
	if len(call.Args) == 0 {
		return nil
	}
	value := constant.ToFloat(p.constantValue(call.Args[0]))
	if value.Kind() == constant.Unknown {
		return nil
	}
	n, _ := constant.Float64Val(value)
	return &n
}

func (p *ASTParser) extractBoolArg(call *ast.CallExpr) *bool {
	return p.extractBoolArgAt(call, 0)
}

func (p *ASTParser) extractBoolArgAt(call *ast.CallExpr, index int) *bool {
	if len(call.Args) <= index {
		return nil
	}
	return p.extractBoolFromExpr(call.Args[index])
}

func (p *ASTParser) extractStringFromExpr(expr ast.Expr) string {
	value, _ := p.stringConstant(expr)
	return value
}

func (p *ASTParser) extractIntFromExpr(expr ast.Expr) *int {
	n, ok := constant.Int64Val(constant.ToInt(p.constantValue(expr)))
	if !ok || int64(int(n)) != n {
		return nil
	}
	value := int(n)
	return &value
}

func (p *ASTParser) extractBoolFromExpr(expr ast.Expr) *bool {
	value := p.constantValue(expr)
	if value.Kind() != constant.Bool {
		return nil
	}
	n := constant.BoolVal(value)
	return &n
}

func literalString(expr ast.Expr) (string, bool) {
	literal, ok := expr.(*ast.BasicLit)
	if !ok || literal.Kind != token.STRING {
		return "", false
	}
	value, err := strconv.Unquote(literal.Value)
	return value, err == nil
}
