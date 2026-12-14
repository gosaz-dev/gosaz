package generator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gosaz-dev/gosaz/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGeneratorGenerateEmitsMustNewManagerDeclaration(t *testing.T) {
	tmpDir := t.TempDir()

	modelSrc := `package testmodels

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
	modelFile := filepath.Join(tmpDir, "models.go")
	require.NoError(t, os.WriteFile(modelFile, []byte(modelSrc), 0644))

	// Run generator with API enabled
	gen := NewGenerator(tmpDir, tmpDir)
	gen.SetGenerateAPI(true)

	err := gen.Generate()
	require.NoError(t, err)

	// Verify gen.go
	genFile := filepath.Join(tmpDir, "gen.go")
	assert.FileExists(t, genFile)
	genBytes, err := os.ReadFile(genFile)
	require.NoError(t, err)
	assert.Contains(t, string(genBytes), "type ProductGenerated struct")
	assert.Contains(t, string(genBytes), "var ProductObjects = orm.MustNewManager[Product]")

	// Verify api.go
	apiFile := filepath.Join(tmpDir, "api.go")
	assert.FileExists(t, apiFile)
	apiBytes, err := os.ReadFile(apiFile)
	require.NoError(t, err)
	assert.NotContains(t, string(apiBytes), "DO NOT EDIT")
	assert.Contains(t, string(apiBytes), "type ProductSerializer struct")
	assert.Contains(t, string(apiBytes), "type ProductViewSet struct")
	assert.Contains(t, string(apiBytes), "vs.ExcludeResponseFields = api.NonSerializableFields(&Product{})")
	assert.Contains(t, string(apiBytes), "vs.ReadOnlyRequestFields = api.NonEditableFields(&Product{})")
	assert.Contains(t, string(apiBytes), "vs.Filterable = api.FilterableFields(&Product{})")
	assert.Contains(t, string(apiBytes), "vs.RejectUnknownRequestFields = true")
	assert.Contains(t, string(apiBytes), "RegisterProductRoutes(router *gosazhttp.Router)")
	assert.Contains(t, string(apiBytes), "RegisterAPIRoutesOn(apiRouter *api.Router)")
	assert.Contains(t, string(apiBytes), "RegisterAPIRoutes(router *gosazhttp.Router)")
}

func TestModelGenerationEmitsSchemaMetadataForAdminRegistration(t *testing.T) {
	tmpDir := t.TempDir()
	modelSrc := `package testmodels
import "github.com/gosaz-dev/gosaz/schema"
type Product struct { schema.BaseSchema; ID int64 }
func (Product) Fields() []schema.Field { return []schema.Field{schema.Int64("id").Primary().AutoIncrement().Build()} }
func (Product) Meta() schema.Meta { return schema.Meta{TableName: "products", VerboseName: "Product"} }
`
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "models.go"), []byte(modelSrc), 0644))
	require.NoError(t, NewGenerator(tmpDir, tmpDir).Generate())
	generated, err := os.ReadFile(filepath.Join(tmpDir, "gen.go"))
	require.NoError(t, err)
	assert.Contains(t, string(generated), `MustNewManager[Product]("products")`)
	assert.NotContains(t, string(generated), "AdminConfig")
}

func TestGeneratorPreservesHandwrittenSerializerOwnership(t *testing.T) {
	for _, apiOnly := range []bool{false, true} {
		t.Run(map[bool]string{false: "generate", true: "api_only"}[apiOnly], func(t *testing.T) {
			dir := t.TempDir()
			models := `package models
import "github.com/gosaz-dev/gosaz/schema"
type User struct { schema.BaseSchema; ID int64 }
func (User) Fields() []schema.Field { return []schema.Field{schema.Int64("id").Primary().AutoIncrement().Build()} }
type Product struct { schema.BaseSchema; ID int64 }
func (Product) Fields() []schema.Field { return []schema.Field{schema.Int64("id").Primary().AutoIncrement().Build()} }
`
			require.NoError(t, os.WriteFile(filepath.Join(dir, "models.go"), []byte(models), 0600))
			require.NoError(t, os.WriteFile(filepath.Join(dir, "serializers.go"), []byte("package models\ntype UserSerializer struct{}\nfunc NewUserSerializer() *UserSerializer { return &UserSerializer{} }\n"), 0600))
			gen := NewGenerator(dir, dir).SetGenerateAPI(true)
			var err error
			if apiOnly {
				err = gen.GenerateAPI()
			} else {
				err = gen.Generate()
			}
			require.NoError(t, err)
			api, err := os.ReadFile(filepath.Join(dir, "api.go"))
			require.NoError(t, err)
			assert.NotContains(t, string(api), "type UserSerializer struct")
			assert.NotContains(t, string(api), "func NewUserSerializer()")
			assert.Contains(t, string(api), "type UserViewSet struct")
			assert.Contains(t, string(api), "func RegisterUserRoutes(")
			assert.Contains(t, string(api), `apiRouter.Register("users", NewUserViewSet())`)
			assert.Contains(t, string(api), "ProductSerializer")
		})
	}
}

func TestGeneratorSkipsExistingAPIFile(t *testing.T) {
	for _, apiOnly := range []bool{false, true} {
		t.Run(map[bool]string{false: "generate", true: "api_only"}[apiOnly], func(t *testing.T) {
			dir := t.TempDir()
			models := `package models
import "github.com/gosaz-dev/gosaz/schema"
type Product struct { schema.BaseSchema; ID int64 }
func (Product) Fields() []schema.Field { return []schema.Field{schema.Int64("id").Primary().AutoIncrement().Build()} }
`
			customAPI := "package models\n\n// User-edited API file.\nfunc CustomEndpoint() {}\n"
			require.NoError(t, os.WriteFile(filepath.Join(dir, "models.go"), []byte(models), 0600))
			require.NoError(t, os.WriteFile(filepath.Join(dir, "api.go"), []byte(customAPI), 0600))

			gen := NewGenerator(dir, dir).SetGenerateAPI(true)
			var err error
			if apiOnly {
				err = gen.GenerateAPI()
			} else {
				err = gen.Generate()
			}
			require.NoError(t, err)

			gotAPI, err := os.ReadFile(filepath.Join(dir, "api.go"))
			require.NoError(t, err)
			assert.Equal(t, customAPI, string(gotAPI), "existing api.go must never be overwritten")
			assert.NoFileExists(t, filepath.Join(dir, "api_gen.go"))
		})
	}
}

func TestGeneratorRejectsIncompleteHandwrittenAPIType(t *testing.T) {
	for _, declaration := range []string{"type UserSerializer struct{}", "type UserViewSet struct{}"} {
		t.Run(declaration, func(t *testing.T) {
			dir := t.TempDir()
			models := `package models
import "github.com/gosaz-dev/gosaz/schema"
type User struct { schema.BaseSchema; ID int64 }
func (User) Fields() []schema.Field { return []schema.Field{schema.Int64("id").Primary().AutoIncrement().Build()} }
`
			require.NoError(t, os.WriteFile(filepath.Join(dir, "models.go"), []byte(models), 0600))
			require.NoError(t, os.WriteFile(filepath.Join(dir, "serializers.go"), []byte("package models\n"+declaration+"\n"), 0600))
			err := NewGenerator(dir, dir).SetGenerateAPI(true).Generate()
			require.ErrorContains(t, err, "handwritten")
			assert.NoFileExists(t, filepath.Join(dir, "api.go"))
		})
	}
}

func TestValidateAPIModels_AcceptsOnlyInt64IDPrimaryKey(t *testing.T) {
	tests := []struct {
		name    string
		model   *ModelDefinition
		wantErr string
	}{
		{name: "auto-increment int64 id", model: &ModelDefinition{Name: "Product", Fields: []FieldDefinition{{Name: "id", Type: "Int64", GoType: "int64", PrimaryKey: true, AutoIncrement: true}}}},
		{name: "extending identity user with extra fields only", model: &ModelDefinition{Name: "User", Meta: MetaDefinition{Extends: schema.ExtendsIdentityUser}, Fields: []FieldDefinition{{Name: "phone", Type: "String", GoType: "string"}}}},
		{name: "extending identity user with extra primary key", model: &ModelDefinition{Name: "User", Meta: MetaDefinition{Extends: schema.ExtendsIdentityUser}, Fields: []FieldDefinition{{Name: "other_id", Type: "Int64", GoType: "int64", PrimaryKey: true}}}, wantErr: "more than one primary key"},
		{name: "non-auto-increment int64 id", model: &ModelDefinition{Name: "Manual", Fields: []FieldDefinition{{Name: "id", Type: "Int64", GoType: "int64", PrimaryKey: true}}}, wantErr: "model Manual"},
		{name: "no primary key", model: &ModelDefinition{Name: "Log", Fields: []FieldDefinition{{Name: "message", Type: "String", GoType: "string"}}}, wantErr: "has no primary key"},
		{name: "int32 id", model: &ModelDefinition{Name: "Counter", Fields: []FieldDefinition{{Name: "id", Type: "Int32", GoType: "int32", PrimaryKey: true}}}, wantErr: "require an int64 primary key"},
		{name: "int64 non id", model: &ModelDefinition{Name: "Product", Fields: []FieldDefinition{{Name: "product_id", Type: "Int64", GoType: "int64", PrimaryKey: true}}}, wantErr: "field \"product_id\""},
		{name: "string id", model: &ModelDefinition{Name: "Category", Fields: []FieldDefinition{{Name: "id", Type: "String", GoType: "string", PrimaryKey: true}}}, wantErr: "non-integer primary key"},
		{name: "two primary keys", model: &ModelDefinition{Name: "Pair", Fields: []FieldDefinition{{Name: "id", Type: "Int64", GoType: "int64", PrimaryKey: true}, {Name: "other_id", Type: "Int64", GoType: "int64", PrimaryKey: true}}}, wantErr: "more than one primary key"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateAPIModels([]*ModelDefinition{tt.model})
			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
			if tt.name == "non-auto-increment int64 id" {
				assert.Contains(t, err.Error(), "API requires an auto-increment id")
			}
		})
	}
}

func TestGeneratorGenerate_APIModelRequiresConcreteWritableIntegerID(t *testing.T) {
	tmpDir := t.TempDir()
	modelSrc := `package testmodels
import "github.com/gosaz-dev/gosaz/schema"
type Product struct { schema.BaseSchema }
func (Product) Fields() []schema.Field {
	return []schema.Field{schema.Int64("id").Primary().AutoIncrement().Build()}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "models.go"), []byte(modelSrc), 0644))

	err := NewGenerator(tmpDir, tmpDir).SetGenerateAPI(true).Generate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "model Product")
	assert.Contains(t, err.Error(), "no concrete int64 ID or Id field")
	assert.NoFileExists(t, filepath.Join(tmpDir, "api.go"))
}

func TestGeneratorGenerate_RejectsConcreteIntID(t *testing.T) {
	tmpDir := t.TempDir()
	modelSrc := `package testmodels
import "github.com/gosaz-dev/gosaz/schema"
type Product struct { schema.BaseSchema; ID int }
func (Product) Fields() []schema.Field {
	return []schema.Field{schema.Int64("id").Primary().AutoIncrement().Build()}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "models.go"), []byte(modelSrc), 0644))

	err := NewGenerator(tmpDir, tmpDir).SetGenerateAPI(true).Generate()
	require.ErrorContains(t, err, "no concrete int64 ID or Id field")
	assert.NoFileExists(t, filepath.Join(tmpDir, "api.go"))
}

func TestGeneratorGenerate_AcceptsModelWithIDMethods(t *testing.T) {
	tmpDir := t.TempDir()
	modelSrc := `package testmodels
import "github.com/gosaz-dev/gosaz/schema"
type Product struct { schema.BaseSchema; key int64 }
func (Product) Fields() []schema.Field {
	return []schema.Field{schema.Int64("id").Primary().AutoIncrement().Build()}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "models.go"), []byte(modelSrc), 0644))
	methodSrc := `package testmodels
func (p *Product) GetID() int64 { return p.key }
func (p *Product) SetID(id int64) { p.key = id }
`
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "model_id.go"), []byte(methodSrc), 0644))
	require.NoError(t, NewGenerator(tmpDir, tmpDir).SetGenerateAPI(true).Generate())
	assert.FileExists(t, filepath.Join(tmpDir, "api.go"))
}

func TestGeneratorGenerate_IgnoresIDMethodsOutsideActiveProductionFiles(t *testing.T) {
	for _, tt := range []struct {
		name     string
		filename string
		source   string
	}{
		{name: "test file", filename: "model_id_test.go", source: `package testmodels
func (p *Product) GetID() int64 { return p.key }
func (p *Product) SetID(id int64) { p.key = id }
`},
		{name: "build excluded file", filename: "model_id_excluded.go", source: `//go:build ignore

package testmodels
func (p *Product) GetID() int64 { return p.key }
func (p *Product) SetID(id int64) { p.key = id }
`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			modelSrc := `package testmodels
import "github.com/gosaz-dev/gosaz/schema"
type Product struct { schema.BaseSchema; key int64 }
func (Product) Fields() []schema.Field {
	return []schema.Field{schema.Int64("id").Primary().AutoIncrement().Build()}
}
`
			require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "models.go"), []byte(modelSrc), 0644))
			require.NoError(t, os.WriteFile(filepath.Join(tmpDir, tt.filename), []byte(tt.source), 0644))

			err := NewGenerator(tmpDir, tmpDir).SetGenerateAPI(true).Generate()
			require.Error(t, err)
			assert.Contains(t, err.Error(), "model Product")
			assert.Contains(t, err.Error(), "no concrete int64 ID or Id field")
		})
	}
}

func TestGeneratorGenerate_AcceptsPromotedModelWithIDMethods(t *testing.T) {
	tmpDir := t.TempDir()
	modelSrc := `package testmodels
import "github.com/gosaz-dev/gosaz/schema"
type Identified struct { key int64 }
func (i *Identified) GetID() int64 { return i.key }
func (i *Identified) SetID(id int64) { i.key = id }
type Product struct { schema.BaseSchema; Identified }
func (Product) Fields() []schema.Field {
	return []schema.Field{schema.Int64("id").Primary().AutoIncrement().Build()}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "models.go"), []byte(modelSrc), 0644))
	require.NoError(t, NewGenerator(tmpDir, tmpDir).SetGenerateAPI(true).Generate())
	assert.FileExists(t, filepath.Join(tmpDir, "api.go"))
}

func TestGeneratorGenerate_RejectsPointerEmbeddedIDMethods(t *testing.T) {
	tmpDir := t.TempDir()
	modelSrc := `package testmodels
import "github.com/gosaz-dev/gosaz/schema"
type Identified struct { key int64 }
func (i *Identified) GetID() int64 { return i.key }
func (i *Identified) SetID(id int64) { i.key = id }
type Product struct { schema.BaseSchema; *Identified }
func (Product) Fields() []schema.Field {
	return []schema.Field{schema.Int64("id").Primary().AutoIncrement().Build()}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "models.go"), []byte(modelSrc), 0644))
	err := NewGenerator(tmpDir, tmpDir).SetGenerateAPI(true).Generate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no concrete int64 ID or Id field")
}

func TestGeneratorGenerate_RejectsUnusablePromotedIDMethods(t *testing.T) {
	identified := `type Identified struct { key int64 }
func (i *Identified) GetID() int64 { return i.key }
func (i *Identified) SetID(id int64) { i.key = id }
`
	for _, tt := range []struct {
		name   string
		source string
	}{
		{name: "shadowed by own GetID", source: identified + `type Product struct { schema.BaseSchema; Identified }
func (p *Product) GetID() string { return "" }
`},
		{name: "ambiguous promotion", source: identified + `type Other struct { key int64 }
func (o *Other) GetID() int64 { return o.key }
func (o *Other) SetID(id int64) { o.key = id }
type Product struct { schema.BaseSchema; Identified; Other }
`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			modelSrc := "package testmodels\nimport \"github.com/gosaz-dev/gosaz/schema\"\n" + tt.source + `func (Product) Fields() []schema.Field {
	return []schema.Field{schema.Int64("id").Primary().AutoIncrement().Build()}
}
`
			require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "models.go"), []byte(modelSrc), 0644))

			err := NewGenerator(tmpDir, tmpDir).SetGenerateAPI(true).Generate()
			require.Error(t, err)
			assert.Contains(t, err.Error(), "model Product")
			assert.NoFileExists(t, filepath.Join(tmpDir, "api.go"))
		})
	}
}

func TestGeneratorGenerate_AcceptsShallowerPromotedIDMethods(t *testing.T) {
	tmpDir := t.TempDir()
	modelSrc := `package testmodels
import "github.com/gosaz-dev/gosaz/schema"
type Deep struct { key int64 }
func (d *Deep) GetID() string { return "" }
type Wrapper struct { Deep }
type Identified struct { key int64 }
func (i *Identified) GetID() int64 { return i.key }
func (i *Identified) SetID(id int64) { i.key = id }
type Product struct { schema.BaseSchema; Identified; Wrapper }
func (Product) Fields() []schema.Field {
	return []schema.Field{schema.Int64("id").Primary().AutoIncrement().Build()}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "models.go"), []byte(modelSrc), 0644))
	require.NoError(t, NewGenerator(tmpDir, tmpDir).SetGenerateAPI(true).Generate())
	assert.FileExists(t, filepath.Join(tmpDir, "api.go"))
}

func TestGeneratorGenerate_HonorsBuildTagsFromGOFLAGS(t *testing.T) {
	tmpDir := t.TempDir()
	modelSrc := `package testmodels
import "github.com/gosaz-dev/gosaz/schema"
type Product struct { schema.BaseSchema; key int64 }
func (Product) Fields() []schema.Field {
	return []schema.Field{schema.Int64("id").Primary().AutoIncrement().Build()}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "models.go"), []byte(modelSrc), 0644))
	methodSrc := `//go:build enterprise

package testmodels
func (p *Product) GetID() int64 { return p.key }
func (p *Product) SetID(id int64) { p.key = id }
`
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "model_id_enterprise.go"), []byte(methodSrc), 0644))

	t.Setenv("GOFLAGS", "-mod=mod -tags=enterprise")
	require.NoError(t, NewGenerator(tmpDir, tmpDir).SetGenerateAPI(true).Generate())
	assert.FileExists(t, filepath.Join(tmpDir, "api.go"))
}

func TestGeneratorGenerate_InvalidAPIModelPreservesGeneratedFiles(t *testing.T) {
	tmpDir := t.TempDir()
	modelSrc := `package testmodels
import "github.com/gosaz-dev/gosaz/schema"
type Category struct { schema.BaseSchema }
func (Category) Fields() []schema.Field {
	return []schema.Field{schema.String("id").Primary().Build()}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "models.go"), []byte(modelSrc), 0644))
	oldGen := []byte("old models output\n")
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "gen.go"), oldGen, 0644))

	err := NewGenerator(tmpDir, tmpDir).SetGenerateAPI(true).Generate()
	require.Error(t, err)
	genContents, readErr := os.ReadFile(filepath.Join(tmpDir, "gen.go"))
	require.NoError(t, readErr)
	assert.Equal(t, oldGen, genContents)
	assert.NoFileExists(t, filepath.Join(tmpDir, "api.go"))
}

func TestGeneratorGenerate_APIWritePreparationFailurePreservesGen(t *testing.T) {
	tmpDir := t.TempDir()
	modelSrc := `package testmodels
import "github.com/gosaz-dev/gosaz/schema"
type Product struct { schema.BaseSchema; ID int64 }
func (Product) Fields() []schema.Field {
	return []schema.Field{schema.Int64("id").Primary().AutoIncrement().Build()}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "models.go"), []byte(modelSrc), 0644))
	oldGen := []byte("old models output\n")
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "gen.go"), oldGen, 0644))
	require.NoError(t, os.Mkdir(filepath.Join(tmpDir, "api.go"), 0755))

	err := NewGenerator(tmpDir, tmpDir).SetGenerateAPI(true).Generate()
	require.Error(t, err)
	genContents, readErr := os.ReadFile(filepath.Join(tmpDir, "gen.go"))
	require.NoError(t, readErr)
	assert.Equal(t, oldGen, genContents)
}

func TestGeneratorGenerate_PluralizesCategoryRoute(t *testing.T) {
	tmpDir := t.TempDir()
	modelSrc := `package testmodels
import "github.com/gosaz-dev/gosaz/schema"
type Category struct { schema.BaseSchema; ID int64 }
func (Category) Fields() []schema.Field {
	return []schema.Field{schema.Int64("id").Primary().AutoIncrement().Build()}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "models.go"), []byte(modelSrc), 0644))
	require.NoError(t, NewGenerator(tmpDir, tmpDir).SetGenerateAPI(true).Generate())

	contents, err := os.ReadFile(filepath.Join(tmpDir, "api.go"))
	require.NoError(t, err)
	assert.Contains(t, string(contents), `apiRouter.Register("categories", NewCategoryViewSet())`)
}

func TestGeneratorGenerate_UsesKebabCasePluralRouteForCompoundModel(t *testing.T) {
	tmpDir := t.TempDir()
	modelSrc := `package testmodels
import "github.com/gosaz-dev/gosaz/schema"
type ProductVariant struct { schema.BaseSchema; ID int64 }
func (ProductVariant) Fields() []schema.Field {
	return []schema.Field{schema.Int64("id").Primary().AutoIncrement().Build()}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "models.go"), []byte(modelSrc), 0644))
	require.NoError(t, NewGenerator(tmpDir, tmpDir).SetGenerateAPI(true).Generate())

	contents, err := os.ReadFile(filepath.Join(tmpDir, "api.go"))
	require.NoError(t, err)
	assert.Contains(t, string(contents), `apiRouter.Register("product-variants", NewProductVariantViewSet())`)
	assert.NotContains(t, string(contents), "product_variants")
}

// Generation writes typed managers for models
func TestGenerationWritesTypedManagersForModels(t *testing.T) {
	tmpDir := t.TempDir()
	modelSrc := `package testmodels
import "github.com/gosaz-dev/gosaz/schema"
type Article struct { schema.BaseSchema; ID int64 }
func (Article) Fields() []schema.Field {
	return []schema.Field{schema.Int64Field("id", schema.Primary(), schema.AutoIncrement())}
}
func (Article) Meta() schema.Meta {
	return schema.Meta{TableName: "articles"}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "models.go"), []byte(modelSrc), 0644))
	require.NoError(t, NewGenerator(tmpDir, tmpDir).Generate())

	genFile := filepath.Join(tmpDir, "gen.go")
	contents, err := os.ReadFile(genFile)
	require.NoError(t, err)
	assert.Contains(t, string(contents), `var ArticleObjects = orm.MustNewManager[Article]("articles")`)
}

// Generated expressions provide compile-time query validation
func TestGeneratedExpressionsProvideCompileTimeQueryValidation(t *testing.T) {
	tmpDir := t.TempDir()
	modelSrc := `package testmodels
import "github.com/gosaz-dev/gosaz/schema"
type Customer struct { schema.BaseSchema; ID int64 }
func (Customer) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("email"),
	}
}
func (Customer) Meta() schema.Meta {
	return schema.Meta{TableName: "customers"}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "models.go"), []byte(modelSrc), 0644))
	require.NoError(t, NewGenerator(tmpDir, tmpDir).Generate())

	genFile := filepath.Join(tmpDir, "gen.go")
	contents, err := os.ReadFile(genFile)
	require.NoError(t, err)
	assert.Contains(t, string(contents), "var CustomerFields = struct {")
	assert.Contains(t, string(contents), "Id    orm.ModelField[Customer, int64]")
	assert.Contains(t, string(contents), "Email orm.ModelField[Customer, string]")
	assert.Contains(t, string(contents), `Id:    orm.NewModelField[Customer, int64]("id", "customers")`)
	assert.Contains(t, string(contents), `Email: orm.NewModelField[Customer, string]("email", "customers")`)
	assert.Contains(t, string(contents), "var CustomerFieldsInstance = CustomerFields")
}

func TestGeneratorForeignKeyAndStructLiteralRelationsCompile(t *testing.T) {
	tmpDir := t.TempDir()
	modelSrc := `package products

import "github.com/gosaz-dev/gosaz/schema"

type Product struct{ ProductGenerated }

func (Product) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.TextField("name", schema.Required()),
	}
}

type WebshopProduct struct{ WebshopProductGenerated }

func (WebshopProduct) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.Int64Field("product_id", schema.Required(), schema.DBIndex(), schema.DBColumn("product_id")),
		schema.Int64Field("primary_product", schema.Optional(), schema.Unique()),
		schema.StringField("sku", schema.Required(), schema.MaxLength(64), schema.Unique()),
		schema.DecimalField("price", schema.Optional(), schema.MaxDigits(10), schema.DecimalPlaces(2), schema.Default(0.0)),
	}
}

func (WebshopProduct) Relations() []schema.Relation {
	return []schema.Relation{
		schema.ForeignKeyField("product_id", "Product", schema.OnDelete(schema.CascadeCASCADE)),
		{
			Name:        "primary_product",
			To:          "Product",
			Type:        schema.RelationOneToOne,
			RelatedName: "webshop_entry",
			OnDelete:    schema.CascadeSET_NULL,
			OnUpdate:    schema.CascadeCASCADE,
		},
		{
			Name:    "related_products",
			To:      "Product",
			Type:    2,
			Through: "webshop_related",
		},
	}
}
`
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "models.go"), []byte(modelSrc), 0644))
	require.NoError(t, NewGenerator(tmpDir, tmpDir).Generate())

	genBytes, err := os.ReadFile(filepath.Join(tmpDir, "gen.go"))
	require.NoError(t, err)
	genStr := string(genBytes)

	assert.NotContains(t, genStr, "<no value>")
	assert.NotContains(t, genStr, "RelationExpr")
	assert.Contains(t, genStr, `schema.Int64Field("id", schema.Primary(), schema.AutoIncrement(), schema.Required())`)
	assert.Contains(t, genStr, `schema.DBIndex()`)
	assert.Contains(t, genStr, `schema.DBColumn("product_id")`)
	assert.Contains(t, genStr, `schema.MaxDigits(10), schema.DecimalPlaces(2)`)
	assert.Contains(t, genStr, `schema.ForeignKeyField("product_id", "Product", schema.OnDelete(schema.CascadeType("CASCADE")))`)
	assert.Contains(t, genStr, `schema.OneToOneField("primary_product", "Product", schema.OnDelete(schema.CascadeType("SET_NULL")), schema.OnUpdate(schema.CascadeType("CASCADE")), schema.RelatedName("webshop_entry"))`)
	assert.Contains(t, genStr, `schema.ManyToManyField("related_products", "Product", schema.Through("webshop_related"))`)
}
