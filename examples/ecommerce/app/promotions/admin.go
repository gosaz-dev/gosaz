package promotions

import (
	"context"

	"github.com/gosaz-dev/gosaz/admin"
)

// RegisterAdmin registers all promotions models with the admin interface
func RegisterAdmin(ctx context.Context) error {
	// Promotion Admin
	_, err := admin.Register(&admin.Config[Promotion]{
		ListDisplay: []admin.FieldOf[Promotion]{
			PromotionFields.Id,
			PromotionFields.Name,
			PromotionFields.Code,
			PromotionFields.DiscountType,
			PromotionFields.DiscountValue,
			PromotionFields.IsActive,
			PromotionFields.UsageCount,
			PromotionFields.StartDate,
			PromotionFields.EndDate,
		},
		SearchFields: []admin.FieldOf[Promotion]{
			PromotionFields.Name,
			PromotionFields.Code,
			PromotionFields.Description,
		},
		ListFilter: []admin.FieldOf[Promotion]{
			PromotionFields.IsActive,
			PromotionFields.DiscountType,
			PromotionFields.IsStackable,
		},
		Ordering: []admin.FieldOf[Promotion]{
			PromotionFields.Priority,
			PromotionFields.CreatedAt,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	// PromotionRule Admin
	_, err = admin.Register(&admin.Config[PromotionRule]{
		ListDisplay: []admin.FieldOf[PromotionRule]{
			PromotionRuleFields.Id,
			PromotionRuleFields.PromotionId,
			PromotionRuleFields.RuleType,
			PromotionRuleFields.Value,
			PromotionRuleFields.LogicType,
		},
		SearchFields: []admin.FieldOf[PromotionRule]{
			PromotionRuleFields.RuleType,
			PromotionRuleFields.Value,
		},
		ListFilter: []admin.FieldOf[PromotionRule]{
			PromotionRuleFields.RuleType,
		},
		Ordering: []admin.FieldOf[PromotionRule]{
			PromotionRuleFields.PromotionId,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	// Banner Admin
	_, err = admin.Register(&admin.Config[Banner]{
		ListDisplay: []admin.FieldOf[Banner]{
			BannerFields.Id,
			BannerFields.Title,
			BannerFields.Placement,
			BannerFields.IsActive,
			BannerFields.ViewCount,
			BannerFields.ClickCount,
			BannerFields.StartDate,
			BannerFields.EndDate,
		},
		SearchFields: []admin.FieldOf[Banner]{
			BannerFields.Title,
			BannerFields.Description,
		},
		ListFilter: []admin.FieldOf[Banner]{
			BannerFields.IsActive,
			BannerFields.Placement,
			BannerFields.TargetGroup,
		},
		Ordering: []admin.FieldOf[Banner]{
			BannerFields.SortOrder,
			BannerFields.CreatedAt,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	// NewsletterSubscription Admin
	_, err = admin.Register(&admin.Config[NewsletterSubscription]{
		ListDisplay: []admin.FieldOf[NewsletterSubscription]{
			NewsletterSubscriptionFields.Id,
			NewsletterSubscriptionFields.Email,
			NewsletterSubscriptionFields.FirstName,
			NewsletterSubscriptionFields.LastName,
			NewsletterSubscriptionFields.Status,
			NewsletterSubscriptionFields.Source,
			NewsletterSubscriptionFields.ConfirmedAt,
			NewsletterSubscriptionFields.CreatedAt,
		},
		SearchFields: []admin.FieldOf[NewsletterSubscription]{
			NewsletterSubscriptionFields.Email,
			NewsletterSubscriptionFields.FirstName,
			NewsletterSubscriptionFields.LastName,
		},
		ListFilter: []admin.FieldOf[NewsletterSubscription]{
			NewsletterSubscriptionFields.Status,
			NewsletterSubscriptionFields.Source,
		},
		Ordering: []admin.FieldOf[NewsletterSubscription]{
			NewsletterSubscriptionFields.CreatedAt,
		},
		ListPerPage: 100,
	})
	if err != nil {
		return err
	}

	// PromotionUsage Admin
	_, err = admin.Register(&admin.Config[PromotionUsage]{
		ListDisplay: []admin.FieldOf[PromotionUsage]{
			PromotionUsageFields.Id,
			PromotionUsageFields.PromotionId,
			PromotionUsageFields.CustomerId,
			PromotionUsageFields.OrderId,
			PromotionUsageFields.DiscountAmount,
			PromotionUsageFields.UsedAt,
		},
		SearchFields: []admin.FieldOf[PromotionUsage]{
			PromotionUsageFields.PromotionId,
			PromotionUsageFields.CustomerId,
			PromotionUsageFields.OrderId,
		},
		ListFilter: []admin.FieldOf[PromotionUsage]{
			PromotionUsageFields.UsedAt,
		},
		Ordering: []admin.FieldOf[PromotionUsage]{
			PromotionUsageFields.UsedAt,
		},
		ListPerPage: 100,
	})
	if err != nil {
		return err
	}

	return nil
}
