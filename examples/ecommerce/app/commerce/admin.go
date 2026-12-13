package commerce

import (
	"context"

	"github.com/gosaz-dev/gosaz/admin"
)

// RegisterAdmin registers all commerce models with the admin interface
func RegisterAdmin(ctx context.Context) error {
	// ShippingMethod Admin
	_, err := admin.Register(&admin.Config[ShippingMethod]{
		ListDisplay: []admin.Field[ShippingMethod]{
			ShippingMethodFields.Id,
			ShippingMethodFields.Name,
			ShippingMethodFields.Code,
			ShippingMethodFields.BasePrice,
			ShippingMethodFields.CarrierName,
			ShippingMethodFields.IsActive,
			ShippingMethodFields.SortOrder,
		},
		SearchFields: []admin.Field[ShippingMethod]{
			ShippingMethodFields.Name,
			ShippingMethodFields.Code,
			ShippingMethodFields.CarrierName,
		},
		ListFilter: []admin.Field[ShippingMethod]{
			ShippingMethodFields.IsActive,
		},
		Ordering: []admin.Field[ShippingMethod]{
			ShippingMethodFields.SortOrder,
			ShippingMethodFields.Name,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	// PaymentMethod Admin
	_, err = admin.Register(&admin.Config[PaymentMethod]{
		ListDisplay: []admin.Field[PaymentMethod]{
			PaymentMethodFields.Id,
			PaymentMethodFields.Name,
			PaymentMethodFields.Code,
			PaymentMethodFields.ProcessorName,
			PaymentMethodFields.IsActive,
			PaymentMethodFields.SupportsRefund,
			PaymentMethodFields.SortOrder,
		},
		SearchFields: []admin.Field[PaymentMethod]{
			PaymentMethodFields.Name,
			PaymentMethodFields.Code,
			PaymentMethodFields.ProcessorName,
		},
		ListFilter: []admin.Field[PaymentMethod]{
			PaymentMethodFields.IsActive,
			PaymentMethodFields.SupportsRefund,
			PaymentMethodFields.RequiresAuth,
		},
		Ordering: []admin.Field[PaymentMethod]{
			PaymentMethodFields.SortOrder,
			PaymentMethodFields.Name,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	// TaxRate Admin
	_, err = admin.Register(&admin.Config[TaxRate]{
		ListDisplay: []admin.Field[TaxRate]{
			TaxRateFields.Id,
			TaxRateFields.Name,
			TaxRateFields.Code,
			TaxRateFields.Rate,
			TaxRateFields.Country,
			TaxRateFields.State,
			TaxRateFields.IsActive,
			TaxRateFields.Priority,
		},
		SearchFields: []admin.Field[TaxRate]{
			TaxRateFields.Name,
			TaxRateFields.Code,
			TaxRateFields.Country,
			TaxRateFields.State,
		},
		ListFilter: []admin.Field[TaxRate]{
			TaxRateFields.IsActive,
			TaxRateFields.Country,
			TaxRateFields.IsCompound,
			TaxRateFields.ApplyToShipping,
		},
		Ordering: []admin.Field[TaxRate]{
			TaxRateFields.Priority,
			TaxRateFields.Country,
			TaxRateFields.State,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	// Currency Admin
	_, err = admin.Register(&admin.Config[Currency]{
		ListDisplay: []admin.Field[Currency]{
			CurrencyFields.Id,
			CurrencyFields.Code,
			CurrencyFields.Name,
			CurrencyFields.Symbol,
			CurrencyFields.DecimalPlaces,
			CurrencyFields.IsActive,
			CurrencyFields.IsDefault,
		},
		SearchFields: []admin.Field[Currency]{
			CurrencyFields.Code,
			CurrencyFields.Name,
		},
		ListFilter: []admin.Field[Currency]{
			CurrencyFields.IsActive,
			CurrencyFields.IsDefault,
		},
		Ordering: []admin.Field[Currency]{
			CurrencyFields.Code,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	// ExchangeRate Admin
	_, err = admin.Register(&admin.Config[ExchangeRate]{
		ListDisplay: []admin.Field[ExchangeRate]{
			ExchangeRateFields.Id,
			ExchangeRateFields.FromCurrencyId,
			ExchangeRateFields.ToCurrencyId,
			ExchangeRateFields.Rate,
			ExchangeRateFields.EffectiveDate,
			ExchangeRateFields.Source,
			ExchangeRateFields.IsActive,
		},
		SearchFields: []admin.Field[ExchangeRate]{
			ExchangeRateFields.Source,
		},
		ListFilter: []admin.Field[ExchangeRate]{
			ExchangeRateFields.IsActive,
			ExchangeRateFields.EffectiveDate,
		},
		Ordering: []admin.Field[ExchangeRate]{
			ExchangeRateFields.EffectiveDate,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	return nil
}
