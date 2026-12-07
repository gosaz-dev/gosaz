package core

import (
	"bytes"
	"context"
	"log/slog"
	"testing"

	"github.com/gosaz-dev/gosaz/audit"
	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/orm"
	"github.com/gosaz-dev/gosaz/stores/storestest"
	"github.com/stretchr/testify/require"
)

func TestAdminCRUDHistoryFailureRollsBackModelWrites(t *testing.T) {
	ctx := context.Background()
	admin, manager, id, _ := setupWriteFieldsDB(t, &Config[writeFieldsTestItem]{HistoryManager: failedHistoryManager{}})

	_, err := admin.CreateObject(ctx, map[string]interface{}{"name": "created"})
	require.Error(t, err)
	items, err := manager.All(ctx)
	require.NoError(t, err)
	require.Len(t, items, 1)

	_, err = admin.UpdateObject(ctx, id, map[string]interface{}{"name": "changed"})
	require.Error(t, err)
	stored, err := manager.Get(ctx, id)
	require.NoError(t, err)
	require.Equal(t, "Original Name", stored.Name)

	err = admin.DeleteObject(ctx, id)
	require.Error(t, err)
	_, err = manager.Get(ctx, id)
	require.NoError(t, err)
}

func TestAdminCRUDHistorySuccessCommitsModelWrites(t *testing.T) {
	ctx := context.Background()
	history := NewMemoryHistoryManager()
	admin, manager, id, _ := setupWriteFieldsDB(t, &Config[writeFieldsTestItem]{HistoryManager: history})

	createdValue, err := admin.CreateObject(ctx, map[string]interface{}{"name": "created"})
	require.NoError(t, err)
	created := createdValue.(*writeFieldsTestItem)
	stored, err := manager.Get(ctx, created.ID)
	require.NoError(t, err)
	require.Equal(t, "created", stored.Name)

	_, err = admin.UpdateObject(ctx, id, map[string]interface{}{"name": "changed"})
	require.NoError(t, err)
	stored, err = manager.Get(ctx, id)
	require.NoError(t, err)
	require.Equal(t, "changed", stored.Name)

	require.NoError(t, admin.DeleteObject(ctx, id))
	_, err = manager.Get(ctx, id)
	require.Error(t, err)
	entries, err := history.GetHistory(ctx, admin.ModelName(), "1")
	require.NoError(t, err)
	require.Len(t, entries, 2)
	entries, err = history.GetHistory(ctx, admin.ModelName(), "2")
	require.NoError(t, err)
	require.Len(t, entries, 1)
}

func TestAdminCRUDFailOpenCommitsAfterHistoryFailure(t *testing.T) {
	ctx := context.Background()
	admin, manager, _, _ := setupWriteFieldsDB(t, &Config[writeFieldsTestItem]{
		HistoryManager: failedHistoryManager{}, AuditPolicy: audit.FailOpen,
	})
	var output bytes.Buffer
	admin.Config().AuditLogger = slog.New(slog.NewTextHandler(&output, nil))
	counter := &audit.Counter{}
	admin.Config().AuditFailures = counter

	value, err := admin.CreateObject(ctx, map[string]interface{}{"name": "committed"})
	require.NoError(t, err)
	created := value.(*writeFieldsTestItem)
	stored, err := manager.Get(ctx, created.ID)
	require.NoError(t, err)
	require.Equal(t, "committed", stored.Name)
	require.EqualValues(t, 1, counter.Count())
	require.Contains(t, output.String(), "audit write failed")
}

type partiallyFailingHistoryManager struct{ failedHistoryManager }

func (partiallyFailingHistoryManager) LogActionWithTx(ctx context.Context, tx *db.Tx, _ LogEntry) error {
	if _, err := tx.ExecContext(ctx, "INSERT INTO test_history (id) VALUES (1)"); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, "INSERT INTO test_history (id) VALUES (1)")
	return err
}

func TestAdminCRUDTransactionalHistoryFailure(t *testing.T) {
	ctx := context.Background()
	for _, backend := range storestest.Backends() {
		t.Run(backend.Name, func(t *testing.T) {
			database := storestest.Open(t, backend.Driver, backend.NewDSN(t))
			idColumn := "INTEGER PRIMARY KEY"
			if backend.Driver == "postgres" {
				idColumn = "BIGSERIAL PRIMARY KEY"
			}
			_, err := database.Exec(`CREATE TABLE write_fields_test_items (
				id ` + idColumn + `, name TEXT NOT NULL, email TEXT, notes TEXT, created_at TIMESTAMP
			)`)
			require.NoError(t, err)
			_, err = database.Exec("CREATE TABLE test_history (id INTEGER PRIMARY KEY)")
			require.NoError(t, err)
			manager, err := orm.NewManagerWithDB[writeFieldsTestItem]("write_fields_test_items", database)
			require.NoError(t, err)

			for _, tc := range []struct {
				name   string
				policy audit.Policy
			}{
				{"fail closed", audit.FailClosed},
				{"fail open", audit.FailOpen},
			} {
				t.Run(tc.name, func(t *testing.T) {
					counter := &audit.Counter{}
					admin, err := NewAdmin(writeFieldsTestItem{}, manager, &Config[writeFieldsTestItem]{
						HistoryManager: partiallyFailingHistoryManager{}, AuditPolicy: tc.policy, AuditFailures: counter,
					})
					require.NoError(t, err)
					_, err = admin.CreateObject(ctx, map[string]interface{}{"name": tc.name})
					items, readErr := manager.All(ctx)
					require.NoError(t, readErr)
					if tc.policy == audit.FailOpen {
						require.NoError(t, err)
						require.Len(t, items, 1)
						require.Equal(t, tc.name, items[0].Name)
						require.EqualValues(t, 1, counter.Count())
					} else {
						require.Error(t, err)
						require.Empty(t, items)
						require.Zero(t, counter.Count())
					}
					var historyCount int
					require.NoError(t, database.QueryRow("SELECT COUNT(*) FROM test_history").Scan(&historyCount))
					require.Zero(t, historyCount)
				})
			}
		})
	}
}
