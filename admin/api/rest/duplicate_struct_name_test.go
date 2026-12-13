package rest

import (
	"reflect"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/gosaz-dev/gosaz/admin/core"
	"github.com/stretchr/testify/require"
)

type typedMockAdmin struct {
	*mockAdmin
	typ reflect.Type
}

func (t *typedMockAdmin) ModelType() reflect.Type { return t.typ }

func TestRegisterModelRoutesDoesNotPanicOnSharedStructName(t *testing.T) {
	registry := core.NewRegistry()

	type Example struct {
		ID   int64
		Name string
	}
	m1 := &typedMockAdmin{mockAdmin: &mockAdmin{modelName: "blog_examples"}, typ: reflect.TypeOf(Example{})}
	m2 := &typedMockAdmin{mockAdmin: &mockAdmin{modelName: "shop_examples"}, typ: reflect.TypeOf(Example{})}
	require.NoError(t, registry.Register(m1))
	require.NoError(t, registry.Register(m2))

	r := NewRouter(registry)
	mux := chi.NewRouter()
	require.NotPanics(t, func() {
		r.registerModelRoutes(mux)
	})
}
