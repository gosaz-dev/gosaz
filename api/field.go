package api

// Field is a field reference bound to model T at compile time.
// Generated model fields (orm.ModelField[T, V]), Name[T], Computed[T], and
// Desc[T] all satisfy Field[T].
type Field[T any] interface {
	Path() string
	FieldModel() *T
}

type nameRef[T any] string

func (n nameRef[T]) Path() string { return string(n) }
func (nameRef[T]) FieldModel() *T { return nil }

// Name creates a dynamic field or relation reference for model T.
// Names are validated against T's schema when registering on an api.Router.
func Name[T any](name string) Field[T] { return nameRef[T](name) }

type computedRef[T any] string

func (c computedRef[T]) Path() string   { return string(c) }
func (computedRef[T]) FieldModel() *T   { return nil }
func (computedRef[T]) isComputed() bool { return true }

// Computed creates a safe reference to a serializer-computed field on model T.
func Computed[T any](name string) Field[T] { return computedRef[T](name) }

// IsComputed reports whether f was created with Computed.
func IsComputed[T any](f Field[T]) bool {
	if f == nil {
		return false
	}
	c, ok := f.(interface{ isComputed() bool })
	return ok && c.isComputed()
}

// Desc returns a descending ordering reference whose Path is "-" + f.Path().
func Desc[T any](f Field[T]) Field[T] {
	if f == nil {
		return nil
	}
	return nameRef[T]("-" + f.Path())
}

// FieldPaths extracts the field paths from refs, preserving order.
// It is nil-safe and returns nil when refs is empty.
func FieldPaths[T any](refs []Field[T]) []string {
	if len(refs) == 0 {
		return nil
	}
	paths := make([]string, len(refs))
	for i, ref := range refs {
		if ref != nil {
			paths[i] = ref.Path()
		}
	}
	return paths
}
