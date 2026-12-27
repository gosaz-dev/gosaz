// Package validation validates Go structs and Gosaz models using struct tags
// and schema-derived rules.
//
// Validator (NewValidator) wraps go-playground/validator with framework tags
// such as slug, phone, choices, and decimal constraints, returning
// ValidationErrors composed of ValidationError items. FieldValidator
// (NewFieldValidator) validates individual fields, while TypedValidator
// (FromSchema, OverrideField) and TypedValidatorBuilder (For, FieldFor)
// provide type-safe validation rules. BuildValidationTag generates validator
// tags from schema fields.
//
// Package schema supplies the field definitions inspected by FromSchema and
// BuildValidationTag, and package orm supplies FieldExpression values and
// invokes model validation before persistence.
//
// See https://gosaz-dev.github.io/gosaz/docs/models for the guide.
package validation
