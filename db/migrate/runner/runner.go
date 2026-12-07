package runner

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"slices"
	"sync/atomic"
	"time"

	"github.com/gosaz-dev/gosaz/db/migrate/sqlfile"
)

// Runner executes migrations from a source against one database.
type Runner struct {
	db     *sql.DB
	cfg    Config
	source Source
}

// Status reads the source and ledger without acquiring a migration lock.
func (r *Runner) Status(ctx context.Context) (result StatusResult, err error) {
	catalog, err := loadCatalog(r.source)
	if err != nil {
		return result, err
	}
	return r.readStatus(ctx, catalog)
}

func (r *Runner) readStatus(ctx context.Context, catalog []Migration) (result StatusResult, err error) {
	conn, err := r.db.Conn(ctx)
	if err != nil {
		return result, fmt.Errorf("pin migration status connection: %w", err)
	}
	defer func() { joinError(&err, closeConn(conn), "close migration status connection") }()
	l, _, err := r.ledgerFor(ctx, conn)
	if err != nil {
		return result, err
	}
	return readStatus(ctx, conn, l, catalog)
}

func readStatus(ctx context.Context, q DBTX, l ledger, catalog []Migration) (StatusResult, error) {
	exists, err := l.inspect(ctx, q)
	if err != nil {
		return StatusResult{}, err
	}
	var records []AppliedRecord
	if exists {
		records, err = l.records(ctx, q)
		if err != nil {
			return StatusResult{}, err
		}
	}
	return describeStatus(catalog, records, exists), nil
}

func describeStatus(catalog []Migration, records []AppliedRecord, exists bool) StatusResult {
	result := StatusResult{LedgerExists: exists, Applied: records}
	seen := make(map[uint64]bool, len(records))
	for _, record := range records {
		seen[record.Version] = true
		if record.Status == statusApplied {
			result.MaxAppliedVersion = max(result.MaxAppliedVersion, record.Version)
		} else {
			result.Dirty = true
		}
	}
	for _, m := range catalog {
		if !seen[m.Version] {
			result.Pending = append(result.Pending, m)
		}
	}
	return result
}

// Plan verifies applied versions and reports the pending migrations and policy diagnostics.
func (r *Runner) Plan(ctx context.Context) (PlanResult, error) {
	catalog, err := loadCatalog(r.source)
	if err != nil {
		return PlanResult{}, err
	}
	status, err := r.readStatus(ctx, catalog)
	if err != nil {
		return PlanResult{}, err
	}
	return r.planStatus(status, catalog)
}

func (r *Runner) planStatus(status StatusResult, catalog []Migration) (PlanResult, error) {
	return r.planStatusForTarget(status, catalog, math.MaxUint64)
}

func (r *Runner) planStatusForTarget(status StatusResult, catalog []Migration, target uint64) (PlanResult, error) {
	plan := PlanResult{StatusResult: status}
	if err := verifyApplied(status.Applied, catalog); err != nil {
		return plan, err
	}
	plan.OutOfOrder = outOfOrder(status)
	if len(plan.OutOfOrder) > 0 && !r.cfg.AllowOutOfOrder {
		return plan, fmt.Errorf("%w: pending versions %v are below applied version %d",
			ErrOutOfOrder, plan.OutOfOrder, status.MaxAppliedVersion)
	}
	for _, m := range status.Pending {
		if m.Version > target {
			break
		}
		if m.Destructive {
			if plan.Destructive == nil {
				plan.Destructive = make(map[uint64][]string)
			}
			plan.Destructive[m.Version] = append(plan.Destructive[m.Version], "go data migration marked destructive")
		}
		if r.cfg.DestructiveChecker == nil {
			continue
		}
		operations, err := r.cfg.DestructiveChecker(m.UpSQL)
		if err != nil {
			return plan, fmt.Errorf("check destructive operations for migration %d: %w", m.Version, err)
		}
		if len(operations) > 0 {
			if plan.Destructive == nil {
				plan.Destructive = make(map[uint64][]string)
			}
			plan.Destructive[m.Version] = append(plan.Destructive[m.Version], operations...)
		}
	}
	if len(plan.Destructive) > 0 && !r.cfg.AllowDestructive {
		return plan, fmt.Errorf("%w: pending migrations contain destructive operations %v", ErrDestructiveBlocked, plan.Destructive)
	}
	return plan, nil
}

func findMigration(catalog []Migration, version uint64) (Migration, bool) {
	index, found := slices.BinarySearchFunc(catalog, version, func(m Migration, version uint64) int {
		return cmp.Compare(m.Version, version)
	})
	if !found {
		return Migration{}, false
	}
	return catalog[index], true
}

func verifyApplied(records []AppliedRecord, catalog []Migration) error {
	for _, record := range records {
		if record.Status != statusApplied {
			return fmt.Errorf("%w: migration %d (%s) is %s. Inspect its progress and resolve it",
				ErrDirtyState, record.Version, record.Direction, record.Status)
		}
	}
	for _, record := range records {
		m, found := findMigration(catalog, record.Version)
		if !found {
			return fmt.Errorf("%w: applied version %d (%s)", ErrMigrationMissing, record.Version, record.Name)
		}
		if record.UpChecksum != m.UpChecksum {
			return fmt.Errorf("%w: version %d (%s), ledger %s, source %s",
				ErrChecksumMismatch, m.Version, m.Name, record.UpChecksum, m.UpChecksum)
		}
	}
	return nil
}

func outOfOrder(status StatusResult) []uint64 {
	var versions []uint64
	for _, m := range status.Pending {
		if m.Version < status.MaxAppliedVersion {
			versions = append(versions, m.Version)
		}
	}
	return versions
}

// CheckMigrated checks read-only startup readiness, allowing versions absent from the source.
func (r *Runner) CheckMigrated(ctx context.Context) error {
	status, err := r.Status(ctx)
	if err != nil {
		if errors.Is(err, ErrLegacyLedger) {
			return fmt.Errorf("%w: %w", ErrNotMigrated, err)
		}
		return err
	}
	if !status.LedgerExists {
		return fmt.Errorf("%w: migration ledger %q does not exist", ErrNotMigrated, r.cfg.Table)
	}
	if status.Dirty {
		return fmt.Errorf("%w: migration ledger contains incomplete migrations", ErrNotMigrated)
	}
	if len(status.Pending) > 0 {
		return fmt.Errorf("%w: source version %d is missing from the ledger", ErrNotMigrated, status.Pending[0].Version)
	}
	return nil
}

// Apply applies all pending migrations in version order.
func (r *Runner) Apply(ctx context.Context) error { return r.ApplyTo(ctx, math.MaxUint64) }

// ApplyTo applies pending migrations through the inclusive target version.
func (r *Runner) ApplyTo(ctx context.Context, target uint64) error {
	catalog, err := loadCatalog(r.source)
	if err != nil {
		return err
	}
	return r.withWriter(ctx, func(s *writerSession) error {
		status, steps, err := r.prepareApply(ctx, s.conn, s.ledger, catalog, target)
		if err != nil {
			return err
		}
		seq := lastSequence(status.Applied)
		required := make(map[uint64]bool, len(status.Applied))
		for _, record := range status.Applied {
			required[record.Version] = true
		}
		for _, step := range steps {
			if r.cfg.Driver == DriverSQLite {
				if err := r.applySQLite(ctx, s.conn, s.ledger, catalog, required, step); err != nil {
					return err
				}
				required[step.migration.Version] = true
				continue
			}
			seq, err = advanceSequence(seq)
			if err != nil {
				return err
			}
			if err := r.execute(ctx, s, step, seq); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *Runner) prepareApply(ctx context.Context, conn *sql.Conn, l ledger, catalog []Migration, target uint64) (StatusResult, []migrationStep, error) {
	var status StatusResult
	var steps []migrationStep
	err := r.transaction(ctx, conn, func(q DBTX) error {
		var err error
		status, err = readStatus(ctx, q, l, catalog)
		if err != nil {
			return err
		}
		plan, err := r.planStatusForTarget(status, catalog, target)
		if err != nil {
			return err
		}
		for _, m := range plan.Pending {
			if m.Version > target {
				break
			}
			step, err := r.prepareStep(m, directionUp)
			if err != nil {
				return err
			}
			steps = append(steps, step)
		}
		if !status.LedgerExists {
			return l.create(ctx, q)
		}
		return l.ensureMeta(ctx, q)
	})
	return status, steps, err
}

func (r *Runner) applySQLite(ctx context.Context, conn *sql.Conn, l ledger, catalog []Migration, required map[uint64]bool, step migrationStep) error {
	return r.sqliteMigrationTransaction(ctx, conn, func(q DBTX) error {
		records, err := l.records(ctx, q)
		if err != nil {
			return err
		}
		if err := verifyApplied(records, catalog); err != nil {
			return err
		}
		seen := make(map[uint64]bool, len(records))
		for _, record := range records {
			seen[record.Version] = true
		}
		for version := range required {
			if !seen[version] {
				return fmt.Errorf("migration %d was rolled back concurrently. Retry apply", version)
			}
		}
		if !r.cfg.AllowOutOfOrder {
			versions := outOfOrder(describeStatus(catalog, records, true))
			if len(versions) > 0 {
				return fmt.Errorf("%w: pending versions %v after concurrent apply", ErrOutOfOrder, versions)
			}
		}
		if seen[step.migration.Version] {
			return nil
		}
		seq, err := advanceSequence(lastSequence(records))
		if err != nil {
			return err
		}
		return step.runInTransaction(ctx, r, q, l, seq)
	})
}

func lastSequence(records []AppliedRecord) int64 {
	if len(records) == 0 {
		return 0
	}
	return records[0].AppliedSeq
}

func advanceSequence(seq int64) (int64, error) {
	if seq == math.MaxInt64 {
		return 0, errors.New("migration application sequence exhausted")
	}
	return seq + 1, nil
}

// Rollback reverts steps migrations in reverse application order.
func (r *Runner) Rollback(ctx context.Context, steps int) error {
	if steps <= 0 {
		return fmt.Errorf("rollback steps must be positive, got %d", steps)
	}
	return r.rollback(ctx, func(records []AppliedRecord) ([]AppliedRecord, error) {
		if steps > len(records) {
			return nil, fmt.Errorf("cannot roll back %d migrations: only %d applied", steps, len(records))
		}
		return records[:steps], nil
	})
}

// RollbackTo reverts applied versions above target in reverse application order.
// Target zero reverts every applied migration.
func (r *Runner) RollbackTo(ctx context.Context, target uint64) error {
	return r.rollback(ctx, func(records []AppliedRecord) ([]AppliedRecord, error) {
		var selected []AppliedRecord
		found := target == 0
		for _, record := range records {
			found = found || record.Version == target
			if record.Version > target {
				selected = append(selected, record)
			}
		}
		if !found {
			return nil, fmt.Errorf("rollback target version %d is not applied", target)
		}
		return selected, nil
	})
}

func (r *Runner) rollback(ctx context.Context, selectRecords func([]AppliedRecord) ([]AppliedRecord, error)) error {
	catalog, err := loadCatalog(r.source)
	if err != nil {
		return err
	}
	return r.withWriter(ctx, func(s *writerSession) error {
		status, err := readStatus(ctx, s.conn, s.ledger, catalog)
		if err != nil {
			return err
		}
		if err := verifyApplied(status.Applied, catalog); err != nil {
			return err
		}
		selected, err := selectRecords(status.Applied)
		if err != nil {
			return err
		}
		steps := make([]migrationStep, 0, len(selected))
		for _, record := range selected {
			m, _ := findMigration(catalog, record.Version) // Verified above.
			step, err := r.prepareStep(m, directionDown)
			if err != nil {
				return err
			}
			steps = append(steps, step)
		}
		expected := status.Applied
		for _, step := range steps {
			if r.cfg.Driver == DriverSQLite {
				if err := r.rollbackSQLite(ctx, s.conn, s.ledger, expected, step); err != nil {
					return err
				}
				expected = slices.DeleteFunc(expected, func(record AppliedRecord) bool {
					return record.Version == step.migration.Version
				})
			} else if err := r.execute(ctx, s, step, 0); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *Runner) rollbackSQLite(ctx context.Context, conn *sql.Conn, l ledger, expected []AppliedRecord, step migrationStep) error {
	return r.sqliteMigrationTransaction(ctx, conn, func(q DBTX) error {
		records, err := l.records(ctx, q)
		if err != nil {
			return err
		}
		if !slices.Equal(expected, records) {
			return errors.New("migration ledger changed concurrently. Retry rollback")
		}
		return step.runInTransaction(ctx, r, q, l, 0)
	})
}

// Resolve records an operator's resolution of a running or failed migration.
func (r *Runner) Resolve(ctx context.Context, version uint64, action ResolveAction) error {
	if action != ResolveMarkApplied && action != ResolveDeleteFailed {
		return fmt.Errorf("invalid migration recovery action %q", action)
	}
	if version == 0 || version > math.MaxInt64 {
		return fmt.Errorf("invalid migration recovery version %d", version)
	}
	return r.withWriter(ctx, func(s *writerSession) error {
		return r.transaction(ctx, s.conn, func(q DBTX) error {
			exists, err := s.ledger.inspect(ctx, q)
			if err != nil {
				return err
			}
			if !exists {
				return fmt.Errorf("%w: no ledger for recovery", ErrNotMigrated)
			}
			if err := s.ledger.resolve(ctx, q, version, action); err != nil {
				return fmt.Errorf("resolve migration %d: %w", version, err)
			}
			return nil
		})
	})
}

type restrictedDBTX struct{ q DBTX }

func (r restrictedDBTX) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return r.q.ExecContext(ctx, query, args...)
}

func (r restrictedDBTX) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return r.q.QueryContext(ctx, query, args...)
}

func (r restrictedDBTX) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return r.q.QueryRowContext(ctx, query, args...)
}

type postgresBatchHandle struct {
	runner *Runner
	conn   *sql.Conn
}

func (h postgresBatchHandle) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return h.conn.ExecContext(ctx, query, args...)
}

func (h postgresBatchHandle) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return h.conn.QueryContext(ctx, query, args...)
}

func (h postgresBatchHandle) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return h.conn.QueryRowContext(ctx, query, args...)
}

func (h postgresBatchHandle) InTx(ctx context.Context, fn func(DBTX) error) error {
	return h.runner.transaction(ctx, h.conn, func(q DBTX) error {
		return fn(restrictedDBTX{q: q})
	})
}

type sqliteSavepointBatchHandle struct {
	q   DBTX
	seq atomic.Int64
}

func (h *sqliteSavepointBatchHandle) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return h.q.ExecContext(ctx, query, args...)
}

func (h *sqliteSavepointBatchHandle) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	return h.q.QueryContext(ctx, query, args...)
}

func (h *sqliteSavepointBatchHandle) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return h.q.QueryRowContext(ctx, query, args...)
}

func (h *sqliteSavepointBatchHandle) InTx(ctx context.Context, fn func(DBTX) error) error {
	sp := fmt.Sprintf("gosaz_batch_%d", h.seq.Add(1))
	if _, err := h.q.ExecContext(ctx, "SAVEPOINT "+sp); err != nil {
		return err
	}
	if err := fn(restrictedDBTX{q: h.q}); err != nil {
		cleanup, cancel := cleanupContext(ctx)
		defer cancel()
		_, _ = h.q.ExecContext(cleanup, "ROLLBACK TO SAVEPOINT "+sp)
		_, _ = h.q.ExecContext(cleanup, "RELEASE SAVEPOINT "+sp)
		return err
	}
	_, err := h.q.ExecContext(ctx, "RELEASE SAVEPOINT "+sp)
	return err
}

type migrationStep struct {
	migration     Migration
	direction     string
	sql           []string
	callback      func(context.Context, DBTX) error
	batchCallback func(context.Context, BatchHandle) error
}

func (r *Runner) prepareStep(m Migration, direction string) (migrationStep, error) {
	step, err := r.buildStep(m, direction)
	if err != nil {
		return step, fmt.Errorf("migration %d (%s) %s: %w", m.Version, m.Name, direction, err)
	}
	return step, nil
}

func (r *Runner) buildStep(m Migration, direction string) (migrationStep, error) {
	step := migrationStep{
		migration:     m,
		direction:     direction,
		callback:      m.UpFunc,
		batchCallback: m.UpBatchFunc,
	}
	sqlText := m.UpSQL
	if direction == directionDown {
		step.callback = m.DownFunc
		step.batchCallback = m.DownBatchFunc
		sqlText = m.DownSQL
	}
	isGoBatch := step.batchCallback != nil
	if m.TxMode == sqlfile.TxModeNone && r.cfg.Driver == DriverSQLite && !isGoBatch {
		return step, errors.New("SQLite does not support -- gosaz:txmode none")
	}
	if step.callback != nil || step.batchCallback != nil {
		return step, nil
	}
	statements, err := sqlfile.SplitStatements(sqlText)
	if err != nil {
		return step, err
	}
	if direction == directionDown && len(statements) == 0 {
		return step, ErrForwardOnly
	}
	if _, found := sqlfile.ContainsTxControl(statements); found {
		if m.TxMode == sqlfile.TxModeFile {
			return step, errors.New("explicit transaction control is incompatible with file mode. Remove it and use -- gosaz:txmode none for statements that must run outside a transaction")
		}
		return step, errors.New("explicit transaction control is incompatible with statement-by-statement execution")
	}
	if m.TxMode == sqlfile.TxModeFile {
		if _, found := sqlfile.ContainsNonTxDDL(statements); found {
			return step, errors.New("SQL requires execution outside a transaction. Use -- gosaz:txmode none")
		}
	}
	step.sql = statements
	return step, nil
}

func (s migrationStep) total() int {
	if s.callback != nil || s.batchCallback != nil {
		return 1
	}
	return len(s.sql)
}

func (s migrationStep) run(ctx context.Context, r *Runner, q DBTX, progress func(int) error) error {
	for i := 0; i < s.total(); i++ {
		var err error
		switch {
		case s.callback != nil:
			err = s.callback(ctx, restrictedDBTX{q: q})
		case s.batchCallback != nil:
			if r.cfg.Driver == DriverSQLite {
				err = s.batchCallback(ctx, &sqliteSavepointBatchHandle{q: q})
			} else {
				conn, ok := q.(*sql.Conn)
				if !ok {
					return errors.New("batch migration requires a pinned PostgreSQL connection")
				}
				err = s.batchCallback(ctx, postgresBatchHandle{runner: r, conn: conn})
			}
		default:
			_, err = q.ExecContext(ctx, s.sql[i])
		}
		if err != nil {
			return fmt.Errorf("migration %d (%s) %s statement %d: %w",
				s.migration.Version, s.migration.Name, s.direction, i+1, err)
		}
		if progress != nil {
			if err := progress(i + 1); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s migrationStep) runInTransaction(ctx context.Context, r *Runner, q DBTX, l ledger, seq int64) error {
	start := time.Now()
	if err := s.run(ctx, r, q, nil); err != nil {
		return err
	}
	if s.direction == directionDown {
		return l.delete(ctx, q, s.migration.Version, " AND status = 'applied'")
	}
	return l.insert(ctx, q, s.migration, seq, statusApplied, s.total(), s.total(), time.Since(start).Milliseconds())
}

func (r *Runner) execute(ctx context.Context, s *writerSession, step migrationStep, seq int64) error {
	if step.migration.TxMode == sqlfile.TxModeFile {
		return r.transaction(ctx, s.conn, func(q DBTX) error {
			return step.runInTransaction(ctx, r, q, s.ledger, seq)
		})
	}
	if step.batchCallback != nil {
		s.discardOnClose = true
	}
	return r.withPostgresTimeouts(ctx, s.conn, func() error {
		return step.runWithoutTransaction(ctx, r, s.conn, s.ledger, seq)
	})
}

func (s migrationStep) runWithoutTransaction(ctx context.Context, r *Runner, conn *sql.Conn, l ledger, seq int64) (err error) {
	version := s.migration.Version
	if s.direction == directionUp {
		err = l.insert(ctx, conn, s.migration, seq, statusRunning, 0, s.total(), 0)
	} else {
		err = l.startDown(ctx, conn, version, s.total())
	}
	if err != nil {
		return err
	}
	start := time.Now()
	executed := false
	defer func() {
		if err != nil && !executed {
			cleanup, cancel := cleanupContext(ctx)
			defer cancel()
			if s.batchCallback != nil {
				// Clear any aborted transaction left by a batch callback before writing failure state.
				_, _ = conn.ExecContext(cleanup, "ROLLBACK")
			}
			joinError(&err, l.fail(cleanup, conn, version, err, time.Since(start).Milliseconds()), "record incomplete migration")
		}
	}()
	if err := s.run(ctx, r, conn, func(applied int) error {
		return l.progress(ctx, conn, version, applied)
	}); err != nil {
		return err
	}
	executed = true
	if s.direction == directionDown {
		return l.delete(ctx, conn, version, " AND status = 'running'")
	}
	return l.finishUp(ctx, conn, version, time.Since(start).Milliseconds())
}
