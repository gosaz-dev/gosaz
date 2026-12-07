package generator

import (
	"errors"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"text/template"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteTemplate_FailurePreservesDestinationAndCleansTemp(t *testing.T) {
	tmpDir := t.TempDir()
	dest := filepath.Join(tmpDir, "output.go")

	initialContent := []byte("// initial valid file content\npackage test\n")
	require.NoError(t, os.WriteFile(dest, initialContent, 0640))

	failTmpl := template.Must(template.New("fail").Funcs(template.FuncMap{
		"failFunc": func() (string, error) {
			return "", errors.New("template execution failure")
		},
	}).Parse("partially written text before error: {{failFunc}} after text"))

	w := NewWriter()
	err := w.writeTemplate(failTmpl, nil, dest)
	require.Error(t, err)

	// Verify destination file is byte-for-byte unchanged
	content, err := os.ReadFile(dest)
	require.NoError(t, err)
	assert.Equal(t, initialContent, content, "destination file must be byte-for-byte unchanged")

	// Verify permissions are preserved
	fi, err := os.Stat(dest)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0640), fi.Mode().Perm())

	// Verify no temp files left behind
	matches, err := filepath.Glob(filepath.Join(tmpDir, ".*tmp*"))
	require.NoError(t, err)
	assert.Empty(t, matches, "no temp files should remain")

	entries, err := os.ReadDir(tmpDir)
	require.NoError(t, err)
	assert.Len(t, entries, 1)
	assert.Equal(t, "output.go", entries[0].Name())
}

func TestWriteTemplate_SuccessReplacesContentAndPreservesPermissions(t *testing.T) {
	tmpDir := t.TempDir()
	dest := filepath.Join(tmpDir, "success.go")

	initialContent := []byte(generatedHeader + "\n// old content\n")
	require.NoError(t, os.WriteFile(dest, initialContent, 0750))

	succTmpl := template.Must(template.New("success").Parse("package {{.Package}}\n// new content\n"))
	data := map[string]string{"Package": "mypkg"}

	w := NewWriter()
	err := w.writeTemplate(succTmpl, data, dest)
	require.NoError(t, err)

	// Verify destination content is replaced fully
	content, err := os.ReadFile(dest)
	require.NoError(t, err)
	assert.Equal(t, "package mypkg\n// new content\n", string(content))

	// Verify previous file's permissions are preserved
	fi, err := os.Stat(dest)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0750), fi.Mode().Perm())

	// Verify no temp files left behind
	matches, err := filepath.Glob(filepath.Join(tmpDir, ".*tmp*"))
	require.NoError(t, err)
	assert.Empty(t, matches)
}

func TestWriteTemplate_DefaultPermissionsWhenFileDoesNotExist(t *testing.T) {
	tmpDir := t.TempDir()
	dest := filepath.Join(tmpDir, "new_file.go")

	succTmpl := template.Must(template.New("new").Parse("package test\n"))

	w := NewWriter()
	err := w.writeTemplate(succTmpl, nil, dest)
	require.NoError(t, err)

	// Verify file was created
	content, err := os.ReadFile(dest)
	require.NoError(t, err)
	assert.Equal(t, "package test\n", string(content))

	// Verify new-file permissions respect the process umask.
	fi, err := os.Stat(dest)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o666&^processUmask()), fi.Mode().Perm())

	// Verify no temp files left behind
	matches, err := filepath.Glob(filepath.Join(tmpDir, ".*tmp*"))
	require.NoError(t, err)
	assert.Empty(t, matches)
}

func TestWriteTemplate_DanglingSymlinkCreatesTargetThroughLink(t *testing.T) {
	tmpDir := t.TempDir()
	targetDir := filepath.Join(tmpDir, "generated")
	require.NoError(t, os.Mkdir(targetDir, 0755))
	// The link target does not exist yet; only its parent directory does.
	link := filepath.Join(tmpDir, "gen.go")
	require.NoError(t, os.Symlink(filepath.Join("generated", "models.go"), link))

	tmpl := template.Must(template.New("dangling").Parse("new contents\n"))
	require.NoError(t, NewWriter().writeTemplate(tmpl, nil, link))

	target := filepath.Join(targetDir, "models.go")
	contents, err := os.ReadFile(target)
	require.NoError(t, err)
	assert.Equal(t, "new contents\n", string(contents))
	info, err := os.Lstat(link)
	require.NoError(t, err)
	assert.NotZero(t, info.Mode()&os.ModeSymlink, "gen.go must still be a symlink")
}

func TestWriteTemplate_RefusesToOverwriteReadOnlyFile(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("read-only permission bits do not apply to root")
	}
	tmpDir := t.TempDir()
	initialContent := []byte(generatedHeader + "\n// protected content\n")

	readOnly := filepath.Join(tmpDir, "protected.go")
	require.NoError(t, os.WriteFile(readOnly, initialContent, 0444))

	tmpl := template.Must(template.New("readonly").Parse("new contents\n"))
	err := NewWriter().writeTemplate(tmpl, nil, readOnly)
	require.Error(t, err)
	assert.Contains(t, err.Error(), readOnly)

	content, readErr := os.ReadFile(readOnly)
	require.NoError(t, readErr)
	assert.Equal(t, initialContent, content, "read-only file must be left unchanged")

	// A regularly writable file in the same directory is still replaced.
	writable := filepath.Join(tmpDir, "writable.go")
	require.NoError(t, os.WriteFile(writable, []byte(generatedHeader+"\n// old\n"), 0644))
	require.NoError(t, NewWriter().writeTemplate(tmpl, nil, writable))
	content, readErr = os.ReadFile(writable)
	require.NoError(t, readErr)
	assert.Equal(t, "new contents\n", string(content))
}

func TestWriteTemplate_UpdatesSymlinkTargetWithoutReplacingLink(t *testing.T) {
	tmpDir := t.TempDir()
	targetDir := filepath.Join(tmpDir, "generated")
	require.NoError(t, os.Mkdir(targetDir, 0755))
	target := filepath.Join(targetDir, "models.go")
	require.NoError(t, os.WriteFile(target, []byte(generatedHeader+"\nold contents\n"), 0644))
	link := filepath.Join(tmpDir, "gen.go")
	require.NoError(t, os.Symlink(filepath.Join("generated", "models.go"), link))

	tmpl := template.Must(template.New("symlink").Parse("new contents\n"))
	require.NoError(t, NewWriter().writeTemplate(tmpl, nil, link))

	contents, err := os.ReadFile(target)
	require.NoError(t, err)
	assert.Equal(t, "new contents\n", string(contents))
	info, err := os.Lstat(link)
	require.NoError(t, err)
	assert.NotZero(t, info.Mode()&os.ModeSymlink)
}

func TestWriteCombinedAndAPI_SecondRenameFailureRestoresGen(t *testing.T) {
	tmpDir := t.TempDir()
	genPath := filepath.Join(tmpDir, "gen.go")
	apiPath := filepath.Join(tmpDir, "api.go")
	oldGen := []byte(generatedHeader + "\nold generated models\n")
	require.NoError(t, os.WriteFile(genPath, oldGen, 0640))

	writer := NewWriter()
	writer.link = func(oldPath, newPath string) error {
		if newPath == apiPath {
			return errors.New("injected second rename failure")
		}
		return os.Link(oldPath, newPath)
	}
	definitions := []*ModelDefinition{{
		Package: "models",
		Name:    "Product",
		Fields: []FieldDefinition{{
			Name:          "id",
			Type:          "Int64",
			GoType:        "int64",
			PrimaryKey:    true,
			AutoIncrement: true,
		}},
	}}

	err := writer.WriteCombinedAndAPI(definitions, tmpDir)
	require.ErrorContains(t, err, "injected second rename failure")
	genContents, readErr := os.ReadFile(genPath)
	require.NoError(t, readErr)
	assert.Equal(t, oldGen, genContents)
	assert.NoFileExists(t, apiPath)
	genInfo, statErr := os.Stat(genPath)
	require.NoError(t, statErr)
	assert.Equal(t, os.FileMode(0640), genInfo.Mode().Perm())
	matches, globErr := filepath.Glob(filepath.Join(tmpDir, ".*.*-*"))
	require.NoError(t, globErr)
	assert.Empty(t, matches)
}

func TestWriteCombinedAndAPI_SkipsExistingAPIFile(t *testing.T) {
	tmpDir := t.TempDir()
	genPath := filepath.Join(tmpDir, "gen.go")
	apiPath := filepath.Join(tmpDir, "api.go")
	customAPI := []byte("package models\n\n// custom user-edited API\n")
	require.NoError(t, os.WriteFile(genPath, []byte(generatedHeader+"\nold gen\n"), 0644))
	require.NoError(t, os.WriteFile(apiPath, customAPI, 0600))
	definitions := []*ModelDefinition{{
		Package: "models",
		Name:    "Product",
		Fields: []FieldDefinition{{
			Name: "id", Type: "Int64", GoType: "int64", PrimaryKey: true, AutoIncrement: true,
		}},
	}}

	require.NoError(t, NewWriter().WriteCombinedAndAPI(definitions, tmpDir))
	gotAPI, err := os.ReadFile(apiPath)
	require.NoError(t, err)
	assert.Equal(t, customAPI, gotAPI)
	gotGen, err := os.ReadFile(genPath)
	require.NoError(t, err)
	assert.Contains(t, string(gotGen), "type ProductGenerated struct")
}

func TestWriteCombinedAndAPI_SuccessRemovesDestinationBackups(t *testing.T) {
	tmpDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "gen.go"), []byte(generatedHeader+"\nold gen\n"), 0644))
	definitions := []*ModelDefinition{{
		Package: "models",
		Name:    "Product",
		Fields: []FieldDefinition{{
			Name: "id", Type: "Int64", GoType: "int64", PrimaryKey: true, AutoIncrement: true,
		}},
	}}

	require.NoError(t, NewWriter().WriteCombinedAndAPI(definitions, tmpDir))
	backups, err := filepath.Glob(filepath.Join(tmpDir, ".*.bak-*"))
	require.NoError(t, err)
	assert.Empty(t, backups)
}

func TestRenderCombinedAndAPI_AreGofmtClean(t *testing.T) {
	defs := []*ModelDefinition{{
		Package: "blog",
		Name:    "Article",
		Meta:    MetaDefinition{TableName: "articles"},
		Fields: []FieldDefinition{
			{Name: "id", Type: "Int64Field", GoType: "int64", PrimaryKey: true, AutoIncrement: true},
			{Name: "title", Type: "StringField", GoType: "string", Required: true},
			{Name: "published_at", Type: "TimeField", GoType: "*time.Time"},
		},
	}}

	w := NewWriter()
	genSrc, err := w.renderCombined(defs)
	require.NoError(t, err)
	formattedGen, err := format.Source(genSrc)
	require.NoError(t, err)
	assert.Equal(t, string(formattedGen), string(genSrc), "gen.go output must be gofmt-clean")
	assert.Contains(t, string(genSrc), generatedHeader)

	apiSrc, err := w.renderAPI("blog", allAPIModels(defs), true)
	require.NoError(t, err)
	formattedAPI, err := format.Source(apiSrc)
	require.NoError(t, err)
	assert.Equal(t, string(formattedAPI), string(apiSrc), "api.go output must be gofmt-clean")
	assert.NotContains(t, string(apiSrc), "DO NOT EDIT")
}

func TestWriteCombinedAndAPI_SkipsSymlinkAPIFile(t *testing.T) {
	defs := []*ModelDefinition{{
		Package: "models",
		Name:    "Product",
		Fields: []FieldDefinition{{
			Name: "id", Type: "Int64", GoType: "int64", PrimaryKey: true, AutoIncrement: true,
		}},
	}}

	t.Run("valid symlink", func(t *testing.T) {
		tmpDir := t.TempDir()
		target := filepath.Join(tmpDir, "real_api.go")
		customAPI := []byte("package models\n\n// symlinked custom api\n")
		require.NoError(t, os.WriteFile(target, customAPI, 0600))
		require.NoError(t, os.Symlink(target, filepath.Join(tmpDir, "api.go")))

		require.NoError(t, NewWriter().WriteCombinedAndAPI(defs, tmpDir))
		gotTarget, err := os.ReadFile(target)
		require.NoError(t, err)
		assert.Equal(t, customAPI, gotTarget)
		assert.FileExists(t, filepath.Join(tmpDir, "gen.go"))
	})

	t.Run("dangling symlink", func(t *testing.T) {
		tmpDir := t.TempDir()
		target := filepath.Join(tmpDir, "missing_api.go")
		require.NoError(t, os.Symlink(target, filepath.Join(tmpDir, "api.go")))

		require.NoError(t, NewWriter().WriteCombinedAndAPI(defs, tmpDir))
		assert.NoFileExists(t, target)
		assert.FileExists(t, filepath.Join(tmpDir, "gen.go"))
	})

	t.Run("symlink to directory returns error", func(t *testing.T) {
		tmpDir := t.TempDir()
		dirTarget := filepath.Join(tmpDir, "apidir")
		require.NoError(t, os.Mkdir(dirTarget, 0750))
		require.NoError(t, os.Symlink(dirTarget, filepath.Join(tmpDir, "api.go")))

		err := NewWriter().WriteCombinedAndAPI(defs, tmpDir)
		require.ErrorContains(t, err, "is a directory")
	})
}

func TestWriteCombinedAndAPI_ConcurrentAPICreationPreservesUserFile(t *testing.T) {
	tmpDir := t.TempDir()
	genPath := filepath.Join(tmpDir, "gen.go")
	apiPath := filepath.Join(tmpDir, "api.go")
	userAPI := []byte("package models\n\n// created concurrently by user\n")
	require.NoError(t, os.WriteFile(genPath, []byte(generatedHeader+"\nold gen\n"), 0644))

	writer := NewWriter()
	writer.link = func(oldPath, newPath string) error {
		if newPath == apiPath {
			// Simulate user/editor creating api.go between apiFileExists and publication.
			if err := os.WriteFile(apiPath, userAPI, 0600); err != nil {
				return err
			}
		}
		return os.Link(oldPath, newPath)
	}
	defs := []*ModelDefinition{{
		Package: "models",
		Name:    "Product",
		Fields: []FieldDefinition{{
			Name: "id", Type: "Int64", GoType: "int64", PrimaryKey: true, AutoIncrement: true,
		}},
	}}

	require.NoError(t, writer.WriteCombinedAndAPI(defs, tmpDir))
	gotAPI, err := os.ReadFile(apiPath)
	require.NoError(t, err)
	assert.Equal(t, userAPI, gotAPI, "concurrently created api.go must never be overwritten")
	gotGen, err := os.ReadFile(genPath)
	require.NoError(t, err)
	assert.Contains(t, string(gotGen), "type ProductGenerated struct")
	matches, err := filepath.Glob(filepath.Join(tmpDir, ".*.*-*"))
	require.NoError(t, err)
	assert.Empty(t, matches)
}

func TestRenderCombined_ImportsTimeOnlyWhenUsed(t *testing.T) {
	cases := map[string]struct {
		goType   string
		wantTime bool
	}{
		"no time field": {goType: "string", wantTime: false},
		"time field":    {goType: "time.Time", wantTime: true},
		"optional time": {goType: "*time.Time", wantTime: true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			defs := []*ModelDefinition{{
				Package: "blog",
				Name:    "Article",
				Meta:    MetaDefinition{TableName: "articles"},
				Fields: []FieldDefinition{
					{Name: "id", Type: "Int64Field", GoType: "int64", PrimaryKey: true, AutoIncrement: true},
					{Name: "value", Type: "Field", GoType: tc.goType},
				},
			}}
			src, err := NewWriter().renderCombined(defs)
			require.NoError(t, err)

			file, err := parser.ParseFile(token.NewFileSet(), "gen.go", src, parser.ImportsOnly)
			require.NoError(t, err)
			hasTime := false
			for _, imp := range file.Imports {
				if imp.Path.Value == `"time"` {
					hasTime = true
				}
			}
			assert.Equal(t, tc.wantTime, hasTime)
		})
	}
}

func TestRenderCombined_FieldOptionsRoundTripAndCompiles(t *testing.T) {
	const modelSrc = `package models

import "github.com/gosaz-dev/gosaz/schema"

type Article struct {
	ArticleGenerated
}

func (Article) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("secret", schema.Serialize(false)),
		schema.StringField("public_note", schema.Serialize(true)),
		schema.StringField("status", schema.OperationOnly()),
		schema.StringField("daily_slug", schema.UniqueForDate("published_at")),
		schema.StringField("monthly_slug", schema.UniqueForMonth("published_at")),
		schema.StringField("yearly_slug", schema.UniqueForYear("published_at")),
		schema.StringField("code", schema.ValidationTag("required,alphanum")),
		schema.StringField("title", schema.ErrorMessages(map[string]string{
			"required": "title is required",
			"max":      "title is too long",
		})),
		schema.StringField("empty_errs", schema.ErrorMessages(map[string]string{})),
	}
}
`
	tmpDir := t.TempDir()
	modelPath := filepath.Join(tmpDir, "models.go")
	require.NoError(t, os.WriteFile(modelPath, []byte(modelSrc), 0o600))

	p := NewASTParser()
	defs, err := p.ParseFile(modelPath)
	require.NoError(t, err)
	require.Empty(t, p.Diagnostics())
	require.Len(t, defs, 1)

	got, err := NewWriter().renderCombined(defs)
	require.NoError(t, err)
	gotStr := string(got)

	wantExprs := []string{
		`schema.StringField("secret", schema.Optional(), schema.Serialize(false))`,
		`schema.StringField("public_note", schema.Optional(), schema.Serialize(true))`,
		`schema.StringField("status", schema.Optional(), schema.OperationOnly())`,
		`schema.StringField("daily_slug", schema.Optional(), schema.UniqueForDate("published_at"))`,
		`schema.StringField("monthly_slug", schema.Optional(), schema.UniqueForMonth("published_at"))`,
		`schema.StringField("yearly_slug", schema.Optional(), schema.UniqueForYear("published_at"))`,
		`schema.StringField("code", schema.Optional(), schema.ValidationTag("required,alphanum"))`,
		`schema.StringField("title", schema.Optional(), schema.ErrorMessages(map[string]string{"max": "title is too long", "required": "title is required"}))`,
		`schema.StringField("empty_errs", schema.Optional(), schema.ErrorMessages(map[string]string{}))`,
	}
	for _, want := range wantExprs {
		assert.Contains(t, gotStr, want)
		// Verify each emitted expression is gofmt-clean.
		formattedExpr, fmtErr := format.Source([]byte("package p\nvar _ = " + want + "\n"))
		require.NoError(t, fmtErr, "expression must be valid Go: %s", want)
		assert.Equal(t, "package p\n\nvar _ = "+want+"\n", string(formattedExpr), "expression must be gofmt-clean")
	}

	// Verify the entire generated file parses and passes go/format.
	_, err = parser.ParseFile(token.NewFileSet(), "gen.go", got, parser.AllErrors)
	require.NoError(t, err)
	formatted, err := format.Source(got)
	require.NoError(t, err)
	assert.True(t, strings.Contains(string(formatted), "func (ArticleGenerated) Fields() []schema.Field"))

	if testing.Short() {
		return
	}

	// Verify the generated gen.go compiles against the real schema package
	// and preserves all option values at runtime.
	repoRoot, err := filepath.Abs("..")
	require.NoError(t, err)
	goMod := "module example.com/fieldopts\n\ngo 1.26\n\nrequire github.com/gosaz-dev/gosaz v0.0.0\n\nreplace github.com/gosaz-dev/gosaz => " + repoRoot + "\n"
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(goMod), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "gen.go"), got, 0o600))

	checkTest := `package models

import (
	"testing"

	"github.com/gosaz-dev/gosaz/schema"
)

func TestGeneratedFieldsPreserveOptions(t *testing.T) {
	fields := (ArticleGenerated{}).Fields()
	byName := make(map[string]schema.Field, len(fields))
	for _, f := range fields {
		byName[f.Name] = f
	}
	if byName["secret"].Serialize != false {
		t.Fatalf("secret.Serialize = %v, want false", byName["secret"].Serialize)
	}
	if byName["public_note"].Serialize != true {
		t.Fatalf("public_note.Serialize = %v, want true", byName["public_note"].Serialize)
	}
	if !byName["status"].OperationOnly {
		t.Fatalf("status.OperationOnly = false, want true")
	}
	if byName["daily_slug"].UniqueForDate != "published_at" {
		t.Fatalf("daily_slug.UniqueForDate = %q", byName["daily_slug"].UniqueForDate)
	}
	if byName["monthly_slug"].UniqueForMonth != "published_at" {
		t.Fatalf("monthly_slug.UniqueForMonth = %q", byName["monthly_slug"].UniqueForMonth)
	}
	if byName["yearly_slug"].UniqueForYear != "published_at" {
		t.Fatalf("yearly_slug.UniqueForYear = %q", byName["yearly_slug"].UniqueForYear)
	}
	if byName["code"].ValidationTag != "required,alphanum" {
		t.Fatalf("code.ValidationTag = %q", byName["code"].ValidationTag)
	}
	if byName["title"].ErrorMessages["required"] != "title is required" || byName["title"].ErrorMessages["max"] != "title is too long" {
		t.Fatalf("title.ErrorMessages = %#v", byName["title"].ErrorMessages)
	}
	if byName["empty_errs"].ErrorMessages == nil || len(byName["empty_errs"].ErrorMessages) != 0 {
		t.Fatalf("empty_errs.ErrorMessages = %#v", byName["empty_errs"].ErrorMessages)
	}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "roundtrip_test.go"), []byte(checkTest), 0o600))

	cmd := exec.Command("go", "test", "-mod=mod", "./...")
	cmd.Dir = tmpDir
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "generated gen.go failed to compile/test:\n%s", out)
}
