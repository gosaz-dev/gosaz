package marketing

import (
	"context"
	"time"

	"github.com/gosaz-dev/gosaz/admin"
	"github.com/gosaz-dev/gosaz/orm"
)

// RegisterAdmin registers marketing models with the admin interface
func RegisterAdmin(ctx context.Context) {
	// Coupon admin
	admin.Register(&admin.Config[Coupon]{
		Icon: "Ticket",
		ListDisplay: []admin.FieldOf[Coupon]{
			CouponFields.Code,
			CouponFields.Name,
			CouponFields.DiscountType,
			CouponFields.DiscountValue,
			CouponFields.IsActive,
			CouponFields.ValidUntil,
		},
		ListFilter: []admin.FieldOf[Coupon]{
			CouponFields.DiscountType,
			CouponFields.IsActive,
		},
		SearchFields: []admin.FieldOf[Coupon]{
			CouponFields.Code,
			CouponFields.Name,
		},
		Fieldsets: []admin.Fieldset[Coupon]{
			{
				Name:   "Basic Information",
				Fields: []admin.FieldOf[Coupon]{CouponFields.Code, CouponFields.Name, CouponFields.Description},
			},
			{
				Name:   "Discount Rules",
				Fields: []admin.FieldOf[Coupon]{CouponFields.DiscountType, CouponFields.DiscountValue, CouponFields.MinimumPurchaseAmount, CouponFields.MaximumDiscountAmount},
			},
			{
				Name:   "Usage Limits",
				Fields: []admin.FieldOf[Coupon]{CouponFields.UsageLimit, CouponFields.UsageLimitPerCustomer, CouponFields.UsageCount},
			},
			{
				Name:      "Applicability",
				Fields:    []admin.FieldOf[Coupon]{CouponFields.AppliesToAllProducts, CouponFields.ProductIds, CouponFields.CategoryIds, CouponFields.ExcludedProductIds},
				Collapsed: true,
			},
			{
				Name:      "Customer Restrictions",
				Fields:    []admin.FieldOf[Coupon]{CouponFields.AppliesToAllCustomers, CouponFields.CustomerGroupIds, CouponFields.CustomerEmailList},
				Collapsed: true,
			},
			{
				Name:   "Validity",
				Fields: []admin.FieldOf[Coupon]{CouponFields.ValidFrom, CouponFields.ValidUntil},
			},
			{
				Name:   "Status",
				Fields: []admin.FieldOf[Coupon]{CouponFields.IsActive, CouponFields.IsPublic, CouponFields.Priority},
			},
		},
		HistoryManager: &admin.HistoryManager{
			TrackFields: []string{"code", "discount_type", "discount_value", "is_active", "usage_limit", "valid_until"},
		},
		ReadOnlyFields: []admin.FieldOf[Coupon]{CouponFields.CreatedAt, CouponFields.UpdatedAt, CouponFields.UsageCount},
		HasAddPermission: func(ctx context.Context, admin *admin.Admin[Coupon], user interface{}) bool {
			return true // Authenticated users can add coupon
		},
		HasViewPermission: func(ctx context.Context, admin *admin.Admin[Coupon], user interface{}, obj *Coupon) bool {
			return true
		},
		HasChangePermission: func(ctx context.Context, admin *admin.Admin[Coupon], user interface{}, obj *Coupon) bool {
			if obj == nil {
				return true
			}
			// Preserve historical pricing integrity: used coupons are immutable.
			return obj.UsageCount == 0
		},
		HasDeletePermission: func(ctx context.Context, admin *admin.Admin[Coupon], user interface{}, obj *Coupon) bool {
			return true
		},
		Filters: []admin.Filter[Coupon]{
			{
				Name:  "active_coupons",
				Label: "Active Coupons",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Coupon], value interface{}) orm.QuerySet[Coupon] {
					return qs.Filter(orm.F("is_active").Eq(true))
				},
			},
			{
				Name:  "expired_coupons",
				Label: "Expired Coupons",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Coupon], value interface{}) orm.QuerySet[Coupon] {
					return qs.Filter(orm.F("valid_until").Lt(time.Now()))
				},
			},
		},
		Actions: []admin.Action[Coupon]{
			{
				Name:  "activate",
				Label: "Activate Coupons",
				Handler: func(ctx context.Context, instances []*Coupon) error {
					for _, coupon := range instances {
						coupon.IsActive = true
						if err := CouponObjects.Update(ctx, coupon); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "deactivate",
				Label: "Deactivate Coupons",
				Handler: func(ctx context.Context, instances []*Coupon) error {
					for _, coupon := range instances {
						coupon.IsActive = false
						if err := CouponObjects.Update(ctx, coupon); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	})

	// CouponUsage admin
	admin.Register(&admin.Config[CouponUsage]{
		Icon: "BarChart3",
		ListDisplay: []admin.FieldOf[CouponUsage]{
			CouponUsageFields.CouponId,
			CouponUsageFields.OrderId,
			CouponUsageFields.CustomerId,
			CouponUsageFields.DiscountAmount,
			CouponUsageFields.CreatedAt,
		},
		ListFilter: []admin.FieldOf[CouponUsage]{
			CouponUsageFields.CouponId,
			CouponUsageFields.OrderId,
			CouponUsageFields.CustomerId,
		},
		Fieldsets: []admin.Fieldset[CouponUsage]{
			{
				Name:   "Usage Details",
				Fields: []admin.FieldOf[CouponUsage]{CouponUsageFields.CouponId, CouponUsageFields.OrderId, CouponUsageFields.CustomerId, CouponUsageFields.DiscountAmount},
			},
			{
				Name:   "Timestamp",
				Fields: []admin.FieldOf[CouponUsage]{CouponUsageFields.CreatedAt},
			},
		},
		HistoryManager: &admin.HistoryManager{
			TrackFields: []string{"discount_amount"},
		},
		ReadOnlyFields: []admin.FieldOf[CouponUsage]{CouponUsageFields.CreatedAt},
		HasAddPermission: func(ctx context.Context, admin *admin.Admin[CouponUsage], user interface{}) bool {
			return true // Authenticated users can add couponusage
		},
		HasViewPermission: func(ctx context.Context, admin *admin.Admin[CouponUsage], user interface{}, obj *CouponUsage) bool {
			return true
		},
		Actions: []admin.Action[CouponUsage]{
			{
				Name:  "zero_discount",
				Label: "Zero Discount Amount",
				Handler: func(ctx context.Context, instances []*CouponUsage) error {
					for _, usage := range instances {
						usage.DiscountAmount = 0
						if err := CouponUsageObjects.Update(ctx, usage); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	})

	// Review admin
	admin.Register(&admin.Config[Review]{
		Icon: "Star",
		ListDisplay: []admin.FieldOf[Review]{
			ReviewFields.ProductId,
			ReviewFields.CustomerId,
			ReviewFields.Rating,
			ReviewFields.Status,
			ReviewFields.IsFeatured,
			ReviewFields.CreatedAt,
		},
		ListFilter: []admin.FieldOf[Review]{
			ReviewFields.Status,
			ReviewFields.Rating,
			ReviewFields.IsFeatured,
		},
		SearchFields: []admin.FieldOf[Review]{
			ReviewFields.Title,
			ReviewFields.Content,
		},
		Fieldsets: []admin.Fieldset[Review]{
			{
				Name:   "Review Content",
				Fields: []admin.FieldOf[Review]{ReviewFields.ProductId, ReviewFields.CustomerId, ReviewFields.OrderId, ReviewFields.Title, ReviewFields.Content, ReviewFields.Rating},
			},
			{
				Name:   "Verification",
				Fields: []admin.FieldOf[Review]{ReviewFields.IsVerifiedPurchase},
			},
			{
				Name:   "Moderation",
				Fields: []admin.FieldOf[Review]{ReviewFields.Status, ReviewFields.IsFeatured},
			},
			{
				Name:      "Helpfulness",
				Fields:    []admin.FieldOf[Review]{ReviewFields.HelpfulCount, ReviewFields.NotHelpfulCount},
				Collapsed: true,
			},
			{
				Name:      "Merchant Response",
				Fields:    []admin.FieldOf[Review]{ReviewFields.MerchantResponse, ReviewFields.MerchantResponseAt},
				Collapsed: true,
			},
			{
				Name:   "Timestamps",
				Fields: []admin.FieldOf[Review]{ReviewFields.CreatedAt, ReviewFields.UpdatedAt, ReviewFields.ApprovedAt},
			},
		},
		InlineRelations: map[string]admin.InlineRelationConfig{
			"images": {
				Type:         admin.InlineTypeOneToMany,
				Label:        "Review Images",
				RelatedModel: "ReviewImage",
				RelatedField: "review_id",
				InlineConfig: admin.InlineConfig{
					ListDisplay: []string{"image_url", "alt_text", "sort_order"},
				},
			},
		},
		HistoryManager: &admin.HistoryManager{
			TrackFields: []string{"status", "is_featured", "rating", "merchant_response"},
		},
		ReadOnlyFields: []admin.FieldOf[Review]{ReviewFields.CreatedAt, ReviewFields.UpdatedAt, ReviewFields.HelpfulCount, ReviewFields.NotHelpfulCount},
		HasAddPermission: func(ctx context.Context, admin *admin.Admin[Review], user interface{}) bool {
			return true // Authenticated users can add review
		},
		HasViewPermission: func(ctx context.Context, admin *admin.Admin[Review], user interface{}, obj *Review) bool {
			return true
		},
		HasChangePermission: func(ctx context.Context, admin *admin.Admin[Review], user interface{}, obj *Review) bool {
			return true
		},
		HasDeletePermission: func(ctx context.Context, admin *admin.Admin[Review], user interface{}, obj *Review) bool {
			return true
		},
		Filters: []admin.Filter[Review]{
			{
				Name:  "pending_reviews",
				Label: "Pending Reviews",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Review], value interface{}) orm.QuerySet[Review] {
					return qs.Filter(orm.F("status").Eq("pending"))
				},
			},
			{
				Name:  "approved_reviews",
				Label: "Approved Reviews",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Review], value interface{}) orm.QuerySet[Review] {
					return qs.Filter(orm.F("status").Eq("approved"))
				},
			},
			{
				Name:  "five_star",
				Label: "5 Star Reviews",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[Review], value interface{}) orm.QuerySet[Review] {
					return qs.Filter(orm.F("rating").Eq(5))
				},
			},
		},
		Actions: []admin.Action[Review]{
			{
				Name:  "approve",
				Label: "Approve Reviews",
				Handler: func(ctx context.Context, instances []*Review) error {
					for _, review := range instances {
						review.Status = "approved"
						if err := ReviewObjects.Update(ctx, review); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "reject",
				Label: "Reject Reviews",
				Handler: func(ctx context.Context, instances []*Review) error {
					for _, review := range instances {
						review.Status = "rejected"
						if err := ReviewObjects.Update(ctx, review); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "feature",
				Label: "Feature Reviews",
				Handler: func(ctx context.Context, instances []*Review) error {
					for _, review := range instances {
						review.IsFeatured = true
						if err := ReviewObjects.Update(ctx, review); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	})

	// ReviewImage admin
	admin.Register(&admin.Config[ReviewImage]{
		Icon: "Image",
		ListDisplay: []admin.FieldOf[ReviewImage]{
			ReviewImageFields.ReviewId,
			ReviewImageFields.AltText,
			ReviewImageFields.SortOrder,
		},
		ListFilter: []admin.FieldOf[ReviewImage]{
			ReviewImageFields.ReviewId,
		},
		Fieldsets: []admin.Fieldset[ReviewImage]{
			{
				Name:   "Image Information",
				Fields: []admin.FieldOf[ReviewImage]{ReviewImageFields.ReviewId, ReviewImageFields.ImageUrl, ReviewImageFields.ThumbnailUrl},
			},
			{
				Name:   "Display",
				Fields: []admin.FieldOf[ReviewImage]{ReviewImageFields.AltText, ReviewImageFields.SortOrder},
			},
		},
		HasAddPermission: func(ctx context.Context, admin *admin.Admin[ReviewImage], user interface{}) bool {
			return true // Authenticated users can add reviewimage
		},
		HasViewPermission: func(ctx context.Context, admin *admin.Admin[ReviewImage], user interface{}, obj *ReviewImage) bool {
			return true
		},
		Actions: []admin.Action[ReviewImage]{
			{
				Name:  "reset_sort",
				Label: "Reset Sort Order",
				Handler: func(ctx context.Context, instances []*ReviewImage) error {
					for _, image := range instances {
						image.SortOrder = 0
						if err := ReviewImageObjects.Update(ctx, image); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	})

	// ReviewHelpfulness admin
	admin.Register(&admin.Config[ReviewHelpfulness]{
		Icon: "ThumbsUp",
		ListDisplay: []admin.FieldOf[ReviewHelpfulness]{
			ReviewHelpfulnessFields.ReviewId,
			ReviewHelpfulnessFields.CustomerId,
			ReviewHelpfulnessFields.IsHelpful,
		},
		ListFilter: []admin.FieldOf[ReviewHelpfulness]{
			ReviewHelpfulnessFields.IsHelpful,
			ReviewHelpfulnessFields.ReviewId,
		},
		Fieldsets: []admin.Fieldset[ReviewHelpfulness]{
			{
				Name:   "Vote Details",
				Fields: []admin.FieldOf[ReviewHelpfulness]{ReviewHelpfulnessFields.ReviewId, ReviewHelpfulnessFields.CustomerId, ReviewHelpfulnessFields.IsHelpful},
			},
			{
				Name:   "Metadata",
				Fields: []admin.FieldOf[ReviewHelpfulness]{ReviewHelpfulnessFields.IpAddress, ReviewHelpfulnessFields.CreatedAt},
			},
		},
		HasAddPermission: func(ctx context.Context, admin *admin.Admin[ReviewHelpfulness], user interface{}) bool {
			return true // Authenticated users can add reviewhelpfulness
		},
		HasViewPermission: func(ctx context.Context, admin *admin.Admin[ReviewHelpfulness], user interface{}, obj *ReviewHelpfulness) bool {
			return true
		},
		Actions: []admin.Action[ReviewHelpfulness]{
			{
				Name:  "mark_helpful",
				Label: "Mark Helpful",
				Handler: func(ctx context.Context, instances []*ReviewHelpfulness) error {
					for _, helpfulness := range instances {
						helpfulness.IsHelpful = true
						if err := ReviewHelpfulnessObjects.Update(ctx, helpfulness); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	})

	// ProductQuestion admin
	admin.Register(&admin.Config[ProductQuestion]{
		Icon: "HelpCircle",
		ListDisplay: []admin.FieldOf[ProductQuestion]{
			ProductQuestionFields.ProductId,
			ProductQuestionFields.CustomerId,
			ProductQuestionFields.Status,
			ProductQuestionFields.IsPublic,
			ProductQuestionFields.CreatedAt,
		},
		ListFilter: []admin.FieldOf[ProductQuestion]{
			ProductQuestionFields.Status,
			ProductQuestionFields.IsPublic,
		},
		SearchFields: []admin.FieldOf[ProductQuestion]{
			ProductQuestionFields.Question,
			ProductQuestionFields.Answer,
		},
		Fieldsets: []admin.Fieldset[ProductQuestion]{
			{
				Name:   "Q&A",
				Fields: []admin.FieldOf[ProductQuestion]{ProductQuestionFields.ProductId, ProductQuestionFields.CustomerId, ProductQuestionFields.Question},
			},
			{
				Name:   "Answer",
				Fields: []admin.FieldOf[ProductQuestion]{ProductQuestionFields.Answer, ProductQuestionFields.AnsweredAt, ProductQuestionFields.AnsweredByUserId},
			},
			{
				Name:   "Status",
				Fields: []admin.FieldOf[ProductQuestion]{ProductQuestionFields.Status, ProductQuestionFields.IsPublic},
			},
			{
				Name:   "Timestamps",
				Fields: []admin.FieldOf[ProductQuestion]{ProductQuestionFields.CreatedAt, ProductQuestionFields.UpdatedAt},
			},
		},
		HistoryManager: &admin.HistoryManager{
			TrackFields: []string{"status", "answer", "is_public"},
		},
		ReadOnlyFields: []admin.FieldOf[ProductQuestion]{ProductQuestionFields.CreatedAt, ProductQuestionFields.UpdatedAt},
		HasAddPermission: func(ctx context.Context, admin *admin.Admin[ProductQuestion], user interface{}) bool {
			return true // Authenticated users can add productquestion
		},
		HasViewPermission: func(ctx context.Context, admin *admin.Admin[ProductQuestion], user interface{}, obj *ProductQuestion) bool {
			return true
		},
		HasChangePermission: func(ctx context.Context, admin *admin.Admin[ProductQuestion], user interface{}, obj *ProductQuestion) bool {
			return true
		},
		HasDeletePermission: func(ctx context.Context, admin *admin.Admin[ProductQuestion], user interface{}, obj *ProductQuestion) bool {
			return true
		},
		Filters: []admin.Filter[ProductQuestion]{
			{
				Name:  "pending",
				Label: "Pending Questions",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[ProductQuestion], value interface{}) orm.QuerySet[ProductQuestion] {
					return qs.Filter(orm.F("status").Eq("pending"))
				},
			},
			{
				Name:  "answered",
				Label: "Answered Questions",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[ProductQuestion], value interface{}) orm.QuerySet[ProductQuestion] {
					return qs.Filter(orm.F("status").Eq("answered"))
				},
			},
			{
				Name:  "unanswered",
				Label: "Unanswered Questions",
				Type:  admin.FilterTypeBoolean,
				Handler: func(ctx context.Context, qs orm.QuerySet[ProductQuestion], value interface{}) orm.QuerySet[ProductQuestion] {
					return qs.Filter(orm.F("answer").IsNull())
				},
			},
		},
		Actions: []admin.Action[ProductQuestion]{
			{
				Name:  "mark_answered",
				Label: "Mark Answered",
				Handler: func(ctx context.Context, instances []*ProductQuestion) error {
					for _, question := range instances {
						question.Status = "answered"
						if err := ProductQuestionObjects.Update(ctx, question); err != nil {
							return err
						}
					}
					return nil
				},
			},
			{
				Name:  "hide",
				Label: "Hide Questions",
				Handler: func(ctx context.Context, instances []*ProductQuestion) error {
					for _, question := range instances {
						question.Status = "hidden"
						if err := ProductQuestionObjects.Update(ctx, question); err != nil {
							return err
						}
					}
					return nil
				},
			},
		},
	})
}
