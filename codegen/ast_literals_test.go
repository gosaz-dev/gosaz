package generator

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckImportPath(t *testing.T) {
	valid := []string{
		"fmt",
		"net/http",
		"encoding/json",
		"github.com/gosaz-dev/gosaz/schema",
		"gopkg.in/yaml.v3",
		"github.com/go-chi/chi/v5",
		"example.com/a_b/c+d/e~f",
	}
	for _, path := range valid {
		t.Run("valid/"+path, func(t *testing.T) {
			assert.NoError(t, checkImportPath(path))
		})
	}

	invalid := []struct {
		name string
		path string
	}{
		{name: "empty", path: ""},
		{name: "leading_dash", path: "-f"},
		{name: "double_dash_flag", path: "--export"},
		{name: "dot", path: "."},
		{name: "dotdot", path: ".."},
		{name: "relative_dot", path: "./pkg"},
		{name: "relative_dotdot", path: "../pkg"},
		{name: "inner_dotdot", path: "a/../b"},
		{name: "wildcard", path: "github.com/gosaz-dev/gosaz/..."},
		{name: "leading_dot_elem", path: "example.com/.git"},
		{name: "trailing_dot_elem", path: "example.com/pkg."},
		{name: "leading_slash", path: "/net/http"},
		{name: "trailing_slash", path: "net/http/"},
		{name: "double_slash", path: "net//http"},
		{name: "whitespace", path: "net/http extra"},
		{name: "newline", path: "net/http\nfmt"},
		{name: "shell_meta", path: "net/http;id"},
		{name: "backslash", path: `net\http`},
		{name: "non_ascii", path: "example.com/pk\u00e9"},
	}
	for _, tc := range invalid {
		t.Run("invalid/"+tc.name, func(t *testing.T) {
			err := checkImportPath(tc.path)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "invalid import path")
		})
	}
}

func TestOpenExportDataRejectsInvalidImportPath(t *testing.T) {
	reader, err := openExportData(t.TempDir(), "-f={{.Dir}}")
	assert.Nil(t, reader)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid import path")
}

func TestOpenExportDataAllowsStdlibImportPath(t *testing.T) {
	reader, err := openExportData(".", "net/http")
	require.NoError(t, err)
	require.NotNil(t, reader)
	assert.NoError(t, reader.Close())
}
