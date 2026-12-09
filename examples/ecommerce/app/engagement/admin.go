package engagement

import (
	"context"

	"github.com/gosaz-dev/gosaz/admin"
)

// RegisterAdmin registers all engagement models with the admin interface
func RegisterAdmin(ctx context.Context) error {
	// RecentlyViewed Admin
	_, err := admin.Register(&admin.Config[RecentlyViewed]{
		ListDisplay: []admin.FieldOf[RecentlyViewed]{
			RecentlyViewedFields.Id,
			RecentlyViewedFields.CustomerId,
			RecentlyViewedFields.ProductId,
			RecentlyViewedFields.ViewedAt,
			RecentlyViewedFields.ViewCount,
		},
		SearchFields: []admin.FieldOf[RecentlyViewed]{
			RecentlyViewedFields.CustomerId,
			RecentlyViewedFields.ProductId,
			RecentlyViewedFields.SessionId,
		},
		ListFilter: []admin.FieldOf[RecentlyViewed]{
			RecentlyViewedFields.ViewedAt,
		},
		Ordering: []admin.FieldOf[RecentlyViewed]{
			RecentlyViewedFields.ViewedAt,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	// ProductComparison Admin
	_, err = admin.Register(&admin.Config[ProductComparison]{
		ListDisplay: []admin.FieldOf[ProductComparison]{
			ProductComparisonFields.Id,
			ProductComparisonFields.CustomerId,
			ProductComparisonFields.Name,
			ProductComparisonFields.IsPublic,
			ProductComparisonFields.CreatedAt,
		},
		SearchFields: []admin.FieldOf[ProductComparison]{
			ProductComparisonFields.Name,
			ProductComparisonFields.CustomerId,
		},
		ListFilter: []admin.FieldOf[ProductComparison]{
			ProductComparisonFields.IsPublic,
		},
		Ordering: []admin.FieldOf[ProductComparison]{
			ProductComparisonFields.CreatedAt,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	// Notification Admin
	_, err = admin.Register(&admin.Config[Notification]{
		ListDisplay: []admin.FieldOf[Notification]{
			NotificationFields.Id,
			NotificationFields.CustomerId,
			NotificationFields.Title,
			NotificationFields.Type,
			NotificationFields.Priority,
			NotificationFields.IsRead,
			NotificationFields.CreatedAt,
		},
		SearchFields: []admin.FieldOf[Notification]{
			NotificationFields.Title,
			NotificationFields.Message,
			NotificationFields.CustomerId,
		},
		ListFilter: []admin.FieldOf[Notification]{
			NotificationFields.Type,
			NotificationFields.Priority,
			NotificationFields.IsRead,
		},
		Ordering: []admin.FieldOf[Notification]{
			NotificationFields.CreatedAt,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	// CustomerActivity Admin
	_, err = admin.Register(&admin.Config[CustomerActivity]{
		ListDisplay: []admin.FieldOf[CustomerActivity]{
			CustomerActivityFields.Id,
			CustomerActivityFields.CustomerId,
			CustomerActivityFields.ActivityType,
			CustomerActivityFields.EntityType,
			CustomerActivityFields.EntityId,
			CustomerActivityFields.CreatedAt,
		},
		SearchFields: []admin.FieldOf[CustomerActivity]{
			CustomerActivityFields.CustomerId,
			CustomerActivityFields.ActivityType,
			CustomerActivityFields.Description,
		},
		ListFilter: []admin.FieldOf[CustomerActivity]{
			CustomerActivityFields.ActivityType,
			CustomerActivityFields.EntityType,
		},
		Ordering: []admin.FieldOf[CustomerActivity]{
			CustomerActivityFields.CreatedAt,
		},
		ListPerPage: 100,
	})
	if err != nil {
		return err
	}

	// AbandonedCartReminder Admin
	_, err = admin.Register(&admin.Config[AbandonedCartReminder]{
		ListDisplay: []admin.FieldOf[AbandonedCartReminder]{
			AbandonedCartReminderFields.Id,
			AbandonedCartReminderFields.CartId,
			AbandonedCartReminderFields.CustomerId,
			AbandonedCartReminderFields.ReminderType,
			AbandonedCartReminderFields.Status,
			AbandonedCartReminderFields.Converted,
			AbandonedCartReminderFields.SentAt,
		},
		SearchFields: []admin.FieldOf[AbandonedCartReminder]{
			AbandonedCartReminderFields.CartId,
			AbandonedCartReminderFields.CustomerId,
			AbandonedCartReminderFields.EmailAddress,
		},
		ListFilter: []admin.FieldOf[AbandonedCartReminder]{
			AbandonedCartReminderFields.Status,
			AbandonedCartReminderFields.Converted,
			AbandonedCartReminderFields.ReminderType,
		},
		Ordering: []admin.FieldOf[AbandonedCartReminder]{
			AbandonedCartReminderFields.SentAt,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	// UserSegment Admin
	_, err = admin.Register(&admin.Config[UserSegment]{
		ListDisplay: []admin.FieldOf[UserSegment]{
			UserSegmentFields.Id,
			UserSegmentFields.Name,
			UserSegmentFields.IsActive,
			UserSegmentFields.IsDynamic,
			UserSegmentFields.MemberCount,
			UserSegmentFields.Priority,
			UserSegmentFields.CreatedAt,
		},
		SearchFields: []admin.FieldOf[UserSegment]{
			UserSegmentFields.Name,
			UserSegmentFields.Description,
		},
		ListFilter: []admin.FieldOf[UserSegment]{
			UserSegmentFields.IsActive,
			UserSegmentFields.IsDynamic,
		},
		Ordering: []admin.FieldOf[UserSegment]{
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
		ListDisplay: []admin.FieldOf[SegmentRule]{
			SegmentRuleFields.Id,
			SegmentRuleFields.SegmentId,
			SegmentRuleFields.Field,
			SegmentRuleFields.Operator,
			SegmentRuleFields.Value,
			SegmentRuleFields.LogicType,
			SegmentRuleFields.SortOrder,
		},
		SearchFields: []admin.FieldOf[SegmentRule]{
			SegmentRuleFields.Field,
			SegmentRuleFields.Value,
		},
		ListFilter: []admin.FieldOf[SegmentRule]{
			SegmentRuleFields.Operator,
			SegmentRuleFields.LogicType,
		},
		Ordering: []admin.FieldOf[SegmentRule]{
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
