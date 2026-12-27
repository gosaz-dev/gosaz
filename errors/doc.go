// Package errors defines typed framework error values and predicate helpers
// shared across Gosaz packages.
//
// Structured error types include NotFoundError, MultipleObjectsReturnedError,
// InvalidInputError, DatabaseError, ConfigurationError, and
// NotImplementedError, alongside sentinel variables (ErrNotFound,
// ErrInvalidInput, ErrDatabaseError, ErrConfiguration, ErrNotImplemented) and
// classification helpers (IsNotFound, IsInvalidInput, IsDatabaseError,
// IsConfiguration, IsNotImplemented).
//
// Packages such as orm, config, and api return and inspect these error types
// so callers and HTTP error handlers can distinguish lookup, validation,
// configuration, and storage failures.
//
// See https://gosaz-dev.github.io/gosaz/docs/api/errors for the guide.
package errors
