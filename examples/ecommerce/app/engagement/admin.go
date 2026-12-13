package engagement

import (
	"context"

	"github.com/gosaz-dev/gosaz/admin"
)

// RegisterAdmin registers all engagement models with the admin interface
func RegisterAdmin(ctx context.Context) error {
	// RecentlyViewed Admin
	_, err := admin.Register(&admin.Config[RecentlyViewed]{
		ListDisplay: []admin.Field[RecentlyViewed]{
			RecentlyViewedFields.Id,
			RecentlyViewedFields.CustomerId,
			RecentlyViewedFields.ProductId,
			RecentlyViewedFields.ViewedAt,
			RecentlyViewedFields.ViewCount,
		},
		SearchFields: []admin.Field[RecentlyViewed]{
			RecentlyViewedFields.CustomerId,
			RecentlyViewedFields.ProductId,
			RecentlyViewedFields.SessionId,
		},
		ListFilter: []admin.Field[RecentlyViewed]{
			RecentlyViewedFields.ViewedAt,
		},
		Ordering: []admin.Field[RecentlyViewed]{
			RecentlyViewedFields.ViewedAt,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	// ProductComparison Admin
	_, err = admin.Register(&admin.Config[ProductComparison]{
		ListDisplay: []admin.Field[ProductComparison]{
			ProductComparisonFields.Id,
			ProductComparisonFields.CustomerId,
			ProductComparisonFields.Name,
			ProductComparisonFields.IsPublic,
			ProductComparisonFields.CreatedAt,
		},
		SearchFields: []admin.Field[ProductComparison]{
			ProductComparisonFields.Name,
			ProductComparisonFields.CustomerId,
		},
		ListFilter: []admin.Field[ProductComparison]{
			ProductComparisonFields.IsPublic,
		},
		Ordering: []admin.Field[ProductComparison]{
			ProductComparisonFields.CreatedAt,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	// Notification Admin
	_, err = admin.Register(&admin.Config[Notification]{
		ListDisplay: []admin.Field[Notification]{
			NotificationFields.Id,
			NotificationFields.CustomerId,
			NotificationFields.Title,
			NotificationFields.Type,
			NotificationFields.Priority,
			NotificationFields.IsRead,
			NotificationFields.CreatedAt,
		},
		SearchFields: []admin.Field[Notification]{
			NotificationFields.Title,
			NotificationFields.Message,
			NotificationFields.CustomerId,
		},
		ListFilter: []admin.Field[Notification]{
			NotificationFields.Type,
			NotificationFields.Priority,
			NotificationFields.IsRead,
		},
		Ordering: []admin.Field[Notification]{
			NotificationFields.CreatedAt,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	// CustomerActivity Admin
	_, err = admin.Register(&admin.Config[CustomerActivity]{
		ListDisplay: []admin.Field[CustomerActivity]{
			CustomerActivityFields.Id,
			CustomerActivityFields.CustomerId,
			CustomerActivityFields.ActivityType,
			CustomerActivityFields.EntityType,
			CustomerActivityFields.EntityId,
			CustomerActivityFields.CreatedAt,
		},
		SearchFields: []admin.Field[CustomerActivity]{
			CustomerActivityFields.CustomerId,
			CustomerActivityFields.ActivityType,
			CustomerActivityFields.Description,
		},
		ListFilter: []admin.Field[CustomerActivity]{
			CustomerActivityFields.ActivityType,
			CustomerActivityFields.EntityType,
		},
		Ordering: []admin.Field[CustomerActivity]{
			CustomerActivityFields.CreatedAt,
		},
		ListPerPage: 100,
	})
	if err != nil {
		return err
	}

	// AbandonedCartReminder Admin
	_, err = admin.Register(&admin.Config[AbandonedCartReminder]{
		ListDisplay: []admin.Field[AbandonedCartReminder]{
			AbandonedCartReminderFields.Id,
			AbandonedCartReminderFields.CartId,
			AbandonedCartReminderFields.CustomerId,
			AbandonedCartReminderFields.ReminderType,
			AbandonedCartReminderFields.Status,
			AbandonedCartReminderFields.Converted,
			AbandonedCartReminderFields.SentAt,
		},
		SearchFields: []admin.Field[AbandonedCartReminder]{
			AbandonedCartReminderFields.CartId,
			AbandonedCartReminderFields.CustomerId,
			AbandonedCartReminderFields.EmailAddress,
		},
		ListFilter: []admin.Field[AbandonedCartReminder]{
			AbandonedCartReminderFields.Status,
			AbandonedCartReminderFields.Converted,
			AbandonedCartReminderFields.ReminderType,
		},
		Ordering: []admin.Field[AbandonedCartReminder]{
			AbandonedCartReminderFields.SentAt,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	// UserSegment Admin
	_, err = admin.Register(&admin.Config[UserSegment]{
		ListDisplay: []admin.Field[UserSegment]{
			UserSegmentFields.Id,
			UserSegmentFields.Name,
			UserSegmentFields.IsActive,
			UserSegmentFields.IsDynamic,
			UserSegmentFields.MemberCount,
			UserSegmentFields.Priority,
			UserSegmentFields.CreatedAt,
		},
		SearchFields: []admin.Field[UserSegment]{
			UserSegmentFields.Name,
			UserSegmentFields.Description,
		},
		ListFilter: []admin.Field[UserSegment]{
			UserSegmentFields.IsActive,
			UserSegmentFields.IsDynamic,
		},
		Ordering: []admin.Field[UserSegment]{
			UserSegmentFields.Priority,
			UserSegmentFields.Name,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	// SegmentRule Admin
	_, err = admin.Register(&admin.Config[SegmentRule]{
		ListDisplay: []admin.Field[SegmentRule]{
			SegmentRuleFields.Id,
			SegmentRuleFields.SegmentId,
			SegmentRuleFields.Field,
			SegmentRuleFields.Operator,
			SegmentRuleFields.Value,
			SegmentRuleFields.LogicType,
			SegmentRuleFields.SortOrder,
		},
		SearchFields: []admin.Field[SegmentRule]{
			SegmentRuleFields.Field,
			SegmentRuleFields.Value,
		},
		ListFilter: []admin.Field[SegmentRule]{
			SegmentRuleFields.Operator,
			SegmentRuleFields.LogicType,
		},
		Ordering: []admin.Field[SegmentRule]{
			SegmentRuleFields.SegmentId,
			SegmentRuleFields.SortOrder,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	return nil
}
