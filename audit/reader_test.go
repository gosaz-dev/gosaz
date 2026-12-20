package audit

import (
	"context"
	"testing"
	"time"

	gosazDB "github.com/gosaz-dev/gosaz/db"
	_ "github.com/mattn/go-sqlite3"
)

func TestSQLSinkListFiltersAndOrdersNewestFirst(t *testing.T) {
	ctx := context.Background()
	database, err := gosazDB.NewDBWithDriver("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	sink := NewSQLSink(database)
	if err := sink.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}

	base := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	fixtures := []Event{
		{OccurredAt: base.Add(1 * time.Minute), ActorID: "u1", ActorKind: "user", Operation: "orders.place", Model: "orders.Order", ObjectID: "10", ObjectRepr: "ORD-10", Outcome: OutcomeSuccess, Changes: `{"status":"pending"}`, CorrelationID: "req-1", Source: "commerce"},
		{OccurredAt: base.Add(2 * time.Minute), ActorID: "u2", ActorKind: "user", Operation: "orders.cancel", Model: "orders.Order", ObjectID: "10", Outcome: OutcomeDenied, CorrelationID: "req-2", Source: "commerce"},
		{OccurredAt: base.Add(3 * time.Minute), ActorID: "u1", ActorKind: "user", Operation: "payments.capture", Model: "payments.Payment", ObjectID: "55", Outcome: OutcomeSuccess, CorrelationID: "req-3", Source: "commerce"},
		{OccurredAt: base.Add(4 * time.Minute), ActorID: "sys", ActorKind: "system", Operation: "system.cleanup", Outcome: OutcomeSuccess, CorrelationID: "req-4", Source: "cron"},
		{OccurredAt: base.Add(5 * time.Minute), ActorID: "u1", ActorKind: "user", Operation: "orders.ship", Model: "Order", ObjectID: "10", ObjectRepr: "ORD-10", Outcome: OutcomeSuccess, Changes: `{"status":"shipped"}`, CorrelationID: "req-5", Source: "admin"},
	}
	for _, ev := range fixtures {
		if err := sink.Record(ctx, nil, ev); err != nil {
			t.Fatalf("Record(%s): %v", ev.Operation, err)
		}
	}

	// All successful events newest first (including nullable model/object_id/changes).
	allSuccess, err := sink.List(ctx, Query{Outcome: OutcomeSuccess})
	if err != nil {
		t.Fatalf("List(allSuccess): %v", err)
	}
	if len(allSuccess) != 4 {
		t.Fatalf("len(allSuccess) = %d, want 4", len(allSuccess))
	}
	if allSuccess[0].Operation != "orders.ship" || allSuccess[1].Operation != "system.cleanup" || allSuccess[2].Operation != "payments.capture" || allSuccess[3].Operation != "orders.place" {
		t.Fatalf("unexpected order: %+v", allSuccess)
	}
	if allSuccess[1].Model != "" || allSuccess[1].ObjectID != "" || allSuccess[1].Changes != "" {
		t.Fatalf("expected empty strings for NULL columns, got %+v", allSuccess[1])
	}

	// Filter by multiple case-insensitive model aliases + ObjectID + Outcome.
	orderEvents, err := sink.List(ctx, Query{
		Models:   []string{"order", "orders.order"},
		ObjectID: "10",
		Outcome:  OutcomeSuccess,
	})
	if err != nil {
		t.Fatalf("List(orderEvents): %v", err)
	}
	if len(orderEvents) != 2 {
		t.Fatalf("len(orderEvents) = %d, want 2", len(orderEvents))
	}
	if orderEvents[0].Operation != "orders.ship" || orderEvents[1].Operation != "orders.place" {
		t.Fatalf("unexpected orderEvents: %+v", orderEvents)
	}

	// Limit respected.
	limited, err := sink.List(ctx, Query{Outcome: OutcomeSuccess, Limit: 2})
	if err != nil {
		t.Fatalf("List(limited): %v", err)
	}
	if len(limited) != 2 || limited[0].Operation != "orders.ship" || limited[1].Operation != "system.cleanup" {
		t.Fatalf("unexpected limited: %+v", limited)
	}
}
