package commerce

import "github.com/gosaz-dev/gosaz/registry"

// Init initializes the commerce module
func Init() {
	// Register models with schema registry
	registry.RegisterModel(ShippingMethod{})
	registry.RegisterModel(PaymentMethod{})
	registry.RegisterModel(TaxRate{})
	registry.RegisterModel(Currency{})
	registry.RegisterModel(ExchangeRate{})
}
