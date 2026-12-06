package schema

import (
	"database/sql"
	"database/sql/driver"
	"reflect"
	"strings"
)

// TypedField declares a database-specific column backed by a Go type that
// supplies its own database/sql conversion behavior.
func TypedField[T driver.Valuer, PT interface {
	*T
	sql.Scanner
}](name, sqlType string, opts ...FieldOpt) Field {
	dbType := strings.TrimSpace(sqlType)
	if dbType == "" {
		panic("schema.TypedField: SQL type cannot be empty")
	}

	field := Field{
		Name:      name,
		Type:      TypeCustom,
		DBType:    dbType,
		GoType:    reflect.TypeOf((*T)(nil)).Elem(),
		Editable:  true,
		Serialize: true,
	}
	for _, opt := range opts {
		opt(&field)
	}
	return field
}
