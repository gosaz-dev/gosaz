package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gosaz-dev/gosaz/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseMetaExtends(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{
			name: "schema constant",
			src: `package auth
import "github.com/gosaz-dev/gosaz/schema"
type User struct { UserGenerated }
func (User) Fields() []schema.Field { return []schema.Field{schema.StringField("phone", schema.Optional())} }
func (User) Meta() schema.Meta { return schema.Meta{Extends: schema.ExtendsIdentityUser} }
`,
		},
		{
			name: "aliased schema constant",
			src: `package auth
import s "github.com/gosaz-dev/gosaz/schema"
type User struct { UserGenerated }
func (User) Fields() []s.Field { return []s.Field{s.StringField("phone", s.Optional())} }
func (User) Meta() s.Meta { return s.Meta{Extends: s.ExtendsIdentityUser} }
`,
		},
		{
			name: "string literal",
			src: `package auth
import "github.com/gosaz-dev/gosaz/schema"
type User struct { UserGenerated }
func (User) Fields() []schema.Field { return []schema.Field{schema.StringField("phone")} }
func (User) Meta() schema.Meta { return schema.Meta{Extends: "identity.User"} }
`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			filename := filepath.Join(t.TempDir(), "models.go")
			require.NoError(t, os.WriteFile(filename, []byte(tc.src), 0o600))

			p := NewASTParser()
			defs, err := p.ParseFile(filename)
			require.NoError(t, err)
			require.Empty(t, p.Diagnostics())
			require.Len(t, defs, 1)
			assert.Equal(t, schema.ExtendsIdentityUser, defs[0].Meta.Extends)
		})
	}
}

func TestGenerateExtendsIdentityUser(t *testing.T) {
	dir := t.TempDir()
	src := `package auth

import "github.com/gosaz-dev/gosaz/schema"

type AppUser struct {
	AppUserGenerated
}

func (AppUser) Fields() []schema.Field {
	return []schema.Field{
		schema.StringField("phone", schema.Optional()),
		schema.StringField("tier", schema.Required(), schema.Default("free")),
		schema.Int64Field("org_id", schema.Optional()),
	}
}

func (AppUser) Relations() []schema.Relation {
	return []schema.Relation{
		schema.ForeignKeyField("org_id", "Organization"),
	}
}

func (AppUser) Meta() schema.Meta {
	return schema.Meta{Extends: schema.ExtendsIdentityUser}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "models.go"), []byte(src), 0o600))

	gen := NewGenerator(dir, dir)
	require.NoError(t, gen.Generate())
	require.Empty(t, gen.Diagnostics())

	genBytes, err := os.ReadFile(filepath.Join(dir, "gen.go"))
	require.NoError(t, err)
	generated := string(genBytes)

	assert.Contains(t, generated, `identitymodels "github.com/gosaz-dev/gosaz/identity/models"`)

	structStart := strings.Index(generated, "type AppUserGenerated struct {")
	require.Greater(t, structStart, -1)
	structEnd := strings.Index(generated[structStart:], "\n}")
	require.Greater(t, structEnd, -1)
	structBody := generated[structStart : structStart+structEnd]
	assert.Contains(t, structBody, "identitymodels.User")
	assert.NotContains(t, structBody, "schema.BaseSchema")

	assert.Contains(t, generated, `return schema.Meta{TableName: "users", Extends: schema.ExtendsIdentityUser}`)
	assert.Contains(t, generated, `var AppUserObjects = orm.MustNewManager[AppUser]("users")`)
	assert.Contains(t, generated, `orm.NewModelField[AppUser, string]("phone", "users")`)
}

func TestGenerateNonExtendingOmitsIdentityModelsImport(t *testing.T) {
	dir := t.TempDir()
	src := `package catalog

import "github.com/gosaz-dev/gosaz/schema"

type Item struct {
	ItemGenerated
}

func (Item) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("name", schema.Required()),
	}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "models.go"), []byte(src), 0o600))

	gen := NewGenerator(dir, dir)
	require.NoError(t, gen.Generate())
	genBytes, err := os.ReadFile(filepath.Join(dir, "gen.go"))
	require.NoError(t, err)
	generated := string(genBytes)

	assert.NotContains(t, generated, "identitymodels")
	assert.NotContains(t, generated, "github.com/gosaz-dev/gosaz/identity/models")
	assert.Contains(t, generated, "schema.BaseSchema")
}

func TestGenerateExtendsIdentityUserCompiles(t *testing.T) {
	const model = `package auth

import "github.com/gosaz-dev/gosaz/schema"

type User struct {
	UserGenerated
}

func (User) Fields() []schema.Field {
	return []schema.Field{
		schema.StringField("phone", schema.Optional()),
		schema.StringField("tier", schema.Required(), schema.Default("free")),
	}
}

func (User) Meta() schema.Meta {
	return schema.Meta{Extends: schema.ExtendsIdentityUser}
}
`
	const exercise = `package auth

import (
	"testing"

	"github.com/gosaz-dev/gosaz/schema"
)

func TestExtendedUserCompiles(t *testing.T) {
	var u User
	u.Email = "alice@example.com"
	u.Phone = "+15551234567"
	u.Tier = "pro"
	u.SetID(42)
	if u.GetID() != 42 {
		t.Fatalf("GetID() = %d, want 42", u.GetID())
	}
	meta := u.UserGenerated.Meta()
	if meta.TableName != "users" || meta.Extends != schema.ExtendsIdentityUser {
		t.Fatalf("unexpected meta: %+v", meta)
	}
	if UserObjects == nil {
		t.Fatal("UserObjects is nil")
	}
}
`
	compileAndRunGeneratedSample(t, "auth", model, exercise)
}

func TestExtendsValidationDiagnostics(t *testing.T) {
	cases := []struct {
		name    string
		src     string
		wantErr string
	}{
		{
			name: "unsupported extends value",
			src: `package auth
import "github.com/gosaz-dev/gosaz/schema"
type User struct { UserGenerated }
func (User) Fields() []schema.Field { return []schema.Field{schema.StringField("phone", schema.Optional())} }
func (User) Meta() schema.Meta { return schema.Meta{Extends: "identity.Group"} }
`,
			wantErr: `model User: Meta.Extends "identity.Group" is not supported (supported: identity.User)`,
		},
		{
			name: "mismatched table name",
			src: `package auth
import "github.com/gosaz-dev/gosaz/schema"
type User struct { UserGenerated }
func (User) Fields() []schema.Field { return []schema.Field{schema.StringField("phone", schema.Optional())} }
func (User) Meta() schema.Meta { return schema.Meta{TableName: "accounts", Extends: schema.ExtendsIdentityUser} }
`,
			wantErr: `TableName "accounts"`,
		},
		{
			name: "base column collision",
			src: `package auth
import "github.com/gosaz-dev/gosaz/schema"
type User struct { UserGenerated }
func (User) Fields() []schema.Field { return []schema.Field{schema.StringField("email", schema.Optional())} }
func (User) Meta() schema.Meta { return schema.Meta{Extends: schema.ExtendsIdentityUser} }
`,
			wantErr: `model User: field "email" is already defined by identity.User`,
		},
		{
			name: "non-null field without default",
			src: `package auth
import "github.com/gosaz-dev/gosaz/schema"
type User struct { UserGenerated }
func (User) Fields() []schema.Field { return []schema.Field{schema.StringField("phone", schema.Required())} }
func (User) Meta() schema.Meta { return schema.Meta{Extends: schema.ExtendsIdentityUser} }
`,
			wantErr: `model User: field "phone" must be nullable or have a default because it is added to an existing table`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			filename := filepath.Join(dir, "models.go")
			require.NoError(t, os.WriteFile(filename, []byte(tc.src), 0o600))

			// Parser diagnostics via ParseFile
			p := NewASTParser()
			_, err := p.ParseFile(filename)
			require.NoError(t, err)
			diags := p.Diagnostics()
			require.NotEmpty(t, diags, "expected parser diagnostic")
			var found bool
			for _, d := range diags {
				if strings.Contains(d.Message, tc.wantErr) {
					found = true
					break
				}
			}
			assert.True(t, found, "diagnostics %v did not contain %q", diags, tc.wantErr)

			// Generator fails loudly
			genErr := NewGenerator(dir, dir).Generate()
			require.Error(t, genErr)
			assert.Contains(t, genErr.Error(), tc.wantErr)
			assert.NoFileExists(t, filepath.Join(dir, "gen.go"))
		})
	}
}

func TestExtendsAllowsMatchingTableNameAndDefaults(t *testing.T) {
	dir := t.TempDir()
	src := `package auth
import "github.com/gosaz-dev/gosaz/schema"
type User struct { UserGenerated }
func (User) Fields() []schema.Field {
	return []schema.Field{
		schema.StringField("phone"),
		schema.StringField("tier", schema.Required(), schema.Default("free")),
		schema.StringField("region", schema.Required(), schema.DBDefault("'us'")),
		schema.TimeField("last_seen_at", schema.Required(), schema.AutoNow()),
	}
}
func (User) Meta() schema.Meta {
	return schema.Meta{TableName: "users", Extends: schema.ExtendsIdentityUser}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(dir, "models.go"), []byte(src), 0o600))

	gen := NewGenerator(dir, dir)
	require.NoError(t, gen.Generate())
	require.Empty(t, gen.Diagnostics())
}

func TestValidateRelationColumnsSeesExtendedPrimaryKey(t *testing.T) {
	defs := []*ModelDefinition{
		{
			Name:   "User",
			Meta:   MetaDefinition{Extends: schema.ExtendsIdentityUser},
			Fields: []FieldDefinition{{Name: "phone", Type: "String", GoType: "string"}},
		},
		{
			Name: "Post",
			Fields: []FieldDefinition{
				{Name: "id", Type: "Int64", GoType: "int64", PrimaryKey: true, AutoIncrement: true},
				{Name: "user_id", Type: "String", GoType: "string"},
			},
			Relations: []RelationDefinition{
				{Name: "user_id", Type: "ForeignKey", To: "users"},
			},
		},
	}

	err := ValidateRelationColumns(defs)
	require.Error(t, err)
	assert.Contains(t, err.Error(), `use schema.Int64Field("user_id") to match the primary key of "users"`)
}
