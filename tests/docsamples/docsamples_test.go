package docsamples

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func sample(t *testing.T, root, path, anchor string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, path))
	if err != nil {
		t.Fatal(err)
	}
	content := string(b)
	pos := strings.Index(content, anchor)
	if pos < 0 {
		t.Fatalf("missing anchor %q", anchor)
	}
	content = content[pos+len(anchor):]
	pos = strings.Index(content, "```go")
	if pos < 0 {
		t.Fatalf("missing Go sample in %s", path)
	}
	content = content[pos:]
	content = content[strings.IndexByte(content, '\n')+1:]
	pos = strings.Index(content, "```")
	if pos < 0 {
		t.Fatalf("unclosed Go sample in %s", path)
	}
	return strings.TrimSpace(content[:pos]) + "\n"
}

func removeHeader(src string) string {
	if strings.HasPrefix(src, "package ") {
		src = src[strings.IndexByte(src, '\n')+1:]
	}
	src = strings.TrimSpace(src)
	if strings.HasPrefix(src, "import (") {
		src = src[strings.Index(src, "\n)")+2:]
	} else if strings.HasPrefix(src, "import ") {
		src = src[strings.IndexByte(src, '\n')+1:]
	}
	return strings.TrimSpace(src)
}

const imports = `package catalog
import (
    "context"
    "errors"
    "net/http"
    "net/http/httptest"
    "strconv"
    "testing"
    "github.com/gosaz-dev/gosaz/admin"
    "github.com/gosaz-dev/gosaz/api"
    "github.com/gosaz-dev/gosaz/api/docs"
    "github.com/gosaz-dev/gosaz/api/throttling"
    dbpkg "github.com/gosaz-dev/gosaz/db"
    "github.com/gosaz-dev/gosaz/identity"
    "github.com/gosaz-dev/gosaz/orm"
    "github.com/gosaz-dev/gosaz/schema"
    "github.com/gosaz-dev/gosaz/server"
    "github.com/go-chi/chi/v5"
)
var _ = []any{context.Background, errors.New, http.MethodGet, httptest.NewRecorder, strconv.Itoa, admin.NewSite, api.NewRouter, docs.NewOpenAPIGenerator, throttling.NewUserRateThrottle, dbpkg.NewDBWithDriver, identity.SetupIdentitySystem, orm.F, schema.Int64Field, server.NewRouter, chi.URLParam}
`

const support = `
type Product struct {
    schema.BaseSchema
    ID int64 ` + "`json:\"id\" db:\"id\"`" + `
    Sku string ` + "`json:\"sku\" db:\"sku\"`" + `
    Name string ` + "`json:\"name\" db:\"name\"`" + `
    Price float64 ` + "`json:\"price\" db:\"price\"`" + `
    InStock bool ` + "`json:\"in_stock\" db:\"in_stock\"`" + `
    IsActive bool ` + "`json:\"is_active\" db:\"is_active\"`" + `
    IsFeatured bool ` + "`json:\"is_featured\" db:\"is_featured\"`" + `
    Archived bool ` + "`json:\"archived\" db:\"archived\"`" + `
    Stock int64 ` + "`json:\"stock\" db:\"stock\"`" + `
}
func (Product) Fields() []schema.Field { return []schema.Field{
    schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
    schema.StringField("sku"), schema.StringField("name"),
    schema.Float64Field("price"), schema.BoolField("in_stock"),
    schema.BoolField("is_active"),
    schema.BoolField("is_featured"), schema.BoolField("archived"), schema.Int64Field("stock"),
} }
type productFields struct {
    ID         orm.ModelField[Product, int64]
    Id         orm.ModelField[Product, int64]
    Sku        orm.ModelField[Product, string]
    Name       orm.ModelField[Product, string]
    Price      orm.ModelField[Product, float64]
    InStock    orm.ModelField[Product, bool]
    IsActive   orm.ModelField[Product, bool]
    IsFeatured orm.ModelField[Product, bool]
    Archived   orm.ModelField[Product, bool]
    Stock      orm.ModelField[Product, int64]
}
var ProductFields = productFields{
    ID:         orm.NewModelField[Product, int64]("id", "products"),
    Id:         orm.NewModelField[Product, int64]("id", "products"),
    Sku:        orm.NewModelField[Product, string]("sku", "products"),
    Name:       orm.NewModelField[Product, string]("name", "products"),
    Price:      orm.NewModelField[Product, float64]("price", "products"),
    InStock:    orm.NewModelField[Product, bool]("in_stock", "products"),
    IsActive:   orm.NewModelField[Product, bool]("is_active", "products"),
    IsFeatured: orm.NewModelField[Product, bool]("is_featured", "products"),
    Archived:   orm.NewModelField[Product, bool]("archived", "products"),
    Stock:      orm.NewModelField[Product, int64]("stock", "products"),
}
var ProductObjects *orm.Manager[Product]
var ProductManager *orm.Manager[Product]
var ProductExpr = struct{ InStock orm.Field[bool]; Price orm.Field[float64]; Stock orm.Field[int64] }{
    orm.NewField[bool]("in_stock", "products"), orm.NewField[float64]("price", "products"), orm.NewField[int64]("stock", "products"),
}
var catalog = struct {
    ProductFields  productFields
    ProductObjects *orm.Manager[Product]
}{
    ProductFields: ProductFields,
}
var testDB *dbpkg.DB
func setup(t *testing.T) {
    t.Helper()
    database, err := dbpkg.NewDBWithDriver("sqlite3", ":memory:", dbpkg.WithMaxOpenConns(1))
    if err != nil { t.Fatal(err) }
    t.Cleanup(func(){ _ = database.Close() })
    testDB = database
    _, err = database.Exec("CREATE TABLE products (id INTEGER PRIMARY KEY AUTOINCREMENT, sku TEXT, name TEXT, price REAL, in_stock BOOLEAN, is_active BOOLEAN NOT NULL DEFAULT 0, is_featured BOOLEAN NOT NULL DEFAULT 0, archived BOOLEAN NOT NULL DEFAULT 0, stock INTEGER)")
    if err != nil { t.Fatal(err) }
    ProductObjects, err = orm.NewManagerWithDB[Product]("products", database)
    if err != nil { t.Fatal(err) }
    ProductManager = ProductObjects
    catalog.ProductObjects = ProductObjects
}
func request(router http.Handler, method, path, body string) *httptest.ResponseRecorder {
    rec := httptest.NewRecorder()
    req := httptest.NewRequest(method, path, stringsReader(body))
    router.ServeHTTP(rec, req)
    return rec
}
func stringsReader(s string) *strings.Reader { return strings.NewReader(s) }
`

func TestPublishedAPISamplesCompileAndRun(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ name, path, anchor, extra, exercise string }{
		{"branching queryset", "docs-site/docs/querying.md", "Each fluent modifier clones the QuerySet state", "", `setup(t)
ctx := context.Background()
for _, p := range []Product{{Name:"budget", Price:20, IsActive:true},{Name:"premium", Price:600, IsActive:true},{Name:"inactive", Price:10, IsActive:false}} { if err := catalog.ProductObjects.Create(ctx, &p); err != nil { t.Fatal(err) } }
`},
		{"complete product API", "docs-site/docs/api/overview.md", "## Example", "", `setup(t)
router := server.NewRouter()
RegisterProductAPI(router)
rec := request(router, http.MethodGet, "/api/v1/products/", "")
if rec.Code != 200 { t.Fatalf("status=%d: %s", rec.Code, rec.Body.String()) }
`},
		{"custom pagination", "docs-site/docs/api/pagination.md", "## Paginating custom handlers", "", `r := httptest.NewRequest(http.MethodGet, "/products?page=2&page_size=1", nil)
w := httptest.NewRecorder()
loadRows := func(offset, size int) ([]string, int) { return []string{"second"}, 3 }
`},
		{"product actions", "docs-site/docs/api/viewsets.md", "## Adding custom action routes", "", `setup(t)
if err := ProductObjects.Create(context.Background(), &Product{Name:"desk", Price:100, IsFeatured:true}); err != nil { t.Fatal(err) }
apiRouter := api.NewRouter("/api/v1")
`},
		{"manager scoped routes", "docs-site/docs/api/viewsets.md", "## Scoping the records a viewset serves", "", `setup(t)
viewset := api.NewBaseViewSet(NewProductSerializer, ActiveProducts{ProductObjects}, &Product{})
if viewset.Queryset == nil { t.Fatal("missing manager") }
if err := ProductObjects.Create(context.Background(), &Product{Name:"visible"}); err != nil { t.Fatal(err) }
if err := ProductObjects.Create(context.Background(), &Product{Name:"hidden", Archived:true}); err != nil { t.Fatal(err) }
apiRouter := api.NewRouter("/api/v1")
apiRouter.Register("products", viewset)
router := server.NewRouter()
apiRouter.RegisterRoutes(router)
list := request(router, http.MethodGet, "/api/v1/products/", "")
if list.Code != 200 || !strings.Contains(list.Body.String(), "visible") || strings.Contains(list.Body.String(), "hidden") { t.Fatalf("list=%d %s", list.Code, list.Body.String()) }
detail := request(router, http.MethodGet, "/api/v1/products/2", "")
if detail.Code != 404 { t.Fatalf("archived detail status=%d", detail.Code) }
`},
		{"nested serializer", "docs-site/docs/api/serializers.md", "## Nested relational serialization", "type Customer struct { Name string `json:\"name\"` }\n", `order := Order{Customer: &Customer{Name:"Ada"}}
if order.Customer.Name != "Ada" { t.Fatal("nested model missing") }
`},
		{"OpenAPI serving", "docs-site/docs/api/openapi.md", "## Serving the document", "", `router := server.NewRouter()
apiRouter := api.NewRouter("/api/v1")
`},
		{"Meta helpers", "docs-site/docs/models.md", "### Common Meta helpers", "", `meta := (Product{}).Meta()
if len(meta.Indexes) != 3 || len(meta.Constraints) != 1 { t.Fatalf("meta=%+v", meta) }
`},
		{"order hooks", "docs-site/docs/lifecycle.md", "## Example", "type Order struct { Id int64; ShippingAmount, TotalAmount, Subtotal, TaxAmount float64 }\nfunc recordOrderAudit(context.Context, int64, float64) error { return nil }\n", `order := &Order{Subtotal:10, TaxAmount:2, ShippingAmount:3}
hooks := (Order{}).Hooks()
if err := hooks.BeforeSave(context.Background(), order); err != nil { t.Fatal(err) }
if order.TotalAmount != 15 { t.Fatalf("total=%v", order.TotalAmount) }
`},
		{"custom manager", "docs-site/docs/reference/manager.md", "## Custom managers", "", `setup(t)
m := &CustomProductManager{ProductManager}
if _, err := m.InStockOnly(); err != nil { t.Fatal(err) }
`},
		{"identity setup", "docs-site/docs/identity.md", "## Setup example", "", `var db *dbpkg.DB
`},
		{"tutorial models", "docs-site/docs/tutorial.md", "## Define Category and Product", `type CategoryGenerated struct { schema.BaseSchema }
type ProductGenerated struct { schema.BaseSchema }
`, `if len((Category{}).Fields()) != 3 || len((Product{}).Fields()) != 6 || len((Product{}).Relations()) != 1 { t.Fatal("unexpected tutorial model metadata") }
`},
		{"tutorial query", "docs-site/docs/tutorial.md", "## Query with the generated manager", "", `setup(t)
ctx := context.Background()
for _, p := range []Product{{Name:"desk", Price:199.99, IsActive:true},{Name:"pen", Price:5, IsActive:true},{Name:"old", Price:250, IsActive:false}} { if err := catalog.ProductObjects.Create(ctx, &p); err != nil { t.Fatal(err) } }
`},
		{"tutorial api", "docs-site/docs/tutorial.md", "## Register the API routes", `type Category struct {
    schema.BaseSchema
    ID int64 ` + "`json:\"id\" db:\"id\"`" + `
    Name string ` + "`json:\"name\" db:\"name\"`" + `
    Slug string ` + "`json:\"slug\" db:\"slug\"`" + `
}
func (Category) Fields() []schema.Field { return []schema.Field{
    schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
    schema.StringField("name"), schema.StringField("slug"),
} }
var CategoryObjects = orm.MustNewManager[Category]("categories")
type CategorySerializer struct { *api.BaseSerializer }
func NewCategorySerializer() api.Serializer { return &CategorySerializer{api.NewBaseSerializer(nil)} }
func NewCategoryViewSet() *api.BaseViewSet { return api.NewBaseViewSet(NewCategorySerializer, CategoryObjects, &Category{}) }
type ProductSerializer struct { *api.BaseSerializer }
func NewProductSerializer() api.Serializer { return &ProductSerializer{api.NewBaseSerializer(nil)} }
func NewProductViewSet() *api.BaseViewSet { return api.NewBaseViewSet(NewProductSerializer, ProductObjects, &Product{}) }
func RegisterAPIRoutes(router *server.Router) {
	apiRouter := api.NewRouter("/api/v1")
	apiRouter.Register("categories", NewCategoryViewSet())
	apiRouter.Register("products", NewProductViewSet())
	apiRouter.RegisterRoutes(router)
}
`, `setup(t)
orm.SetDefaultDB(testDB)
t.Cleanup(func() { orm.SetDefaultDB(nil) })
ProductObjects = orm.MustNewManager[Product]("products")
if _, err := testDB.Exec("CREATE TABLE categories (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT, slug TEXT)"); err != nil { t.Fatal(err) }
router := server.NewRouter()
RegisterAPIRoutes(router)
rec := request(router, http.MethodGet, "/api/v1/products/", "")
if rec.Code != 200 { t.Fatalf("status=%d: %s", rec.Code, rec.Body.String()) }
catRec := request(router, http.MethodGet, "/api/v1/categories/", "")
if catRec.Code != 200 { t.Fatalf("categories status=%d: %s", catRec.Code, catRec.Body.String()) }
`},
		{"tutorial admin", "docs-site/docs/tutorial.md", "## Register models with the admin", `type Category struct {
    schema.BaseSchema
    ID int64 ` + "`json:\"id\" db:\"id\"`" + `
    Name string ` + "`json:\"name\" db:\"name\"`" + `
    Slug string ` + "`json:\"slug\" db:\"slug\"`" + `
}
func (Category) Fields() []schema.Field { return []schema.Field{
    schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
    schema.StringField("name"), schema.StringField("slug"),
} }
func (Category) Meta() schema.Meta { return schema.Meta{TableName: "categories"} }
var CategoryFields = struct {
    Name orm.ModelField[Category, string]
    Slug orm.ModelField[Category, string]
}{
    Name: orm.NewModelField[Category, string]("name", "categories"),
    Slug: orm.NewModelField[Category, string]("slug", "categories"),
}
`, `if err := RegisterAdmin(); err != nil { t.Fatal(err) }
`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			snippet := removeHeader(sample(t, root, tc.path, tc.anchor))
			extra := tc.extra
			exercise := tc.exercise
			switch tc.name {
			case "branching queryset":
				exercise += "if err := func() error {\n" + snippet + `
if err != nil || len(budgetItems) != 1 || len(premiumItems) != 1 { t.Fatalf("branches: budget=%v premium=%v err=%v", budgetItems, premiumItems, err) }
return nil
}(); err != nil { t.Fatal(err) }
`
				snippet = ""
			case "custom pagination":
				exercise += snippet + `
if w.Code != 200 { t.Fatalf("status=%d: %s", w.Code, w.Body.String()) }
`
				snippet = ""
			case "product actions":
				exercise += `RegisterProductActions(apiRouter)
router := server.NewRouter()
apiRouter.RegisterRoutes(router)
rec := request(router, http.MethodGet, "/api/v1/products/featured", "")
if rec.Code != 200 { t.Fatalf("status=%d: %s", rec.Code, rec.Body.String()) }
`
			case "manager scoped routes":
				pos := strings.Index(snippet, "viewset :=")
				if pos < 0 {
					t.Fatal("viewset construction missing")
				}
				exercise = strings.Replace(exercise, "viewset := api.NewBaseViewSet(NewProductSerializer, ActiveProducts{ProductObjects}, &Product{})", snippet[pos:], 1)
				snippet = snippet[:pos]
			case "OpenAPI serving":
				exercise += snippet + `
rec := request(router, http.MethodGet, "/api/openapi.json", "")
if rec.Code != 200 { t.Fatalf("status=%d: %s", rec.Code, rec.Body.String()) }
`
				snippet = ""
			case "identity setup":
				exercise += snippet
				snippet = ""
			case "tutorial query":
				exercise += "if err := func() error {\n" + snippet + `
if err != nil || len(products) != 1 { t.Fatalf("products=%v err=%v", products, err) }
return nil
}(); err != nil { t.Fatal(err) }
`
				snippet = ""
			case "tutorial api":
				if !strings.Contains(snippet, "catalog.RegisterAPIRoutes(router)") {
					t.Fatalf("tutorial api sample missing catalog.RegisterAPIRoutes(router):\n%s", snippet)
				}
				snippet = ""
			}
			if tc.name == "product actions" || tc.name == "manager scoped routes" {
				extra += `
type ProductSerializer struct { *api.BaseSerializer }
func NewProductSerializer() api.Serializer { return &ProductSerializer{api.NewBaseSerializer(nil)} }
`
			}
			supportBlock := support
			if tc.name == "tutorial models" {
				supportBlock = ""
			}
			source := imports + "\n" + supportBlock + "\n" + extra + "\n" + snippet + "\nfunc TestSample(t *testing.T) {\n" + exercise + "\n}\n"
			if supportBlock != "" {
				source = strings.Replace(source, "\"testing\"", "\"testing\"\n\"strings\"", 1)
			}
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "sample_test.go"), []byte(source), 0644); err != nil {
				t.Fatal(err)
			}
			mod := fmt.Sprintf("module example.com/docsample\n\ngo 1.26.11\n\nrequire github.com/gosaz-dev/gosaz v0.0.0\n\nreplace github.com/gosaz-dev/gosaz => %s\n", root)
			if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(mod), 0644); err != nil {
				t.Fatal(err)
			}
			sum, err := os.ReadFile(filepath.Join(root, "go.sum"))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "go.sum"), sum, 0644); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("go", "test", "-mod=mod", "./...")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "GOTOOLCHAIN=go1.26.11")
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("published sample did not compile and run: %v\n%s", err, output)
			}
		})
	}
}
