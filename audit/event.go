// Package audit writes durable, transaction-aware audit events to the
// gosaz_audit_events ledger in PostgreSQL or SQLite, with configurable
// failure policies and admin activity log integration.
//
// See https://gosaz-dev.github.io/gosaz/docs/audit-log for the guide.
package audit

import "time"

type Outcome string

const (
	OutcomeSuccess Outcome = "success"
	OutcomeDenied  Outcome = "denied"
	OutcomeFailed  Outcome = "failed"
)

// Event describes a security relevant or business significant operation.
type Event struct {
	ID            int64
	OccurredAt    time.Time
	ActorID       string
	ActorKind     string
	Operation     string
	Model         string
	ObjectID      string
	ObjectRepr    string
	Outcome       Outcome
	Changes       string
	CorrelationID string
	Source        string
}
