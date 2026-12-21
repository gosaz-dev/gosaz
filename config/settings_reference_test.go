package config

import (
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
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

// configReadMethods are the *config.Config / *viper.Viper lookup methods whose
// first string-literal argument names a dotted configuration key.
var configReadMethods = map[string]bool{
	"GetString":      true,
	"GetInt":         true,
	"GetInt64":       true,
	"GetBool":        true,
	"GetDuration":    true,
	"GetFloat64":     true,
	"GetStringSlice": true,
	"GetStringMap":   true,
	"IsSet":          true,
	"UnmarshalKey":   true,
	"Get":            true,
}

// driftSkipDirs are non-module or fixture directories skipped by the drift scan.
var driftSkipDirs = map[string]bool{
	".git":            true,
	"docs-site":       true,
	"examples":        true,
	"helper-projects": true,
	"node_modules":    true,
	"testdata":        true,
	"tests":           true,
	"tmp":             true,
}

// driftAllowlist holds dotted string literals passed to a method named like a
// config getter (e.g. a non-config helper's Get) that are not configuration keys.
var driftAllowlist = map[string]string{}

func moduleRootDir(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	require.NoError(t, err)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not locate go.mod from working directory")
		}
		dir = parent
	}
}

func TestSettingsReferenceCoversAllCodeKeys(t *testing.T) {
	root := moduleRootDir(t)

	exactKeys := make(map[string]SettingDoc, len(SettingsReference))
	commentedPrefixes := make([]string, 0)
	for _, doc := range SettingsReference {
		exactKeys[doc.Key] = doc
		if doc.Commented {
			commentedPrefixes = append(commentedPrefixes, doc.Key+".")
		}
	}

	isDocumented := func(key string) bool {
		if _, ok := exactKeys[key]; ok {
			return true
		}
		for _, prefix := range commentedPrefixes {
			if strings.HasPrefix(key, prefix) {
				return true
			}
		}
		return false
	}

	fset := token.NewFileSet()
	missing := map[string][]string{}

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if driftSkipDirs[d.Name()] {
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

		// Collect package-local string constants so keys referenced through a
		// constant (such as core.AppsDirConfigKey = "apps.dir") are also checked.
		localConsts := map[string]string{}
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.CONST {
				continue
			}
			for _, spec := range gen.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, name := range vs.Names {
					if i >= len(vs.Values) {
						continue
					}
					if lit, ok := vs.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
						if unquoted, err := strconv.Unquote(lit.Value); err == nil {
							localConsts[name.Name] = unquoted
						}
					}
				}
			}
		}

		relPath, _ := filepath.Rel(root, path)
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || !configReadMethods[sel.Sel.Name] {
				return true
			}

			var key string
			switch arg := call.Args[0].(type) {
			case *ast.BasicLit:
				if arg.Kind != token.STRING {
					return true
				}
				unquoted, err := strconv.Unquote(arg.Value)
				if err != nil {
					return true
				}
				key = unquoted
			case *ast.Ident:
				if v, ok := localConsts[arg.Name]; ok {
					key = v
				} else {
					return true
				}
			default:
				return true
			}

			if !strings.Contains(key, ".") {
				return true
			}
			if _, allowed := driftAllowlist[key]; allowed {
				return true
			}
			if !isDocumented(key) {
				pos := fset.Position(call.Pos())
				missing[key] = append(missing[key], fmt.Sprintf("%s:%d (%s)", relPath, pos.Line, sel.Sel.Name))
			}
			return true
		})
		return nil
	})
	require.NoError(t, err)

	if len(missing) > 0 {
		keys := make([]string, 0, len(missing))
		for k := range missing {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var b strings.Builder
		b.WriteString("config keys read in code but missing from SettingsReference:\n")
		for _, k := range keys {
			fmt.Fprintf(&b, "  - %s (%s)\n", k, strings.Join(missing[k], ", "))
		}
		t.Fatal(b.String())
	}
}

func TestSettingsReferenceEntriesAreWellFormed(t *testing.T) {
	require.NotEmpty(t, SettingsReference)
	seen := make(map[string]bool, len(SettingsReference))
	for _, doc := range SettingsReference {
		require.NotEmpty(t, doc.Key, "every SettingDoc must have a Key")
		require.Contains(t, doc.Key, ".", "SettingDoc key %q must be dotted", doc.Key)
		require.False(t, seen[doc.Key], "duplicate SettingDoc key %q", doc.Key)
		seen[doc.Key] = true

		require.True(t, strings.HasPrefix(doc.Env, "GOSAZ_"), "key %q Env %q must start with GOSAZ_", doc.Key, doc.Env)
		require.NotEmpty(t, doc.Comment, "key %q must have at least one comment line", doc.Key)
		if !doc.Secret && !doc.Commented {
			require.NotEmpty(t, doc.Default, "non-secret, non-commented key %q must specify Default", doc.Key)
		}
	}
}

func TestSettingsReferenceMatchesNewConfigSetDefaults(t *testing.T) {
	// Parse config/config.go to find every key registered via v.SetDefault(...)
	// so any mismatch between NewConfig() and SettingsReference fails immediately.
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "config.go", nil, 0)
	require.NoError(t, err)

	setDefaultKeys := map[string]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) < 2 {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "SetDefault" {
			return true
		}
		lit, ok := call.Args[0].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		if key, err := strconv.Unquote(lit.Value); err == nil {
			setDefaultKeys[key] = true
		}
		return true
	})
	require.NotEmpty(t, setDefaultKeys)

	// Run NewConfig() in an isolated empty directory with no GOSAZ_* env vars.
	for _, kv := range os.Environ() {
		name, _, ok := strings.Cut(kv, "=")
		if ok && strings.HasPrefix(name, "GOSAZ_") {
			t.Setenv(name, "")
			require.NoError(t, os.Unsetenv(name))
		}
	}
	origWD, err := os.Getwd()
	require.NoError(t, err)
	tmpDir := t.TempDir()
	require.NoError(t, os.Chdir(tmpDir))
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	cfg := NewConfig()

	docsByKey := make(map[string]SettingDoc, len(SettingsReference))
	for _, doc := range SettingsReference {
		docsByKey[doc.Key] = doc
	}

	for key := range setDefaultKeys {
		doc, ok := docsByKey[key]
		require.True(t, ok, "v.SetDefault key %q must exist in SettingsReference", key)
		if doc.Secret || doc.Commented {
			continue
		}

		var want any
		require.NoError(t, yaml.Unmarshal([]byte(doc.Default), &want), "parse Default YAML for %q", key)

		got := cfg.Viper.Get(key)
		switch expected := want.(type) {
		case []any:
			wantSlice := make([]string, 0, len(expected))
			for _, item := range expected {
				wantSlice = append(wantSlice, fmt.Sprint(item))
			}
			if len(wantSlice) == 0 {
				require.Empty(t, cfg.GetStringSlice(key, nil), "key %q slice default mismatch", key)
			} else {
				require.Equal(t, wantSlice, cfg.GetStringSlice(key, nil), "key %q slice default mismatch", key)
			}
		case int:
			require.Equal(t, expected, cfg.GetInt(key, -999999), "key %q int default mismatch", key)
		case bool:
			require.Equal(t, expected, cfg.GetBool(key, !expected), "key %q bool default mismatch", key)
		case string:
			// Duration defaults in NewConfig are stored as strings like "5m".
			if d, err := time.ParseDuration(expected); err == nil && (strings.HasSuffix(key, "_time") || strings.HasSuffix(key, "_lifetime")) {
				require.Equal(t, d, cfg.GetDuration(key, 0), "key %q duration default mismatch", key)
			} else {
				require.Equal(t, expected, fmt.Sprint(got), "key %q string default mismatch", key)
			}
		default:
			require.Equal(t, want, got, "key %q default mismatch", key)
		}
	}
}

func TestRenderReferenceYAMLIsValidAndMatchesDefaults(t *testing.T) {
	rendered := RenderReferenceYAML(nil)
	require.NotEmpty(t, rendered)

	var parsed map[string]any
	require.NoError(t, yaml.Unmarshal([]byte(rendered), &parsed), "RenderReferenceYAML(nil) must produce valid YAML:\n%s", rendered)

	// Load the rendered YAML through config.Config + LoadSettings with no GOSAZ_* env.
	for _, kv := range os.Environ() {
		name, _, ok := strings.Cut(kv, "=")
		if ok && strings.HasPrefix(name, "GOSAZ_") {
			t.Setenv(name, "")
			require.NoError(t, os.Unsetenv(name))
		}
	}

	tmpDir := t.TempDir()
	cfgFile := filepath.Join(tmpDir, "config.yaml")
	require.NoError(t, os.WriteFile(cfgFile, []byte(rendered), 0o600))

	origWD, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(tmpDir))
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	cfg := NewConfig()
	settings := LoadSettings(cfg)

	require.Equal(t, 30, settings.Server.ReadTimeout)
	require.Equal(t, "json", settings.Logging.Format)
	require.Equal(t, "/static", settings.Server.StaticFilesURL)
	require.Equal(t, "https://api.example.com/problems", settings.Errors.ProblemDetails.TypeBaseURL)
	require.Equal(t, 3600, settings.Errors.Idempotency.CacheTTL)
	require.Empty(t, cfg.SettingsWarnings(), "rendered defaults must not trigger SettingsWarnings")

	// Secret keys must appear only as comments, never as parsed YAML values.
	for _, doc := range SettingsReference {
		if !doc.Secret {
			continue
		}
		require.Contains(t, rendered, doc.Env, "secret key %q should reference %s in comments", doc.Key, doc.Env)
		require.False(t, yamlHasKey(parsed, doc.Key), "secret key %q must not be emitted as an active YAML value", doc.Key)
	}
}

func TestRenderReferenceYAMLAppliesOverridesAndBlocksSecretOverrides(t *testing.T) {
	rendered := RenderReferenceYAML(map[string]string{
		"database.driver":          "sqlite3",
		"database.name":            "./gosaz.db",
		"server.static_files_path": "./static",
		"security.secret_key":      "must-never-be-written",
		"database.password":        "also-never-written",
	})

	require.NotContains(t, rendered, "must-never-be-written")
	require.NotContains(t, rendered, "also-never-written")

	var parsed map[string]any
	require.NoError(t, yaml.Unmarshal([]byte(rendered), &parsed))

	dbMap, ok := parsed["database"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "sqlite3", dbMap["driver"])
	require.Equal(t, "./gosaz.db", dbMap["name"])
	_, hasPassword := dbMap["password"]
	require.False(t, hasPassword)

	srvMap, ok := parsed["server"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "./static", srvMap["static_files_path"])
}

func yamlHasKey(root map[string]any, dotted string) bool {
	parts := strings.Split(dotted, ".")
	cur := root
	for i, part := range parts {
		val, ok := cur[part]
		if !ok {
			return false
		}
		if i == len(parts)-1 {
			return true
		}
		next, ok := val.(map[string]any)
		if !ok {
			return false
		}
		cur = next
	}
	return false
}
