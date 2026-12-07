package orm

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newErasedTestManager(t *testing.T) ErasedManager {
	t.Helper()
	manager, err := NewManager[ExistsTestItem]("exists_test_items")
	require.NoError(t, err)
	manager.SetDB(setupExistsDB(t))
	var erasable ErasableManager = manager
	return erasable.Erase()
}

func names(t *testing.T, rows []any) []string {
	t.Helper()
	result := make([]string, 0, len(rows))
	for _, row := range rows {
		item, ok := row.(*ExistsTestItem)
		require.Truef(t, ok, "row is %T, want *ExistsTestItem", row)
		result = append(result, item.Name)
	}
	return result
}

func TestErasedQuerySetDelegatesToTypedQuerySet(t *testing.T) {
	ctx := context.Background()
	manager := newErasedTestManager(t)
	qs := manager.QuerySet().OrderBy("name")

	count, err := qs.Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(2), count)

	active := qs.Filter(F("active").Eq(true))
	rows, err := active.All(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{"item1"}, names(t, rows))

	rows, err = qs.Exclude(F("active").Eq(true)).All(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{"item2"}, names(t, rows))

	rows, err = qs.Offset(1).Limit(1).All(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{"item2"}, names(t, rows))

	exists, err := qs.Filter(F("name").Eq("missing")).Exists(ctx)
	require.NoError(t, err)
	assert.False(t, exists)

	row, err := active.Get(ctx)
	require.NoError(t, err)
	assert.Equal(t, "item1", row.(*ExistsTestItem).Name)
}

func TestErasedBaseQuerySetErase(t *testing.T) {
	qs, err := NewQuerySet[ExistsTestItem]("exists_test_items")
	require.NoError(t, err)
	erasable, ok := qs.(ErasableQuerySet)
	require.True(t, ok, "BaseQuerySet must implement ErasableQuerySet")
	qs = qs.SetDB(setupExistsDB(t))
	count, err := qs.(ErasableQuerySet).Erase().Count(context.Background())
	require.NoError(t, err)
	assert.Equal(t, int64(2), count)
	assert.NotNil(t, erasable.Erase())
}

func TestErasedManagerWritesTypedInstances(t *testing.T) {
	ctx := context.Background()
	manager := newErasedTestManager(t)

	created, ok := manager.NewModel().(*ExistsTestItem)
	require.True(t, ok)
	created.Name, created.Active = "item3", true
	require.NoError(t, manager.Create(ctx, created))
	require.NotZero(t, created.ID)

	created.Name = "renamed"
	require.NoError(t, manager.Update(ctx, created))
	got, err := manager.Get(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, "renamed", got.(*ExistsTestItem).Name)

	require.NoError(t, manager.Delete(ctx, created))
	count, err := manager.QuerySet().Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(2), count)
	assert.Equal(t, "exists_test_items", manager.ModelSchema().TableName)
}

func TestErasedManagerRejectsWrongInstanceType(t *testing.T) {
	ctx := context.Background()
	manager := newErasedTestManager(t)
	var nilItem *ExistsTestItem
	for name, instance := range map[string]any{
		"value not pointer": ExistsTestItem{},
		"other type":        &struct{ Name string }{},
		"nil":               nil,
		"typed nil":         nilItem,
	} {
		t.Run(name, func(t *testing.T) {
			for op, write := range map[string]func(context.Context, any) error{
				"create": manager.Create, "update": manager.Update, "delete": manager.Delete,
			} {
				err := write(ctx, instance)
				require.ErrorIsf(t, err, ErrInstanceType, "%s", op)
				assert.Containsf(t, err.Error(), "want *orm.ExistsTestItem", "%s", op)
			}
		})
	}
}

type scopedErasedManager struct{ *Manager[ExistsTestItem] }

type scopedErasedQuerySet struct{ *BaseQuerySet[ExistsTestItem] }

func TestAsErasedAcceptsOnlyTheORMTypesThemselves(t *testing.T) {
	manager, err := NewManager[ExistsTestItem]("exists_test_items")
	require.NoError(t, err)
	_, ok := AsErasedManager(manager)
	assert.True(t, ok, "*Manager[T] erases")
	_, ok = AsErasedManager(scopedErasedManager{manager})
	assert.False(t, ok, "a type embedding *Manager[T] keeps its overrides")
	_, ok = AsErasedManager(&scopedErasedManager{manager})
	assert.False(t, ok, "a pointer to an embedding type keeps its overrides")
	_, ok = AsErasedManager((*Manager[ExistsTestItem])(nil))
	assert.False(t, ok, "a typed nil *Manager[T] does not erase")
	assert.Nil(t, (*Manager[ExistsTestItem])(nil).Erase())
	_, ok = AsErasedManager("not a manager")
	assert.False(t, ok)

	qs, err := NewQuerySet[ExistsTestItem]("exists_test_items")
	require.NoError(t, err)
	_, ok = AsErasedQuerySet(qs)
	assert.True(t, ok, "*BaseQuerySet[T] erases")
	_, ok = AsErasedQuerySet(scopedErasedQuerySet{qs.(*BaseQuerySet[ExistsTestItem])})
	assert.False(t, ok, "a type embedding *BaseQuerySet[T] keeps its overrides")
	_, ok = AsErasedQuerySet((*BaseQuerySet[ExistsTestItem])(nil))
	assert.False(t, ok, "a typed nil *BaseQuerySet[T] does not erase")
	assert.Nil(t, (*BaseQuerySet[ExistsTestItem])(nil).Erase())
	assert.Nil(t, EraseQuerySet[ExistsTestItem](nil))
	_, ok = AsErasedQuerySet(manager)
	assert.False(t, ok)
}

type nilGetQuerySet struct {
	QuerySet[ExistsTestItem]
}

func (nilGetQuerySet) Get(context.Context) (*ExistsTestItem, error) { return nil, nil }

func TestErasedQuerySetGetNormalizesTypedNil(t *testing.T) {
	row, err := EraseQuerySet[ExistsTestItem](nilGetQuerySet{}).Get(context.Background())
	require.NoError(t, err)
	assert.True(t, row == nil, "nil *T must be returned as untyped nil, not %T", row)
}

func TestEraseQuerySetRejectsTypedNilBaseQuerySet(t *testing.T) {
	var qs *BaseQuerySet[ExistsTestItem]
	assert.True(t, EraseQuerySet[ExistsTestItem](qs) == nil)
}
