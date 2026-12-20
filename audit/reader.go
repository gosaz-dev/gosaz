package audit

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

const (
	defaultListLimit = 500
	maxListLimit     = 1000
)

// Query filters audit events returned by a Reader.
type Query struct {
	// Model matches events whose model equals Model (case-insensitively).
	Model string
	// Models matches events whose model equals any value in Models
	// (case-insensitively). Combined with Model when both are set.
	Models []string
	// ObjectID filters events targeting a specific record identifier.
	ObjectID string
	// Outcome filters events by recorded outcome (for example OutcomeSuccess).
	Outcome Outcome
	// Limit bounds the number of returned events (defaults to 500, capped at 1000).
	Limit int
}

// Reader queries persisted audit events ordered newest first
// (occurred_at DESC, id DESC).
type Reader interface {
	List(ctx context.Context, query Query) ([]Event, error)
}

var _ Reader = (*SQLSink)(nil)

// List returns matching audit events from gosaz_audit_events ordered newest first.
func (s *SQLSink) List(ctx context.Context, query Query) ([]Event, error) {
	if s == nil || s.database == nil || s.database.DB == nil {
		return nil, fmt.Errorf("audit database is nil")
	}

	limit := query.Limit
	if limit <= 0 {
		limit = defaultListLimit
	} else if limit > maxListLimit {
		limit = maxListLimit
	}

	var conditions []string
	var args []any

	models := normalizeQueryModels(query.Model, query.Models)
	if len(models) == 1 {
		args = append(args, models[0])
		conditions = append(conditions, fmt.Sprintf("lower(model) = $%d", len(args)))
	} else if len(models) > 1 {
		placeholders := make([]string, len(models))
		for i, model := range models {
			args = append(args, model)
			placeholders[i] = fmt.Sprintf("$%d", len(args))
		}
		conditions = append(conditions, "lower(model) IN ("+strings.Join(placeholders, ", ")+")")
	}

	if objectID := strings.TrimSpace(query.ObjectID); objectID != "" {
		args = append(args, objectID)
		conditions = append(conditions, fmt.Sprintf("object_id = $%d", len(args)))
	}

	if query.Outcome != "" {
		args = append(args, string(query.Outcome))
		conditions = append(conditions, fmt.Sprintf("outcome = $%d", len(args)))
	}

	var sqlBuilder strings.Builder
	sqlBuilder.WriteString(`SELECT id, occurred_at, actor_id, actor_kind, operation, model, object_id, object_repr, outcome, changes, correlation_id, source FROM gosaz_audit_events`)
	if len(conditions) > 0 {
		sqlBuilder.WriteString(" WHERE ")
		sqlBuilder.WriteString(strings.Join(conditions, " AND "))
	}
	args = append(args, limit)
	fmt.Fprintf(&sqlBuilder, " ORDER BY occurred_at DESC, id DESC LIMIT $%d", len(args))

	rows, err := s.database.QueryContext(ctx, s.database.RebindPlaceholders(sqlBuilder.String()), args...)
	if err != nil {
		return nil, fmt.Errorf("query audit events: %w", err)
	}
	defer rows.Close()

	events := make([]Event, 0)
	for rows.Next() {
		var (
			ev         Event
			model      sql.NullString
			objectID   sql.NullString
			objectRepr sql.NullString
			outcome    string
			changes    sql.NullString
		)
		if err := rows.Scan(
			&ev.ID,
			&ev.OccurredAt,
			&ev.ActorID,
			&ev.ActorKind,
			&ev.Operation,
			&model,
			&objectID,
			&objectRepr,
			&outcome,
			&changes,
			&ev.CorrelationID,
			&ev.Source,
		); err != nil {
			return nil, fmt.Errorf("scan audit event: %w", err)
		}
		ev.Model = model.String
		ev.ObjectID = objectID.String
		ev.ObjectRepr = objectRepr.String
		ev.Outcome = Outcome(outcome)
		ev.Changes = changes.String
		events = append(events, ev)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate audit events: %w", err)
	}
	return events, nil
}

func normalizeQueryModels(single string, many []string) []string {
	seen := make(map[string]struct{}, len(many)+1)
	out := make([]string, 0, len(many)+1)
	add := func(raw string) {
		trimmed := strings.ToLower(strings.TrimSpace(raw))
		if trimmed == "" {
			return
		}
		if _, exists := seen[trimmed]; exists {
			return
		}
		seen[trimmed] = struct{}{}
		out = append(out, trimmed)
	}
	add(single)
	for _, m := range many {
		add(m)
	}
	return out
}
