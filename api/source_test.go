package api

import (
	"context"
	"testing"

	"github.com/gosaz-dev/gosaz/orm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newSourceTestManager(t *testing.T) *orm.Manager[sampleProduct] {
	t.Helper()
	manager, err := orm.NewManager[sampleProduct]("sample_products")
	require.NoError(t, err)
	return manager
}

func TestListSourceUsesTypedCallsForORMValues(t *testing.T) {
	manager := newSourceTestManager(t)

	source, ok := listSource(manager)
	require.True(t, ok)
	assert.IsType(t, ormQuerySource{}, source, "a manager lists through its typed QuerySet")

	source, ok = listSource(manager.QuerySet())
	require.True(t, ok)
	assert.IsType(t, ormQuerySource{}, source, "a queryset lists through typed calls")

	store, ok := objectStoreFor(manager, false)
	require.True(t, ok)
	_, isReflect := store.(reflectObjectStore)
	assert.False(t, isReflect, "a manager writes through typed calls")
}

func TestListSourceKeepsOverridesOfTypesEmbeddingAManager(t *testing.T) {
	scoped := activeProducts{newSourceTestManager(t)}

	source, ok := listSource(scoped)
	require.True(t, ok)
	assert.IsType(t, reflectQuerySource{}, source, "the embedding type's QuerySet override must run")

	store, ok := objectStoreFor(scoped, false)
	require.True(t, ok)
	assert.IsType(t, reflectObjectStore{}, store, "the embedding type's Get override must run")
}

type getOnlyStore struct{}

func (getOnlyStore) Get(context.Context, int64) (*sampleProduct, error) { return nil, nil }

func TestObjectStoreForRequiresAManager(t *testing.T) {
	_, ok := objectStoreFor(nil, false)
	assert.False(t, ok)
	_, ok = objectStoreFor(getOnlyStore{}, false)
	assert.False(t, ok, "a writable viewset needs Create")

	store, ok := objectStoreFor(getOnlyStore{}, true)
	require.True(t, ok, "a read-only viewset needs only Get")
	err := store.Update(context.Background(), &sampleProduct{})
	var missing *storeMethodError
	require.ErrorAs(t, err, &missing)
	assert.Equal(t, "Update method not found", missing.msg)
}

func TestSourcesRejectTypedNilPointers(t *testing.T) {
	var nilManager *orm.Manager[sampleProduct]
	var nilQS *orm.BaseQuerySet[sampleProduct]
	var nilCustom *getOnlyStore

	_, ok := listSource(nilManager)
	assert.False(t, ok, "typed nil *orm.Manager must be rejected")
	_, ok = listSource(nilQS)
	assert.False(t, ok, "typed nil *orm.BaseQuerySet must be rejected")
	_, ok = listSource(nilCustom)
	assert.False(t, ok, "typed nil custom store must be rejected")

	_, ok = objectStoreFor(nilManager, false)
	assert.False(t, ok, "typed nil *orm.Manager must be rejected")
	_, ok = objectStoreFor(nilCustom, true)
	assert.False(t, ok, "typed nil custom store must be rejected")
}
