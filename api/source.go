package api

import (
	"context"
	"errors"

	"github.com/gosaz-dev/gosaz/orm"
)

// querySource is the list chain a viewset runs: filter, order, paginate,
// count and fetch rows. An ORM manager or queryset is served by typed
// calls; any other Queryset value goes through reflectQuerySource.
type querySource interface {
	Filter(expr orm.Expression) (querySource, error)
	OrderBy(fields ...string) (querySource, error)
	Offset(n int) (querySource, error)
	Limit(n int) (querySource, error)
	Count(ctx context.Context) (int64, error)
	All(ctx context.Context) ([]any, error)
}

// objectStore is the single-object side of a Queryset: lookup by primary
// key and writes.
type objectStore interface {
	Get(ctx context.Context, id int64) (any, error)
	Create(ctx context.Context, instance any) error
	Update(ctx context.Context, instance any) error
	Delete(ctx context.Context, instance any) error
}

// storeMethodError reports a Queryset without the method an action needs.
// The viewset answers it with a 500 carrying the message.
type storeMethodError struct{ msg string }

func (e *storeMethodError) Error() string { return e.msg }

// listCallError reports a list chain value whose method cannot be called the
// way List calls it. It is a configuration error, not a client error.
type listCallError struct{ err error }

func (e *listCallError) Error() string { return e.err.Error() }
func (e *listCallError) Unwrap() error { return e.err }

func isListCallError(err error) bool {
	var target *listCallError
	return errors.As(err, &target)
}

// listSource returns the list chain for queryset, or false when it is nil.
// A manager without Offset and Limit lists through its QuerySet.
func listSource(queryset any) (querySource, bool) {
	if queryset == nil {
		return nil, false
	}
	if manager, ok := orm.AsErasedManager(queryset); ok {
		return ormQuerySource{qs: manager.QuerySet()}, true
	}
	if qs, ok := orm.AsErasedQuerySet(queryset); ok {
		return ormQuerySource{qs: qs}, true
	}
	return newReflectQuerySource(queryset)
}

// objectStoreFor returns the store for queryset, or false when it is not a
// manager: it has no Create method, or no Get method when readOnly.
func objectStoreFor(queryset any, readOnly bool) (objectStore, bool) {
	if queryset == nil {
		return nil, false
	}
	if manager, ok := orm.AsErasedManager(queryset); ok {
		return manager, true
	}
	return newReflectObjectStore(queryset, readOnly)
}

type ormQuerySource struct {
	qs orm.ErasedQuerySet
}

func (s ormQuerySource) Filter(expr orm.Expression) (querySource, error) {
	return ormQuerySource{qs: s.qs.Filter(expr)}, nil
}

func (s ormQuerySource) OrderBy(fields ...string) (querySource, error) {
	args := make([]any, len(fields))
	for i, field := range fields {
		args[i] = field
	}
	return ormQuerySource{qs: s.qs.OrderBy(args...)}, nil
}

func (s ormQuerySource) Offset(n int) (querySource, error) {
	return ormQuerySource{qs: s.qs.Offset(n)}, nil
}

func (s ormQuerySource) Limit(n int) (querySource, error) {
	return ormQuerySource{qs: s.qs.Limit(n)}, nil
}

func (s ormQuerySource) Count(ctx context.Context) (int64, error) {
	return s.qs.Count(ctx)
}

func (s ormQuerySource) All(ctx context.Context) ([]any, error) {
	return s.qs.All(ctx)
}
