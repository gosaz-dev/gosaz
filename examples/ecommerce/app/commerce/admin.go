package commerce

import (
	"context"

	"github.com/gosaz-dev/gosaz/admin"
)

// RegisterAdmin registers all commerce models with the admin interface
func RegisterAdmin(ctx context.Context) error {
	// ShippingMethod Admin
	_, err := admin.Register(&admin.Config[ShippingMethod]{
		ListDisplay: []admin.FieldOf[ShippingMethod]{
			ShippingMethodFields.Id,
			ShippingMethodFields.Name,
			ShippingMethodFields.Code,
			ShippingMethodFields.BasePrice,
			ShippingMethodFields.CarrierName,
			ShippingMethodFields.IsActive,
			ShippingMethodFields.SortOrder,
		},
		SearchFields: []admin.FieldOf[ShippingMethod]{
			ShippingMethodFields.Name,
			ShippingMethodFields.Code,
			ShippingMethodFields.CarrierName,
		},
		ListFilter: []admin.FieldOf[ShippingMethod]{
			ShippingMethodFields.IsActive,
		},
		Ordering: []admin.FieldOf[ShippingMethod]{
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
		ListDisplay: []admin.FieldOf[PaymentMethod]{
			PaymentMethodFields.Id,
			PaymentMethodFields.Name,
			PaymentMethodFields.Code,
			PaymentMethodFields.ProcessorName,
			PaymentMethodFields.IsActive,
			PaymentMethodFields.SupportsRefund,
			PaymentMethodFields.SortOrder,
		},
		SearchFields: []admin.FieldOf[PaymentMethod]{
			PaymentMethodFields.Name,
			PaymentMethodFields.Code,
			PaymentMethodFields.ProcessorName,
		},
		ListFilter: []admin.FieldOf[PaymentMethod]{
			PaymentMethodFields.IsActive,
			PaymentMethodFields.SupportsRefund,
			PaymentMethodFields.RequiresAuth,
		},
		Ordering: []admin.FieldOf[PaymentMethod]{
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
		ListDisplay: []admin.FieldOf[TaxRate]{
			TaxRateFields.Id,
			TaxRateFields.Name,
			TaxRateFields.Code,
			TaxRateFields.Rate,
			TaxRateFields.Country,
			TaxRateFields.State,
			TaxRateFields.IsActive,
			TaxRateFields.Priority,
		},
		SearchFields: []admin.FieldOf[TaxRate]{
			TaxRateFields.Name,
			TaxRateFields.Code,
			TaxRateFields.Country,
			TaxRateFields.State,
		},
		ListFilter: []admin.FieldOf[TaxRate]{
			TaxRateFields.IsActive,
			TaxRateFields.Country,
			TaxRateFields.IsCompound,
			TaxRateFields.ApplyToShipping,
		},
		Ordering: []admin.FieldOf[TaxRate]{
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
		ListDisplay: []admin.FieldOf[Currency]{
			CurrencyFields.Id,
			CurrencyFields.Code,
			CurrencyFields.Name,
			CurrencyFields.Symbol,
			CurrencyFields.DecimalPlaces,
			CurrencyFields.IsActive,
			CurrencyFields.IsDefault,
		},
		SearchFields: []admin.FieldOf[Currency]{
			CurrencyFields.Code,
			CurrencyFields.Name,
		},
		ListFilter: []admin.FieldOf[Currency]{
			CurrencyFields.IsActive,
			CurrencyFields.IsDefault,
		},
		Ordering: []admin.FieldOf[Currency]{
			CurrencyFields.Code,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	// ExchangeRate Admin
	_, err = admin.Register(&admin.Config[ExchangeRate]{
		ListDisplay: []admin.FieldOf[ExchangeRate]{
			ExchangeRateFields.Id,
			ExchangeRateFields.FromCurrencyId,
			ExchangeRateFields.ToCurrencyId,
			ExchangeRateFields.Rate,
			ExchangeRateFields.EffectiveDate,
			ExchangeRateFields.Source,
			ExchangeRateFields.IsActive,
		},
		SearchFields: []admin.FieldOf[ExchangeRate]{
			ExchangeRateFields.Source,
		},
		ListFilter: []admin.FieldOf[ExchangeRate]{
			ExchangeRateFields.IsActive,
			ExchangeRateFields.EffectiveDate,
		},
		Ordering: []admin.FieldOf[ExchangeRate]{
			ExchangeRateFields.EffectiveDate,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	return nil
}
