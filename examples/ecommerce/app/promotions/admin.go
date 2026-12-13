package promotions

import (
	"context"

	"github.com/gosaz-dev/gosaz/admin"
)

// RegisterAdmin registers all promotions models with the admin interface
func RegisterAdmin(ctx context.Context) error {
	// Promotion Admin
	_, err := admin.Register(&admin.Config[Promotion]{
		ListDisplay: []admin.Field[Promotion]{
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
		SearchFields: []admin.Field[Promotion]{
			PromotionFields.Name,
			PromotionFields.Code,
			PromotionFields.Description,
		},
		ListFilter: []admin.Field[Promotion]{
			PromotionFields.IsActive,
			PromotionFields.DiscountType,
			PromotionFields.IsStackable,
		},
		Ordering: []admin.Field[Promotion]{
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
		ListDisplay: []admin.Field[PromotionRule]{
			PromotionRuleFields.Id,
			PromotionRuleFields.PromotionId,
			PromotionRuleFields.RuleType,
			PromotionRuleFields.Value,
			PromotionRuleFields.LogicType,
		},
		SearchFields: []admin.Field[PromotionRule]{
			PromotionRuleFields.RuleType,
			PromotionRuleFields.Value,
		},
		ListFilter: []admin.Field[PromotionRule]{
			PromotionRuleFields.RuleType,
		},
		Ordering: []admin.Field[PromotionRule]{
			PromotionRuleFields.PromotionId,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	// Banner Admin
	_, err = admin.Register(&admin.Config[Banner]{
		ListDisplay: []admin.Field[Banner]{
			BannerFields.Id,
			BannerFields.Title,
			BannerFields.Placement,
			BannerFields.IsActive,
			BannerFields.ViewCount,
			BannerFields.ClickCount,
			BannerFields.StartDate,
			BannerFields.EndDate,
		},
		SearchFields: []admin.Field[Banner]{
			BannerFields.Title,
			BannerFields.Description,
		},
		ListFilter: []admin.Field[Banner]{
			BannerFields.IsActive,
			BannerFields.Placement,
			BannerFields.TargetGroup,
		},
		Ordering: []admin.Field[Banner]{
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
		ListDisplay: []admin.Field[NewsletterSubscription]{
			NewsletterSubscriptionFields.Id,
			NewsletterSubscriptionFields.Email,
			NewsletterSubscriptionFields.FirstName,
			NewsletterSubscriptionFields.LastName,
			NewsletterSubscriptionFields.Status,
			NewsletterSubscriptionFields.Source,
			NewsletterSubscriptionFields.ConfirmedAt,
			NewsletterSubscriptionFields.CreatedAt,
		},
		SearchFields: []admin.Field[NewsletterSubscription]{
			NewsletterSubscriptionFields.Email,
			NewsletterSubscriptionFields.FirstName,
			NewsletterSubscriptionFields.LastName,
		},
		ListFilter: []admin.Field[NewsletterSubscription]{
			NewsletterSubscriptionFields.Status,
			NewsletterSubscriptionFields.Source,
		},
		Ordering: []admin.Field[NewsletterSubscription]{
			NewsletterSubscriptionFields.CreatedAt,
		},
		ListPerPage: 100,
	})
	if err != nil {
		return err
	}

	// PromotionUsage Admin
	_, err = admin.Register(&admin.Config[PromotionUsage]{
		ListDisplay: []admin.Field[PromotionUsage]{
			PromotionUsageFields.Id,
			PromotionUsageFields.PromotionId,
			PromotionUsageFields.CustomerId,
			PromotionUsageFields.OrderId,
			PromotionUsageFields.DiscountAmount,
			PromotionUsageFields.UsedAt,
		},
		SearchFields: []admin.Field[PromotionUsage]{
			PromotionUsageFields.PromotionId,
			PromotionUsageFields.CustomerId,
			PromotionUsageFields.OrderId,
		},
		ListFilter: []admin.Field[PromotionUsage]{
			PromotionUsageFields.UsedAt,
		},
		Ordering: []admin.Field[PromotionUsage]{
			PromotionUsageFields.UsedAt,
		},
		ListPerPage: 100,
	})
	if err != nil {
		return err
	}

	return nil
}
