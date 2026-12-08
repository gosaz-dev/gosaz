// Package orm provides a typed object-relational mapper for querying and
// persisting Gosaz models.
//
// Callers start from a generated or manually constructed Manager[T]
// (NewManager, NewManagerWithDB) bound to a *db.DB connection and chain
// operations on a QuerySet[T]. Filters are built with Expression constructors
// (Where, And, Or, Not, Q) or typed Field[T] accessors via FieldAccessor[T],
// while UpdateBuilder[T] and Aggregate handle bulk updates and aggregations.
//
// Model metadata comes from package schema, connections and transactions come
// from package db, codegen emits <Model>Objects managers and typed field
// accessors, and package filter translates query parameters into ORM filters.
//
// See https://gosaz-dev.github.io/gosaz/docs/querying for the guide.
package orm
