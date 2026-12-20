package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/gosaz-dev/gosaz/admin/api/rest"
	"github.com/gosaz-dev/gosaz/admin/core"
	"github.com/gosaz-dev/gosaz/audit"
	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/identity/models"
	"github.com/gosaz-dev/gosaz/operation"
	"github.com/gosaz-dev/gosaz/schema"
	"github.com/gosaz-dev/gosaz/stores"
	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type siteAuditOrder struct {
	schema.BaseSchema
	ID     int64  `db:"id" json:"id"`
	Status string `db:"status" json:"status"`
}

func (siteAuditOrder) Meta() schema.Meta {
	return schema.Meta{TableName: "site_audit_orders"}
}

func (siteAuditOrder) Fields() []schema.Field {
	return []schema.Field{
		schema.Int64Field("id", schema.Primary(), schema.AutoIncrement()),
		schema.StringField("status"),
	}
}

type siteAuditActor struct{ id string }

func (a siteAuditActor) ID() string                                          { return a.id }
func (a siteAuditActor) Kind() string                                        { return "user" }
func (a siteAuditActor) HasPermission(context.Context, string) (bool, error) { return true, nil }

type siteAuditUserStore struct {
	user *models.User
}

func (s siteAuditUserStore) GetByUsername(_ context.Context, username string) (*models.User, error) {
	if s.user != nil && s.user.Username == username {
		return s.user, nil
	}
	return nil, nil
}

func TestSite_ActivityIncludesOperationRunnerAuditEventsAndHandlesUnmigratedAuditTable(t *testing.T) {
	ctx := context.Background()
	database, err := db.NewDBWithDriver("sqlite3", filepath.Join(t.TempDir(), "site-audit.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close() })

	require.NoError(t, stores.Migrate(ctx, database))

	site := NewSite("test")
	site.SetDB(database)
	site.SetUserStore(siteAuditUserStore{
		user: &models.User{ID: 1, Username: "staff", IsStaff: true, IsSuperuser: true, IsActive: true},
	})
	_, err = RegisterWithSite(site, &Config[siteAuditOrder]{})
	require.NoError(t, err)

	handler := site.Handler()
	token, err := site.apiStores.Tokens.IssueToken(ctx, "staff", time.Hour)
	require.NoError(t, err)

	// Before audit migrations are applied, /api/activity succeeds cleanly with 200 OK.
	reqBefore := httptest.NewRequest(http.MethodGet, "/api/activity", nil)
	reqBefore.Header.Set("Authorization", "Bearer "+token)
	recBefore := httptest.NewRecorder()
	handler.ServeHTTP(recBefore, reqBefore)
	require.Equal(t, http.StatusOK, recBefore.Code, recBefore.Body.String())

	var before rest.ActivityResponse
	require.NoError(t, json.Unmarshal(recBefore.Body.Bytes(), &before))
	assert.Equal(t, 0, before.Count)

	// Apply audit migrations and execute an operation via operation.Runner.
	sink := audit.NewSQLSink(database)
	require.NoError(t, sink.EnsureSchema(ctx))
	runner := operation.NewRunner(database, sink)

	op := operation.Operation[string, string]{
		Name:       "orders.capture",
		Permission: "orders.capture",
		Audit: operation.AuditDetails{
			Model:      "admin.siteAuditOrder",
			ObjectRepr: "ORD-42",
			Source:     "commerce",
		},
		Run: func(_ context.Context, _ operation.Transaction, _ operation.Actor, in string) (string, []operation.Effect, error) {
			return in, nil, nil
		},
	}
	_, err = operation.Run(operation.WithActor(ctx, siteAuditActor{id: "ops-admin"}), runner, op, "ok")
	require.NoError(t, err)

	// After audit migrations + operation execution, /api/activity automatically surfaces the event.
	reqAfter := httptest.NewRequest(http.MethodGet, "/api/activity", nil)
	reqAfter.Header.Set("Authorization", "Bearer "+token)
	recAfter := httptest.NewRecorder()
	handler.ServeHTTP(recAfter, reqAfter)
	require.Equal(t, http.StatusOK, recAfter.Code, recAfter.Body.String())

	var after rest.ActivityResponse
	require.NoError(t, json.Unmarshal(recAfter.Body.Bytes(), &after))
	require.Equal(t, 1, after.Count)
	require.Len(t, after.Results, 1)
	assert.Less(t, after.Results[0].ID, int64(0))
	assert.Equal(t, core.ActionType("orders.capture"), after.Results[0].Action)
	assert.Equal(t, "ops-admin", after.Results[0].UserID)
	assert.Equal(t, "ORD-42", after.Results[0].ObjectRepr)
	assert.Equal(t, "commerce", after.Results[0].Source)
	assert.Equal(t, "success", after.Results[0].Outcome)
}

func TestOptionalSQLAuditReader_SurfacesDatabaseErrors(t *testing.T) {
	database, err := db.NewDBWithDriver("sqlite3", filepath.Join(t.TempDir(), "closed.sqlite"))
	require.NoError(t, err)
	require.NoError(t, database.Close())

	reader := newOptionalSQLAuditReader(database)
	_, err = reader.List(context.Background(), audit.Query{Outcome: audit.OutcomeSuccess})
	require.Error(t, err)
}
