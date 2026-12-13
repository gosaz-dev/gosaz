package orm

// ModelField is a Field[V] bound to model M. It is what saz generate emits.
type ModelField[M any, V any] struct {
	Field[V]
}

// NewModelField creates a type-safe field expression bound to model M.
func NewModelField[M any, V any](path, table string) ModelField[M, V] {
	return ModelField[M, V]{Field: NewField[V](path, table)}
}

// FieldModel reports the model a field belongs to; it binds the field to M at compile time.
func (ModelField[M, V]) FieldModel() *M { return nil }
