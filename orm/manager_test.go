package orm

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/gosaz-dev/gosaz/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewManager(t *testing.T) {
	t.Run("create manager", func(t *testing.T) {
		manager, err := NewManager[testModel]("test_table")
		require.NoError(t, err)
		assert.NotNil(t, manager)
		assert.Equal(t, "test_table", manager.tableName)
	})

	t.Run("create manager with empty table name", func(t *testing.T) {
		manager, err := NewManager[testModel]("")
		// Should use schema table name if available
		if err == nil {
			assert.NotNil(t, manager)
		}
	})
}

func TestDocumentedManagerWriteSignatures(t *testing.T) {
	manager := MustNewManager[testModel]("test_table")
	var create func(context.Context, *testModel) error = manager.Create
	var remove func(context.Context, *testModel) error = manager.Delete
	var bulk func(context.Context, []*testModel) error = manager.BulkCreate
	if create == nil || remove == nil || bulk == nil {
		t.Fatal("manager write methods are unavailable")
	}
}

type invalidManagerModel struct{}

func TestMustNewManagerReturnsManagerForValidModel(t *testing.T) {
	manager := MustNewManager[testModel]("test_table")

	require.NotNil(t, manager)
	assert.Equal(t, "test_table", manager.tableName)
}

func TestMustNewManagerPanicsWithModelTypeAndSchemaError(t *testing.T) {
	_, schemaErr := NewManager[invalidManagerModel]("")
	require.Error(t, schemaErr)

	panicValue := capturePanic(func() {
		MustNewManager[invalidManagerModel]("")
	})
	require.NotEmpty(t, panicValue)
	require.Contains(t, panicValue, "invalidManagerModel")
	require.Contains(t, panicValue, schemaErr.Error())
}

func capturePanic(fn func()) (panicValue string) {
	defer func() {
		panicValue = fmt.Sprint(recover())
	}()
	fn()
	return ""
}

func TestNewManagerWithDB(t *testing.T) {
	t.Run("nil db returns ConfigurationError", func(t *testing.T) {
		manager, err := NewManagerWithDB[testModel]("test_table", nil)
		require.Error(t, err)
		assert.Nil(t, manager)

		// Verify it's a ConfigurationError
		var configErr *errors.ConfigurationError
		require.ErrorAs(t, err, &configErr)
		assert.Equal(t, "db", configErr.Field)
		assert.Contains(t, configErr.Message, "database connection is required")
	})
}

func TestManager_SetDB(t *testing.T) {
	manager, err := NewManager[testModel]("test_table")
	require.NoError(t, err)

	// SetDB should not panic even with nil
	manager.SetDB(nil)
	assert.NotNil(t, manager)
}

func TestManager_GetFieldAccessor(t *testing.T) {
	manager, err := NewManager[testModel]("test_table")
	require.NoError(t, err)

	fa, err := manager.FieldAccessor()
	require.NoError(t, err)
	assert.NotNil(t, fa)
}

func TestManager_Filter(t *testing.T) {
	manager, err := NewManager[testModel]("test_table")
	require.NoError(t, err)

	priceField := NewField[float64]("price", "test_table")
	expr := priceField.Gt(10.0)

	qs, err := manager.Filter(expr)
	require.NoError(t, err)
	assert.NotNil(t, qs)
}

func TestManager_Filter_WithoutDB(t *testing.T) {
	manager, err := NewManager[testModel]("test_table")
	require.NoError(t, err)

	priceField := NewField[float64]("price", "test_table")
	expr := priceField.Gt(10.0)

	// Should work even without DB set
	qs, err := manager.Filter(expr)
	require.NoError(t, err)
	assert.NotNil(t, qs)
}

func TestManager_QuerySetShortcuts(t *testing.T) {
	manager, err := NewManager[testModel]("test_table")
	require.NoError(t, err)

	expr := NewField[float64]("price", "test_table").Gt(10)
	excluded := manager.Exclude(expr)
	require.NotNil(t, excluded)
	assert.Len(t, excluded.(*BaseQuerySet[testModel]).excludes, 1)

	ordered := manager.OrderBy("-price", "name")
	require.NotNil(t, ordered)
	assert.Equal(t, []OrderField{Desc("price"), Asc("name")}, ordered.(*BaseQuerySet[testModel]).orderBy)

	related := manager.SelectRelated("category")
	require.NotNil(t, related)
	assert.Equal(t, []string{"category"}, related.(*BaseQuerySet[testModel]).selectRelated)

	assert.Empty(t, manager.QuerySet().(*BaseQuerySet[testModel]).excludes)
	assert.Empty(t, manager.QuerySet().(*BaseQuerySet[testModel]).orderBy)
	assert.Empty(t, manager.QuerySet().(*BaseQuerySet[testModel]).selectRelated)
}

func TestManager_Get_WithoutDB_ReturnsConfigurationError(t *testing.T) {
	manager, err := NewManager[testModel]("test_table")
	require.NoError(t, err)

	ctx := context.Background()
	_, err = manager.Get(ctx, 1)
	require.Error(t, err)

	// Verify it's a ConfigurationError, not NotImplementedError
	var configErr *errors.ConfigurationError
	require.ErrorAs(t, err, &configErr)
	assert.Equal(t, "db", configErr.Field)
	assert.Equal(t, "orm: no database for testModel (test_table): call orm.SetDefaultDB(database) at startup or bind the manager with WithDB", configErr.Message)
}

func TestManager_WithoutDB_QuerySetOperationsReportConfigurationError(t *testing.T) {
	manager := MustNewManager[testModel]("test_table")
	ctx := t.Context()
	qs, err := manager.Filter(F("price").Gt(10))
	require.NoError(t, err)

	_, err = qs.All(ctx)
	require.ErrorContains(t, err, "orm: no database for testModel (test_table)")
	require.ErrorContains(t, err, "orm.SetDefaultDB(database)")
	_, err = manager.Count(ctx)
	require.ErrorContains(t, err, "orm: no database for testModel (test_table)")
	require.ErrorContains(t, qs.BulkUpdate(ctx, nil), "orm: no database for testModel (test_table)")
}

func TestManager_NilReceiverRawExecReturnsConfigurationError(t *testing.T) {
	var manager *Manager[testModel]
	_, err := manager.RawExec(t.Context(), "SELECT 1")
	var configErr *errors.ConfigurationError
	require.ErrorAs(t, err, &configErr)
}

func TestManager_Create_WithoutDB_ReturnsConfigurationError(t *testing.T) {
	manager, err := NewManager[testModel]("test_table")
	require.NoError(t, err)

	ctx := context.Background()
	instance := &testModel{ID: 0, Name: "test"}
	err = manager.Create(ctx, instance)
	require.Error(t, err)

	// Verify it's a ConfigurationError, not NotImplementedError
	var configErr *errors.ConfigurationError
	require.ErrorAs(t, err, &configErr)
	assert.Equal(t, "db", configErr.Field)
}

func TestManager_Update_WithoutDB_ReturnsConfigurationError(t *testing.T) {
	manager, err := NewManager[testModel]("test_table")
	require.NoError(t, err)

	ctx := context.Background()
	instance := &testModel{ID: 1, Name: "test"}
	err = manager.Update(ctx, instance)
	require.Error(t, err)

	// Verify it's a ConfigurationError, not NotImplementedError
	var configErr *errors.ConfigurationError
	require.ErrorAs(t, err, &configErr)
	assert.Equal(t, "db", configErr.Field)
}

func TestManager_Delete_WithoutDB_ReturnsConfigurationError(t *testing.T) {
	manager, err := NewManager[testModel]("test_table")
	require.NoError(t, err)

	ctx := context.Background()
	instance := &testModel{ID: 1, Name: "test"}
	err = manager.Delete(ctx, instance)
	require.Error(t, err)

	// Verify it's a ConfigurationError, not NotImplementedError
	var configErr *errors.ConfigurationError
	require.ErrorAs(t, err, &configErr)
	assert.Equal(t, "db", configErr.Field)
}

func TestManager_BulkCreate_WithoutDB_ReturnsConfigurationError(t *testing.T) {
	manager, err := NewManager[testModel]("test_table")
	require.NoError(t, err)

	ctx := context.Background()
	instances := []*testModel{{ID: 0, Name: "test1"}, {ID: 0, Name: "test2"}}
	err = manager.BulkCreate(ctx, instances)
	require.Error(t, err)

	// Verify it's a ConfigurationError, not NotImplementedError
	var configErr *errors.ConfigurationError
	require.ErrorAs(t, err, &configErr)
	assert.Equal(t, "db", configErr.Field)
}

func TestManager_ErrorMessagesAreDescriptive(t *testing.T) {
	manager, err := NewManager[testModel]("test_table")
	require.NoError(t, err)

	ctx := context.Background()

	// Test Get error message
	_, err = manager.Get(ctx, 1)
	require.Error(t, err)
	errStr := err.Error()
	if !strings.Contains(errStr, "configuration error") {
		t.Errorf("Expected error to contain 'configuration error', got: %s", errStr)
	}
	if !strings.Contains(errStr, "db") {
		t.Errorf("Expected error to contain field 'db', got: %s", errStr)
	}
}
