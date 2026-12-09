package orders

import (
	"context"
	"time"

	"github.com/gosaz-dev/gosaz/admin"
	"github.com/gosaz-dev/gosaz/orm"
)

// RegisterAdmin registers order models with the admin interface
func RegisterAdmin(ctx context.Context) {
	// Cart admin
	admin.Register(&admin.Config[Cart]{
		Icon: "ShoppingCart",
		ListDisplay: []admin.FieldOf[Cart]{
			CartFields.Id,
			CartFields.CustomerId,
			CartFields.GuestEmail,
			CartFields.Total,
			CartFields.Status,
			CartFields.IsAbandoned,
			CartFields.LastActivityAt,
			CartFields.CreatedAt,
		},
		ListFilter: []admin.FieldOf[Cart]{
			CartFields.Status,
			CartFields.IsAbandoned,
		},
		SearchFields: []admin.FieldOf[Cart]{
			CartFields.GuestEmail,
			CartFields.CustomerId,
		},
		Fieldsets: []admin.Fieldset[Cart]{
			{
				Name:   "Cart Information",
				Fields: []admin.FieldOf[Cart]{CartFields.CustomerId, CartFields.SessionId, CartFields.GuestEmail},
			},
			{
				Name:   "Pricing",
				Fields: []admin.FieldOf[Cart]{CartFields.Subtotal, CartFields.DiscountAmount, CartFields.TaxAmount, CartFields.ShippingAmount, CartFields.Total},
			},
			{
				Name:   "Coupon",
				Fields: []admin.FieldOf[Cart]{CartFields.CouponId, CartFields.CouponCode},
			},
			{
				Name:   "Status",
				Fields: []admin.FieldOf[Cart]{CartFields.Status, CartFields.IsAbandoned},
			},
			{
				Name:   "Timestamps",
				Fields: []admin.FieldOf[Cart]{CartFields.CreatedAt, CartFields.UpdatedAt, CartFields.LastActivityAt, CartFields.ConvertedAt},
			},
		},
		InlineRelations: map[string]admin.InlineRelationConfig{
			"items": {
				Type:         admin.InlineTypeOneToMany,
				Label:        "Cart Items",
				RelatedModel: "CartItem",
				RelatedField: "cart_id",
				InlineConfig: admin.InlineConfig{
					ListDisplay: []string{"product_name", "quantity", "unit_price", "total"},
					Fieldsets: []admin.Fieldset[CartItem]{
						{Name: "Product", Fields: []admin.FieldOf[CartItem]{CartItemFields.ProductId, CartItemFields.VariantId, CartItemFields.ProductName, CartItemFields.VariantName}},
						{Name: "Pricing", Fields: []admin.FieldOf[CartItem]{CartItemFields.Quantity, CartItemFields.UnitPrice, CartItemFields.DiscountAmount, CartItemFields.TaxAmount, CartItemFields.Total}},
					},
				},
			},
		},
		HistoryManager: &admin.HistoryManager{
			TrackFields: []string{"status", "is_abandoned", "total"},
		},
		ReadOnlyFields: []admin.FieldOf[Cart]{CartFields.CreatedAt, CartFields.UpdatedAt, CartFields.ConvertedAt},
		HasAddPermission: func(ctx context.Context, admin *admin.Admin[Cart], user interface{}) bool {
			return true // Authenticated users can add cart
		},
		HasViewPermission: func(ctx context.Context, admin *admin.Admin[Cart], user interface{}, obj *Cart) bool {
			return true
		},
		HasChangePermission: func(ctx context.Context, admin *admin.Admin[Cart], user interface{}, obj *Cart) bool {
			return true
		},
		HasDeletePermission: func(ctx context.Context, admin *admin.Admin[Cart], user interface{}, obj *Cart) bool {
			return true
		},
		Filters: []admin.Filter[Cart]{
			{
				Name:  "abandoned_carts",
				Label: "Abandoned Carts",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Cart], value interface{}) orm.QuerySet[Cart] {
					return qs.Filter(orm.F("is_abandoned").Eq(true))
				},
			},
			{
				Name:  "active_carts",
				Label: "Active Carts",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Cart], value interface{}) orm.QuerySet[Cart] {
					return qs.Filter(orm.F("status").Eq("active"))
				},
			},
			{
				Name:  "high_value",
				Label: "High Value Carts ($100+)",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Cart], value interface{}) orm.QuerySet[Cart] {
					return qs.Filter(orm.F("total").Gte(100))
				},
			},
		},
		Actions: []admin.Action[Cart]{
			{
				Name:  "mark_abandoned",
				Label: "Mark Abandoned",
				Handler: func(ctx context.Context, instances []*Cart) error {
					for _, cart := range instances {
						cart.IsAbandoned = true
						cart.Status = "abandoned"
						if err := CartObjects.Update(ctx, cart); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "mark_active",
				Label: "Mark Active",
				Handler: func(ctx context.Context, instances []*Cart) error {
					for _, cart := range instances {
						cart.IsAbandoned = false
						cart.Status = "active"
						if err := CartObjects.Update(ctx, cart); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	})

	// CartItem admin
	admin.Register(&admin.Config[CartItem]{
		Icon: "ShoppingBag",
		ListDisplay: []admin.FieldOf[CartItem]{
			CartItemFields.CartId,
			CartItemFields.ProductName,
			CartItemFields.VariantName,
			CartItemFields.Quantity,
			CartItemFields.UnitPrice,
			CartItemFields.Total,
		},
		ListFilter: []admin.FieldOf[CartItem]{
			CartItemFields.CartId,
			CartItemFields.ProductId,
		},
		Fieldsets: []admin.Fieldset[CartItem]{
			{
				Name:   "Item",
				Fields: []admin.FieldOf[CartItem]{CartItemFields.CartId, CartItemFields.ProductId, CartItemFields.VariantId},
			},
			{
				Name:   "Product Snapshot",
				Fields: []admin.FieldOf[CartItem]{CartItemFields.ProductName, CartItemFields.VariantName, CartItemFields.ImageUrl},
			},
			{
				Name:   "Pricing",
				Fields: []admin.FieldOf[CartItem]{CartItemFields.Quantity, CartItemFields.UnitPrice, CartItemFields.DiscountAmount, CartItemFields.TaxAmount, CartItemFields.Total},
			},
			{
				Name:   "Timestamps",
				Fields: []admin.FieldOf[CartItem]{CartItemFields.CreatedAt, CartItemFields.UpdatedAt},
			},
		},
		HistoryManager: &admin.HistoryManager{
			TrackFields: []string{"quantity", "unit_price", "discount_amount"},
		},
		ReadOnlyFields: []admin.FieldOf[CartItem]{CartItemFields.CreatedAt, CartItemFields.UpdatedAt, CartItemFields.Total},
		HasAddPermission: func(ctx context.Context, admin *admin.Admin[CartItem], user interface{}) bool {
			return true // Authenticated users can add cartitem
		},
		HasViewPermission: func(ctx context.Context, admin *admin.Admin[CartItem], user interface{}, obj *CartItem) bool {
			return true
		},
		HasChangePermission: func(ctx context.Context, admin *admin.Admin[CartItem], user interface{}, obj *CartItem) bool {
			return true
		},
		HasDeletePermission: func(ctx context.Context, admin *admin.Admin[CartItem], user interface{}, obj *CartItem) bool {
			return true
		},
		Actions: []admin.Action[CartItem]{
			{
				Name:  "reset_quantity",
				Label: "Reset Quantity to 1",
				Handler: func(ctx context.Context, instances []*CartItem) error {
					for _, item := range instances {
						item.Quantity = 1
						if err := CartItemObjects.Update(ctx, item); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "increase_quantity",
				Label: "Increase Quantity by 1",
				Handler: func(ctx context.Context, instances []*CartItem) error {
					for _, item := range instances {
						item.Quantity++
						if err := CartItemObjects.Update(ctx, item); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	})

	// Order admin
	admin.Register(&admin.Config[Order]{
		Icon: "ClipboardList",
		ListDisplay: []admin.FieldOf[Order]{
			OrderFields.OrderNumber,
			OrderFields.CustomerEmail,
			OrderFields.Total,
			OrderFields.Status,
			OrderFields.PaymentStatus,
			OrderFields.FulfillmentStatus,
			OrderFields.CreatedAt,
		},
		ListFilter: []admin.FieldOf[Order]{
			OrderFields.Status,
			OrderFields.PaymentStatus,
			OrderFields.FulfillmentStatus,
		},
		SearchFields: []admin.FieldOf[Order]{
			OrderFields.OrderNumber,
			OrderFields.CustomerEmail,
			OrderFields.CustomerFirstName,
			OrderFields.CustomerLastName,
		},
		Fieldsets: []admin.Fieldset[Order]{
			{
				Name:   "Order Information",
				Fields: []admin.FieldOf[Order]{OrderFields.OrderNumber, OrderFields.CustomerId, OrderFields.CustomerEmail, OrderFields.CustomerFirstName, OrderFields.CustomerLastName, OrderFields.CustomerPhone},
			},
			{
				Name:   "Pricing",
				Fields: []admin.FieldOf[Order]{OrderFields.Subtotal, OrderFields.DiscountAmount, OrderFields.TaxAmount, OrderFields.ShippingAmount, OrderFields.Total},
			},
			{
				Name:   "Coupon",
				Fields: []admin.FieldOf[Order]{OrderFields.CouponId, OrderFields.CouponCode, OrderFields.CouponDiscount},
			},
			{
				Name:   "Status",
				Fields: []admin.FieldOf[Order]{OrderFields.Status, OrderFields.PaymentStatus, OrderFields.FulfillmentStatus},
			},
			{
				Name:   "Shipping Address",
				Fields: []admin.FieldOf[Order]{OrderFields.ShippingFirstName, OrderFields.ShippingLastName, OrderFields.ShippingCompany, OrderFields.ShippingAddressLine1, OrderFields.ShippingAddressLine2, OrderFields.ShippingCity, OrderFields.ShippingState, OrderFields.ShippingPostalCode, OrderFields.ShippingCountryCode, OrderFields.ShippingPhone},
			},
			{
				Name:   "Billing Address",
				Fields: []admin.FieldOf[Order]{OrderFields.BillingFirstName, OrderFields.BillingLastName, OrderFields.BillingCompany, OrderFields.BillingAddressLine1, OrderFields.BillingAddressLine2, OrderFields.BillingCity, OrderFields.BillingState, OrderFields.BillingPostalCode, OrderFields.BillingCountryCode},
			},
			{
				Name:   "Payment",
				Fields: []admin.FieldOf[Order]{OrderFields.PaymentMethod, OrderFields.PaymentTransactionId},
			},
			{
				Name:   "Shipping",
				Fields: []admin.FieldOf[Order]{OrderFields.ShippingMethod, OrderFields.TrackingNumber, OrderFields.Carrier},
			},
			{
				Name:   "Notes",
				Fields: []admin.FieldOf[Order]{OrderFields.CustomerNotes, OrderFields.AdminNotes},
			},
			{
				Name:   "Technical",
				Fields: []admin.FieldOf[Order]{OrderFields.IpAddress, OrderFields.UserAgent},
			},
			{
				Name:   "Timestamps",
				Fields: []admin.FieldOf[Order]{OrderFields.CreatedAt, OrderFields.UpdatedAt, OrderFields.PaidAt, OrderFields.ShippedAt, OrderFields.DeliveredAt, OrderFields.CancelledAt, OrderFields.ExpiresAt},
			},
		},
		InlineRelations: map[string]admin.InlineRelationConfig{
			"items": {
				Type:         admin.InlineTypeOneToMany,
				Label:        "Order Items",
				RelatedModel: "OrderItem",
				RelatedField: "order_id",
				InlineConfig: admin.InlineConfig{
					ListDisplay: []string{"product_name", "quantity", "unit_price", "total", "fulfillment_status"},
					Fieldsets: []admin.Fieldset[OrderItem]{
						{Name: "Product", Fields: []admin.FieldOf[OrderItem]{OrderItemFields.ProductId, OrderItemFields.VariantId, OrderItemFields.ProductName, OrderItemFields.ProductSku, OrderItemFields.VariantName, OrderItemFields.VariantSku, OrderItemFields.ImageUrl}},
						{Name: "Pricing", Fields: []admin.FieldOf[OrderItem]{OrderItemFields.Quantity, OrderItemFields.UnitPrice, OrderItemFields.DiscountAmount, OrderItemFields.TaxAmount, OrderItemFields.Total}},
						{Name: "Fulfillment", Fields: []admin.FieldOf[OrderItem]{OrderItemFields.QuantityFulfilled, OrderItemFields.QuantityRefunded, OrderItemFields.FulfillmentStatus}},
					},
				},
			},
			"payments": {
				Type:         admin.InlineTypeOneToMany,
				Label:        "Payments",
				RelatedModel: "Payment",
				RelatedField: "order_id",
				InlineConfig: admin.InlineConfig{
					ListDisplay: []string{"transaction_id", "amount", "currency", "payment_method", "status"},
				},
			},
			"shipments": {
				Type:         admin.InlineTypeOneToMany,
				Label:        "Shipments",
				RelatedModel: "Shipment",
				RelatedField: "order_id",
				InlineConfig: admin.InlineConfig{
					ListDisplay: []string{"tracking_number", "carrier", "status", "shipped_at"},
				},
			},
		},
		HistoryManager: &admin.HistoryManager{
			TrackFields: []string{"status", "payment_status", "fulfillment_status", "total", "admin_notes"},
		},
		ReadOnlyFields: []admin.FieldOf[Order]{OrderFields.CreatedAt, OrderFields.UpdatedAt, OrderFields.OrderNumber, OrderFields.PaidAt, OrderFields.ShippedAt, OrderFields.DeliveredAt, OrderFields.CancelledAt},
		HasAddPermission: func(ctx context.Context, admin *admin.Admin[Order], user interface{}) bool {
			return true // Authenticated users can add order
		},
		HasViewPermission: func(ctx context.Context, admin *admin.Admin[Order], user interface{}, obj *Order) bool {
			return true
		},
		HasChangePermission: func(ctx context.Context, admin *admin.Admin[Order], user interface{}, obj *Order) bool {
			if obj == nil {
				return true
			}
			// Finalized orders are immutable in admin; only non-finalized orders can be edited.
			return obj.Status != "delivered" && obj.Status != "cancelled"
		},
		HasDeletePermission: func(ctx context.Context, admin *admin.Admin[Order], user interface{}, obj *Order) bool {
			return false // Orders should not be deleted, only cancelled
		},
		Filters: []admin.Filter[Order]{
			{
				Name:  "pending_orders",
				Label: "Pending Orders",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Order], value interface{}) orm.QuerySet[Order] {
					return qs.Filter(orm.F("status").Eq("pending"))
				},
			},
			{
				Name:  "processing_orders",
				Label: "Processing Orders",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Order], value interface{}) orm.QuerySet[Order] {
					return qs.Filter(orm.F("status").Eq("processing"))
				},
			},
			{
				Name:  "shipped_orders",
				Label: "Shipped Orders",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Order], value interface{}) orm.QuerySet[Order] {
					return qs.Filter(orm.F("status").Eq("shipped"))
				},
			},
			{
				Name:  "completed_orders",
				Label: "Completed Orders",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Order], value interface{}) orm.QuerySet[Order] {
					return qs.Filter(orm.F("status").Eq("delivered"))
				},
			},
			{
				Name:  "cancelled_orders",
				Label: "Cancelled Orders",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Order], value interface{}) orm.QuerySet[Order] {
					return qs.Filter(orm.F("status").Eq("cancelled"))
				},
			},
			{
				Name:  "unpaid_orders",
				Label: "Unpaid Orders",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Order], value interface{}) orm.QuerySet[Order] {
					return qs.Filter(orm.F("payment_status").Eq("pending"))
				},
			},
			{
				Name:  "paid_orders",
				Label: "Paid Orders",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Order], value interface{}) orm.QuerySet[Order] {
					return qs.Filter(orm.F("payment_status").Eq("paid"))
				},
			},
			{
				Name:  "unfulfilled_orders",
				Label: "Unfulfilled Orders",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Order], value interface{}) orm.QuerySet[Order] {
					return qs.Filter(orm.F("fulfillment_status").Eq("unfulfilled"))
				},
			},
			{
				Name:  "high_value_orders",
				Label: "High Value Orders ($500+)",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Order], value interface{}) orm.QuerySet[Order] {
					return qs.Filter(orm.F("total").Gte(500))
				},
			},
			{
				Name:  "today_orders",
				Label: "Today's Orders",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Order], value interface{}) orm.QuerySet[Order] {
					return qs.Filter(orm.F("created_at").Gte(time.Now().Add(-24 * time.Hour)))
				},
			},
		},
		Actions: []admin.Action[Order]{
			{
				Name:  "mark_processing",
				Label: "Mark Processing",
				Handler: func(ctx context.Context, instances []*Order) error {
					for _, order := range instances {
						order.Status = "processing"
						if err := OrderObjects.Update(ctx, order); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "mark_shipped",
				Label: "Mark Shipped",
				Handler: func(ctx context.Context, instances []*Order) error {
					for _, order := range instances {
						order.Status = "shipped"
						order.ShippedAt = time.Now()
						if err := OrderObjects.Update(ctx, order); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "mark_delivered",
				Label: "Mark Delivered",
				Handler: func(ctx context.Context, instances []*Order) error {
					for _, order := range instances {
						order.Status = "delivered"
						order.FulfillmentStatus = "fulfilled"
						order.DeliveredAt = time.Now()
						if err := OrderObjects.Update(ctx, order); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "cancel_order",
				Label: "Cancel Order",
				Handler: func(ctx context.Context, instances []*Order) error {
					for _, order := range instances {
						order.Status = "cancelled"
						order.CancelledAt = time.Now()
						if err := OrderObjects.Update(ctx, order); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "mark_paid",
				Label: "Mark as Paid",
				Handler: func(ctx context.Context, instances []*Order) error {
					for _, order := range instances {
						order.PaymentStatus = "paid"
						order.PaidAt = time.Now()
						if err := OrderObjects.Update(ctx, order); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "export_orders",
				Label: "Export Orders",
				Handler: func(ctx context.Context, instances []*Order) error {
					return nil
				},
			},
		},
	})

	// OrderItem admin
	admin.Register(&admin.Config[OrderItem]{
		Icon: "Package",
		ListDisplay: []admin.FieldOf[OrderItem]{
			OrderItemFields.OrderId,
			OrderItemFields.ProductName,
			OrderItemFields.Quantity,
			OrderItemFields.UnitPrice,
			OrderItemFields.Total,
			OrderItemFields.FulfillmentStatus,
		},
		ListFilter: []admin.FieldOf[OrderItem]{
			OrderItemFields.OrderId,
			OrderItemFields.FulfillmentStatus,
		},
		SearchFields: []admin.FieldOf[OrderItem]{
			OrderItemFields.ProductName,
			OrderItemFields.ProductSku,
		},
		Fieldsets: []admin.Fieldset[OrderItem]{
			{
				Name:   "Order Reference",
				Fields: []admin.FieldOf[OrderItem]{OrderItemFields.OrderId},
			},
			{
				Name:   "Product Information",
				Fields: []admin.FieldOf[OrderItem]{OrderItemFields.ProductId, OrderItemFields.VariantId, OrderItemFields.ProductName, OrderItemFields.ProductSku, OrderItemFields.VariantName, OrderItemFields.VariantSku, OrderItemFields.ImageUrl},
			},
			{
				Name:   "Pricing",
				Fields: []admin.FieldOf[OrderItem]{OrderItemFields.Quantity, OrderItemFields.UnitPrice, OrderItemFields.DiscountAmount, OrderItemFields.TaxAmount, OrderItemFields.Total},
			},
			{
				Name:   "Fulfillment",
				Fields: []admin.FieldOf[OrderItem]{OrderItemFields.QuantityFulfilled, OrderItemFields.QuantityRefunded, OrderItemFields.FulfillmentStatus},
			},
			{
				Name:   "Shipping",
				Fields: []admin.FieldOf[OrderItem]{OrderItemFields.Weight},
			},
			{
				Name:   "Timestamps",
				Fields: []admin.FieldOf[OrderItem]{OrderItemFields.CreatedAt, OrderItemFields.UpdatedAt},
			},
		},
		HistoryManager: &admin.HistoryManager{
			TrackFields: []string{"fulfillment_status", "quantity_fulfilled"},
		},
		ReadOnlyFields: []admin.FieldOf[OrderItem]{OrderItemFields.CreatedAt, OrderItemFields.UpdatedAt, OrderItemFields.Total},
		HasAddPermission: func(ctx context.Context, admin *admin.Admin[OrderItem], user interface{}) bool {
			return true // Authenticated users can add orderitem
		},
		HasViewPermission: func(ctx context.Context, admin *admin.Admin[OrderItem], user interface{}, obj *OrderItem) bool {
			return true
		},
		HasChangePermission: func(ctx context.Context, admin *admin.Admin[OrderItem], user interface{}, obj *OrderItem) bool {
			return true
		},
		HasDeletePermission: func(ctx context.Context, admin *admin.Admin[OrderItem], user interface{}, obj *OrderItem) bool {
			return true
		},
		Filters: []admin.Filter[OrderItem]{
			{
				Name:  "unfulfilled",
				Label: "Unfulfilled Items",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[OrderItem], value interface{}) orm.QuerySet[OrderItem] {
					return qs.Filter(orm.F("fulfillment_status").Eq("unfulfilled"))
				},
			},
			{
				Name:  "fulfilled",
				Label: "Fulfilled Items",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[OrderItem], value interface{}) orm.QuerySet[OrderItem] {
					return qs.Filter(orm.F("fulfillment_status").Eq("fulfilled"))
				},
			},
			{
				Name:  "partially_fulfilled",
				Label: "Partially Fulfilled",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[OrderItem], value interface{}) orm.QuerySet[OrderItem] {
					return qs.Filter(orm.F("quantity_fulfilled").Gt(0))
				},
			},
		},
		Actions: []admin.Action[OrderItem]{
			{
				Name:  "mark_fulfilled",
				Label: "Mark Fulfilled",
				Handler: func(ctx context.Context, instances []*OrderItem) error {
					for _, item := range instances {
						item.FulfillmentStatus = "fulfilled"
						if err := OrderItemObjects.Update(ctx, item); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "mark_refunded",
				Label: "Mark Refunded",
				Handler: func(ctx context.Context, instances []*OrderItem) error {
					for _, item := range instances {
						item.FulfillmentStatus = "refunded"
						item.QuantityRefunded = item.Quantity
						if err := OrderItemObjects.Update(ctx, item); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	})

	// Payment admin
	admin.Register(&admin.Config[Payment]{
		Icon: "CreditCard",
		ListDisplay: []admin.FieldOf[Payment]{
			PaymentFields.OrderId,
			PaymentFields.Amount,
			PaymentFields.Currency,
			PaymentFields.PaymentMethod,
			PaymentFields.Status,
			PaymentFields.TransactionId,
		},
		ListFilter: []admin.FieldOf[Payment]{
			PaymentFields.Status,
			PaymentFields.PaymentMethod,
		},
		SearchFields: []admin.FieldOf[Payment]{
			PaymentFields.TransactionId,
			PaymentFields.OrderId,
		},
		Fieldsets: []admin.Fieldset[Payment]{
			{
				Name:   "Transaction",
				Fields: []admin.FieldOf[Payment]{PaymentFields.OrderId, PaymentFields.TransactionId},
			},
			{
				Name:   "Amount",
				Fields: []admin.FieldOf[Payment]{PaymentFields.Amount, PaymentFields.Currency},
			},
			{
				Name:   "Payment Method",
				Fields: []admin.FieldOf[Payment]{PaymentFields.PaymentMethod, PaymentFields.PaymentGateway, PaymentFields.CardLast4, PaymentFields.CardBrand},
			},
			{
				Name:   "Status",
				Fields: []admin.FieldOf[Payment]{PaymentFields.Status},
			},
			{
				Name:   "Gateway Response",
				Fields: []admin.FieldOf[Payment]{PaymentFields.GatewayResponse, PaymentFields.FailureReason},
			},
			{
				Name:   "Timestamps",
				Fields: []admin.FieldOf[Payment]{PaymentFields.CreatedAt, PaymentFields.UpdatedAt, PaymentFields.CompletedAt, PaymentFields.FailedAt, PaymentFields.RefundedAt},
			},
		},
		HistoryManager: &admin.HistoryManager{
			TrackFields: []string{"status", "transaction_id"},
		},
		ReadOnlyFields: []admin.FieldOf[Payment]{PaymentFields.CreatedAt, PaymentFields.UpdatedAt, PaymentFields.CompletedAt, PaymentFields.FailedAt, PaymentFields.RefundedAt},
		HasAddPermission: func(ctx context.Context, admin *admin.Admin[Payment], user interface{}) bool {
			return true // Authenticated users can add payment
		},
		HasViewPermission: func(ctx context.Context, admin *admin.Admin[Payment], user interface{}, obj *Payment) bool {
			return true
		},
		HasChangePermission: func(ctx context.Context, admin *admin.Admin[Payment], user interface{}, obj *Payment) bool {
			if obj == nil {
				return true
			}
			// Finalized payments are immutable in admin; only pending/failed can be edited.
			return obj.Status != "completed" && obj.Status != "refunded"
		},
		HasDeletePermission: func(ctx context.Context, admin *admin.Admin[Payment], user interface{}, obj *Payment) bool {
			return false // Payments should not be deleted
		},
		Filters: []admin.Filter[Payment]{
			{
				Name:  "pending_payments",
				Label: "Pending Payments",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Payment], value interface{}) orm.QuerySet[Payment] {
					return qs.Filter(orm.F("status").Eq("pending"))
				},
			},
			{
				Name:  "completed_payments",
				Label: "Completed Payments",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Payment], value interface{}) orm.QuerySet[Payment] {
					return qs.Filter(orm.F("status").Eq("completed"))
				},
			},
			{
				Name:  "failed_payments",
				Label: "Failed Payments",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Payment], value interface{}) orm.QuerySet[Payment] {
					return qs.Filter(orm.F("status").Eq("failed"))
				},
			},
			{
				Name:  "refunded_payments",
				Label: "Refunded Payments",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Payment], value interface{}) orm.QuerySet[Payment] {
					return qs.Filter(orm.F("status").Eq("refunded"))
				},
			},
		},
		Actions: []admin.Action[Payment]{
			{
				Name:  "mark_completed",
				Label: "Mark Completed",
				Handler: func(ctx context.Context, instances []*Payment) error {
					for _, payment := range instances {
						payment.Status = "completed"
						if err := PaymentObjects.Update(ctx, payment); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "mark_failed",
				Label: "Mark Failed",
				Handler: func(ctx context.Context, instances []*Payment) error {
					for _, payment := range instances {
						payment.Status = "failed"
						if err := PaymentObjects.Update(ctx, payment); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "refund",
				Label: "Refund Payment",
				Handler: func(ctx context.Context, instances []*Payment) error {
					for _, payment := range instances {
						payment.Status = "refunded"
						if err := PaymentObjects.Update(ctx, payment); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	})

	// Shipment admin
	admin.Register(&admin.Config[Shipment]{
		Icon: "Truck",
		ListDisplay: []admin.FieldOf[Shipment]{
			ShipmentFields.OrderId,
			ShipmentFields.TrackingNumber,
			ShipmentFields.Carrier,
			ShipmentFields.Status,
			ShipmentFields.ShippedAt,
		},
		ListFilter: []admin.FieldOf[Shipment]{
			ShipmentFields.Status,
			ShipmentFields.Carrier,
		},
		SearchFields: []admin.FieldOf[Shipment]{
			ShipmentFields.TrackingNumber,
			ShipmentFields.OrderId,
		},
		Fieldsets: []admin.Fieldset[Shipment]{
			{
				Name:   "Shipment Details",
				Fields: []admin.FieldOf[Shipment]{ShipmentFields.OrderId, ShipmentFields.TrackingNumber, ShipmentFields.Carrier},
			},
			{
				Name:   "Status",
				Fields: []admin.FieldOf[Shipment]{ShipmentFields.Status},
			},
			{
				Name:   "Address",
				Fields: []admin.FieldOf[Shipment]{ShipmentFields.RecipientName, ShipmentFields.AddressLine1, ShipmentFields.AddressLine2, ShipmentFields.City, ShipmentFields.State, ShipmentFields.PostalCode, ShipmentFields.CountryCode},
			},
			{
				Name:   "Dates",
				Fields: []admin.FieldOf[Shipment]{ShipmentFields.ShippedAt, ShipmentFields.DeliveredAt, ShipmentFields.EstimatedDeliveryAt},
			},
			{
				Name:   "Notes",
				Fields: []admin.FieldOf[Shipment]{ShipmentFields.Notes},
			},
		},
		HistoryManager: &admin.HistoryManager{
			TrackFields: []string{"status", "tracking_number"},
		},
		ReadOnlyFields: []admin.FieldOf[Shipment]{ShipmentFields.CreatedAt, ShipmentFields.UpdatedAt, ShipmentFields.ShippedAt, ShipmentFields.DeliveredAt},
		HasAddPermission: func(ctx context.Context, admin *admin.Admin[Shipment], user interface{}) bool {
			return true // Authenticated users can add shipment
		},
		HasViewPermission: func(ctx context.Context, admin *admin.Admin[Shipment], user interface{}, obj *Shipment) bool {
			return true
		},
		HasChangePermission: func(ctx context.Context, admin *admin.Admin[Shipment], user interface{}, obj *Shipment) bool {
			return true
		},
		HasDeletePermission: func(ctx context.Context, admin *admin.Admin[Shipment], user interface{}, obj *Shipment) bool {
			return true
		},
		Filters: []admin.Filter[Shipment]{
			{
				Name:  "pending_shipments",
				Label: "Pending Shipments",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Shipment], value interface{}) orm.QuerySet[Shipment] {
					return qs.Filter(orm.F("status").Eq("pending"))
				},
			},
			{
				Name:  "in_transit",
				Label: "In Transit",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Shipment], value interface{}) orm.QuerySet[Shipment] {
					return qs.Filter(orm.F("status").Eq("in_transit"))
				},
			},
			{
				Name:  "delivered",
				Label: "Delivered",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Shipment], value interface{}) orm.QuerySet[Shipment] {
					return qs.Filter(orm.F("status").Eq("delivered"))
				},
			},
			{
				Name:  "has_tracking",
				Label: "Has Tracking Number",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Shipment], value interface{}) orm.QuerySet[Shipment] {
					return qs.Filter(orm.F("tracking_number").IsNotNull())
				},
			},
		},
		Actions: []admin.Action[Shipment]{
			{
				Name:  "mark_in_transit",
				Label: "Mark In Transit",
				Handler: func(ctx context.Context, instances []*Shipment) error {
					for _, shipment := range instances {
						shipment.Status = "in_transit"
						if err := ShipmentObjects.Update(ctx, shipment); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "mark_delivered",
				Label: "Mark Delivered",
				Handler: func(ctx context.Context, instances []*Shipment) error {
					for _, shipment := range instances {
						shipment.Status = "delivered"
						shipment.DeliveredAt = time.Now()
						if err := ShipmentObjects.Update(ctx, shipment); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "mark_returned",
				Label: "Mark Returned",
				Handler: func(ctx context.Context, instances []*Shipment) error {
					for _, shipment := range instances {
						shipment.Status = "returned"
						if err := ShipmentObjects.Update(ctx, shipment); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	})
}
