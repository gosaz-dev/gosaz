package engagement

import "github.com/gosaz-dev/gosaz/registry"

// Init initializes the engagement module
func Init() {
	// Register models with schema registry
	registry.RegisterModel(RecentlyViewed{})
	registry.RegisterModel(ProductComparison{})
	registry.RegisterModel(Notification{})
	registry.RegisterModel(CustomerActivity{})
	registry.RegisterModel(AbandonedCartReminder{})
	registry.RegisterModel(UserSegment{})
	registry.RegisterModel(SegmentRule{})
}
