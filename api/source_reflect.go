package api

import (
	"context"
	"errors"
	"fmt"
	"reflect"

	"github.com/gosaz-dev/gosaz/orm"
)

// This file is the only place a viewset calls Queryset methods by name. It
// serves custom stores: values that are not an orm.Manager or orm.QuerySet
// but have the methods a viewset calls. CheckConfiguration validates their
// signatures at registration; values whose type is only known at run time
// are checked here before each call.

type reflectQuerySource struct {
	qs reflect.Value
}

func newReflectQuerySource(queryset any) (querySource, bool) {
	value := reflect.ValueOf(queryset)
	if !value.IsValid() || isNilReflectValue(value) {
		return nil, false
	}
	value = paginatableQueryset(value)
	if qs, ok := orm.AsErasedQuerySet(value.Interface()); ok {
		return ormQuerySource{qs: qs}, true
	}
	return reflectQuerySource{qs: value}, true
}

// chain runs the chain method name with args and returns the source for its
// first result. A missing method or a nil result leaves the source as is.
func (s reflectQuerySource) chain(name string, args ...reflect.Value) (querySource, error) {
	if err := checkListCall(s.qs.Type(), name); err != nil {
		return s, &listCallError{err: err}
	}
	method, ok := globalCache.GetMethod(s.qs.Type(), name)
	if !ok {
		return s, nil
	}
	results := method.Func.Call(append([]reflect.Value{s.qs}, args...))
	if len(results) == 0 {
		return s, nil
	}
	next := unwrapInterface(results[0])
	if !next.IsValid() || isNilReflectValue(next) {
		return s, nil
	}
	return reflectQuerySource{qs: next}, nil
}

func (s reflectQuerySource) Filter(expr orm.Expression) (querySource, error) {
	next, err := s.chain("Filter", reflect.ValueOf(expr))
	if err != nil {
		return next, err
	}
	// Check the result now, so a chain value that cannot be filtered again
	// fails on this request rather than on a later one.
	if err := checkListCall(next.(reflectQuerySource).qs.Type(), "Filter"); err != nil {
		return next, &listCallError{err: err}
	}
	return next, nil
}

func (s reflectQuerySource) OrderBy(fields ...string) (querySource, error) {
	args := make([]reflect.Value, len(fields))
	for i, field := range fields {
		args[i] = reflect.ValueOf(field)
	}
	return s.chain("OrderBy", args...)
}

func (s reflectQuerySource) Offset(n int) (querySource, error) {
	return s.chain("Offset", reflect.ValueOf(n))
}

func (s reflectQuerySource) Limit(n int) (querySource, error) {
	return s.chain("Limit", reflect.ValueOf(n))
}

func (s reflectQuerySource) Count(ctx context.Context) (int64, error) {
	qsType := s.qs.Type()
	if err := checkListCall(qsType, "Count"); err != nil {
		return 0, &listCallError{err: err}
	}
	method, _ := globalCache.GetMethod(qsType, "Count")
	results := method.Func.Call([]reflect.Value{s.qs, reflect.ValueOf(ctx)})
	if err := errorResult(results[1]); err != nil {
		return 0, err
	}
	count, _ := results[0].Interface().(int64)
	return count, nil
}

func (s reflectQuerySource) All(ctx context.Context) ([]any, error) {
	qsType := s.qs.Type()
	if err := checkListCall(qsType, "All"); err != nil {
		return nil, &listCallError{err: err}
	}
	method, _ := globalCache.GetMethod(qsType, "All")
	results := method.Func.Call([]reflect.Value{s.qs, reflect.ValueOf(ctx)})
	if err := errorResult(results[1]); err != nil {
		return nil, err
	}
	items := results[0]
	if items.Kind() == reflect.Interface {
		if items.IsNil() {
			return []any{}, nil
		}
		items = items.Elem()
	}
	if items.Kind() != reflect.Slice && items.Kind() != reflect.Array {
		return nil, &listCallError{err: fmt.Errorf("all returned %s instead of a slice", items.Kind())}
	}
	rows := make([]any, 0, items.Len())
	for i := range items.Len() {
		rows = append(rows, items.Index(i).Interface())
	}
	return rows, nil
}

// paginatableQueryset returns qs, or the result of its QuerySet method when
// qs lacks Offset or Limit, so pagination runs in the store instead of
// loading every row.
func paginatableQueryset(qs reflect.Value) reflect.Value {
	qsType := qs.Type()
	_, hasOffset := globalCache.GetMethod(qsType, "Offset")
	_, hasLimit := globalCache.GetMethod(qsType, "Limit")
	if hasOffset && hasLimit {
		return qs
	}
	return maybeConvertToQueryset(qs)
}

func maybeConvertToQueryset(qs reflect.Value) reflect.Value {
	qsMethod, ok := globalCache.GetMethod(qs.Type(), "QuerySet")
	if !ok || !qsMethod.Func.IsValid() || qsMethod.Func.Type().NumIn() != 1 {
		return qs
	}
	results := qsMethod.Func.Call([]reflect.Value{qs})
	if len(results) == 0 {
		return qs
	}
	if len(results) >= 2 && errorResult(results[1]) != nil {
		return qs
	}
	first := unwrapInterface(results[0])
	if !first.IsValid() || isNilReflectValue(first) || !first.CanInterface() {
		return qs
	}
	return first
}

func unwrapInterface(value reflect.Value) reflect.Value {
	if value.Kind() == reflect.Interface {
		return value.Elem()
	}
	return value
}

type reflectObjectStore struct {
	manager reflect.Value
}

// newReflectObjectStore returns a store for queryset when it looks like a
// manager: it has a Create method, or a Get method when readOnly.
func newReflectObjectStore(queryset any, readOnly bool) (objectStore, bool) {
	value := reflect.ValueOf(queryset)
	if !value.IsValid() || isNilReflectValue(value) {
		return nil, false
	}
	required := "Create"
	if readOnly {
		required = "Get"
	}
	if _, ok := globalCache.GetMethod(value.Type(), required); !ok {
		return nil, false
	}
	return reflectObjectStore{manager: value}, true
}

func (s reflectObjectStore) Get(ctx context.Context, id int64) (any, error) {
	method, ok := globalCache.GetMethod(s.manager.Type(), "Get")
	if !ok {
		return nil, &storeMethodError{msg: "Get method not found"}
	}
	results := method.Func.Call([]reflect.Value{s.manager, reflect.ValueOf(ctx), reflect.ValueOf(id)})
	if len(results) < 2 {
		return nil, &storeMethodError{msg: "Invalid Get method"}
	}
	if err := errorResult(results[1]); err != nil {
		return nil, err
	}
	row := unwrapInterface(results[0])
	if !row.IsValid() || isNilReflectValue(row) {
		return nil, nil
	}
	return row.Interface(), nil
}

func (s reflectObjectStore) Create(ctx context.Context, instance any) error {
	return s.write("Create", ctx, instance)
}

func (s reflectObjectStore) Update(ctx context.Context, instance any) error {
	return s.write("Update", ctx, instance)
}

func (s reflectObjectStore) Delete(ctx context.Context, instance any) error {
	return s.write("Delete", ctx, instance)
}

func (s reflectObjectStore) write(name string, ctx context.Context, instance any) error {
	method, ok := globalCache.GetMethod(s.manager.Type(), name)
	if !ok {
		return &storeMethodError{msg: name + " method not found"}
	}
	results := method.Func.Call([]reflect.Value{s.manager, reflect.ValueOf(ctx), reflect.ValueOf(instance)})
	if len(results) == 0 {
		return nil
	}
	return errorResult(results[0])
}

// errNonErrorResult reports a store method whose error result holds a value
// that is not an error.
var errNonErrorResult = errors.New("store method returned a non-error failure value")

// errorResult returns the error held by a method's error result, or nil.
func errorResult(value reflect.Value) error {
	if !value.IsValid() || isNilReflectValue(value) {
		return nil
	}
	err, ok := value.Interface().(error)
	if !ok {
		return errNonErrorResult
	}
	return err
}
