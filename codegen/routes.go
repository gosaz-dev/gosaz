package generator

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// AppRouteEntry describes one app package whose RegisterAPIRoutes function
// should be mounted from routes_gen.go.
type AppRouteEntry struct {
	ImportPath    string
	PackageName   string
	RelPath       string
	HasRegisterOn bool
}

// HasRegisterAPIRoutes reports whether Go files directly inside dir declare
// a top-level function named RegisterAPIRoutes accepting a single argument.
func HasRegisterAPIRoutes(dir string) (bool, error) {
	return hasTopLevelSingleArgFunc(dir, "RegisterAPIRoutes")
}

// HasRegisterAPIRoutesOn reports whether Go files directly inside dir declare
// a top-level function named RegisterAPIRoutesOn accepting a single argument.
func HasRegisterAPIRoutesOn(dir string) (bool, error) {
	return hasTopLevelSingleArgFunc(dir, "RegisterAPIRoutesOn")
}

func hasTopLevelSingleArgFunc(dir, funcName string) (bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	fset := token.NewFileSet()
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		filePath := filepath.Join(dir, name)
		node, parseErr := parser.ParseFile(fset, filePath, nil, 0)
		if parseErr != nil {
			continue
		}
		for _, decl := range node.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Name.Name != funcName {
				continue
			}
			if fn.Type.Params != nil && fn.Type.Params.NumFields() == 1 {
				return true, nil
			}
		}
	}
	return false, nil
}

// FindProjectModule walks upward from startDir looking for go.mod and returns
// its directory and module path.
func FindProjectModule(startDir string) (moduleRoot, modulePath string, ok bool, err error) {
	abs, err := filepath.Abs(startDir)
	if err != nil {
		return "", "", false, err
	}
	cur := abs
	for {
		goMod := filepath.Join(cur, "go.mod")
		raw, readErr := os.ReadFile(filepath.Clean(goMod))
		if readErr == nil {
			for _, line := range strings.Split(string(raw), "\n") {
				fields := strings.Fields(line)
				if len(fields) >= 2 && fields[0] == "module" {
					return cur, strings.Trim(fields[1], `"`), true, nil
				}
			}
			return cur, "", false, fmt.Errorf("%s has no module directive", goMod)
		}
		if !os.IsNotExist(readErr) {
			return "", "", false, readErr
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return "", "", false, nil
		}
		cur = parent
	}
}

// SyncAppRoutes discovers app packages under appsRoot that export
// RegisterAPIRoutes (plus any planned directories in extraAPIDirs for dry-run
// and --check runs) and writes <appsRoot>/routes_gen.go with RegisterAll.
// If no go.mod exists above appsRoot, it returns an empty FileResult and nil.
func SyncAppRoutes(appsRoot string, extraAPIDirs map[string]bool, dryRun bool) (FileResult, error) {
	absRoot, err := filepath.Abs(appsRoot)
	if err != nil {
		return FileResult{}, err
	}
	moduleRoot, modulePath, foundMod, err := FindProjectModule(absRoot)
	if err != nil || !foundMod {
		return FileResult{}, err
	}

	normalizedExtra := make(map[string]bool, len(extraAPIDirs))
	for dir, enabled := range extraAPIDirs {
		if !enabled {
			continue
		}
		absDir, absErr := filepath.Abs(dir)
		if absErr == nil {
			normalizedExtra[filepath.Clean(absDir)] = true
		}
	}

	var entries []AppRouteEntry
	walkErr := filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		if path == absRoot {
			return nil
		}
		if shouldSkipDir(d.Name()) {
			return filepath.SkipDir
		}

		cleanPath := filepath.Clean(path)
		hasRoutes := normalizedExtra[cleanPath]
		var hasRegisterOn bool
		if !hasRoutes {
			var checkErr error
			hasRoutes, checkErr = HasRegisterAPIRoutes(cleanPath)
			if checkErr != nil {
				return checkErr
			}
			if hasRoutes {
				hasRegisterOn, checkErr = HasRegisterAPIRoutesOn(cleanPath)
				if checkErr != nil {
					return checkErr
				}
			}
		} else {
			if exists, err := apiFileExists(filepath.Join(cleanPath, "api.go")); err == nil && exists {
				var checkErr error
				hasRegisterOn, checkErr = HasRegisterAPIRoutesOn(cleanPath)
				if checkErr != nil {
					return checkErr
				}
			} else {
				hasRegisterOn = true
			}
		}
		if !hasRoutes {
			return nil
		}

		relMod, relErr := filepath.Rel(moduleRoot, cleanPath)
		if relErr != nil || strings.HasPrefix(relMod, "..") {
			return nil
		}
		relApps, relAppsErr := filepath.Rel(absRoot, cleanPath)
		if relAppsErr != nil {
			relApps = d.Name()
		}
		pkgName := detectDirPackageName(cleanPath, d.Name())
		entries = append(entries, AppRouteEntry{
			ImportPath:    modulePath + "/" + filepath.ToSlash(relMod),
			PackageName:   pkgName,
			RelPath:       filepath.ToSlash(relApps),
			HasRegisterOn: hasRegisterOn,
		})
		return nil
	})
	if walkErr != nil {
		return FileResult{}, walkErr
	}

	rootPkg := detectDirPackageName(absRoot, filepath.Base(absRoot))
	contents, err := RenderAppRoutes(rootPkg, entries)
	if err != nil {
		return FileResult{}, err
	}

	routesPath := filepath.Join(appsRoot, "routes_gen.go")
	return NewWriter().writeGeneratedBytes(contents, routesPath, dryRun)
}

// RenderAppRoutes formats the generated routes_gen.go source for packageName
// calling RegisterAPIRoutes on each entry in deterministic order.
func RenderAppRoutes(packageName string, entries []AppRouteEntry) ([]byte, error) {
	sorted := append([]AppRouteEntry(nil), entries...)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].ImportPath < sorted[j].ImportPath
	})

	hasAnyRegisterOn := false
	for _, entry := range sorted {
		if entry.HasRegisterOn {
			hasAnyRegisterOn = true
			break
		}
	}

	usedAliases := map[string]bool{
		"server": true,
		"router": true,
	}
	if hasAnyRegisterOn {
		usedAliases["api"] = true
		usedAliases["apiRouter"] = true
	}
	type resolvedEntry struct {
		Alias         string
		ImportSpec    string
		HasRegisterOn bool
	}
	resolved := make([]resolvedEntry, 0, len(sorted))
	for _, entry := range sorted {
		alias := allocateRouteAlias(entry, usedAliases)
		usedAliases[alias] = true
		spec := strconv.Quote(entry.ImportPath)
		if alias != entry.PackageName {
			spec = alias + " " + spec
		}
		resolved = append(resolved, resolvedEntry{
			Alias:         alias,
			ImportSpec:    spec,
			HasRegisterOn: entry.HasRegisterOn,
		})
	}

	var buf bytes.Buffer
	buf.WriteString(generatedHeader)
	buf.WriteString("\n\npackage ")
	buf.WriteString(sanitizeGoIdent(packageName, "app"))
	buf.WriteString("\n\n")

	if len(resolved) == 0 {
		buf.WriteString("import \"github.com/gosaz-dev/gosaz/server\"\n\n")
	} else {
		buf.WriteString("import (\n")
		for _, item := range resolved {
			buf.WriteString("\t")
			buf.WriteString(item.ImportSpec)
			buf.WriteString("\n")
		}
		buf.WriteString("\n")
		if hasAnyRegisterOn {
			buf.WriteString("\t\"github.com/gosaz-dev/gosaz/api\"\n")
		}
		buf.WriteString("\t\"github.com/gosaz-dev/gosaz/server\"\n")
		buf.WriteString(")\n\n")
	}

	buf.WriteString("// RegisterAll registers generated REST API routes for all apps.\n")
	buf.WriteString("func RegisterAll(router *server.Router) {\n")
	for _, item := range resolved {
		buf.WriteString("\t")
		buf.WriteString(item.Alias)
		buf.WriteString(".RegisterAPIRoutes(router)\n")
	}
	buf.WriteString("}\n")
	if hasAnyRegisterOn {
		buf.WriteString("\n// RegisterAllOn registers generated REST API viewsets for all apps onto an existing api.Router.\n")
		buf.WriteString("func RegisterAllOn(apiRouter *api.Router) {\n")
		for _, item := range resolved {
			if !item.HasRegisterOn {
				continue
			}
			buf.WriteString("\t")
			buf.WriteString(item.Alias)
			buf.WriteString(".RegisterAPIRoutesOn(apiRouter)\n")
		}
		buf.WriteString("}\n")
	}

	return formatGoSource(buf.Bytes(), "routes_gen.go")
}

func allocateRouteAlias(entry AppRouteEntry, used map[string]bool) string {
	base := sanitizeGoIdent(entry.PackageName, "app")
	if !used[base] && !token.Lookup(base).IsKeyword() {
		return base
	}
	fromRel := sanitizeGoIdent(strings.ReplaceAll(entry.RelPath, "/", "_"), base)
	if !used[fromRel] && !token.Lookup(fromRel).IsKeyword() {
		return fromRel
	}
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s%d", fromRel, i)
		if !used[candidate] {
			return candidate
		}
	}
}

func detectDirPackageName(dir, fallback string) string {
	entries, err := os.ReadDir(dir)
	if err == nil {
		fset := token.NewFileSet()
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			node, parseErr := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.PackageClauseOnly)
			if parseErr == nil && node.Name != nil && node.Name.Name != "" {
				return node.Name.Name
			}
		}
	}
	return sanitizeGoIdent(fallback, "app")
}

func sanitizeGoIdent(raw, fallback string) string {
	var b strings.Builder
	for _, r := range raw {
		if unicode.IsLetter(r) || r == '_' || unicode.IsDigit(r) {
			b.WriteRune(r)
		} else if b.Len() > 0 {
			b.WriteRune('_')
		}
	}
	out := strings.Trim(b.String(), "_")
	if out == "" {
		return fallback
	}
	first := []rune(out)[0]
	if unicode.IsDigit(first) {
		out = fallback + "_" + out
	}
	if token.Lookup(out).IsKeyword() {
		return fallback
	}
	return out
}
