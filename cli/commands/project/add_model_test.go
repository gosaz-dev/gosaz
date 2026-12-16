package project

import (
	"bytes"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/stretchr/testify/require"
)

// generateFieldCode must emit the functional constructors the schema package
// exports; the builder form (schema.String("x").Build()) does not compile.
func TestGenerateFieldCodeUsesFunctionalConstructors(t *testing.T) {
	cases := []struct {
		field FieldDefinition
		want  string
	}{
		{FieldDefinition{Name: "title", Type: "String", Required: true, MaxLength: 200},
			`schema.StringField("title", schema.MaxLength(200), schema.Required())`},
		{FieldDefinition{Name: "views", Type: "Int64", Default: "0"},
			`schema.Int64Field("views", schema.Default(0))`},
		{FieldDefinition{Name: "published", Type: "Bool"}, `schema.BoolField("published")`},
		{FieldDefinition{Name: "sent_at", Type: "Time", Unique: true}, `schema.TimeField("sent_at", schema.Unique())`},
		{FieldDefinition{Name: "price", Type: "Float64"}, `schema.Float64Field("price")`},
	}
	for _, tc := range cases {
		require.Equal(t, tc.want, generateFieldCode(tc.field))
	}
}

func TestGenerateModelCodeParses(t *testing.T) {
	code := "package blog\n\nimport \"github.com/gosaz-dev/gosaz/schema\"\n" +
		generateModelCode("Post", "posts", []FieldDefinition{{Name: "title", Type: "String", Required: true}})
	_, err := parser.ParseFile(token.NewFileSet(), "models.go", code, 0)
	require.NoError(t, err)
	require.Contains(t, code, `schema.Int64Field("id", schema.Primary(), schema.AutoIncrement())`)
	require.NotContains(t, code, ".Build()")
}

func TestAddModelScaffoldsCompilableSchema(t *testing.T) {
	root := scaffoldProject(t)
	scaffoldRun(t, NewAddAppCommand(), nil, "tasks")
	path := filepath.Join(root, "app", "tasks", "models.go")
	start := readScaffold(t, path)
	for _, tc := range []struct {
		name, source, model, table, qualifier string
	}{
		{"app stub", start, "Task", "tasks", "schema"},
		{"fresh file", "", "OrderItem", "order_items", "schema"},
		{"existing imports", "package tasks\n\nimport \"time\"\n\nvar _ time.Time\n", "Task", "tasks", "schema"},
		{"existing schema alias", "package tasks\n\nimport fields \"github.com/gosaz-dev/gosaz/schema\"\n\nvar _ fields.Meta\n", "Task", "tasks", "fields"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.source == "" {
				require.NoError(t, os.Remove(path))
			} else {
				require.NoError(t, os.WriteFile(path, []byte(tc.source), 0600))
			}
			scaffoldRun(t, NewAddModelCommand(), []string{"--app", "tasks", "--field", "title:string:required", "--field", "due_on:time"}, tc.model)
			source := readScaffold(t, path)
			file, err := parser.ParseFile(token.NewFileSet(), path, source, 0)
			require.NoError(t, err)
			require.Equal(t, "tasks", file.Name.Name)
			var imports []string
			for _, spec := range file.Imports {
				imports = append(imports, spec.Path.Value)
			}
			wantImports := []string{`"github.com/gosaz-dev/gosaz/schema"`}
			if tc.name == "existing imports" {
				wantImports = append(wantImports, `"time"`)
			}
			require.ElementsMatch(t, wantImports, imports)
			require.Contains(t, source, "\n\t"+tc.model+"Generated\n")
			require.Regexp(t, `TableName:\s+"`+tc.table+`"`, source)
			require.Contains(t, source, tc.qualifier+`.StringField("title", `+tc.qualifier+`.Required())`)
			require.Contains(t, source, tc.qualifier+`.TimeField("due_on")`)
		})
	}
}

func TestParseFieldSpecs(t *testing.T) {
	tests := []struct {
		name    string
		specs   []string
		want    []FieldDefinition
		wantErr string
	}{
		{
			name:  "basic string field",
			specs: []string{"title:string"},
			want: []FieldDefinition{
				{Name: "title", Type: "String"},
			},
		},
		{
			name:  "multiple fields with options",
			specs: []string{"title:String:required,max_length=200", "slug:string:required,unique,max_length=120", "views:int64:default=0", "published:bool:default=false", "price:float64:default=9.99", "published_at:time:required"},
			want: []FieldDefinition{
				{Name: "title", Type: "String", Required: true, MaxLength: 200},
				{Name: "slug", Type: "String", Required: true, Unique: true, MaxLength: 120},
				{Name: "views", Type: "Int64", Default: "0"},
				{Name: "published", Type: "Bool", Default: "false"},
				{Name: "price", Type: "Float64", Default: "9.99"},
				{Name: "published_at", Type: "Time", Required: true},
			},
		},
		{
			name:  "type aliases and string default quoting",
			specs: []string{"count:int:required", "ratio:float:default=0.5", "status:string:default=draft"},
			want: []FieldDefinition{
				{Name: "count", Type: "Int64", Required: true},
				{Name: "ratio", Type: "Float64", Default: "0.5"},
				{Name: "status", Type: "String", Default: `"draft"`},
			},
		},
		{
			name:    "missing type",
			specs:   []string{"title"},
			wantErr: "name:type",
		},
		{
			name:    "empty name",
			specs:   []string{":string"},
			wantErr: "field name",
		},
		{
			name:    "invalid field name",
			specs:   []string{"123bad:string"},
			wantErr: "invalid field name",
		},
		{
			name:    "uppercase field name rejected",
			specs:   []string{"Title:string"},
			wantErr: "invalid field name",
		},
		{
			name:    "leading underscore field name rejected",
			specs:   []string{"_secret:string"},
			wantErr: "invalid field name",
		},
		{
			name:    "hyphen in field name rejected",
			specs:   []string{"first-name:string"},
			wantErr: "invalid field name",
		},
		{
			name:    "non-ascii field name rejected",
			specs:   []string{"café:string"},
			wantErr: "invalid field name",
		},
		{
			name:    "reserved id field name rejected",
			specs:   []string{"id:int64"},
			wantErr: "reserved",
		},
		{
			name:    "non-finite float NaN rejected",
			specs:   []string{"score:float64:default=NaN"},
			wantErr: "finite",
		},
		{
			name:    "non-finite float Inf rejected",
			specs:   []string{"score:float64:default=Inf"},
			wantErr: "finite",
		},
		{
			name:    "non-finite float +Inf rejected",
			specs:   []string{"score:float64:default=+Inf"},
			wantErr: "finite",
		},
		{
			name:    "non-finite float -Inf rejected",
			specs:   []string{"score:float64:default=-Inf"},
			wantErr: "finite",
		},
		{
			name:  "canonical int float bool and quoted string defaults",
			specs: []string{"n:int64:default=+007", "r:float64:default=01.50", "ok:bool:default=1", `s:string:default="draft"`},
			want: []FieldDefinition{
				{Name: "n", Type: "Int64", Default: "7"},
				{Name: "r", Type: "Float64", Default: "1.5"},
				{Name: "ok", Type: "Bool", Default: "true"},
				{Name: "s", Type: "String", Default: `"draft"`},
			},
		},
		{
			name:    "unsupported type",
			specs:   []string{"title:blob"},
			wantErr: "unsupported field type",
		},
		{
			name:    "empty option segment",
			specs:   []string{"title:string:"},
			wantErr: "empty field option",
		},
		{
			name:    "unknown option",
			specs:   []string{"title:string:bogus"},
			wantErr: "unknown field option",
		},
		{
			name:    "invalid max_length",
			specs:   []string{"title:string:max_length=abc"},
			wantErr: "max_length",
		},
		{
			name:    "non-positive max_length",
			specs:   []string{"title:string:max_length=0"},
			wantErr: "max_length",
		},
		{
			name:    "max_length on non-string",
			specs:   []string{"views:int64:max_length=10"},
			wantErr: "max_length",
		},
		{
			name:    "invalid int64 default",
			specs:   []string{"views:int64:default=abc"},
			wantErr: "invalid int64 default",
		},
		{
			name:    "invalid bool default",
			specs:   []string{"active:bool:default=maybe"},
			wantErr: "invalid bool default",
		},
		{
			name:    "duplicate field name",
			specs:   []string{"title:string", "title:int64"},
			wantErr: "duplicate field",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseFieldSpecs(tc.specs)
			if tc.wantErr != "" {
				require.Error(t, err)
				require.Contains(t, err.Error(), tc.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func setupTestAppForAddModel(t *testing.T, appName string) string {
	t.Helper()
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/shop\n\ngo 1.26.11\n"), 0600))
	appDir := filepath.Join(root, "app", appName)
	require.NoError(t, os.MkdirAll(appDir, 0700))
	modelsSrc := "package " + appName + "\n\nimport \"github.com/gosaz-dev/gosaz/schema\"\n"
	require.NoError(t, os.WriteFile(filepath.Join(appDir, "models.go"), []byte(modelsSrc), 0600))
	adminSrc := "package " + appName + "\n\nfunc init() {\n}\n"
	require.NoError(t, os.WriteFile(filepath.Join(appDir, "admin.go"), []byte(adminSrc), 0600))
	return root
}

func TestAddModelWithFieldFlags(t *testing.T) {
	root := setupTestAppForAddModel(t, "blog")
	origWD, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(root))
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	cmd := NewAddModelCommand().Definition()
	var out bytes.Buffer
	cmd.SetOut(&out)
	require.NoError(t, cmd.ParseFlags([]string{
		"--app", "blog",
		"--field", "title:string:required,max_length=200",
		"--field", "published:bool:default=false",
	}))

	err = NewAddModelCommand().Execute(&core.Context{Cmd: cmd}, []string{"Post"})
	require.NoError(t, err)

	content, err := os.ReadFile(filepath.Join(root, "app", "blog", "models.go"))
	require.NoError(t, err)
	src := string(content)
	_, err = parser.ParseFile(token.NewFileSet(), "models.go", src, 0)
	require.NoError(t, err)
	require.Contains(t, src, `type Post struct`)
	require.Contains(t, src, `schema.StringField("title", schema.MaxLength(200), schema.Required())`)
	require.Contains(t, src, `schema.BoolField("published", schema.Default(false))`)
}

func TestAddModelWithoutAdminGoSkipsRegistration(t *testing.T) {
	root := setupTestAppForAddModel(t, "blog")
	adminPath := filepath.Join(root, "app", "blog", "admin.go")
	require.NoError(t, os.Remove(adminPath))

	origWD, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(root))
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	cmd := NewAddModelCommand().Definition()
	var out bytes.Buffer
	cmd.SetOut(&out)
	require.NoError(t, cmd.ParseFlags([]string{"--app", "blog", "--field", "title:string:required"}))

	require.NoError(t, NewAddModelCommand().Execute(&core.Context{Cmd: cmd}, []string{"Post"}))

	models := readScaffold(t, filepath.Join(root, "app", "blog", "models.go"))
	require.Contains(t, models, "type Post struct")

	_, err = os.Stat(adminPath)
	require.True(t, errors.Is(err, fs.ErrNotExist), "admin.go must stay absent, got err=%v", err)
	require.Contains(t, out.String(), "skipped admin registration")
	require.Contains(t, out.String(), "admin.Register(&admin.Config[Post]{})")
}

func TestAddModelInsertsActiveAdminRegistration(t *testing.T) {
	root := setupTestAppForAddModel(t, "blog")

	origWD, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(root))
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	cmd := NewAddModelCommand().Definition()
	require.NoError(t, cmd.ParseFlags([]string{"--app", "blog", "--field", "title:string:required"}))

	require.NoError(t, NewAddModelCommand().Execute(&core.Context{Cmd: cmd}, []string{"Post"}))

	adminSrc := readScaffold(t, filepath.Join(root, "app", "blog", "admin.go"))
	require.Contains(t, adminSrc, `"github.com/gosaz-dev/gosaz/admin"`)
	require.Contains(t, adminSrc, "if _, err := admin.Register(&admin.Config[Post]{}); err != nil {")
	require.NotContains(t, adminSrc, "// if _, err := admin.Register")
	require.NotContains(t, adminSrc, "NewManager")
	require.NotContains(t, adminSrc, "schemaInstance")
}

func TestAddModelNoAdminFlagSkipsAdminRegistration(t *testing.T) {
	root := setupTestAppForAddModel(t, "blog")
	adminPath := filepath.Join(root, "app", "blog", "admin.go")
	beforeAdmin := readScaffold(t, adminPath)

	origWD, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(root))
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	cmd := NewAddModelCommand().Definition()
	require.NoError(t, cmd.ParseFlags([]string{"--app", "blog", "--no-admin", "--field", "tag_id:int64:required"}))

	require.NoError(t, NewAddModelCommand().Execute(&core.Context{Cmd: cmd}, []string{"PostTag"}))

	models := readScaffold(t, filepath.Join(root, "app", "blog", "models.go"))
	require.Contains(t, models, "type PostTag struct")
	require.Equal(t, beforeAdmin, readScaffold(t, adminPath))
}

func TestAddModelUpdatesScaffoldedAdminForMultipleModelsAndDeduplicates(t *testing.T) {
	root := scaffoldProject(t)
	scaffoldRun(t, NewAddAppCommand(), nil, "catalog")

	scaffoldRun(t, NewAddModelCommand(), []string{"--app", "catalog", "--field", "name:string:required"}, "Product")
	scaffoldRun(t, NewAddModelCommand(), []string{"--app", "catalog", "--field", "name:string:required"}, "Category")

	adminPath := filepath.Join(root, "app", "catalog", "admin.go")
	adminSrc := readScaffold(t, adminPath)
	_, err := parser.ParseFile(token.NewFileSet(), adminPath, adminSrc, parser.ParseComments)
	require.NoError(t, err, "admin.go must be valid Go:\n%s", adminSrc)
	require.Equal(t, 1, strings.Count(adminSrc, `"github.com/gosaz-dev/gosaz/admin"`), "admin import must not be duplicated:\n%s", adminSrc)
	require.Contains(t, adminSrc, "if _, err := admin.Register(&admin.Config[Product]{}); err != nil {")
	require.Contains(t, adminSrc, "if _, err := admin.Register(&admin.Config[Category]{}); err != nil {")
	require.Equal(t, 1, strings.Count(adminSrc, "func init()"), "admin.go must contain exactly one init():\n%s", adminSrc)

	// Adding Product a second time must not duplicate its registration.
	scaffoldRun(t, NewAddModelCommand(), []string{"--app", "catalog", "--field", "name:string:required"}, "Product")
	adminSrcAfter := readScaffold(t, adminPath)
	_, err = parser.ParseFile(token.NewFileSet(), adminPath, adminSrcAfter, parser.ParseComments)
	require.NoError(t, err, "admin.go must remain valid Go:\n%s", adminSrcAfter)
	require.Equal(t, 1, strings.Count(adminSrcAfter, "admin.Config[Product]"), "Product registration must not be duplicated:\n%s", adminSrcAfter)
	require.Equal(t, 1, strings.Count(adminSrcAfter, "admin.Config[Category]"), "Category registration must be preserved:\n%s", adminSrcAfter)
	require.Equal(t, 1, strings.Count(adminSrcAfter, "func init()"))
}

func TestAddModelUnreadableAdminLeavesModelsUnchanged(t *testing.T) {
	root := setupTestAppForAddModel(t, "blog")
	adminPath := filepath.Join(root, "app", "blog", "admin.go")
	modelsPath := filepath.Join(root, "app", "blog", "models.go")
	beforeModels := readScaffold(t, modelsPath)

	require.NoError(t, os.Remove(adminPath))
	require.NoError(t, os.Mkdir(adminPath, 0700))

	origWD, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(root))
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	cmd := NewAddModelCommand().Definition()
	var out bytes.Buffer
	cmd.SetOut(&out)
	require.NoError(t, cmd.ParseFlags([]string{"--app", "blog", "--field", "title:string:required"}))

	err = NewAddModelCommand().Execute(&core.Context{Cmd: cmd}, []string{"Post"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "cannot read")
	require.Equal(t, beforeModels, readScaffold(t, modelsPath), "models.go must remain unchanged when admin.go cannot be read")
}

func TestAddModelWithoutFieldsReturnsError(t *testing.T) {
	root := setupTestAppForAddModel(t, "blog")
	origWD, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(root))
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	cmd := NewAddModelCommand().Definition()
	require.NoError(t, cmd.ParseFlags([]string{"--app", "blog"}))

	err = NewAddModelCommand().Execute(&core.Context{Cmd: cmd}, []string{"Post"})
	require.EqualError(t, err, "at least one field required: pass --field name:type[:opt,...] (repeatable)")
}

func TestAddModelWithoutAppOutsideAppDirReturnsError(t *testing.T) {
	root := setupTestAppForAddModel(t, "blog")
	origWD, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(root))
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	cmd := NewAddModelCommand().Definition()
	require.NoError(t, cmd.ParseFlags([]string{"--field", "title:string:required"}))

	err = NewAddModelCommand().Execute(&core.Context{Cmd: cmd}, []string{"Post"})
	require.EqualError(t, err, "app name required: pass --app <name>")
}

func TestAddModelDetectsAppFromAppDir(t *testing.T) {
	root := setupTestAppForAddModel(t, "blog")
	origWD, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(filepath.Join(root, "app", "blog")))
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	cmd := NewAddModelCommand().Definition()
	var out bytes.Buffer
	cmd.SetOut(&out)
	require.NoError(t, cmd.ParseFlags([]string{"--field", "title:string:required"}))

	require.NoError(t, NewAddModelCommand().Execute(&core.Context{Cmd: cmd}, []string{"Post"}))
	models := readScaffold(t, filepath.Join(root, "app", "blog", "models.go"))
	require.Contains(t, models, "type Post struct")
}

func TestFormatFieldDefaultPreventsCodeInjection(t *testing.T) {
	payload := `"x"); os.Exit(1); ("`
	tests := []struct {
		name      string
		fieldType string
		spec      string
	}{
		{name: "string injection payload", fieldType: "String", spec: "title:string:default=" + payload},
		{name: "time injection payload", fieldType: "Time", spec: "created_at:time:default=" + payload},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fields, err := parseFieldSpecs([]string{tc.spec})
			require.NoError(t, err)
			require.Len(t, fields, 1)
			require.Equal(t, `"\"x\"); os.Exit(1); (\""`, fields[0].Default)

			code := "package blog\n\nimport \"github.com/gosaz-dev/gosaz/schema\"\n" +
				generateModelCode("Post", "posts", fields)
			file, err := parser.ParseFile(token.NewFileSet(), "models.go", code, 0)
			require.NoError(t, err, "generated code must be valid Go:\n%s", code)

			// Verify no os.Exit call was injected and schema.Default receives a single string literal.
			var sawDefaultCall bool
			ast.Inspect(file, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				ident, ok := sel.X.(*ast.Ident)
				if !ok {
					return true
				}
				if ident.Name == "os" && sel.Sel.Name == "Exit" {
					t.Fatalf("injected os.Exit call found in generated AST:\n%s", code)
				}
				if ident.Name == "schema" && sel.Sel.Name == "Default" {
					sawDefaultCall = true
					require.Len(t, call.Args, 1)
					lit, ok := call.Args[0].(*ast.BasicLit)
					require.True(t, ok, "schema.Default argument must be a basic literal, got %T", call.Args[0])
					require.Equal(t, token.STRING, lit.Kind)
				}
				return true
			})
			require.True(t, sawDefaultCall, "expected schema.Default call in generated AST")
		})
	}
}
