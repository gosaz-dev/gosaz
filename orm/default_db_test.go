package orm

import (
	"errors"
	"sync"
	"testing"

	"github.com/gosaz-dev/gosaz/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestManager_DefaultDBBindingPrecedence(t *testing.T) {
	first, firstObjects := setupTxTestDB(t)
	t.Cleanup(func() { _ = first.Close() })
	second, secondObjects := setupTxTestDB(t)
	t.Cleanup(func() { _ = second.Close() })
	t.Cleanup(func() { SetDefaultDB(nil) })

	ctx := t.Context()
	require.NoError(t, firstObjects.Create(ctx, &TxTestItem{Name: "default", Value: 1}))
	require.NoError(t, secondObjects.Create(ctx, &TxTestItem{Name: "explicit", Value: 1}))
	objects := MustNewManager[TxTestItem]("tx_test_items")
	SetDefaultDB(first)
	require.Same(t, first, DefaultDB())

	requireName := func(manager *Manager[TxTestItem], name string) {
		t.Helper()
		item, err := manager.Get(ctx, 1)
		require.NoError(t, err)
		require.Equal(t, name, item.Name)
	}
	requireName(objects, "default")
	require.Same(t, first, objects.Database())
	requireName(secondObjects, "explicit") // NewManagerWithDB
	requireName(objects.WithDB(second), "explicit")
	objects.SetDB(second)
	requireName(objects, "explicit")

	rollback := errors.New("roll back transaction")
	err := first.WithTx(ctx, func(tx *db.Tx) error {
		bound := objects.WithTx(tx)
		_, err := bound.RawExec(ctx, "UPDATE tx_test_items SET name = ? WHERE id = ?", "transaction", 1)
		require.NoError(t, err)
		requireName(bound, "transaction")
		require.Nil(t, bound.Database())
		return rollback
	})
	require.ErrorIs(t, err, rollback)
	objects.SetDB(nil)
	requireName(objects, "default")
	requireName(secondObjects.WithDB(nil), "default")
}

func TestManager_ConcurrentSetDefaultDB(t *testing.T) {
	first, firstObjects := setupTxTestDB(t)
	t.Cleanup(func() { _ = first.Close() })
	second, secondObjects := setupTxTestDB(t)
	t.Cleanup(func() { _ = second.Close() })
	t.Cleanup(func() { SetDefaultDB(nil) })

	ctx := t.Context()
	require.NoError(t, firstObjects.Create(ctx, &TxTestItem{Name: "first", Value: 1}))
	require.NoError(t, secondObjects.Create(ctx, &TxTestItem{Name: "second", Value: 1}))
	SetDefaultDB(first)
	objects := MustNewManager[TxTestItem]("tx_test_items")
	var workers sync.WaitGroup
	workers.Go(func() {
		for range 100 {
			SetDefaultDB(second)
			SetDefaultDB(first)
		}
	})
	for range 100 {
		item, err := objects.QuerySet().Get(ctx)
		if !assert.NoError(t, err) {
			break
		}
		assert.Contains(t, []string{"first", "second"}, item.Name)
	}
	workers.Wait()
}

func TestNewQuerySet_UsesDefaultDB(t *testing.T) {
	database, objects := setupTxTestDB(t)
	t.Cleanup(func() { _ = database.Close() })
	t.Cleanup(func() { SetDefaultDB(nil) })
	require.NoError(t, objects.Create(t.Context(), &TxTestItem{Name: "default", Value: 1}))
	SetDefaultDB(database)

	qs, err := NewQuerySet[TxTestItem]("tx_test_items")
	require.NoError(t, err)
	item, err := qs.Get(t.Context())
	require.NoError(t, err)
	require.Equal(t, "default", item.Name)
}
