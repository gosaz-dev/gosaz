package schema

import (
	"database/sql/driver"
	"reflect"
	"testing"
)

type typedFieldTestValue string

func (v typedFieldTestValue) Value() (driver.Value, error) { return string(v), nil }

func (v *typedFieldTestValue) Scan(src any) error {
	if src == nil {
		*v = ""
		return nil
	}
	*v = typedFieldTestValue(src.(string))
	return nil
}

func TestTypedField(t *testing.T) {
	tests := []struct {
		name     string
		opts     []FieldOpt
		required bool
	}{
		{name: "optional", opts: []FieldOpt{Optional()}},
		{name: "required", opts: []FieldOpt{Required()}, required: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Supplying only T proves that PT is inferred from its *T constraint.
			field := TypedField[typedFieldTestValue]("address", "  inet  ", tt.opts...)
			if field.Type != TypeCustom {
				t.Fatalf("Type = %v, want TypeCustom", field.Type)
			}
			if field.DBType != "inet" {
				t.Fatalf("DBType = %q, want inet", field.DBType)
			}
			if field.GoType != reflect.TypeOf(typedFieldTestValue("")) {
				t.Fatalf("GoType = %v, want %v", field.GoType, reflect.TypeOf(typedFieldTestValue("")))
			}
			if field.Required != tt.required {
				t.Fatalf("Required = %v, want %v", field.Required, tt.required)
			}
			if !field.Editable || !field.Serialize {
				t.Fatal("TypedField must retain functional field presentation defaults")
			}
			if len(field.Validators) != 0 {
				t.Fatalf("Validators = %v, want no implicit format validator", field.Validators)
			}
		})
	}
}

func TestTypedFieldRejectsEmptySQLType(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("TypedField did not panic for an empty SQL type")
		}
	}()
	_ = TypedField[typedFieldTestValue]("address", "  ")
}

func TestSQLiteTypeAndTypeCustomString(t *testing.T) {
	field := TypedField[typedFieldTestValue]("address", "inet", SQLiteType("TEXT"))
	if field.SQLiteType != "TEXT" {
		t.Fatalf("SQLiteType = %q, want TEXT", field.SQLiteType)
	}
	if got := TypeCustom.String(); got != "Custom" {
		t.Fatalf("TypeCustom.String() = %q, want Custom", got)
	}
}
