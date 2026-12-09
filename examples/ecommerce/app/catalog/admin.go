package catalog

import (
	"context"
	"math"
	"time"

	"github.com/gosaz-dev/gosaz/admin"
	"github.com/gosaz-dev/gosaz/orm"
)

// RegisterAdmin registers catalog models with the admin interface
func RegisterAdmin(ctx context.Context) {
	// Category admin
	admin.Register(&admin.Config[Category]{
		Icon: "FolderTree",
		ListDisplay: []admin.FieldOf[Category]{
			CategoryFields.Name,
			CategoryFields.ParentId,
			CategoryFields.SortOrder,
			CategoryFields.IsActive,
			CategoryFields.CreatedAt,
		},
		ListFilter: []admin.FieldOf[Category]{
			CategoryFields.IsActive,
			CategoryFields.ParentId,
			CategoryFields.Level,
		},
		SearchFields: []admin.FieldOf[Category]{
			CategoryFields.Name,
			CategoryFields.Slug,
			CategoryFields.Description,
		},
		Ordering: []admin.FieldOf[Category]{
			CategoryFields.SortOrder,
			CategoryFields.Name,
		},
		// Fieldsets for grouping form fields
		Fieldsets: []admin.Fieldset[Category]{
			{
				Name:   "Basic Information",
				Fields: []admin.FieldOf[Category]{CategoryFields.Name, CategoryFields.Slug, CategoryFields.Description, CategoryFields.ImageUrl},
			},
			{
				Name:   "Hierarchy",
				Fields: []admin.FieldOf[Category]{CategoryFields.ParentId, CategoryFields.Level, CategoryFields.SortOrder},
			},
			{
				Name:   "Status",
				Fields: []admin.FieldOf[Category]{CategoryFields.IsActive},
			},
		},
		// Inline relations for related models
		InlineRelations: map[string]admin.InlineRelationConfig{
			"children": {
				Type:         admin.InlineTypeOneToMany,
				Label:        "Subcategories",
				RelatedModel: "Category",
				RelatedField: "parent_id",
				InlineConfig: admin.InlineConfig{
					ListDisplay: []string{"name", "slug", "is_active", "sort_order"},
				},
			},
		},
		// History manager for audit logging
		HistoryManager: &admin.HistoryManager{
			TrackFields: []string{"name", "slug", "is_active", "parent_id"},
		},
		// Read-only fields
		ReadOnlyFields: []admin.FieldOf[Category]{CategoryFields.CreatedAt, CategoryFields.UpdatedAt, CategoryFields.Level},
		// Custom permission checkers
		HasAddPermission: func(ctx context.Context, admin *admin.Admin[Category], user interface{}) bool {
			return true // Authenticated users can add category
		},
		HasViewPermission: func(ctx context.Context, admin *admin.Admin[Category], user interface{}, obj *Category) bool {
			return true // All authenticated users can view categories
		},
		HasChangePermission: func(ctx context.Context, admin *admin.Admin[Category], user interface{}, obj *Category) bool {
			return true // Admins can change categories
		},
		HasDeletePermission: func(ctx context.Context, admin *admin.Admin[Category], user interface{}, obj *Category) bool {
			return true // Admins can delete categories (check for children in real implementation)
		},
		// Custom filters
		Filters: []admin.Filter[Category]{
			{
				Name:  "active_categories",
				Label: "Active Categories Only",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Category], value interface{}) orm.QuerySet[Category] {
					return qs.Filter(orm.F("is_active").Eq(true))
				},
			},
			{
				Name:  "root_categories",
				Label: "Root Categories",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Category], value interface{}) orm.QuerySet[Category] {
					return qs.Filter(orm.F("parent_id").IsNull())
				},
			},
		},
		// Custom bulk actions
		Actions: []admin.Action[Category]{
			{
				Name:         "activate",
				Label:        "Activate Categories",
				Icon:         "Check",
				Confirmation: "Are you sure you want to activate the selected categories?",
				Handler: func(ctx context.Context, instances []*Category) error {
					for _, category := range instances {
						if err := CategoryObjects.UpdateFields(ctx, category.Id, orm.UpdateMap{"is_active": true}); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:         "deactivate",
				Label:        "Deactivate Categories",
				Icon:         "X",
				Confirmation: "Are you sure you want to deactivate the selected categories?",
				Handler: func(ctx context.Context, instances []*Category) error {
					for _, category := range instances {
						if err := CategoryObjects.UpdateFields(ctx, category.Id, orm.UpdateMap{"is_active": false}); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	})

	// Brand admin
	admin.Register(&admin.Config[Brand]{
		Icon: "Tag",
		ListDisplay: []admin.FieldOf[Brand]{
			BrandFields.Name,
			BrandFields.Slug,
			BrandFields.WebsiteUrl,
			BrandFields.IsActive,
			BrandFields.CreatedAt,
		},
		ListFilter: []admin.FieldOf[Brand]{
			BrandFields.IsActive,
		},
		SearchFields: []admin.FieldOf[Brand]{
			BrandFields.Name,
			BrandFields.Slug,
			BrandFields.Description,
		},
		Ordering: []admin.FieldOf[Brand]{
			BrandFields.Name,
		},
		// Fieldsets
		Fieldsets: []admin.Fieldset[Brand]{
			{
				Name:   "Basic Information",
				Fields: []admin.FieldOf[Brand]{BrandFields.Name, BrandFields.Slug, BrandFields.Description, BrandFields.LogoUrl},
			},
			{
				Name:   "Contact",
				Fields: []admin.FieldOf[Brand]{BrandFields.WebsiteUrl},
			},
			{
				Name:   "Status",
				Fields: []admin.FieldOf[Brand]{BrandFields.IsActive},
			},
		},
		// History manager
		HistoryManager: &admin.HistoryManager{
			TrackFields: []string{"name", "slug", "is_active"},
		},
		// Read-only fields
		ReadOnlyFields: []admin.FieldOf[Brand]{BrandFields.CreatedAt, BrandFields.UpdatedAt},
		// Permission checkers
		HasAddPermission: func(ctx context.Context, admin *admin.Admin[Brand], user interface{}) bool {
			return true // Authenticated users can add brand
		},
		HasViewPermission: func(ctx context.Context, admin *admin.Admin[Brand], user interface{}, obj *Brand) bool {
			return true
		},
		HasChangePermission: func(ctx context.Context, admin *admin.Admin[Brand], user interface{}, obj *Brand) bool {
			return true
		},
		HasDeletePermission: func(ctx context.Context, admin *admin.Admin[Brand], user interface{}, obj *Brand) bool {
			return true
		},
		// Custom actions
		Actions: []admin.Action[Brand]{
			{
				Name:         "activate",
				Label:        "Activate Brands",
				Icon:         "Check",
				Confirmation: "Are you sure you want to activate the selected brands?",
				Handler: func(ctx context.Context, instances []*Brand) error {
					for _, brand := range instances {
						brand.IsActive = true
						if err := BrandObjects.Update(ctx, brand); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:         "deactivate",
				Label:        "Deactivate Brands",
				Icon:         "X",
				Confirmation: "Are you sure you want to deactivate the selected brands?",
				Handler: func(ctx context.Context, instances []*Brand) error {
					for _, brand := range instances {
						brand.IsActive = false
						if err := BrandObjects.Update(ctx, brand); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	})

	// Product admin
	admin.Register(&admin.Config[Product]{
		Icon: "Package",
		ListDisplay: []admin.FieldOf[Product]{
			ProductFields.Name,
			ProductFields.Sku,
			ProductFields.Price,
			ProductFields.StockQuantity,
			ProductFields.IsActive,
			ProductFields.CreatedAt,
		},
		ListFilter: []admin.FieldOf[Product]{
			ProductFields.IsActive,
			ProductFields.IsFeatured,
			ProductFields.CategoryId,
			ProductFields.BrandId,
		},
		SearchFields: []admin.FieldOf[Product]{
			ProductFields.Name,
			ProductFields.Sku,
			ProductFields.Description,
		},
		Ordering: []admin.FieldOf[Product]{
			admin.Desc(ProductFields.CreatedAt),
		},
		// Fieldsets for comprehensive product management
		Fieldsets: []admin.Fieldset[Product]{
			{
				Name:   "Basic Information",
				Fields: []admin.FieldOf[Product]{ProductFields.Name, ProductFields.Slug, ProductFields.Sku, ProductFields.Description, ProductFields.ShortDescription},
			},
			{
				Name:        "Categorization",
				Fields:      []admin.FieldOf[Product]{ProductFields.CategoryId, ProductFields.BrandId},
				Collapsed:   false,
				Description: "Product category and brand associations",
			},
			{
				Name:        "Pricing",
				Fields:      []admin.FieldOf[Product]{ProductFields.Price, ProductFields.CostPrice, ProductFields.CompareAtPrice},
				Collapsed:   true,
				Description: "Product pricing information",
			},
			{
				Name:        "Inventory",
				Fields:      []admin.FieldOf[Product]{ProductFields.StockQuantity, ProductFields.TrackInventory, ProductFields.AllowBackorder},
				Collapsed:   true,
				Description: "Inventory tracking settings",
			},
			{
				Name:        "Physical Attributes",
				Fields:      []admin.FieldOf[Product]{ProductFields.Weight, ProductFields.Length, ProductFields.Width, ProductFields.Height},
				Collapsed:   true,
				Description: "Product physical dimensions",
			},
			{
				Name:        "Status",
				Fields:      []admin.FieldOf[Product]{ProductFields.IsActive, ProductFields.IsFeatured, ProductFields.IsDigital},
				Collapsed:   false,
				Description: "Product status flags",
			},
			{
				Name:        "SEO",
				Fields:      []admin.FieldOf[Product]{ProductFields.MetaTitle, ProductFields.MetaDescription, ProductFields.MetaKeywords},
				Collapsed:   true,
				Description: "Search engine optimization",
			},
			{
				Name:        "Statistics",
				Fields:      []admin.FieldOf[Product]{ProductFields.ViewCount, ProductFields.OrderCount, ProductFields.RatingAverage, ProductFields.RatingCount},
				Collapsed:   true,
				Description: "Product statistics (read-only)",
			},
		},
		// Inline relations for variants and images
		InlineRelations: map[string]admin.InlineRelationConfig{
			"variants": {
				Type:         admin.InlineTypeOneToMany,
				Label:        "Product Variants",
				RelatedModel: "ProductVariant",
				RelatedField: "product_id",
				InlineConfig: admin.InlineConfig{
					ListDisplay: []string{"name", "sku", "price", "stock_quantity", "is_active"},
					Fieldsets: []admin.Fieldset[ProductVariant]{
						{Name: "Identification", Fields: []admin.FieldOf[ProductVariant]{ProductVariantFields.Sku, ProductVariantFields.Name, ProductVariantFields.IsDefault}},
						{Name: "Options", Fields: []admin.FieldOf[ProductVariant]{ProductVariantFields.Option1Name, ProductVariantFields.Option1Value, ProductVariantFields.Option2Name, ProductVariantFields.Option2Value}},
						{Name: "Pricing", Fields: []admin.FieldOf[ProductVariant]{ProductVariantFields.Price, ProductVariantFields.CostPrice, ProductVariantFields.CompareAtPrice}},
						{Name: "Inventory", Fields: []admin.FieldOf[ProductVariant]{ProductVariantFields.StockQuantity, ProductVariantFields.TrackInventory}},
					},
				},
			},
			"images": {
				Type:         admin.InlineTypeOneToMany,
				Label:        "Product Images",
				RelatedModel: "ProductImage",
				RelatedField: "product_id",
				InlineConfig: admin.InlineConfig{
					ListDisplay: []string{"image_url", "alt_text", "is_primary", "sort_order"},
					Fieldsets: []admin.Fieldset[ProductImage]{
						{Name: "Image", Fields: []admin.FieldOf[ProductImage]{ProductImageFields.ImageUrl, ProductImageFields.ThumbnailUrl, ProductImageFields.AltText}},
						{Name: "Display", Fields: []admin.FieldOf[ProductImage]{ProductImageFields.IsPrimary, ProductImageFields.SortOrder}},
					},
				},
			},
			"attribute_values": {
				Type:         admin.InlineTypeOneToMany,
				Label:        "Attribute Values",
				RelatedModel: "ProductAttributeValue",
				RelatedField: "product_id",
				InlineConfig: admin.InlineConfig{
					ListDisplay: []string{"attribute_id", "value"},
				},
			},
		},
		// History manager
		HistoryManager: &admin.HistoryManager{
			TrackFields: []string{"name", "slug", "price", "is_active", "is_featured", "stock_quantity"},
		},
		// Read-only fields
		ReadOnlyFields: []admin.FieldOf[Product]{ProductFields.CreatedAt, ProductFields.UpdatedAt, ProductFields.PublishedAt, ProductFields.ViewCount, ProductFields.OrderCount, ProductFields.RatingAverage, ProductFields.RatingCount},
		// Permission checkers
		HasAddPermission: func(ctx context.Context, admin *admin.Admin[Product], user interface{}) bool {
			return true // Authenticated users can add product
		},
		HasViewPermission: func(ctx context.Context, admin *admin.Admin[Product], user interface{}, obj *Product) bool {
			return true
		},
		HasChangePermission: func(ctx context.Context, admin *admin.Admin[Product], user interface{}, obj *Product) bool {
			return true
		},
		HasDeletePermission: func(ctx context.Context, admin *admin.Admin[Product], user interface{}, obj *Product) bool {
			return true
		},
		// Custom filters
		Filters: []admin.Filter[Product]{
			{
				Name:  "in_stock",
				Label: "In Stock",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Product], value interface{}) orm.QuerySet[Product] {
					return qs.Filter(orm.F("stock_quantity").Gt(0))
				},
			},
			{
				Name:  "out_of_stock",
				Label: "Out of Stock",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Product], value interface{}) orm.QuerySet[Product] {
					return qs.Filter(orm.F("stock_quantity").Eq(0))
				},
			},
			{
				Name:  "featured",
				Label: "Featured Products",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Product], value interface{}) orm.QuerySet[Product] {
					return qs.Filter(orm.F("is_featured").Eq(true))
				},
			},
			{
				Name:  "price_range",
				Label: "Price Range",
				Type:  admin.FilterTypeChoice,
				Choices: []admin.Choice{
					{Value: "0-50", Label: "Under $50"},
					{Value: "50-100", Label: "$50 - $100"},
					{Value: "100-500", Label: "$100 - $500"},
					{Value: "500+", Label: "$500+"},
				},
				Handler: func(ctx context.Context, qs orm.QuerySet[Product], value interface{}) orm.QuerySet[Product] {
					switch value {
					case "0-50":
						return qs.Filter(orm.F("price").Lt(50))
					case "50-100":
						return qs.Filter(orm.F("price").Gte(50)).Filter(orm.F("price").Lte(100))
					case "100-500":
						return qs.Filter(orm.F("price").Gte(100)).Filter(orm.F("price").Lte(500))
					case "500+":
						return qs.Filter(orm.F("price").Gt(500))
					}
					return qs
				},
			},
		},
		// Custom bulk actions
		Actions: []admin.Action[Product]{
			{
				Name:         "activate",
				Label:        "Activate Products",
				Icon:         "Check",
				Confirmation: "Are you sure you want to activate the selected products?",
				Handler: func(ctx context.Context, instances []*Product) error {
					for _, p := range instances {
						p.IsActive = true
						if err := ProductObjects.Update(ctx, p); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:         "deactivate",
				Label:        "Deactivate Products",
				Icon:         "X",
				Confirmation: "Are you sure you want to deactivate the selected products?",
				Handler: func(ctx context.Context, instances []*Product) error {
					for _, p := range instances {
						p.IsActive = false
						if err := ProductObjects.Update(ctx, p); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:         "feature",
				Label:        "Mark as Featured",
				Icon:         "Star",
				Confirmation: "Mark selected products as featured?",
				Handler: func(ctx context.Context, instances []*Product) error {
					for _, p := range instances {
						p.IsFeatured = true
						if err := ProductObjects.Update(ctx, p); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:         "unfeature",
				Label:        "Remove from Featured",
				Icon:         "StarOff",
				Confirmation: "Remove selected products from featured?",
				Handler: func(ctx context.Context, instances []*Product) error {
					for _, p := range instances {
						p.IsFeatured = false
						if err := ProductObjects.Update(ctx, p); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:         "apply_discount_10",
				Label:        "Apply 10% Discount",
				Icon:         "Percent",
				Confirmation: "Apply 10% discount to selected products?",
				Handler: func(ctx context.Context, instances []*Product) error {
					for _, p := range instances {
						p.CompareAtPrice = p.Price
						p.Price = math.Round(p.Price*0.90*100) / 100
						if err := ProductObjects.Update(ctx, p); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	})

	// ProductVariant admin
	admin.Register(&admin.Config[ProductVariant]{
		Icon: "Layers",
		ListDisplay: []admin.FieldOf[ProductVariant]{
			ProductVariantFields.Name,
			ProductVariantFields.Sku,
			ProductVariantFields.Price,
			ProductVariantFields.StockQuantity,
			ProductVariantFields.IsActive,
		},
		ListFilter: []admin.FieldOf[ProductVariant]{
			ProductVariantFields.IsActive,
			ProductVariantFields.ProductId,
		},
		SearchFields: []admin.FieldOf[ProductVariant]{
			ProductVariantFields.Name,
			ProductVariantFields.Sku,
		},
		// Fieldsets
		Fieldsets: []admin.Fieldset[ProductVariant]{
			{
				Name:   "Identification",
				Fields: []admin.FieldOf[ProductVariant]{ProductVariantFields.ProductId, ProductVariantFields.Sku, ProductVariantFields.Name, ProductVariantFields.IsDefault},
			},
			{
				Name:   "Options",
				Fields: []admin.FieldOf[ProductVariant]{ProductVariantFields.Option1Name, ProductVariantFields.Option1Value, ProductVariantFields.Option2Name, ProductVariantFields.Option2Value, ProductVariantFields.Option3Name, ProductVariantFields.Option3Value},
			},
			{
				Name:        "Pricing",
				Fields:      []admin.FieldOf[ProductVariant]{ProductVariantFields.Price, ProductVariantFields.CostPrice, ProductVariantFields.CompareAtPrice},
				Collapsed:   true,
				Description: "Variant pricing (overrides product price if set)",
			},
			{
				Name:        "Inventory",
				Fields:      []admin.FieldOf[ProductVariant]{ProductVariantFields.StockQuantity, ProductVariantFields.ReservedQuantity, ProductVariantFields.TrackInventory},
				Collapsed:   false,
				Description: "Inventory levels",
			},
			{
				Name:        "Physical Attributes",
				Fields:      []admin.FieldOf[ProductVariant]{ProductVariantFields.Weight, ProductVariantFields.Length, ProductVariantFields.Width, ProductVariantFields.Height},
				Collapsed:   true,
				Description: "Physical dimensions",
			},
			{
				Name:   "Display",
				Fields: []admin.FieldOf[ProductVariant]{ProductVariantFields.ImageUrl, ProductVariantFields.SortOrder, ProductVariantFields.IsActive},
			},
		},
		// Inline relations
		InlineRelations: map[string]admin.InlineRelationConfig{
			"images": {
				Type:         admin.InlineTypeOneToMany,
				Label:        "Variant Images",
				RelatedModel: "ProductImage",
				RelatedField: "variant_id",
				InlineConfig: admin.InlineConfig{
					ListDisplay: []string{"image_url", "alt_text", "is_primary", "sort_order"},
				},
			},
			"stock_records": {
				Type:         admin.InlineTypeOneToMany,
				Label:        "Stock by Warehouse",
				RelatedModel: "Stock",
				RelatedField: "product_variant_id",
				InlineConfig: admin.InlineConfig{
					ListDisplay: []string{"warehouse_id", "quantity", "reserved_quantity"},
				},
			},
			"movements": {
				Type:         admin.InlineTypeOneToMany,
				Label:        "Stock Movements",
				RelatedModel: "StockMovement",
				RelatedField: "product_variant_id",
				InlineConfig: admin.InlineConfig{
					ListDisplay: []string{"type", "quantity", "movement_date"},
				},
			},
		},
		// History manager
		HistoryManager: &admin.HistoryManager{
			TrackFields: []string{"name", "sku", "price", "stock_quantity", "is_active"},
		},
		// Read-only fields
		ReadOnlyFields: []admin.FieldOf[ProductVariant]{ProductVariantFields.CreatedAt, ProductVariantFields.UpdatedAt, ProductVariantFields.ReservedQuantity},
		// Permission checkers
		HasAddPermission: func(ctx context.Context, admin *admin.Admin[ProductVariant], user interface{}) bool {
			return true // Authenticated users can add productvariant
		},
		HasViewPermission: func(ctx context.Context, admin *admin.Admin[ProductVariant], user interface{}, obj *ProductVariant) bool {
			return true
		},
		HasChangePermission: func(ctx context.Context, admin *admin.Admin[ProductVariant], user interface{}, obj *ProductVariant) bool {
			return true
		},
		HasDeletePermission: func(ctx context.Context, admin *admin.Admin[ProductVariant], user interface{}, obj *ProductVariant) bool {
			return true
		},
		// Custom filters
		Filters: []admin.Filter[ProductVariant]{
			{
				Name:  "in_stock",
				Label: "In Stock",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[ProductVariant], value interface{}) orm.QuerySet[ProductVariant] {
					return qs.Filter(orm.F("stock_quantity").Gt(0))
				},
			},
			{
				Name:  "low_stock",
				Label: "Low Stock",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[ProductVariant], value interface{}) orm.QuerySet[ProductVariant] {
					return qs.Filter(orm.F("stock_quantity").Lte(10))
				},
			},
		},
		// Custom actions
		Actions: []admin.Action[ProductVariant]{
			{
				Name:         "activate",
				Label:        "Activate Variants",
				Icon:         "Check",
				Confirmation: "Are you sure you want to activate the selected variants?",
				Handler: func(ctx context.Context, instances []*ProductVariant) error {
					for _, variant := range instances {
						variant.IsActive = true
						if err := ProductVariantObjects.Update(ctx, variant); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:         "deactivate",
				Label:        "Deactivate Variants",
				Icon:         "X",
				Confirmation: "Are you sure you want to deactivate the selected variants?",
				Handler: func(ctx context.Context, instances []*ProductVariant) error {
					for _, variant := range instances {
						variant.IsActive = false
						if err := ProductVariantObjects.Update(ctx, variant); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:         "set_default",
				Label:        "Set as Default",
				Icon:         "CheckCircle",
				Confirmation: "Set selected variant as the default for its product?",
				Handler: func(ctx context.Context, instances []*ProductVariant) error {
					if len(instances) == 1 {
						variant := instances[0]
						variant.IsDefault = true
						if err := ProductVariantObjects.Update(ctx, variant); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	})

	// ProductImage admin
	admin.Register(&admin.Config[ProductImage]{
		Icon: "Image",
		ListDisplay: []admin.FieldOf[ProductImage]{
			ProductImageFields.ProductId,
			ProductImageFields.AltText,
			ProductImageFields.IsPrimary,
			ProductImageFields.SortOrder,
		},
		ListFilter: []admin.FieldOf[ProductImage]{
			ProductImageFields.IsPrimary,
			ProductImageFields.ProductId,
		},
		// Fieldsets
		Fieldsets: []admin.Fieldset[ProductImage]{
			{
				Name:   "Image Information",
				Fields: []admin.FieldOf[ProductImage]{ProductImageFields.ProductId, ProductImageFields.VariantId, ProductImageFields.ImageUrl, ProductImageFields.ThumbnailUrl},
			},
			{
				Name:   "Display",
				Fields: []admin.FieldOf[ProductImage]{ProductImageFields.AltText, ProductImageFields.IsPrimary, ProductImageFields.SortOrder},
			},
		},
		// History manager
		HistoryManager: &admin.HistoryManager{
			TrackFields: []string{"image_url", "is_primary", "sort_order"},
		},
		// Read-only fields
		ReadOnlyFields: []admin.FieldOf[ProductImage]{ProductImageFields.CreatedAt, ProductImageFields.UpdatedAt},
		// Permission checkers
		HasAddPermission: func(ctx context.Context, admin *admin.Admin[ProductImage], user interface{}) bool {
			return true // Authenticated users can add productimage
		},
		HasViewPermission: func(ctx context.Context, admin *admin.Admin[ProductImage], user interface{}, obj *ProductImage) bool {
			return true
		},
		HasChangePermission: func(ctx context.Context, admin *admin.Admin[ProductImage], user interface{}, obj *ProductImage) bool {
			return true
		},
		HasDeletePermission: func(ctx context.Context, admin *admin.Admin[ProductImage], user interface{}, obj *ProductImage) bool {
			return true
		},
		// Custom actions
		Actions: []admin.Action[ProductImage]{
			{
				Name:         "mark_primary",
				Label:        "Mark as Primary",
				Icon:         "Check",
				Confirmation: "Mark selected images as primary?",
				Handler: func(ctx context.Context, instances []*ProductImage) error {
					for _, image := range instances {
						image.IsPrimary = true
						if err := ProductImageObjects.Update(ctx, image); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:         "reset_sort",
				Label:        "Reset Sort Order",
				Icon:         "RefreshCw",
				Confirmation: "Reset sort order for selected images?",
				Handler: func(ctx context.Context, instances []*ProductImage) error {
					for _, image := range instances {
						image.SortOrder = 0
						if err := ProductImageObjects.Update(ctx, image); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	})

	// ProductAttribute admin
	admin.Register(&admin.Config[ProductAttribute]{
		Icon: "Settings",
		ListDisplay: []admin.FieldOf[ProductAttribute]{
			ProductAttributeFields.Name,
			ProductAttributeFields.Code,
			ProductAttributeFields.Type,
			ProductAttributeFields.IsFilterable,
			ProductAttributeFields.IsVisible,
			ProductAttributeFields.SortOrder,
		},
		ListFilter: []admin.FieldOf[ProductAttribute]{
			ProductAttributeFields.Type,
			ProductAttributeFields.IsFilterable,
			ProductAttributeFields.IsVisible,
		},
		SearchFields: []admin.FieldOf[ProductAttribute]{
			ProductAttributeFields.Name,
			ProductAttributeFields.Code,
		},
		Ordering: []admin.FieldOf[ProductAttribute]{
			ProductAttributeFields.SortOrder,
			ProductAttributeFields.Name,
		},
		// Fieldsets
		Fieldsets: []admin.Fieldset[ProductAttribute]{
			{
				Name:   "Attribute Definition",
				Fields: []admin.FieldOf[ProductAttribute]{ProductAttributeFields.Name, ProductAttributeFields.Code, ProductAttributeFields.Type},
			},
			{
				Name:   "Display Settings",
				Fields: []admin.FieldOf[ProductAttribute]{ProductAttributeFields.IsFilterable, ProductAttributeFields.IsVisible, ProductAttributeFields.SortOrder},
			},
		},
		// History manager
		HistoryManager: &admin.HistoryManager{
			TrackFields: []string{"name", "code", "type", "is_filterable", "is_visible"},
		},
		// Read-only fields
		ReadOnlyFields: []admin.FieldOf[ProductAttribute]{ProductAttributeFields.CreatedAt},
		// Permission checkers
		HasAddPermission: func(ctx context.Context, admin *admin.Admin[ProductAttribute], user interface{}) bool {
			return true // Authenticated users can add productattribute
		},
		HasViewPermission: func(ctx context.Context, admin *admin.Admin[ProductAttribute], user interface{}, obj *ProductAttribute) bool {
			return true
		},
		HasChangePermission: func(ctx context.Context, admin *admin.Admin[ProductAttribute], user interface{}, obj *ProductAttribute) bool {
			return true
		},
		HasDeletePermission: func(ctx context.Context, admin *admin.Admin[ProductAttribute], user interface{}, obj *ProductAttribute) bool {
			return true
		},
		// Custom actions
		Actions: []admin.Action[ProductAttribute]{
			{
				Name:         "toggle_filterable",
				Label:        "Toggle Filterable",
				Icon:         "Filter",
				Confirmation: "Toggle filterable status for selected attributes?",
				Handler: func(ctx context.Context, instances []*ProductAttribute) error {
					for _, attr := range instances {
						attr.IsFilterable = !attr.IsFilterable
						if err := ProductAttributeObjects.Update(ctx, attr); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:         "toggle_visible",
				Label:        "Toggle Visible",
				Icon:         "Eye",
				Confirmation: "Toggle visible status for selected attributes?",
				Handler: func(ctx context.Context, instances []*ProductAttribute) error {
					for _, attr := range instances {
						attr.IsVisible = !attr.IsVisible
						if err := ProductAttributeObjects.Update(ctx, attr); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	})

	// ProductAttributeValue admin
	admin.Register(&admin.Config[ProductAttributeValue]{
		Icon: "Tag",
		ListDisplay: []admin.FieldOf[ProductAttributeValue]{
			ProductAttributeValueFields.ProductId,
			ProductAttributeValueFields.AttributeId,
			ProductAttributeValueFields.Value,
			ProductAttributeValueFields.CreatedAt,
		},
		ListFilter: []admin.FieldOf[ProductAttributeValue]{
			ProductAttributeValueFields.ProductId,
			ProductAttributeValueFields.AttributeId,
		},
		// Fieldsets
		Fieldsets: []admin.Fieldset[ProductAttributeValue]{
			{
				Name:   "Attribute Value",
				Fields: []admin.FieldOf[ProductAttributeValue]{ProductAttributeValueFields.ProductId, ProductAttributeValueFields.AttributeId, ProductAttributeValueFields.Value},
			},
		},
		// History manager
		HistoryManager: &admin.HistoryManager{
			TrackFields: []string{"value"},
		},
		// Read-only fields
		ReadOnlyFields: []admin.FieldOf[ProductAttributeValue]{ProductAttributeValueFields.CreatedAt},
		// Permission checkers
		HasAddPermission: func(ctx context.Context, admin *admin.Admin[ProductAttributeValue], user interface{}) bool {
			return true // Authenticated users can add productattributevalue
		},
		HasViewPermission: func(ctx context.Context, admin *admin.Admin[ProductAttributeValue], user interface{}, obj *ProductAttributeValue) bool {
			return true
		},
		HasChangePermission: func(ctx context.Context, admin *admin.Admin[ProductAttributeValue], user interface{}, obj *ProductAttributeValue) bool {
			return true
		},
		HasDeletePermission: func(ctx context.Context, admin *admin.Admin[ProductAttributeValue], user interface{}, obj *ProductAttributeValue) bool {
			return true
		},
	})
}

// Helper function to get current time
func now() time.Time {
	return time.Now()
}
