// Package schema defines the declarative model DSL used to describe database
// tables, fields, relations, indexes, constraints, and lifecycle hooks.
//
// Models implement the Schema interface (typically by embedding BaseSchema)
// and declare fields with functional builders such as Int64Field, StringField,
// and DateTimeField paired with FieldOpt options (Primary, AutoIncrement,
// Required). Relations use ForeignKeyField, OneToOneField, and
// ManyToManyField; table options use Meta and BuildMeta with Index,
// Constraint, and ModelHooks.
//
// Package codegen parses these declarations statically to generate struct
// fields and managers, package orm reads the schema metadata at runtime, and
// package validate derives field validation rules from it.
//
// See https://gosaz-dev.github.io/gosaz/docs/models for the guide.
package schema
