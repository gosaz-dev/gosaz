package generator

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTemporalFieldPointerShape(t *testing.T) {
	for _, builder := range []string{"Date", "Time", "DateTime"} {
		for _, tc := range []struct {
			name, options, want string
		}{
			{"implicit", "", "time.Time"},
			{"optional", ", schema.Optional()", "*time.Time"},
			{"requiredLast", ", schema.Optional(), schema.Required()", "time.Time"},
			{"optionalLast", ", schema.Required(), schema.Optional()", "*time.Time"},
			{"autoNow", ", schema.Optional(), schema.AutoNow()", "*time.Time"},
			{"autoNowAdd", ", schema.AutoNowAdd()", "time.Time"},
		} {
			t.Run(builder+"/"+tc.name, func(t *testing.T) {
				def := parseSingleModelDefinition(t, fmt.Sprintf(`package models
import "github.com/gosaz-dev/gosaz/schema"
type Task struct { schema.BaseSchema }
func (Task) Fields() []schema.Field {
	return []schema.Field{schema.%sField("due_on"%s)}
}
`, builder, tc.options))
				require.Len(t, def.Fields, 1)
				assert.Equal(t, tc.want, def.Fields[0].GoType)
				source, err := NewWriter().renderCombined([]*ModelDefinition{def})
				require.NoError(t, err)
				assert.Contains(t, string(source), "orm.NewModelField[Task, "+tc.want+"]")
			})
		}
	}
}

func TestPackageConstantFieldOptions(t *testing.T) {
	for _, tc := range []struct {
		name, field, literal string
		value                any
	}{
		{"untyped", `schema.Int64Field("value", schema.Default(Base))`, "2", 2},
		{"typed expression", `schema.Int64Field("value", schema.Default(Priority))`, "3", 3},
		{"iota", `schema.Int64Field("value", schema.Default(Second))`, "11", 11},
		{"typed conversion", `schema.StringField("value", schema.Default(string(StatusOpen)))`, `"open"`, "open"},
		{"binary expression", `schema.Int64Field("value", schema.Default((Base + 1) << 1))`, "6", 6},
		{"typed string", `schema.StringField("value", schema.Default(StatusOpen))`, `"open"`, "open"},
		{"empty string", `schema.StringField("value", schema.Default(""))`, `""`, ""},
		{"concatenation and siblings", `schema.StringField("value", schema.Default("a" + "b"), schema.MaxLength(Base + 1), schema.ChoicesFromPairsOpts(Choice, Label, "a" + "b", "AB"))`, `"ab"`, "ab"},
		{"bool", `schema.BoolField("value", schema.Default(Base == 2))`, "true", true},
		{"float", `schema.Float64Field("value", schema.Default(-Base / 2.0))`, "-1.0", -1.0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, "constants.go"), []byte(`package models
const Base = 2
const Priority int64 = Base + 1
const (
	First = iota + 10
	Second
)
type Status string
const StatusOpen Status = "open"
const Choice = "open"
const Label = "O" + "pen"
`), 0o600))
			require.NoError(t, os.WriteFile(filepath.Join(dir, "model.go"), []byte(`package models
import "github.com/gosaz-dev/gosaz/schema"
type Task struct { TaskGenerated }
func (Task) Fields() []schema.Field {
	return []schema.Field{`+tc.field+`}
}
`), 0o600))
			g := NewGenerator(dir, dir)
			require.NoError(t, g.Generate())
			assert.Empty(t, g.Diagnostics())
			defs, err := NewASTParser().ParseDirectory(dir)
			require.NoError(t, err)
			require.Len(t, defs, 1)
			require.Len(t, defs[0].Fields, 1)
			field := defs[0].Fields[0]
			assert.Equal(t, tc.value, field.Default)
			generated, err := os.ReadFile(filepath.Join(dir, "gen.go"))
			require.NoError(t, err)
			assert.Contains(t, string(generated), "schema.Default("+tc.literal+")")
			if tc.name == "concatenation and siblings" {
				assert.Equal(t, 3, field.Options["max_length"])
				assert.Equal(t, []string{"open", "ab"}, field.Options["choices"])
				assert.Contains(t, string(generated), "schema.MaxLength(3)")
			}
		})
	}
}

func TestGenerateRejectsRuntimeDefaults(t *testing.T) {
	for _, expr := range []string{"dynamic", "load()", "dynamic + 1", "Base"} {
		t.Run(expr, func(t *testing.T) {
			dir := t.TempDir()
			source := `package models
import "github.com/gosaz-dev/gosaz/schema"
type Task struct { TaskGenerated }
var dynamic = 2
const Base = 2
func load() int { return 2 }
func (Task) Fields() []schema.Field {
	Base := dynamic
	_ = Base
	return []schema.Field{schema.Int64Field("priority", schema.Default(` + expr + `))}
}
`
			require.NoError(t, os.WriteFile(filepath.Join(dir, "models.go"), []byte(source), 0o600))
			err := NewGenerator(dir, dir).Generate()
			require.ErrorContains(t, err, "Default")
			require.ErrorContains(t, err, expr)
			assert.NoFileExists(t, filepath.Join(dir, "gen.go"))
		})
	}
}

func TestImportedConstantDefaults(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/constantfixture\n\ngo 1.26.11\n"), 0o600))
	rolesDir := filepath.Join(dir, "roles")
	require.NoError(t, os.Mkdir(rolesDir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(rolesDir, "roles.go"), []byte(`package roles
type Role string
const Admin Role = "admin"
var Dynamic = "guest"
`), 0o600))
	source := `package models
import (
	"net/http"
	"example.com/constantfixture/roles"
	"github.com/gosaz-dev/gosaz/schema"
)
type Task struct { TaskGenerated }
func (Task) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("status", schema.Default(http.StatusOK)),
		schema.StringField("role", schema.Default(%s)),
	}
}
`
	models := filepath.Join(dir, "models.go")
	require.NoError(t, os.WriteFile(models, []byte(fmt.Sprintf(source, "roles.Admin")), 0o600))

	t.Run("directory", func(t *testing.T) {
		defs, err := NewASTParser().ParseDirectory(dir)
		require.NoError(t, err)
		require.Len(t, defs, 1)
		require.Len(t, defs[0].Fields, 2)
		assert.Equal(t, 200, defs[0].Fields[0].Default)
		assert.Equal(t, "admin", defs[0].Fields[1].Default)
	})
	t.Run("file", func(t *testing.T) {
		defs, err := NewASTParser().ParseFile(models)
		require.NoError(t, err)
		require.Len(t, defs, 1)
		require.Len(t, defs[0].Fields, 2)
		assert.Equal(t, 200, defs[0].Fields[0].Default)
		assert.Equal(t, "admin", defs[0].Fields[1].Default)
	})
	t.Run("runtime value", func(t *testing.T) {
		require.NoError(t, os.WriteFile(models, []byte(fmt.Sprintf(source, "roles.Dynamic")), 0o600))
		err := NewGenerator(dir, dir).Generate()
		require.ErrorContains(t, err, "models.go:11:")
		assert.ErrorContains(t, err, "Default(roles.Dynamic) requires a static")
		assert.NoFileExists(t, filepath.Join(dir, "gen.go"))
	})
}

func TestGeneratedLargeIntegerDefaultsBuildOn386(t *testing.T) {
	dir := t.TempDir()
	root, err := filepath.Abs("..")
	require.NoError(t, err)
	mod := fmt.Sprintf("module example.com/defaultfixture\n\ngo 1.26.11\n\nrequire github.com/gosaz-dev/gosaz v0.0.0\nreplace github.com/gosaz-dev/gosaz => %q\n", root)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte(mod), 0o600))
	sum, err := os.ReadFile(filepath.Join(root, "go.sum"))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.sum"), sum, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "models.go"), []byte(`package models
import "github.com/gosaz-dev/gosaz/schema"
type Task struct { TaskGenerated }
func (Task) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("positive", schema.Default(int64(1<<40))),
		schema.Int64Field("negative", schema.Default(-int64(1<<40))),
	}
}
`), 0o600))
	require.NoError(t, NewGenerator(dir, dir).Generate())
	cmd := exec.Command("go", "build", "-mod=mod", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOARCH=386", "CGO_ENABLED=0", "GOWORK=off")
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s", output)
}
