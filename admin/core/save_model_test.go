package core

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateObjectCallsSaveModelHook(t *testing.T) {
	ctx := context.Background()
	history := NewMemoryHistoryManager()

	var (
		calls   int
		gotNew  bool
		gotCopy writeFieldsTestItem
	)

	cfg := &Config[writeFieldsTestItem]{
		HistoryManager: history,
		SaveModel: func(ctx context.Context, adm *Admin[writeFieldsTestItem], instance *writeFieldsTestItem, isNew bool) error {
			calls++
			gotNew = isNew
			gotCopy = *instance
			return adm.Manager().Update(ctx, instance)
		},
	}

	admin, manager, id, initialTime := setupWriteFieldsDB(t, cfg)

	updatedObj, err := admin.UpdateObject(ctx, id, map[string]interface{}{
		"name": "Patched Name",
	})
	require.NoError(t, err)

	assert.Equal(t, 1, calls, "SaveModel should be called once on UpdateObject")
	assert.False(t, gotNew, "SaveModel should receive isNew == false on UpdateObject")
	assert.Equal(t, id, gotCopy.ID)
	assert.Equal(t, "Patched Name", gotCopy.Name, "SaveModel should receive patched field value")
	assert.Equal(t, "orig@example.com", gotCopy.Email, "SaveModel should preserve untouched stored email")
	assert.Equal(t, "orig note", gotCopy.Notes, "SaveModel should preserve untouched stored notes")
	assert.Equal(t, initialTime.Unix(), gotCopy.CreatedAt.Unix(), "SaveModel should preserve untouched stored created_at")

	updated, ok := updatedObj.(*writeFieldsTestItem)
	require.True(t, ok)
	assert.Equal(t, "Patched Name", updated.Name)
	assert.Equal(t, "orig@example.com", updated.Email)

	stored, err := manager.Get(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, "Patched Name", stored.Name)
	assert.Equal(t, "orig@example.com", stored.Email)

	// Verify history diff still has the before/after values (before state not clobbered).
	entries, err := history.GetHistory(ctx, admin.ModelName(), "1")
	require.NoError(t, err)
	require.Len(t, entries, 1)
	var diff map[string]historyFieldDiff
	require.NoError(t, json.Unmarshal([]byte(entries[0].ChangeStats), &diff))
	assert.Equal(t, "Original Name", diff["name"].Old)
	assert.Equal(t, "Patched Name", diff["name"].New)
}

func TestUpdateObjectSaveModelHookErrorAbortsWrite(t *testing.T) {
	ctx := context.Background()
	hookErr := errors.New("save model rejected update")
	calls := 0

	cfg := &Config[writeFieldsTestItem]{
		SaveModel: func(ctx context.Context, adm *Admin[writeFieldsTestItem], instance *writeFieldsTestItem, isNew bool) error {
			calls++
			return hookErr
		},
	}

	admin, manager, id, _ := setupWriteFieldsDB(t, cfg)

	_, err := admin.UpdateObject(ctx, id, map[string]interface{}{
		"name": "Should Not Persist",
	})
	require.ErrorIs(t, err, hookErr)
	assert.Equal(t, 1, calls)

	stored, err := manager.Get(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, "Original Name", stored.Name, "nothing should be written when SaveModel returns an error")
	assert.Equal(t, "orig@example.com", stored.Email)
}

func TestUpdateObjectWithoutSaveModelUsesUpdateFields(t *testing.T) {
	ctx := context.Background()
	admin, manager, id, initialTime := setupWriteFieldsDB(t, nil)

	updatedObj, err := admin.UpdateObject(ctx, id, map[string]interface{}{
		"name": "Direct Update",
	})
	require.NoError(t, err)

	updated, ok := updatedObj.(*writeFieldsTestItem)
	require.True(t, ok)
	assert.Equal(t, "Direct Update", updated.Name)
	assert.Equal(t, "orig@example.com", updated.Email)

	stored, err := manager.Get(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, "Direct Update", stored.Name)
	assert.Equal(t, "orig@example.com", stored.Email)
	assert.Equal(t, "orig note", stored.Notes)
	assert.Equal(t, initialTime.Unix(), stored.CreatedAt.Unix())
}
