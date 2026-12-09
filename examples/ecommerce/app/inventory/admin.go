package inventory

import (
	"context"

	"github.com/gosaz-dev/gosaz/admin"
	"github.com/gosaz-dev/gosaz/orm"
)

// RegisterAdmin registers inventory models with the admin interface
func RegisterAdmin(ctx context.Context) {
	// Warehouse admin
	admin.Register(&admin.Config[Warehouse]{
		Icon: "Warehouse",
		ListDisplay: []admin.FieldOf[Warehouse]{
			WarehouseFields.Name,
			WarehouseFields.Code,
			WarehouseFields.City,
			WarehouseFields.CountryCode,
			WarehouseFields.IsActive,
			WarehouseFields.IsPrimary,
		},
		ListFilter: []admin.FieldOf[Warehouse]{
			WarehouseFields.IsActive,
			WarehouseFields.IsPrimary,
			WarehouseFields.CountryCode,
		},
		SearchFields: []admin.FieldOf[Warehouse]{
			WarehouseFields.Name,
			WarehouseFields.Code,
			WarehouseFields.City,
		},
		// Fieldsets
		Fieldsets: []admin.Fieldset[Warehouse]{
			{
				Name:   "Basic Information",
				Fields: []admin.FieldOf[Warehouse]{WarehouseFields.Name, WarehouseFields.Code, WarehouseFields.ContactName, WarehouseFields.ContactEmail, WarehouseFields.ContactPhone},
			},
			{
				Name:   "Address",
				Fields: []admin.FieldOf[Warehouse]{WarehouseFields.AddressLine1, WarehouseFields.AddressLine2, WarehouseFields.City, WarehouseFields.State, WarehouseFields.PostalCode, WarehouseFields.CountryCode, WarehouseFields.CountryName},
			},
			{
				Name:      "Geolocation",
				Fields:    []admin.FieldOf[Warehouse]{WarehouseFields.Latitude, WarehouseFields.Longitude},
				Collapsed: true,
			},
			{
				Name:   "Settings",
				Fields: []admin.FieldOf[Warehouse]{WarehouseFields.IsActive, WarehouseFields.IsPrimary, WarehouseFields.Priority, WarehouseFields.TotalCapacity},
			},
		},
		// Inline relations
		InlineRelations: map[string]admin.InlineRelationConfig{
			"stock_records": {
				Type:         admin.InlineTypeOneToMany,
				Label:        "Stock Records",
				RelatedModel: "Stock",
				RelatedField: "warehouse_id",
				InlineConfig: admin.InlineConfig{
					ListDisplay: []string{"product_variant_id", "quantity", "reserved_quantity"},
				},
			},
			"stock_movements": {
				Type:         admin.InlineTypeOneToMany,
				Label:        "Stock Movements",
				RelatedModel: "StockMovement",
				RelatedField: "warehouse_id",
				InlineConfig: admin.InlineConfig{
					ListDisplay: []string{"product_variant_id", "type", "quantity", "movement_date"},
				},
			},
		},
		// History manager
		HistoryManager: &admin.HistoryManager{
			TrackFields: []string{"name", "code", "is_active", "is_primary", "priority"},
		},
		// Read-only fields
		ReadOnlyFields: []admin.FieldOf[Warehouse]{WarehouseFields.CreatedAt, WarehouseFields.UpdatedAt},
		// Permission checkers
		HasAddPermission: func(ctx context.Context, admin *admin.Admin[Warehouse], user interface{}) bool {
			return true // Authenticated users can add warehouse
		},
		HasViewPermission: func(ctx context.Context, admin *admin.Admin[Warehouse], user interface{}, obj *Warehouse) bool {
			return true
		},
		HasChangePermission: func(ctx context.Context, admin *admin.Admin[Warehouse], user interface{}, obj *Warehouse) bool {
			if obj == nil {
				return true
			}
			// Keep primary warehouse mutable only via explicit primary-management flows.
			return !obj.IsPrimary
		},
		HasDeletePermission: func(ctx context.Context, admin *admin.Admin[Warehouse], user interface{}, obj *Warehouse) bool {
			return true
		},
		// Custom filters
		Filters: []admin.Filter[Warehouse]{
			{
				Name:  "active_warehouses",
				Label: "Active Warehouses",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Warehouse], value interface{}) orm.QuerySet[Warehouse] {
					return qs.Filter(orm.F("is_active").Eq(true))
				},
			},
			{
				Name:  "primary_warehouse",
				Label: "Primary Warehouse",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Warehouse], value interface{}) orm.QuerySet[Warehouse] {
					return qs.Filter(orm.F("is_primary").Eq(true))
				},
			},
			{
				Name:  "by_country",
				Label: "By Country",
				Type:  admin.FilterTypeText,
				Handler: func(ctx context.Context, qs orm.QuerySet[Warehouse], value interface{}) orm.QuerySet[Warehouse] {
					return qs.Filter(orm.F("country_code").Eq(value))
				},
			},
		},
		// Custom actions
		Actions: []admin.Action[Warehouse]{
			{
				Name:  "activate",
				Label: "Activate Warehouses",
				Handler: func(ctx context.Context, instances []*Warehouse) error {
					for _, warehouse := range instances {
						warehouse.IsActive = true
						if err := WarehouseObjects.Update(ctx, warehouse); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "deactivate",
				Label: "Deactivate Warehouses",
				Handler: func(ctx context.Context, instances []*Warehouse) error {
					for _, warehouse := range instances {
						warehouse.IsActive = false
						if err := WarehouseObjects.Update(ctx, warehouse); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "set_primary",
				Label: "Set as Primary",
				Handler: func(ctx context.Context, instances []*Warehouse) error {
					for _, warehouse := range instances {
						warehouse.IsPrimary = true
						if err := WarehouseObjects.Update(ctx, warehouse); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	})

	// Stock admin
	admin.Register(&admin.Config[Stock]{
		Icon: "Activity",
		ListDisplay: []admin.FieldOf[Stock]{
			StockFields.ProductVariantId,
			StockFields.WarehouseId,
			StockFields.Quantity,
			StockFields.ReservedQuantity,
			StockFields.AvailableQuantity,
			StockFields.IsActive,
		},
		ListFilter: []admin.FieldOf[Stock]{
			StockFields.WarehouseId,
			StockFields.IsActive,
		},
		SearchFields: []admin.FieldOf[Stock]{
			StockFields.ProductVariantId,
			StockFields.BinLocation,
		},
		// Fieldsets
		Fieldsets: []admin.Fieldset[Stock]{
			{
				Name:   "Stock Levels",
				Fields: []admin.FieldOf[Stock]{StockFields.ProductVariantId, StockFields.WarehouseId, StockFields.Quantity, StockFields.ReservedQuantity, StockFields.AvailableQuantity},
			},
			{
				Name:      "Thresholds",
				Fields:    []admin.FieldOf[Stock]{StockFields.ReorderPoint, StockFields.ReorderQuantity},
				Collapsed: true,
			},
			{
				Name:   "Location",
				Fields: []admin.FieldOf[Stock]{StockFields.BinLocation},
			},
			{
				Name:   "Status",
				Fields: []admin.FieldOf[Stock]{StockFields.IsActive, StockFields.AllowBackorder},
			},
		},
		// Inline relations
		InlineRelations: map[string]admin.InlineRelationConfig{
			"movements": {
				Type:         admin.InlineTypeOneToMany,
				Label:        "Stock Movements",
				RelatedModel: "StockMovement",
				RelatedField: "stock_id",
				InlineConfig: admin.InlineConfig{
					ListDisplay: []string{"type", "quantity", "movement_date"},
				},
			},
			"alerts": {
				Type:         admin.InlineTypeOneToMany,
				Label:        "Stock Alerts",
				RelatedModel: "StockAlert",
				RelatedField: "stock_id",
				InlineConfig: admin.InlineConfig{
					ListDisplay: []string{"alert_type", "current_quantity", "status"},
				},
			},
		},
		// History manager
		HistoryManager: &admin.HistoryManager{
			TrackFields: []string{"quantity", "reserved_quantity", "reorder_point", "is_active"},
		},
		// Read-only fields
		ReadOnlyFields: []admin.FieldOf[Stock]{StockFields.CreatedAt, StockFields.UpdatedAt, StockFields.LastCountedAt, StockFields.AvailableQuantity},
		// Permission checkers
		HasAddPermission: func(ctx context.Context, admin *admin.Admin[Stock], user interface{}) bool {
			return true // Authenticated users can add stock
		},
		HasViewPermission: func(ctx context.Context, admin *admin.Admin[Stock], user interface{}, obj *Stock) bool {
			return true
		},
		HasChangePermission: func(ctx context.Context, admin *admin.Admin[Stock], user interface{}, obj *Stock) bool {
			return true
		},
		HasDeletePermission: func(ctx context.Context, admin *admin.Admin[Stock], user interface{}, obj *Stock) bool {
			return true
		},
		// Custom filters
		Filters: []admin.Filter[Stock]{
			{
				Name:  "low_stock",
				Label: "Low Stock",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Stock], value interface{}) orm.QuerySet[Stock] {
					return qs.Filter(orm.F("quantity").Lte(10))
				},
			},
			{
				Name:  "out_of_stock",
				Label: "Out of Stock",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Stock], value interface{}) orm.QuerySet[Stock] {
					return qs.Filter(orm.F("quantity").Eq(0))
				},
			},
			{
				Name:  "in_stock",
				Label: "In Stock",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Stock], value interface{}) orm.QuerySet[Stock] {
					return qs.Filter(orm.F("quantity").Gt(10))
				},
			},
			{
				Name:  "needs_reorder",
				Label: "Needs Reorder",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Stock], value interface{}) orm.QuerySet[Stock] {
					return qs.Filter(orm.F("quantity").Lte(10))
				},
			},
			{
				Name:  "has_reservations",
				Label: "Has Reservations",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Stock], value interface{}) orm.QuerySet[Stock] {
					return qs.Filter(orm.F("reserved_quantity").Gt(0))
				},
			},
		},
		// Custom actions
		Actions: []admin.Action[Stock]{
			{
				Name:  "activate",
				Label: "Activate Stock Records",
				Handler: func(ctx context.Context, instances []*Stock) error {
					for _, stock := range instances {
						stock.IsActive = true
						if err := StockObjects.Update(ctx, stock); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "deactivate",
				Label: "Deactivate Stock Records",
				Handler: func(ctx context.Context, instances []*Stock) error {
					for _, stock := range instances {
						stock.IsActive = false
						if err := StockObjects.Update(ctx, stock); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "restock_50",
				Label: "Restock Selected (+50 units)",
				Handler: func(ctx context.Context, instances []*Stock) error {
					for _, stock := range instances {
						stock.Quantity += 50
						stock.AvailableQuantity += 50
						if err := StockObjects.Update(ctx, stock); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "mark_out_of_stock",
				Label: "Mark Out of Stock",
				Handler: func(ctx context.Context, instances []*Stock) error {
					for _, stock := range instances {
						stock.Quantity = 0
						stock.AvailableQuantity = 0
						if err := StockObjects.Update(ctx, stock); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	})

	// StockMovement admin
	admin.Register(&admin.Config[StockMovement]{
		Icon: "TrendingUp",
		ListDisplay: []admin.FieldOf[StockMovement]{
			StockMovementFields.ProductVariantId,
			StockMovementFields.WarehouseId,
			StockMovementFields.Type,
			StockMovementFields.Quantity,
			StockMovementFields.MovementDate,
		},
		ListFilter: []admin.FieldOf[StockMovement]{
			StockMovementFields.Type,
			StockMovementFields.WarehouseId,
			StockMovementFields.MovementDate,
		},
		SearchFields: []admin.FieldOf[StockMovement]{
			StockMovementFields.ReferenceNumber,
			StockMovementFields.Reason,
		},
		// Fieldsets
		Fieldsets: []admin.Fieldset[StockMovement]{
			{
				Name:   "Movement Details",
				Fields: []admin.FieldOf[StockMovement]{StockMovementFields.ProductVariantId, StockMovementFields.WarehouseId, StockMovementFields.Type, StockMovementFields.Quantity, StockMovementFields.QuantityBefore, StockMovementFields.QuantityAfter},
			},
			{
				Name:   "Reference",
				Fields: []admin.FieldOf[StockMovement]{StockMovementFields.ReferenceType, StockMovementFields.ReferenceId, StockMovementFields.ReferenceNumber, StockMovementFields.FromWarehouseId, StockMovementFields.ToWarehouseId},
			},
			{
				Name:      "Additional Information",
				Fields:    []admin.FieldOf[StockMovement]{StockMovementFields.Reason, StockMovementFields.Notes, StockMovementFields.UserId, StockMovementFields.UserName},
				Collapsed: true,
			},
			{
				Name:      "Cost Information",
				Fields:    []admin.FieldOf[StockMovement]{StockMovementFields.UnitCost, StockMovementFields.TotalCost},
				Collapsed: true,
			},
			{
				Name:   "Date",
				Fields: []admin.FieldOf[StockMovement]{StockMovementFields.MovementDate, StockMovementFields.CreatedAt},
			},
		},
		// History manager
		HistoryManager: &admin.HistoryManager{
			TrackFields: []string{"type", "quantity", "reason"},
		},
		// Read-only fields
		ReadOnlyFields: []admin.FieldOf[StockMovement]{StockMovementFields.CreatedAt, StockMovementFields.QuantityBefore, StockMovementFields.QuantityAfter},
		// Permission checkers
		HasAddPermission: func(ctx context.Context, admin *admin.Admin[StockMovement], user interface{}) bool {
			return true // Authenticated users can add stockmovement
		},
		HasViewPermission: func(ctx context.Context, admin *admin.Admin[StockMovement], user interface{}, obj *StockMovement) bool {
			return true
		},
		HasChangePermission: func(ctx context.Context, admin *admin.Admin[StockMovement], user interface{}, obj *StockMovement) bool {
			return true
		},
		HasDeletePermission: func(ctx context.Context, admin *admin.Admin[StockMovement], user interface{}, obj *StockMovement) bool {
			return true
		},
		// Custom filters
		Filters: []admin.Filter[StockMovement]{
			{
				Name:  "incoming",
				Label: "Incoming Stock",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[StockMovement], value interface{}) orm.QuerySet[StockMovement] {
					return qs.Filter(orm.F("quantity").Gt(0))
				},
			},
			{
				Name:  "outgoing",
				Label: "Outgoing Stock",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[StockMovement], value interface{}) orm.QuerySet[StockMovement] {
					return qs.Filter(orm.F("quantity").Lt(0))
				},
			},
			{
				Name:  "by_type",
				Label: "By Movement Type",
				Type:  admin.FilterTypeChoice,
				Choices: []admin.Choice{
					{Value: "purchase", Label: "Purchase"},
					{Value: "sale", Label: "Sale"},
					{Value: "return", Label: "Return"},
					{Value: "adjustment", Label: "Adjustment"},
					{Value: "transfer", Label: "Transfer"},
					{Value: "damage", Label: "Damage"},
					{Value: "loss", Label: "Loss"},
					{Value: "count", Label: "Count"},
				},
				Handler: func(ctx context.Context, qs orm.QuerySet[StockMovement], value interface{}) orm.QuerySet[StockMovement] {
					return qs.Filter(orm.F("type").Eq(value))
				},
			},
			{
				Name:  "date_range",
				Label: "Date Range",
				Type:  admin.FilterTypeDateRange,
				Handler: func(ctx context.Context, qs orm.QuerySet[StockMovement], value interface{}) orm.QuerySet[StockMovement] {
					return qs.Filter(orm.F("movement_date").Gte(value))
				},
			},
		},
		// Custom actions
		Actions: []admin.Action[StockMovement]{
			{
				Name:  "mark_adjustment",
				Label: "Mark as Adjustment",
				Handler: func(ctx context.Context, instances []*StockMovement) error {
					for _, movement := range instances {
						movement.Type = "adjustment"
						if err := StockMovementObjects.Update(ctx, movement); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "mark_damage",
				Label: "Mark as Damage",
				Handler: func(ctx context.Context, instances []*StockMovement) error {
					for _, movement := range instances {
						movement.Type = "damage"
						if err := StockMovementObjects.Update(ctx, movement); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "export_movements",
				Label: "Export Movements",
				Handler: func(ctx context.Context, instances []*StockMovement) error {
					return nil
				},
			},
		},
	})

	// StockAlert admin
	admin.Register(&admin.Config[StockAlert]{
		Icon: "AlertTriangle",
		ListDisplay: []admin.FieldOf[StockAlert]{
			StockAlertFields.ProductVariantId,
			StockAlertFields.WarehouseId,
			StockAlertFields.AlertType,
			StockAlertFields.CurrentQuantity,
			StockAlertFields.Threshold,
			StockAlertFields.Status,
		},
		ListFilter: []admin.FieldOf[StockAlert]{
			StockAlertFields.AlertType,
			StockAlertFields.Status,
			StockAlertFields.WarehouseId,
		},
		SearchFields: []admin.FieldOf[StockAlert]{
			StockAlertFields.ProductVariantId,
		},
		// Fieldsets
		Fieldsets: []admin.Fieldset[StockAlert]{
			{
				Name:   "Alert Details",
				Fields: []admin.FieldOf[StockAlert]{StockAlertFields.ProductVariantId, StockAlertFields.WarehouseId, StockAlertFields.AlertType, StockAlertFields.CurrentQuantity, StockAlertFields.Threshold},
			},
			{
				Name:   "Status",
				Fields: []admin.FieldOf[StockAlert]{StockAlertFields.Status, StockAlertFields.NotificationSent},
			},
			{
				Name:      "Resolution",
				Fields:    []admin.FieldOf[StockAlert]{StockAlertFields.ResolvedByUserId, StockAlertFields.ResolvedByUserName, StockAlertFields.ResolutionNotes, StockAlertFields.ResolvedAt},
				Collapsed: true,
			},
			{
				Name:      "Notification",
				Fields:    []admin.FieldOf[StockAlert]{StockAlertFields.NotificationSentAt},
				Collapsed: true,
			},
			{
				Name:   "Timestamps",
				Fields: []admin.FieldOf[StockAlert]{StockAlertFields.CreatedAt, StockAlertFields.UpdatedAt, StockAlertFields.AcknowledgedAt},
			},
		},
		// History manager
		HistoryManager: &admin.HistoryManager{
			TrackFields: []string{"status", "resolution_notes"},
		},
		// Read-only fields
		ReadOnlyFields: []admin.FieldOf[StockAlert]{StockAlertFields.CreatedAt, StockAlertFields.UpdatedAt, StockAlertFields.ProductVariantId, StockAlertFields.WarehouseId, StockAlertFields.CurrentQuantity, StockAlertFields.Threshold},
		// Permission checkers
		HasAddPermission: func(ctx context.Context, admin *admin.Admin[StockAlert], user interface{}) bool {
			return true // Authenticated users can add stockalert
		},
		HasViewPermission: func(ctx context.Context, admin *admin.Admin[StockAlert], user interface{}, obj *StockAlert) bool {
			return true
		},
		HasChangePermission: func(ctx context.Context, admin *admin.Admin[StockAlert], user interface{}, obj *StockAlert) bool {
			return true
		},
		HasDeletePermission: func(ctx context.Context, admin *admin.Admin[StockAlert], user interface{}, obj *StockAlert) bool {
			return true
		},
		// Custom filters
		Filters: []admin.Filter[StockAlert]{
			{
				Name:  "active_alerts",
				Label: "Active Alerts",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[StockAlert], value interface{}) orm.QuerySet[StockAlert] {
					return qs.Filter(orm.F("status").Eq("active"))
				},
			},
			{
				Name:  "low_stock",
				Label: "Low Stock Alerts",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[StockAlert], value interface{}) orm.QuerySet[StockAlert] {
					return qs.Filter(orm.F("alert_type").Eq("low_stock"))
				},
			},
			{
				Name:  "out_of_stock",
				Label: "Out of Stock Alerts",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[StockAlert], value interface{}) orm.QuerySet[StockAlert] {
					return qs.Filter(orm.F("alert_type").Eq("out_of_stock"))
				},
			},
			{
				Name:  "unresolved",
				Label: "Unresolved",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[StockAlert], value interface{}) orm.QuerySet[StockAlert] {
					return qs.Filter(orm.F("status").In("active", "acknowledged"))
				},
			},
			{
				Name:  "notification_sent",
				Label: "Notification Sent",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[StockAlert], value interface{}) orm.QuerySet[StockAlert] {
					return qs.Filter(orm.F("notification_sent").Eq(true))
				},
			},
		},
		// Custom actions
		Actions: []admin.Action[StockAlert]{
			{
				Name:  "resolve",
				Label: "Mark Resolved",
				Handler: func(ctx context.Context, instances []*StockAlert) error {
					for _, alert := range instances {
						alert.Status = "resolved"
						if err := StockAlertObjects.Update(ctx, alert); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "acknowledge",
				Label: "Mark Acknowledged",
				Handler: func(ctx context.Context, instances []*StockAlert) error {
					for _, alert := range instances {
						alert.Status = "acknowledged"
						if err := StockAlertObjects.Update(ctx, alert); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "dismiss",
				Label: "Dismiss Alert",
				Handler: func(ctx context.Context, instances []*StockAlert) error {
					for _, alert := range instances {
						alert.Status = "dismissed"
						if err := StockAlertObjects.Update(ctx, alert); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "send_notification",
				Label: "Send Notification",
				Handler: func(ctx context.Context, instances []*StockAlert) error {
					for _, alert := range instances {
						alert.NotificationSent = true
						if err := StockAlertObjects.Update(ctx, alert); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	})

	// StockTransfer admin
	admin.Register(&admin.Config[StockTransfer]{
		Icon: "Repeat",
		ListDisplay: []admin.FieldOf[StockTransfer]{
			StockTransferFields.TransferNumber,
			StockTransferFields.FromWarehouseId,
			StockTransferFields.ToWarehouseId,
			StockTransferFields.Quantity,
			StockTransferFields.Status,
		},
		ListFilter: []admin.FieldOf[StockTransfer]{
			StockTransferFields.Status,
			StockTransferFields.FromWarehouseId,
			StockTransferFields.ToWarehouseId,
		},
		SearchFields: []admin.FieldOf[StockTransfer]{
			StockTransferFields.TransferNumber,
			StockTransferFields.TrackingNumber,
		},
		// Fieldsets
		Fieldsets: []admin.Fieldset[StockTransfer]{
			{
				Name:   "Transfer Details",
				Fields: []admin.FieldOf[StockTransfer]{StockTransferFields.TransferNumber, StockTransferFields.FromWarehouseId, StockTransferFields.ToWarehouseId, StockTransferFields.ProductVariantId, StockTransferFields.Quantity},
			},
			{
				Name:   "Status Tracking",
				Fields: []admin.FieldOf[StockTransfer]{StockTransferFields.Status, StockTransferFields.TrackingNumber, StockTransferFields.Carrier},
			},
			{
				Name:   "Notes",
				Fields: []admin.FieldOf[StockTransfer]{StockTransferFields.Notes, StockTransferFields.Reason},
			},
			{
				Name:      "User Tracking",
				Fields:    []admin.FieldOf[StockTransfer]{StockTransferFields.RequestedByUserId, StockTransferFields.RequestedByUserName, StockTransferFields.ApprovedByUserId, StockTransferFields.ApprovedByUserName},
				Collapsed: true,
			},
			{
				Name:   "Timestamps",
				Fields: []admin.FieldOf[StockTransfer]{StockTransferFields.CreatedAt, StockTransferFields.UpdatedAt, StockTransferFields.ShippedAt, StockTransferFields.CompletedAt, StockTransferFields.CancelledAt},
			},
		},
		// History manager
		HistoryManager: &admin.HistoryManager{
			TrackFields: []string{"status", "quantity", "tracking_number"},
		},
		// Read-only fields
		ReadOnlyFields: []admin.FieldOf[StockTransfer]{StockTransferFields.CreatedAt, StockTransferFields.UpdatedAt, StockTransferFields.TransferNumber, StockTransferFields.RequestedByUserName, StockTransferFields.ApprovedByUserName},
		// Permission checkers
		HasAddPermission: func(ctx context.Context, admin *admin.Admin[StockTransfer], user interface{}) bool {
			return true // Authenticated users can add stocktransfer
		},
		HasViewPermission: func(ctx context.Context, admin *admin.Admin[StockTransfer], user interface{}, obj *StockTransfer) bool {
			return true
		},
		HasChangePermission: func(ctx context.Context, admin *admin.Admin[StockTransfer], user interface{}, obj *StockTransfer) bool {
			return true
		},
		HasDeletePermission: func(ctx context.Context, admin *admin.Admin[StockTransfer], user interface{}, obj *StockTransfer) bool {
			return true
		},
		// Custom filters
		Filters: []admin.Filter[StockTransfer]{
			{
				Name:  "pending",
				Label: "Pending Transfers",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[StockTransfer], value interface{}) orm.QuerySet[StockTransfer] {
					return qs.Filter(orm.F("status").Eq("pending"))
				},
			},
			{
				Name:  "in_transit",
				Label: "In Transit",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[StockTransfer], value interface{}) orm.QuerySet[StockTransfer] {
					return qs.Filter(orm.F("status").Eq("in_transit"))
				},
			},
			{
				Name:  "completed",
				Label: "Completed Transfers",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[StockTransfer], value interface{}) orm.QuerySet[StockTransfer] {
					return qs.Filter(orm.F("status").Eq("completed"))
				},
			},
			{
				Name:  "cancelled",
				Label: "Cancelled Transfers",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[StockTransfer], value interface{}) orm.QuerySet[StockTransfer] {
					return qs.Filter(orm.F("status").Eq("cancelled"))
				},
			},
			{
				Name:  "has_tracking",
				Label: "Has Tracking Number",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[StockTransfer], value interface{}) orm.QuerySet[StockTransfer] {
					return qs.Filter(orm.F("tracking_number").IsNotNull())
				},
			},
		},
		// Custom actions
		Actions: []admin.Action[StockTransfer]{
			{
				Name:  "complete",
				Label: "Mark Completed",
				Handler: func(ctx context.Context, instances []*StockTransfer) error {
					for _, transfer := range instances {
						transfer.Status = "completed"
						if err := StockTransferObjects.Update(ctx, transfer); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "ship",
				Label: "Mark Shipped",
				Handler: func(ctx context.Context, instances []*StockTransfer) error {
					for _, transfer := range instances {
						transfer.Status = "in_transit"
						if err := StockTransferObjects.Update(ctx, transfer); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "cancel",
				Label: "Cancel Transfer",
				Handler: func(ctx context.Context, instances []*StockTransfer) error {
					for _, transfer := range instances {
						transfer.Status = "cancelled"
						if err := StockTransferObjects.Update(ctx, transfer); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "approve",
				Label: "Approve Transfer",
				Handler: func(ctx context.Context, instances []*StockTransfer) error {
					for _, transfer := range instances {
						if transfer.Status == "pending" {
							transfer.Status = "approved"
							if err := StockTransferObjects.Update(ctx, transfer); err != nil {
								return err
							}
						}
					}
					return nil
				},
			},
		},
	})
}
