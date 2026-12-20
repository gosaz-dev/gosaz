package admin

import (
	"context"
	"errors"
	"sync/atomic"

	"github.com/gosaz-dev/gosaz/audit"
	auditmigrations "github.com/gosaz-dev/gosaz/audit/migrations"
	"github.com/gosaz-dev/gosaz/db"
)

// optionalSQLAuditReader reads gosaz_audit_events once the audit migration
// stream is present, returning an empty slice when audit migrations have not
// been applied while surfacing all real database errors.
type optionalSQLAuditReader struct {
	database *db.DB
	sink     *audit.SQLSink
	migrated atomic.Bool
}

func newOptionalSQLAuditReader(database *db.DB) *optionalSQLAuditReader {
	return &optionalSQLAuditReader{
		database: database,
		sink:     audit.NewSQLSink(database),
	}
}

func (r *optionalSQLAuditReader) List(ctx context.Context, query audit.Query) ([]audit.Event, error) {
	if !r.migrated.Load() {
		if err := auditmigrations.CheckMigrated(ctx, r.database); err != nil {
			if errors.Is(err, auditmigrations.ErrNotMigrated) {
				return []audit.Event{}, nil
			}
			return nil, err
		}
		r.migrated.Store(true)
	}
	return r.sink.List(ctx, query)
}
