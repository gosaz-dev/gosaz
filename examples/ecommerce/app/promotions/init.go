package promotions

import "github.com/gosaz-dev/gosaz/registry"

// Init initializes the promotions module
func Init() {
	// Register models with schema registry
	registry.RegisterModel(Promotion{})
	registry.RegisterModel(PromotionRule{})
	registry.RegisterModel(Banner{})
	registry.RegisterModel(NewsletterSubscription{})
	registry.RegisterModel(PromotionUsage{})
}
