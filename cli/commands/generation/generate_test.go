package generation

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/gosaz-dev/gosaz/cli/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testUUIDModelSource = `package testmodels

import (
	"github.com/gosaz-dev/gosaz/schema"
)

type Document struct {
	schema.BaseSchema
}

func (Document) Fields() []schema.Field {
	return []schema.Field{
		schema.UUID("id").Primary().Build(),
		schema.String("title").Required().MaxLength(255).Build(),
	}
}

func (Document) Meta() schema.Meta {
	return schema.Meta{
		TableName: "test_documents",
		VerboseName: "Document",
	}
}

func (Document) Relations() []schema.Relation {
	return []schema.Relation{}
}

func (Document) Hooks() *schema.ModelHooks {
	return nil
}
`

const testStringPKModelSource = `package testmodels

import (
	"github.com/gosaz-dev/gosaz/schema"
)

type Category struct {
	schema.BaseSchema
}

func (Category) Fields() []schema.Field {
	return []schema.Field{
		schema.String("code").Primary().Build(),
		schema.String("title").Build(),
	}
}

func (Category) Meta() schema.Meta {
	return schema.Meta{
		TableName: "test_categories",
		VerboseName: "Category",
	}
}

func (Category) Relations() []schema.Relation {
	return []schema.Relation{}
}

func (Category) Hooks() *schema.ModelHooks {
	return nil
}
`

const testNoPKModelSource = `package testmodels

import "github.com/gosaz-dev/gosaz/schema"

type Log struct { schema.BaseSchema }

func (Log) Fields() []schema.Field {
	return []schema.Field{schema.String("message").Build()}
}
`

const testInt32PKModelSource = `package testmodels

import "github.com/gosaz-dev/gosaz/schema"

type Counter struct { schema.BaseSchema }

func (Counter) Fields() []schema.Field {
	return []schema.Field{schema.Int32("id").Primary().Build()}
}
`

func TestGenerateCommand_APIFlag_RejectsNonIntegerPrimaryKey(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "uuid primary key", source: testUUIDModelSource},
		{name: "string primary key", source: testStringPKModelSource},
		{name: "no primary key", source: testNoPKModelSource},
		{name: "int32 primary key", source: testInt32PKModelSource},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			modelFile := filepath.Join(tmpDir, "models.go")
			require.NoError(t, os.WriteFile(modelFile, []byte(tc.source), 0644))

			cmd := NewGenerateCommand()
			def := cmd.Definition()
			require.NoError(t, def.ParseFlags([]string{"--models", tmpDir}))

			ctx := &core.Context{Cmd: def}
			err := cmd.Execute(ctx, []string{})
			require.Error(t, err)
			if tc.name == "no primary key" {
				assert.Contains(t, err.Error(), "has no primary key")
			} else if tc.name == "int32 primary key" {
				assert.Contains(t, err.Error(), "require an int64 primary key")
			} else {
				assert.Contains(t, err.Error(), "non-integer primary key")
			}
			assert.NoFileExists(t, filepath.Join(tmpDir, "api.go"))
		})
	}
}

const testModelSource = `package testmodels

import (
	"github.com/gosaz-dev/gosaz/schema"
)

type Product struct {
	schema.BaseSchema
	ID int64
}

func (Product) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64("id").Primary().AutoIncrement().Build(),
		schema.String("name").Required().MaxLength(255).Build(),
		schema.Decimal("price").Required().Build(),
	}
}

func (Product) Meta() schema.Meta {
	return schema.Meta{
		TableName: "test_products",
		VerboseName: "Product",
	}
}

func (Product) Relations() []schema.Relation {
	return []schema.Relation{}
}

func (Product) Hooks() *schema.ModelHooks {
	return nil
}
`

func TestGenerateCommand_Definition(t *testing.T) {
	cmd := NewGenerateCommand()
	def := cmd.Definition()

	assert.Equal(t, "generate [app | app.Model ...]", def.Use)
	assert.NotNil(t, def.Flags().Lookup("models"))
	assert.Nil(t, def.Flags().Lookup("output"), "--output flag must be removed")
	noAPIFlag := def.Flags().Lookup("no-api")
	require.NotNil(t, noAPIFlag)
	assert.Equal(t, "false", noAPIFlag.DefValue)
	strictFlag := def.Flags().Lookup("strict")
	require.NotNil(t, strictFlag)
	assert.Equal(t, "true", strictFlag.DefValue)
	checkFlag := def.Flags().Lookup("check")
	require.NotNil(t, checkFlag)
	assert.Equal(t, "false", checkFlag.DefValue)
	dryRunFlag := def.Flags().Lookup("dry-run")
	require.NotNil(t, dryRunFlag)
	assert.Equal(t, "false", dryRunFlag.DefValue)
}

func TestGenerateCommand_APIDefaultAndNoAPI(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		expectAPI bool
	}{
		{
			name:      "default generates API",
			args:      []string{},
			expectAPI: true,
		},
		{
			name:      "with --no-api flag",
			args:      []string{"--no-api"},
			expectAPI: false,
		},
	}

	var genGoOutputs [][]byte

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			modelFile := filepath.Join(tmpDir, "models.go")
			require.NoError(t, os.WriteFile(modelFile, []byte(testModelSource), 0644))

			cmd := NewGenerateCommand()
			def := cmd.Definition()

			allArgs := append([]string{"--models", tmpDir}, tc.args...)
			require.NoError(t, def.ParseFlags(allArgs))

			ctx := &core.Context{
				Cmd: def,
			}

			err := cmd.Execute(ctx, []string{})
			require.NoError(t, err)

			// gen.go should always be produced
			genFile := filepath.Join(tmpDir, "gen.go")
			require.FileExists(t, genFile)
			genBytes, err := os.ReadFile(genFile)
			require.NoError(t, err)
			assert.Contains(t, string(genBytes), "type ProductGenerated struct")
			assert.Contains(t, string(genBytes), "var ProductObjects = orm.MustNewManager[Product]")
			genGoOutputs = append(genGoOutputs, genBytes)

			// api.go check
			apiFile := filepath.Join(tmpDir, "api.go")
			if tc.expectAPI {
				assert.FileExists(t, apiFile)
				apiBytes, err := os.ReadFile(apiFile)
				require.NoError(t, err)
				assert.NotContains(t, string(apiBytes), "DO NOT EDIT")
				assert.Contains(t, string(apiBytes), "type ProductSerializer struct")
				assert.Contains(t, string(apiBytes), "type ProductViewSet struct")
				assert.Contains(t, string(apiBytes), "RegisterAPIRoutes(router *gosazhttp.Router)")
			} else {
				assert.NoFileExists(t, apiFile)
			}
		})
	}

	// Verify that other generated files (gen.go) are identical in both runs
	require.Len(t, genGoOutputs, 2)
	assert.Equal(t, genGoOutputs[0], genGoOutputs[1], "gen.go should be identical in both runs")
}

func TestGenerateCommand_AppDirectory_APIDefaultAndNoAPI(t *testing.T) {
	tests := []struct {
		name      string
		noAPI     bool
		expectAPI bool
	}{
		{
			name:      "app mode default generates API",
			noAPI:     false,
			expectAPI: true,
		},
		{
			name:      "app mode with --no-api flag",
			noAPI:     true,
			expectAPI: false,
		},
	}

	var genGoOutputs [][]byte

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			appDir := filepath.Join(tmpDir, "app", "catalog")
			require.NoError(t, os.MkdirAll(appDir, 0755))
			modelFile := filepath.Join(appDir, "models.go")
			require.NoError(t, os.WriteFile(modelFile, []byte(testModelSource), 0644))

			cmd := NewGenerateCommand()
			def := cmd.Definition()

			args := []string{"--models", filepath.Join(tmpDir, "app")}
			if tc.noAPI {
				args = append(args, "--no-api")
			}
			require.NoError(t, def.ParseFlags(args))

			ctx := &core.Context{
				Cmd: def,
			}

			err := cmd.Execute(ctx, []string{})
			require.NoError(t, err)

			genFile := filepath.Join(appDir, "gen.go")
			require.FileExists(t, genFile)
			genBytes, err := os.ReadFile(genFile)
			require.NoError(t, err)
			genGoOutputs = append(genGoOutputs, genBytes)

			apiFile := filepath.Join(appDir, "api.go")
			if tc.expectAPI {
				assert.FileExists(t, apiFile)
			} else {
				assert.NoFileExists(t, apiFile)
			}
		})
	}

	require.Len(t, genGoOutputs, 2)
	assert.Equal(t, genGoOutputs[0], genGoOutputs[1], "gen.go should be identical in both runs")
}

func TestGenerateStrictReportsUnsupportedExpressions(t *testing.T) {
	modelsDir := t.TempDir()
	filename := filepath.Join(modelsDir, "models.go")
	source := `package models
import "github.com/gosaz-dev/gosaz/schema"
type Product struct { schema.BaseSchema }
func (Product) Fields() []schema.Field {
	return []schema.Field{defaultFields()}
}
func defaultFields() schema.Field { return schema.StringField("name") }
`
	if err := os.WriteFile(filename, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}

	if output, err := executeGenerate(t, modelsDir, false); err != nil {
		t.Fatalf("non-strict generation failed: %v", err)
	} else if !strings.Contains(output, "warning: "+filename+":5:") {
		t.Fatalf("warning did not name file and line: %q", output)
	}
	if output, err := executeGenerate(t, modelsDir, true); err == nil {
		t.Fatal("strict generation succeeded")
	} else if !strings.Contains(err.Error(), "generation found 1 model expressions") || !strings.Contains(output, "warning: "+filename+":5:") {
		t.Fatalf("strict error/output = %v / %q", err, output)
	}
}

func TestGenerateStrictLeavesPreviousOutputIntact(t *testing.T) {
	modelsDir := t.TempDir()
	filename := filepath.Join(modelsDir, "models.go")
	valid := `package models
import "github.com/gosaz-dev/gosaz/schema"
type Product struct { schema.BaseSchema }
func (Product) Fields() []schema.Field {
	return []schema.Field{schema.StringField("name")}
}
`
	if err := os.WriteFile(filename, []byte(valid), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := executeGenerate(t, modelsDir, false); err != nil {
		t.Fatalf("initial generation failed: %v", err)
	}
	genFile := filepath.Join(modelsDir, "gen.go")
	before, err := os.ReadFile(genFile)
	if err != nil {
		t.Fatal(err)
	}
	unsupported := `package models
import "github.com/gosaz-dev/gosaz/schema"
type Product struct { schema.BaseSchema }
func (Product) Fields() []schema.Field {
	return []schema.Field{defaultFields()}
}
func defaultFields() schema.Field { return schema.StringField("name") }
`
	if err := os.WriteFile(filename, []byte(unsupported), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := executeGenerate(t, modelsDir, true); err == nil {
		t.Fatal("strict generation succeeded")
	}
	after, err := os.ReadFile(genFile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("strict run truncated previously generated file")
	}
}

func TestGenerateApps_InvalidLaterAPIModelPreservesEarlierGeneratedFiles(t *testing.T) {
	root := t.TempDir()
	appsDir := filepath.Join(root, "app")
	firstDir := filepath.Join(appsDir, "a_valid")
	secondDir := filepath.Join(appsDir, "z_invalid")
	require.NoError(t, os.MkdirAll(firstDir, 0o755))
	require.NoError(t, os.MkdirAll(secondDir, 0o755))

	valid := `package valid
import "github.com/gosaz-dev/gosaz/schema"
type Product struct { schema.BaseSchema; ID int64 }
func (Product) Fields() []schema.Field {
	return []schema.Field{schema.Int64("id").Primary().AutoIncrement().Build()}
}
`
	invalid := `package invalid
import "github.com/gosaz-dev/gosaz/schema"
type ManualKey struct { schema.BaseSchema }
func (ManualKey) Fields() []schema.Field {
	return []schema.Field{schema.Int64("id").Primary().Build()}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(firstDir, "models.go"), []byte(valid), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(secondDir, "models.go"), []byte(invalid), 0o600))

	oldGen := []byte("// Code generated by gosaz. DO NOT EDIT.\npackage valid\n")
	oldAPI := []byte("package valid\n// previous generated API\n")
	require.NoError(t, os.WriteFile(filepath.Join(firstDir, "gen.go"), oldGen, 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(firstDir, "api.go"), oldAPI, 0o600))

	command := NewGenerateCommand().Definition()
	require.NoError(t, command.Flags().Set("models", appsDir))
	err := NewGenerateCommand().Execute(&core.Context{Cmd: command}, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ManualKey")

	gotGen, readErr := os.ReadFile(filepath.Join(firstDir, "gen.go"))
	require.NoError(t, readErr)
	gotAPI, readErr := os.ReadFile(filepath.Join(firstDir, "api.go"))
	require.NoError(t, readErr)
	assert.Equal(t, oldGen, gotGen)
	assert.Equal(t, oldAPI, gotAPI)
}

func TestGenerateCommand_AppDirectory_SkipsExistingAPIFile(t *testing.T) {
	tmpDir := t.TempDir()
	appsDir := filepath.Join(tmpDir, "app")
	customDir := filepath.Join(appsDir, "custom")
	freshDir := filepath.Join(appsDir, "fresh")
	require.NoError(t, os.MkdirAll(customDir, 0o755))
	require.NoError(t, os.MkdirAll(freshDir, 0o755))

	require.NoError(t, os.WriteFile(filepath.Join(customDir, "models.go"), []byte(testModelSource), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(freshDir, "models.go"), []byte(testModelSource), 0o600))
	customAPI := []byte("package testmodels\n\n// custom user-edited API\n")
	require.NoError(t, os.WriteFile(filepath.Join(customDir, "api.go"), customAPI, 0o600))

	command := NewGenerateCommand().Definition()
	require.NoError(t, command.Flags().Set("models", appsDir))
	require.NoError(t, NewGenerateCommand().Execute(&core.Context{Cmd: command}, nil))

	gotCustomAPI, err := os.ReadFile(filepath.Join(customDir, "api.go"))
	require.NoError(t, err)
	assert.Equal(t, customAPI, gotCustomAPI)
	assert.FileExists(t, filepath.Join(customDir, "gen.go"))
	assert.FileExists(t, filepath.Join(freshDir, "gen.go"))
	assert.FileExists(t, filepath.Join(freshDir, "api.go"))
}

func TestGenerateRejectsUnreadableAppModels(t *testing.T) {
	appDir := filepath.Join(t.TempDir(), "app")
	broken := filepath.Join(appDir, "catalog", "models.go")
	require.NoError(t, os.MkdirAll(filepath.Dir(broken), 0755))
	require.NoError(t, os.Symlink(filepath.Join(appDir, "gone"), broken))
	good := filepath.Join(appDir, "valid", "models.go")
	require.NoError(t, os.MkdirAll(filepath.Dir(good), 0755))
	require.NoError(t, os.WriteFile(good, []byte(testNoPKModelSource), 0600))
	_, err := executeGenerate(t, appDir, true)
	require.ErrorContains(t, err, broken)
}

func TestGenerateRelationColumns(t *testing.T) {
	const source = `package models
import "github.com/gosaz-dev/gosaz/schema"
type List struct { schema.BaseSchema; ListGenerated }
func (List) Fields() []schema.Field {
	return []schema.Field{schema.Int64Field("id", schema.Primary(), schema.AutoIncrement())}
}
type Task struct { schema.BaseSchema; TaskGenerated }
func (Task) Fields() []schema.Field {
	return []schema.Field{COLUMN}
}
func (Task) Relations() []schema.Relation {
	return []schema.Relation{schema.RELATION("list_id", "List")}
}
`
	for _, relation := range []string{"ForeignKeyField", "OneToOneField", "ManyToManyField"} {
		t.Run(relation, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "models.go")
			models := strings.ReplaceAll(source, "RELATION", relation)
			require.NoError(t, os.WriteFile(path, []byte(strings.ReplaceAll(models, "COLUMN", "")), 0600))
			_, err := executeGenerate(t, dir, false)
			if relation == "ManyToManyField" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, `Task.list_id: `+relation+` "list_id" has no column; add schema.Int64Field("list_id") to Fields()`)
			require.NoFileExists(t, filepath.Join(dir, "gen.go"))

			require.NoError(t, os.WriteFile(path, []byte(strings.ReplaceAll(models, "COLUMN", `schema.Int64Field("list_id")`)), 0600))
			_, err = executeGenerate(t, dir, false)
			require.NoError(t, err)
			generated, err := os.ReadFile(filepath.Join(dir, "gen.go"))
			require.NoError(t, err)
			require.Regexp(t, `ListId\s+int64`, string(generated))
		})
	}
}

func executeGenerate(t *testing.T, modelsDir string, strict bool) (string, error) {
	t.Helper()
	command := NewGenerateCommand().Definition()
	if err := command.Flags().Set("models", modelsDir); err != nil {
		t.Fatal(err)
	}
	if err := command.Flags().Set("no-api", "true"); err != nil {
		t.Fatal(err)
	}
	if err := command.Flags().Set("strict", strconv.FormatBool(strict)); err != nil {
		t.Fatal(err)
	}
	read, write, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	original := os.Stderr
	os.Stderr = write
	err = NewGenerateCommand().Execute(&core.Context{Cmd: command}, nil)
	_ = write.Close()
	os.Stderr = original
	output, readErr := io.ReadAll(read)
	_ = read.Close()
	if readErr != nil {
		t.Fatal(readErr)
	}
	return string(output), err
}
