package codegen

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAdminGeneratorEmitsCurrentRegisterAPI(t *testing.T) {
	dir := t.TempDir()
	gen := NewAdminGenerator(dir)

	fields := []FieldInfo{
		{Name: "name", Type: "string", IsRequired: true},
		{Name: "price", Type: "int64"},
		{Name: "description", Type: "text"},
	}

	require.NoError(t, gen.GenerateAdmin("Product", "catalog", fields))

	outPath := filepath.Join(dir, "product_admin.go")
	raw, err := os.ReadFile(outPath)
	require.NoError(t, err)
	src := string(raw)

	file, err := parser.ParseFile(token.NewFileSet(), outPath, src, parser.ParseComments)
	require.NoError(t, err, "generated admin file must parse as valid Go:\n%s", src)
	require.Equal(t, "catalog", file.Name.Name)

	require.Contains(t, src, `"github.com/gosaz-dev/gosaz/admin"`)
	require.Contains(t, src, "func init()")
	require.Contains(t, src, "admin.Register(&admin.Config[Product]{")
	require.Contains(t, src, "ListDisplay: []admin.FieldOf[Product]{")
	require.Contains(t, src, "ProductFields.Name,")
	require.Contains(t, src, "SearchFields: []admin.FieldOf[Product]{")
	require.NotContains(t, src, "admincore")
	require.NotContains(t, src, "NewManager")
	require.NotContains(t, src, "schemaInstance")
}
