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
	assert.IsType(t, ormQuerySource{}, source, "the override returns an ORM queryset")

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

type concreteQuerySetManager struct {
	*orm.Manager[sampleProduct]
	qs *orm.BaseQuerySet[sampleProduct]
}

func (m concreteQuerySetManager) QuerySet() *orm.BaseQuerySet[sampleProduct] { return m.qs }

func TestListSourceUsesConcreteQuerySetOverride(t *testing.T) {
	manager := newSourceTestManager(t)
	override := manager.QuerySet().Filter(orm.F("archived").Eq(false)).(*orm.BaseQuerySet[sampleProduct])
	source, ok := listSource(concreteQuerySetManager{Manager: manager, qs: override})
	require.True(t, ok)
	typed, ok := source.(ormQuerySource)
	require.True(t, ok, "source is %T, want ormQuerySource", source)
	want, ok := orm.AsErasedQuerySet(override)
	require.True(t, ok)
	assert.True(t, typed.qs == want, "typed source must use the exact queryset returned by the override")
}

type nilResultStore struct{}

func (*nilResultStore) Limit(int) *nilResultStore { return nil }
func (*nilResultStore) Offset(int) any            { return (*nilResultStore)(nil) }
func (*nilResultStore) Get(context.Context, int64) (any, error) {
	return (*sampleProduct)(nil), nil
}

func TestReflectChainKeepsSourceOnTypedNil(t *testing.T) {
	source, ok := listSource(&nilResultStore{})
	require.True(t, ok)
	next, err := source.Limit(1)
	require.NoError(t, err)
	assert.True(t, source == next, "nil chain result must preserve the source")
	next, err = source.Offset(1)
	require.NoError(t, err)
	assert.True(t, source == next, "nil chain result must preserve the source")
}

type nilQuerySetManager struct{}

func (*nilQuerySetManager) QuerySet() orm.QuerySet[sampleProduct] {
	return (*orm.BaseQuerySet[sampleProduct])(nil)
}

func (*nilQuerySetManager) Count(context.Context) (int64, error) { return 7, nil }

func TestListSourceKeepsManagerOnTypedNilQuerySet(t *testing.T) {
	source, ok := listSource(&nilQuerySetManager{})
	require.True(t, ok)
	require.IsType(t, &nilQuerySetManager{}, source.(reflectQuerySource).qs.Interface())
	count, err := source.Count(context.Background())
	require.NoError(t, err)
	assert.EqualValues(t, 7, count)
}

func TestReflectObjectStoreGetNormalizesTypedNil(t *testing.T) {
	store, ok := objectStoreFor(&nilResultStore{}, true)
	require.True(t, ok)
	row, err := store.Get(context.Background(), 1)
	require.NoError(t, err)
	assert.True(t, row == nil, "Get returned a non-nil interface holding %T", row)
}
