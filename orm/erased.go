package orm

import (
	"context"
	stderrors "errors"
	"fmt"
	"reflect"
)

// ErrInstanceType reports a model instance of the wrong type passed to an
// ErasedManager.
var ErrInstanceType = stderrors.New("orm: wrong model instance type")

// ErasedQuerySet is a QuerySet[T] with T hidden, for callers that hold models
// as any, such as REST viewsets. Every method delegates to the typed
// QuerySet, so calls are compile-checked rather than dispatched by name.
type ErasedQuerySet interface {
	Filter(expr Expression) ErasedQuerySet
	Exclude(expr Expression) ErasedQuerySet
	OrderBy(fields ...any) ErasedQuerySet
	Limit(n int) ErasedQuerySet
	Offset(n int) ErasedQuerySet
	Count(ctx context.Context) (int64, error)
	Exists(ctx context.Context) (bool, error)
	// All returns the matching rows; each element is a *T.
	All(ctx context.Context) ([]any, error)
	// Get returns the single matching row as a *T.
	Get(ctx context.Context) (any, error)
}

// ErasedManager is a Manager[T] with T hidden. Instances passed in and
// returned are *T; a value of another type is rejected with ErrInstanceType.
type ErasedManager interface {
	QuerySet() ErasedQuerySet
	Get(ctx context.Context, id int64) (any, error)
	Create(ctx context.Context, instance any) error
	Update(ctx context.Context, instance any) error
	Delete(ctx context.Context, instance any) error
	// NewModel returns a new zero *T.
	NewModel() any
	ModelSchema() *ModelSchema
}

// ErasableManager is implemented by *Manager[T].
type ErasableManager interface {
	Erase() ErasedManager
}

// ErasableQuerySet is implemented by *BaseQuerySet[T].
type ErasableQuerySet interface {
	Erase() ErasedQuerySet
}

// erasedSource reports the typed value an erased wrapper delegates to.
type erasedSource interface {
	source() any
}

// AsErasedManager returns v erased when v is itself a *Manager[T]. It reports
// false for any other value, including a type that embeds a *Manager[T]:
// such a type may override manager methods, and those overrides must run.
func AsErasedManager(v any) (ErasedManager, bool) {
	erasable, ok := v.(ErasableManager)
	if !ok {
		return nil, false
	}
	erased := erasable.Erase()
	if src, ok := erased.(erasedSource); !ok || src.source() != v {
		return nil, false
	}
	return erased, true
}

// AsErasedQuerySet returns v erased when v is itself a *BaseQuerySet[T]. Like
// AsErasedManager, it reports false for a type that embeds one.
func AsErasedQuerySet(v any) (ErasedQuerySet, bool) {
	erasable, ok := v.(ErasableQuerySet)
	if !ok {
		return nil, false
	}
	erased := erasable.Erase()
	if src, ok := erased.(erasedSource); !ok || src.source() != v {
		return nil, false
	}
	return erased, true
}

// EraseQuerySet hides the model type of qs. A nil queryset or a nil
// *BaseQuerySet[T] returns nil.
func EraseQuerySet[T any](qs QuerySet[T]) ErasedQuerySet {
	switch qs := qs.(type) {
	case nil:
		return nil
	case *BaseQuerySet[T]:
		if qs == nil {
			return nil
		}
	}
	return erasedQuerySet[T]{qs: qs}
}

// Erase hides the model type of the queryset.
func (qs *BaseQuerySet[T]) Erase() ErasedQuerySet {
	return EraseQuerySet[T](qs)
}

// Erase hides the model type of the manager.
func (m *Manager[T]) Erase() ErasedManager {
	if m == nil {
		return nil
	}
	return erasedManager[T]{m: m}
}

type erasedQuerySet[T any] struct {
	qs QuerySet[T]
}

func (e erasedQuerySet[T]) source() any { return e.qs }

func (e erasedQuerySet[T]) Filter(expr Expression) ErasedQuerySet {
	return erasedQuerySet[T]{qs: e.qs.Filter(expr)}
}

func (e erasedQuerySet[T]) Exclude(expr Expression) ErasedQuerySet {
	return erasedQuerySet[T]{qs: e.qs.Exclude(expr)}
}

func (e erasedQuerySet[T]) OrderBy(fields ...any) ErasedQuerySet {
	return erasedQuerySet[T]{qs: e.qs.OrderBy(fields...)}
}

func (e erasedQuerySet[T]) Limit(n int) ErasedQuerySet {
	return erasedQuerySet[T]{qs: e.qs.Limit(n)}
}

func (e erasedQuerySet[T]) Offset(n int) ErasedQuerySet {
	return erasedQuerySet[T]{qs: e.qs.Offset(n)}
}

func (e erasedQuerySet[T]) Count(ctx context.Context) (int64, error) {
	return e.qs.Count(ctx)
}

func (e erasedQuerySet[T]) Exists(ctx context.Context) (bool, error) {
	return e.qs.Exists(ctx)
}

func (e erasedQuerySet[T]) All(ctx context.Context) ([]any, error) {
	rows, err := e.qs.All(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]any, len(rows))
	for i, row := range rows {
		result[i] = row
	}
	return result, nil
}

func (e erasedQuerySet[T]) Get(ctx context.Context) (any, error) {
	row, err := e.qs.Get(ctx)
	if err != nil || row == nil {
		return nil, err
	}
	return row, nil
}

type erasedManager[T any] struct {
	m *Manager[T]
}

func (e erasedManager[T]) source() any { return e.m }

func (e erasedManager[T]) QuerySet() ErasedQuerySet {
	return EraseQuerySet(e.m.QuerySet())
}

func (e erasedManager[T]) Get(ctx context.Context, id int64) (any, error) {
	row, err := e.m.Get(ctx, id)
	if err != nil || row == nil {
		return nil, err
	}
	return row, nil
}

func (e erasedManager[T]) Create(ctx context.Context, instance any) error {
	typed, err := instanceOf[T](instance)
	if err != nil {
		return err
	}
	return e.m.Create(ctx, typed)
}

func (e erasedManager[T]) Update(ctx context.Context, instance any) error {
	typed, err := instanceOf[T](instance)
	if err != nil {
		return err
	}
	return e.m.Update(ctx, typed)
}

func (e erasedManager[T]) Delete(ctx context.Context, instance any) error {
	typed, err := instanceOf[T](instance)
	if err != nil {
		return err
	}
	return e.m.Delete(ctx, typed)
}

func (e erasedManager[T]) NewModel() any {
	return new(T)
}

func (e erasedManager[T]) ModelSchema() *ModelSchema {
	return e.m.GetModelSchema()
}

func instanceOf[T any](instance any) (*T, error) {
	typed, ok := instance.(*T)
	if !ok || typed == nil {
		return nil, fmt.Errorf("%w: got %T, want %s", ErrInstanceType, instance, reflect.TypeFor[*T]())
	}
	return typed, nil
}
