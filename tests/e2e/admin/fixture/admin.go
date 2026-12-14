package main

import (
	"context"

	"github.com/gosaz-dev/gosaz/admin"
	"github.com/gosaz-dev/gosaz/admin/components"
	"github.com/gosaz-dev/gosaz/admin/core"
	identitymodels "github.com/gosaz-dev/gosaz/identity/models"
	"github.com/gosaz-dev/gosaz/orm"
)

func isSuperuser(user interface{}) bool {
	if u, ok := user.(*identitymodels.User); ok && u != nil {
		return u.IsSuperuser
	}
	if u, ok := user.(identitymodels.User); ok {
		return u.IsSuperuser
	}
	return false
}

func registerAdmin(ctx context.Context, site *admin.Site) error {
	var catAdmin *admin.Admin[Category]
	var err error
	catAdmin, err = admin.RegisterWithSite(site, &admin.Config[Category]{
		Group: "Catalog",
		ListDisplay: []admin.Field[Category]{
			CategoryFields.Id,
			CategoryFields.Name,
			CategoryFields.Slug,
			CategoryFields.ParentId,
			CategoryFields.Level,
			CategoryFields.SortOrder,
			CategoryFields.IsActive,
		},
		ListDisplayLinks: []admin.Field[Category]{CategoryFields.Id, CategoryFields.Name},
		ListFilter:       []admin.Field[Category]{CategoryFields.IsActive, CategoryFields.ParentId, CategoryFields.Level},
		SearchFields:     []admin.Field[Category]{CategoryFields.Name, CategoryFields.Slug, CategoryFields.Description},
		ReadOnlyFields:   []admin.Field[Category]{CategoryFields.Level, CategoryFields.CreatedAt, CategoryFields.UpdatedAt},
		Ordering:         []admin.Field[Category]{CategoryFields.SortOrder, CategoryFields.Name},
		ListPerPage:      25,
		Fieldsets: []admin.Fieldset[Category]{
			{
				Name:   "Basic Information",
				Fields: []admin.Field[Category]{CategoryFields.Name, CategoryFields.Slug, CategoryFields.Description},
			},
			{
				Name:   "Hierarchy",
				Fields: []admin.Field[Category]{CategoryFields.ParentId, CategoryFields.Level, CategoryFields.SortOrder},
			},
			{
				Name:   "Status",
				Fields: []admin.Field[Category]{CategoryFields.IsActive, CategoryFields.CreatedAt, CategoryFields.UpdatedAt},
			},
		},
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
		HistoryManager: &admin.HistoryManager{
			TrackFields: []string{"name", "slug", "is_active", "parent_id"},
		},
		Actions: []admin.Action[Category]{
			{
				Name:         "activate",
				Label:        "Activate Categories",
				Confirmation: "Are you sure you want to activate the selected categories?",
				Handler: func(ctx context.Context, objs []*Category) error {
					for _, c := range objs {
						if err := catAdmin.Manager().UpdateFields(ctx, c.Id, orm.UpdateMap{"is_active": true}); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	})
	if err != nil {
		return err
	}

	if _, err := admin.RegisterWithSite(site, &admin.Config[Product]{
		Group: "Catalog",
		ListDisplay: []admin.Field[Product]{
			ProductFields.Id,
			ProductFields.Sku,
			ProductFields.Name,
			ProductFields.CategoryId,
			ProductFields.Price,
			ProductFields.StockQuantity,
			ProductFields.IsActive,
		},
		ListFilter:     []admin.Field[Product]{ProductFields.CategoryId, ProductFields.IsActive},
		SearchFields:   []admin.Field[Product]{ProductFields.Name, ProductFields.Sku, ProductFields.Slug},
		ReadOnlyFields: []admin.Field[Product]{ProductFields.CreatedAt},
	}); err != nil {
		return err
	}

	var cartAdmin *admin.Admin[Cart]
	cartAdmin, err = admin.RegisterWithSite(site, &admin.Config[Cart]{
		Group: "Sales",
		ListDisplay: []admin.Field[Cart]{
			CartFields.Id,
			CartFields.SessionToken,
			CartFields.Status,
			CartFields.CreatedAt,
		},
		ListFilter:     []admin.Field[Cart]{CartFields.Status},
		SearchFields:   []admin.Field[Cart]{CartFields.SessionToken, CartFields.Status},
		ReadOnlyFields: []admin.Field[Cart]{CartFields.CreatedAt, CartFields.UpdatedAt},
		HasChangePermission: func(_ context.Context, _ *admin.Admin[Cart], user interface{}, obj *Cart) bool {
			if !isSuperuser(user) {
				return false
			}
			return obj == nil || obj.Status != "converted"
		},
		Actions: []admin.Action[Cart]{
			{
				Name:  "activate",
				Label: "Activate Carts",
				Handler: func(ctx context.Context, objs []*Cart) error {
					for _, c := range objs {
						if err := cartAdmin.Manager().UpdateFields(ctx, c.Id, orm.UpdateMap{"status": "active"}); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	})
	if err != nil {
		return err
	}

	if _, err := admin.RegisterWithSite(site, &admin.Config[Payment]{
		Group: "Sales",
		ListDisplay: []admin.Field[Payment]{
			PaymentFields.Id,
			PaymentFields.TransactionId,
			PaymentFields.Provider,
			PaymentFields.Amount,
			PaymentFields.Currency,
			PaymentFields.Status,
			PaymentFields.CreatedAt,
		},
		ListFilter:     []admin.Field[Payment]{PaymentFields.Status, PaymentFields.Provider},
		SearchFields:   []admin.Field[Payment]{PaymentFields.TransactionId},
		ReadOnlyFields: []admin.Field[Payment]{PaymentFields.CreatedAt},
		HasDeletePermission: func(_ context.Context, _ *admin.Admin[Payment], _ interface{}, _ *Payment) bool {
			return false
		},
	}); err != nil {
		return err
	}

	return site.RegisterPlugin(ctx, &reportsPlugin{})
}

type reportsPlugin struct {
	core.BasePlugin
}

func (p *reportsPlugin) ID() string   { return "reports" }
func (p *reportsPlugin) Name() string { return "Reports" }

func (p *reportsPlugin) GetMenuItems() []core.MenuItem {
	return []core.MenuItem{
		{
			Label: "Reports",
			Icon:  "BarChart",
			Path:  "/plugins/reports/pages/overview",
			Children: []core.MenuItem{
				{Label: "Overview", Path: "/plugins/reports/pages/overview"},
				{Label: "Sales", Path: "/plugins/reports/pages/sales"},
			},
		},
	}
}

func (p *reportsPlugin) GetPages() map[string]components.Component {
	return map[string]components.Component{
		"overview": components.Page("Reports Overview").WithChildren(
			components.Grid(2).WithChildren(
				components.Card("Sales Report").WithChildren(
					components.Text("Monthly sales performance and revenue analytics"),
				),
				components.Card("Catalog Report").WithChildren(
					components.Text("Category hierarchy and product coverage"),
				),
			),
		),
		"sales": components.Page("Sales Report").WithChildren(
			components.Card("Monthly Sales Trend").WithChildren(
				components.Chart("Sales Trend", "line", []map[string]interface{}{
					{"month": "Jan", "sales": 4000},
					{"month": "Feb", "sales": 5200},
				}).WithProp("xAxisKey", "month"),
			),
		),
	}
}
