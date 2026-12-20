package rest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/gosaz-dev/gosaz/admin/core"
	"github.com/gosaz-dev/gosaz/audit"
	"github.com/gosaz-dev/gosaz/identity/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubAuditReader struct {
	events []audit.Event
	err    error
}

func (s *stubAuditReader) List(_ context.Context, _ audit.Query) ([]audit.Event, error) {
	if s.err != nil {
		return nil, s.err
	}
	out := make([]audit.Event, len(s.events))
	copy(out, s.events)
	return out, nil
}

func newAuthenticatedActivityRouterWithAudit(t *testing.T, registry *core.Registry, hm core.HistoryManager, reader audit.Reader) (http.Handler, string) {
	t.Helper()
	router := NewRouter(registry)
	tokens := newAdminSessionStore()
	token, err := tokens.IssueToken(context.Background(), "staffuser", time.Hour)
	require.NoError(t, err)
	router.SetStores(Stores{Tokens: tokens})
	router.SetUserRepository(&stubAdminUserStore{
		users: map[string]*models.User{
			"staffuser": {ID: 1, Username: "staffuser", IsStaff: true, IsSuperuser: true, IsActive: true},
		},
	})
	if hm != nil {
		router.SetHistory(hm)
	}
	if reader != nil {
		router.SetAuditReader(reader)
	}
	r := chi.NewRouter()
	router.RegisterRoutes(r)
	return r, token
}

func TestHandleActivity_MergesAuditEventsWithPermissionsRedactionAndDisjointIDs(t *testing.T) {
	registry := core.NewRegistry()
	allowed := &activityPrivateAdmin{
		mockAdmin: mockAdmin{
			modelName:         "items",
			moduleAllowed:     true,
			getObjectResponse: &privateResponseModel{ID: 10, Name: "Visible Item"},
		},
	}
	noModule := &mockAdmin{modelName: "secret_module", moduleAllowed: false}
	noView := &mockAdmin{modelName: "no_view", moduleAllowed: true, denyView: true}
	require.NoError(t, registry.Register(allowed))
	require.NoError(t, registry.Register(noModule))
	require.NoError(t, registry.Register(noView))

	base := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	history := &stubHistoryStore{
		entries: []core.LogEntry{
			{
				ID:          1,
				Timestamp:   base.Add(1 * time.Minute),
				UserID:      "1",
				UserName:    "staffuser",
				ModelName:   "items",
				ObjectID:    "10",
				ObjectRepr:  "Visible Item",
				Action:      core.ActionAdd,
				ChangeStats: `{"name":"Visible Item"}`,
			},
			{
				ID:          2,
				Timestamp:   base.Add(4 * time.Minute),
				UserID:      "1",
				UserName:    "staffuser",
				ModelName:   "items",
				ObjectID:    "10",
				ObjectRepr:  "Visible Item",
				Action:      core.ActionChange,
				ChangeStats: `{"name":{"old":"a","new":"b"}}`,
			},
		},
	}

	auditReader := &stubAuditReader{
		events: []audit.Event{
			{
				// Same numeric ID=1 as gosaz_admin_log entry, package-qualified model name, and secret field in changes.
				ID:            1,
				OccurredAt:    base.Add(3 * time.Minute),
				ActorID:       "admin-op",
				ActorKind:     "user",
				Operation:     "items.approve",
				Model:         "rest.privateResponseModel",
				ObjectID:      "10",
				ObjectRepr:    "Visible Item",
				Outcome:       audit.OutcomeSuccess,
				Changes:       `{"name":{"old":"x","new":"y"},"private_value":{"old":"top","new":"secret"}}`,
				CorrelationID: "req-approve-1",
				Source:        "commerce",
			},
			{
				// Denied event must NOT appear in operational activity feed.
				ID:         2,
				OccurredAt: base.Add(5 * time.Minute),
				ActorID:    "attacker",
				Operation:  "items.delete",
				Model:      "items",
				ObjectID:   "10",
				Outcome:    audit.OutcomeDenied,
				Source:     "api",
			},
			{
				// Failed event must NOT appear in operational activity feed.
				ID:         3,
				OccurredAt: base.Add(6 * time.Minute),
				ActorID:    "worker",
				Operation:  "items.sync",
				Model:      "items",
				ObjectID:   "10",
				Outcome:    audit.OutcomeFailed,
				Source:     "cli",
			},
			{
				// Unregistered / empty model must NOT leak into activity feed.
				ID:         4,
				OccurredAt: base.Add(7 * time.Minute),
				ActorID:    "system",
				Operation:  "auth.rotate_keys",
				Model:      "",
				Outcome:    audit.OutcomeSuccess,
				Source:     "system",
			},
			{
				// Forbidden module must NOT appear.
				ID:         5,
				OccurredAt: base.Add(8 * time.Minute),
				ActorID:    "admin",
				Operation:  "secret.update",
				Model:      "secret_module",
				Outcome:    audit.OutcomeSuccess,
			},
			{
				// Forbidden view model must NOT appear.
				ID:         6,
				OccurredAt: base.Add(9 * time.Minute),
				ActorID:    "admin",
				Operation:  "noview.update",
				Model:      "no_view",
				Outcome:    audit.OutcomeSuccess,
			},
		},
	}

	handler, token := newAuthenticatedActivityRouterWithAudit(t, registry, history, auditReader)

	req := httptest.NewRequest(http.MethodGet, "/api/activity", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	body := rec.Body.String()
	assert.NotContains(t, body, "private_value")
	assert.NotContains(t, body, "top")
	assert.NotContains(t, body, "attacker")
	assert.NotContains(t, body, "auth.rotate_keys")
	assert.NotContains(t, body, "secret.update")
	assert.NotContains(t, body, "noview.update")

	var act ActivityResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &act))
	require.Equal(t, 3, act.Count)
	require.Len(t, act.Results, 3)

	// Chronological newest-first: admin log #2 (t+4m), audit event #1 -> ID -1 (t+3m), admin log #1 (t+1m).
	assert.Equal(t, int64(2), act.Results[0].ID)
	assert.Equal(t, int64(-1), act.Results[1].ID)
	assert.Equal(t, int64(1), act.Results[2].ID)

	auditEntry := act.Results[1]
	assert.Equal(t, "items", auditEntry.ModelName, "package-qualified model should normalize to registered admin name")
	assert.Equal(t, core.ActionType("items.approve"), auditEntry.Action)
	assert.Equal(t, "admin-op", auditEntry.UserID)
	assert.Equal(t, "commerce", auditEntry.Source)
	assert.Equal(t, "items.approve", auditEntry.Operation)
	assert.Equal(t, "success", auditEntry.Outcome)
	assert.Equal(t, "req-approve-1", auditEntry.CorrelationID)

	// Model filter also includes package-qualified audit events.
	filteredReq := httptest.NewRequest(http.MethodGet, "/api/activity?model=items", nil)
	filteredReq.Header.Set("Authorization", "Bearer "+token)
	filteredRec := httptest.NewRecorder()
	handler.ServeHTTP(filteredRec, filteredReq)
	require.Equal(t, http.StatusOK, filteredRec.Code)
	var filtered ActivityResponse
	require.NoError(t, json.Unmarshal(filteredRec.Body.Bytes(), &filtered))
	assert.Equal(t, 3, filtered.Count)
}

func TestHandleHistory_MergesMatchingObjectAuditEventsAndEnforcesRedaction(t *testing.T) {
	registry := core.NewRegistry()
	base := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	allowed := &activityPrivateAdmin{
		mockAdmin: mockAdmin{
			modelName:         "items",
			moduleAllowed:     true,
			getObjectResponse: &privateResponseModel{ID: 10, Name: "Item 10"},
			historyEntries: []core.LogEntry{
				{
					ID:          1,
					Timestamp:   base.Add(1 * time.Minute),
					ModelName:   "items",
					ObjectID:    "10",
					Action:      core.ActionAdd,
					ChangeStats: `{"name":"Item 10"}`,
				},
			},
		},
	}
	require.NoError(t, registry.Register(allowed))

	auditReader := &stubAuditReader{
		events: []audit.Event{
			{
				ID:         9,
				OccurredAt: base.Add(2 * time.Minute),
				ActorID:    "op-user",
				Operation:  "items.publish",
				Model:      "rest.privateResponseModel",
				ObjectID:   "10",
				Outcome:    audit.OutcomeSuccess,
				Changes:    `{"name":"Published","private_value":"must-redact"}`,
			},
			{
				ID:         10,
				OccurredAt: base.Add(3 * time.Minute),
				ActorID:    "op-user",
				Operation:  "items.publish",
				Model:      "items",
				ObjectID:   "99",
				Outcome:    audit.OutcomeSuccess,
			},
			{
				ID:         11,
				OccurredAt: base.Add(4 * time.Minute),
				ActorID:    "op-user",
				Operation:  "items.bulk",
				Model:      "items",
				ObjectID:   "",
				Outcome:    audit.OutcomeSuccess,
			},
		},
	}

	handler, token := newAuthenticatedActivityRouterWithAudit(t, registry, nil, auditReader)
	req := httptest.NewRequest(http.MethodGet, "/api/items/10/history", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.NotContains(t, rec.Body.String(), "must-redact")

	var payload struct {
		Entries []core.LogEntry `json:"entries"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &payload))
	require.Len(t, payload.Entries, 2)
	assert.Equal(t, int64(-9), payload.Entries[0].ID)
	assert.Equal(t, core.ActionType("items.publish"), payload.Entries[0].Action)
	assert.Equal(t, int64(1), payload.Entries[1].ID)
}

func TestHandleActivity_AuditReaderErrorFailsLoudly(t *testing.T) {
	registry := core.NewRegistry()
	require.NoError(t, registry.Register(&mockAdmin{modelName: "items", moduleAllowed: true}))
	handler, token := newAuthenticatedActivityRouterWithAudit(t, registry, &stubHistoryStore{}, &stubAuditReader{
		err: errors.New("audit store unavailable"),
	})

	req := httptest.NewRequest(http.MethodGet, "/api/activity", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}
