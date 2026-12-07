package runner

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gosaz-dev/gosaz/db/migrate/sqlfile"
	_ "github.com/mattn/go-sqlite3"
)

func sqliteDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", path)
	must(t, err)
	t.Cleanup(func() { must(t, db.Close()) })
	return db
}

func newRunner(t *testing.T, db *sql.DB, cfg Config, source Source) *Runner {
	t.Helper()
	r, err := New(db, cfg, source)
	must(t, err)
	return r
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func wantError(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("got %v, want %v", err, want)
	}
}

func execSQL(t *testing.T, db *sql.DB, query string) {
	t.Helper()
	_, err := db.ExecContext(t.Context(), query)
	must(t, err)
}

func count(t *testing.T, db *sql.DB, query string) int {
	t.Helper()
	var n int
	must(t, db.QueryRowContext(t.Context(), query).Scan(&n))
	return n
}

func TestSQLiteTransactionalFailure(t *testing.T) {
	db := sqliteDB(t, filepath.Join(t.TempDir(), "migrations.db"))
	r := newRunner(t, db, Config{Driver: "sqlite"}, SliceSource([]Migration{{
		Version: 1, UpSQL: "CREATE TABLE widgets(id); INSERT INTO missing VALUES (1);",
	}}))
	if err := r.Apply(t.Context()); err == nil {
		t.Fatal("expected SQL execution error")
	}
	if got := count(t, db, "SELECT count(*) FROM gosaz_migrations"); got != 0 {
		t.Fatalf("ledger rows = %d, want 0", got)
	}
	if got := count(t, db, "SELECT count(*) FROM sqlite_master WHERE name='widgets'"); got != 0 {
		t.Fatal("failed migration left its table behind")
	}
}

func TestSQLiteCompetingWriters(t *testing.T) {
	path := filepath.Join(t.TempDir(), "migrations.db")
	testCompetingWriters(t, sqliteDB(t, path), sqliteDB(t, path), Config{Driver: "sqlite3"})
}

func TestSQLiteFreshDefaultLedger(t *testing.T) {
	db := sqliteDB(t, filepath.Join(t.TempDir(), "migrations.db"))
	must(t, newRunner(t, db, Config{Driver: DriverSQLite}, SliceSource([]Migration{{Version: 1, UpSQL: "SELECT 1;"}})).Apply(t.Context()))
	if count(t, db, "SELECT count(*) FROM sqlite_master WHERE name='gosaz_migrations'") != 1 {
		t.Fatal("fresh apply did not create gosaz_migrations")
	}
}

func testCompetingWriters(t *testing.T, first, second *sql.DB, cfg Config) {
	t.Helper()
	ctx := t.Context()
	entered, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	source := SliceSource([]Migration{NewGoMigration(1, "competing_writers", func(ctx context.Context, tx DBTX) error {
		if calls.Add(1) != 1 {
			return errors.New("migration executed twice")
		}
		close(entered)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-release:
		}
		_, err := tx.ExecContext(ctx, "CREATE TABLE widgets(id INTEGER)")
		return err
	})})
	r1 := newRunner(t, first, cfg, source)
	r2 := newRunner(t, second, cfg, source)
	cfg.LockWait = 100 * time.Millisecond
	blocked := newRunner(t, second, cfg, source)
	done, competing := make(chan error, 1), make(chan error, 1)
	go func() { done <- r1.Apply(ctx) }()
	select {
	case <-entered:
	case err := <-done:
		t.Fatalf("first writer exited before executing the migration: %v", err)
	}
	go func() { competing <- blocked.Apply(ctx) }()
	wantError(t, <-competing, context.DeadlineExceeded)
	go func() { competing <- r2.Apply(ctx) }()
	close(release)
	must(t, <-done)
	must(t, <-competing)
	if got := calls.Load(); got != 1 {
		t.Fatalf("migration executed %d times", got)
	}
}

func TestSQLiteOutOfOrderAndRollbackSequence(t *testing.T) {
	db := sqliteDB(t, filepath.Join(t.TempDir(), "migrations.db"))
	cfg := Config{Driver: "sqlite3"}
	m1 := Migration{Version: 1, UpSQL: "CREATE TABLE one(id)"}
	m2 := Migration{Version: 2, UpSQL: "CREATE TABLE two(id)", DownSQL: "DROP TABLE two"}
	m3 := Migration{Version: 3, UpSQL: "CREATE TABLE three(id)"}
	must(t, newRunner(t, db, cfg, SliceSource([]Migration{m1, m2, m3})).ApplyTo(t.Context(), 1))
	must(t, newRunner(t, db, cfg, SliceSource([]Migration{m1, m3})).Apply(t.Context()))
	source := SliceSource([]Migration{m3, m2, m1})
	strict := newRunner(t, db, cfg, source)
	plan, err := strict.Plan(t.Context())
	wantError(t, err, ErrOutOfOrder)
	if !reflect.DeepEqual(plan.OutOfOrder, []uint64{2}) {
		t.Fatalf("out-of-order versions = %v", plan.OutOfOrder)
	}
	wantError(t, strict.Apply(t.Context()), ErrOutOfOrder)
	cfg.AllowOutOfOrder = true
	permissive := newRunner(t, db, cfg, source)
	must(t, permissive.Apply(t.Context()))
	status, err := permissive.Status(t.Context())
	must(t, err)
	if len(status.Applied) != 3 || status.Applied[0].Version != 2 || status.Applied[0].AppliedSeq != 3 {
		t.Fatalf("unexpected ledger order: %+v", status.Applied)
	}
	must(t, permissive.Rollback(t.Context(), 1))
	if count(t, db, "SELECT count(*) FROM sqlite_master WHERE name IN ('one', 'three')") != 2 ||
		count(t, db, "SELECT count(*) FROM sqlite_master WHERE name = 'two'") != 0 {
		t.Fatal("rollback did not undo only version 2")
	}
}

func TestLateDownAndForwardOnlyPreflight(t *testing.T) {
	db := sqliteDB(t, filepath.Join(t.TempDir(), "migrations.db"))
	cfg := Config{Driver: "sqlite"}
	files := fstest.MapFS{
		"1_base.sql": {Data: []byte("CREATE TABLE base(id);")},
		"2_next.sql": {Data: []byte("CREATE TABLE next(id);\n-- gosaz:down\nDROP TABLE next;")},
	}
	r := newRunner(t, db, cfg, FSSource(files, "."))
	must(t, r.Apply(t.Context()))
	wantError(t, r.RollbackTo(t.Context(), 0), ErrForwardOnly)
	if count(t, db, "SELECT count(*) FROM next") != 0 || count(t, db, "SELECT count(*) FROM gosaz_migrations") != 2 {
		t.Fatal("forward-only preflight changed the database")
	}
	files["1_base.sql"].Data = []byte("CREATE TABLE base(id);\n-- gosaz:down\nDROP TABLE base;")
	_, err := r.Plan(t.Context())
	must(t, err)
	must(t, r.RollbackTo(t.Context(), 0))
	if got := count(t, db, "SELECT count(*) FROM gosaz_migrations"); got != 0 {
		t.Fatalf("ledger rows = %d, want 0", got)
	}
}

func TestRejectedMigrationSQL(t *testing.T) {
	for _, tc := range []struct {
		name, sql, message string
		mode               sqlfile.TxMode
	}{
		{"none", "SELECT 1", "SQLite", sqlfile.TxModeNone},
		{"begin", "BEGIN; SELECT 1; COMMIT;", "gosaz:txmode none", sqlfile.TxModeFile},
		{"concurrent index", "CREATE INDEX CONCURRENTLY ix ON widgets(id)", "gosaz:txmode none", sqlfile.TxModeFile},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := sqliteDB(t, filepath.Join(t.TempDir(), "migrations.db"))
			r := newRunner(t, db, Config{Driver: "sqlite"}, SliceSource([]Migration{{
				Version: 1, UpSQL: tc.sql, TxMode: tc.mode,
			}}))
			if err := r.Apply(t.Context()); err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("got %v, want error containing %q", err, tc.message)
			}
		})
	}
}

func TestLegacyLedger(t *testing.T) {
	for _, legacy := range []string{"schema_migrations", "gosaz_migration_checksums", "gosaz_framework_migrations"} {
		t.Run(legacy, func(t *testing.T) {
			db := sqliteDB(t, filepath.Join(t.TempDir(), "migrations.db"))
			execSQL(t, db, "CREATE TABLE "+legacy+"(version INTEGER, dirty INTEGER)")
			cfg := Config{Driver: "sqlite"}
			if legacy == "gosaz_framework_migrations" {
				cfg.Table = legacy
			}
			r := newRunner(t, db, cfg, SliceSource(nil))
			wantError(t, r.Apply(t.Context()), ErrLegacyLedger)
			if got := count(t, db, "SELECT count(*) FROM sqlite_master WHERE type='table'"); got != 1 {
				t.Fatalf("table count = %d, want 1", got)
			}
		})
	}
}

func TestReadOnlyReadiness(t *testing.T) {
	path := filepath.Join(t.TempDir(), "migrations.db")
	db := sqliteDB(t, path)
	execSQL(t, db, "CREATE TABLE app(id)")
	cfg := Config{Driver: "sqlite"}
	ro := sqliteDB(t, "file:"+path+"?mode=ro")
	m1 := Migration{Version: 1, UpSQL: "SELECT 1"}
	m2 := Migration{Version: 2, UpSQL: "SELECT 2"}
	r := newRunner(t, ro, cfg, SliceSource([]Migration{m1}))
	wantError(t, r.CheckMigrated(t.Context()), ErrNotMigrated)
	if got := count(t, db, "SELECT count(*) FROM sqlite_master WHERE name='gosaz_migrations'"); got != 0 {
		t.Fatal("readiness created the ledger")
	}
	must(t, newRunner(t, db, cfg, SliceSource([]Migration{m1, m2})).Apply(t.Context()))
	must(t, r.CheckMigrated(t.Context()))
	wantError(t, newRunner(t, ro, cfg, SliceSource([]Migration{{Version: 4}})).CheckMigrated(t.Context()), ErrNotMigrated)
	execSQL(t, db, "UPDATE gosaz_migrations SET status='failed' WHERE version=2")
	wantError(t, r.CheckMigrated(t.Context()), ErrNotMigrated)
}

func TestPlanChecksCatalogOnceAndReportsPolicyErrors(t *testing.T) {
	db := sqliteDB(t, filepath.Join(t.TempDir(), "migrations.db"))
	ctx := t.Context()
	cfg := Config{Driver: "sqlite"}
	m4 := Migration{Version: 4, UpSQL: "SELECT 4"}
	must(t, newRunner(t, db, cfg, SliceSource([]Migration{m4})).Apply(ctx))
	var loads, checked int
	source := loadFunc(func() ([]Migration, error) {
		loads++
		return []Migration{m4, {Version: 1, UpSQL: "DROP TABLE a"}, {Version: 3, UpSQL: "DROP TABLE b"}}, nil
	})
	cfg.DestructiveChecker = func(upSQL string) ([]string, error) {
		checked++
		return []string{upSQL}, nil
	}
	plan, err := newRunner(t, db, cfg, source).Plan(ctx)
	wantError(t, err, ErrOutOfOrder)
	if !reflect.DeepEqual(plan.OutOfOrder, []uint64{1, 3}) || loads != 1 {
		t.Fatalf("out-of-order versions = %v, source loads = %d", plan.OutOfOrder, loads)
	}
	cfg.AllowOutOfOrder = true
	plan, err = newRunner(t, db, cfg, source).Plan(ctx)
	wantError(t, err, ErrDestructiveBlocked)
	if len(plan.Destructive) != 2 || loads != 2 || checked != 2 {
		t.Fatalf("destructive operations = %v, source loads = %d, checker calls = %d", plan.Destructive, loads, checked)
	}
	cfg.AllowDestructive = true
	_, err = newRunner(t, db, cfg, source).Plan(ctx)
	must(t, err)
}

func TestPlanRejectsMissingAndChangedUp(t *testing.T) {
	db := sqliteDB(t, filepath.Join(t.TempDir(), "migrations.db"))
	cfg := Config{Driver: "sqlite"}
	ctx := t.Context()
	version := Migration{Version: 1, UpSQL: "SELECT 1"}
	must(t, newRunner(t, db, cfg, SliceSource([]Migration{version})).Apply(ctx))
	_, err := newRunner(t, db, cfg, SliceSource(nil)).Plan(ctx)
	wantError(t, err, ErrMigrationMissing)
	version.UpSQL = "SELECT 2"
	r := newRunner(t, db, cfg, SliceSource([]Migration{version}))
	_, err = r.Plan(ctx)
	wantError(t, err, ErrChecksumMismatch)
	wantError(t, r.Apply(ctx), ErrChecksumMismatch)
}

func TestApplyPropagatesSourceAndCheckerErrors(t *testing.T) {
	db := sqliteDB(t, filepath.Join(t.TempDir(), "migrations.db"))
	cfg := Config{Driver: "sqlite", AllowDestructive: true}
	ctx := t.Context()
	sourceErr := errors.New("source error")
	source := loadFunc(func() ([]Migration, error) { return nil, sourceErr })
	wantError(t, newRunner(t, db, cfg, source).Apply(ctx), sourceErr)
	checkErr := errors.New("checker error")
	cfg.DestructiveChecker = func(string) ([]string, error) { return nil, checkErr }
	r := newRunner(t, db, cfg, SliceSource([]Migration{{Version: 1, UpSQL: "SELECT 1"}}))
	wantError(t, r.Apply(ctx), checkErr)
	if count(t, db, "SELECT count(*) FROM sqlite_master WHERE name='gosaz_migrations'") != 0 {
		t.Fatal("source or checker failure created the ledger")
	}
}

func TestSQLiteDownFailurePreservesAppliedMigration(t *testing.T) {
	db := sqliteDB(t, filepath.Join(t.TempDir(), "migrations.db"))
	r := newRunner(t, db, Config{Driver: "sqlite", Table: "9_Custom"}, SliceSource([]Migration{{
		Version: 1,
		UpSQL:   "CREATE TABLE widgets(id);",
		DownSQL: "DROP TABLE widgets; DELETE FROM missing;",
	}}))
	ctx := t.Context()
	must(t, r.Apply(ctx))
	if err := r.Rollback(ctx, 1); err == nil {
		t.Fatal("expected SQL execution error")
	}
	must(t, r.CheckMigrated(ctx))
	if count(t, db, "SELECT count(*) FROM widgets") != 0 {
		t.Fatal("unexpected widgets rows")
	}
	if _, err := New(db, Config{Driver: "sqlite", Table: "invalid table"}, SliceSource(nil)); err == nil {
		t.Fatal("expected unsafe ledger name to be rejected")
	}
}

func TestLedgerFormatVersionAndSharedSchemaMigrations(t *testing.T) {
	db := sqliteDB(t, filepath.Join(t.TempDir(), "migrations.db"))
	// A non-golang-migrate schema_migrations table (no dirty column) must not block Gosaz.
	execSQL(t, db, "CREATE TABLE schema_migrations(version TEXT PRIMARY KEY)")
	r := newRunner(t, db, Config{Driver: "sqlite"}, SliceSource([]Migration{{Version: 1, UpSQL: "CREATE TABLE widgets(id);"}}))
	must(t, r.Apply(t.Context()))

	var ver string
	must(t, db.QueryRowContext(t.Context(), "SELECT value FROM gosaz_migrations_meta WHERE key = 'format_version'").Scan(&ver))
	if ver != "1" {
		t.Fatalf("format_version = %q, want 1", ver)
	}

	execSQL(t, db, "UPDATE gosaz_migrations_meta SET value = '99' WHERE key = 'format_version'")
	if err := r.Apply(t.Context()); err == nil || !strings.Contains(err.Error(), "newer than this binary supports") {
		t.Fatalf("expected newer format_version error, got %v", err)
	}
}

func sqliteFKDB(t *testing.T, name string) *sql.DB {
	t.Helper()
	db := sqliteDB(t, filepath.Join(t.TempDir(), name)+"?_foreign_keys=1")
	db.SetMaxOpenConns(1)
	if got := count(t, db, "PRAGMA foreign_keys"); got != 1 {
		t.Fatalf("PRAGMA foreign_keys = %d, want 1", got)
	}
	return db
}

func TestSQLiteMigrationRollbackParentChildWithRows(t *testing.T) {
	ctx := t.Context()
	db := sqliteFKDB(t, "rollback_fk.db")

	m1 := Migration{
		Version: 1,
		Name:    "parent_child",
		UpSQL: `
			CREATE TABLE parents (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				name TEXT NOT NULL
			);
			CREATE TABLE children (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				parent_id INTEGER NOT NULL REFERENCES parents(id) ON DELETE RESTRICT
			);
		`,
		// Intentionally drops parent before child to verify PRAGMA foreign_keys=OFF
		// before BEGIN IMMEDIATE allows rolling back populated parent+child tables.
		DownSQL: `
			DROP TABLE parents;
			DROP TABLE children;
		`,
		HasDown: true,
	}

	r := newRunner(t, db, Config{Driver: DriverSQLite}, SliceSource([]Migration{m1}))
	must(t, r.Apply(ctx))

	execSQL(t, db, "INSERT INTO parents (id, name) VALUES (1, 'p1')")
	execSQL(t, db, "INSERT INTO children (id, parent_id) VALUES (10, 1)")

	must(t, r.Rollback(ctx, 1))

	if got := count(t, db, "SELECT count(*) FROM sqlite_master WHERE type='table' AND name IN ('parents', 'children')"); got != 0 {
		t.Fatalf("remaining parent/child tables = %d, want 0", got)
	}
	if got := count(t, db, "SELECT count(*) FROM gosaz_migrations"); got != 0 {
		t.Fatalf("ledger rows = %d, want 0", got)
	}
	if got := count(t, db, "PRAGMA foreign_keys"); got != 1 {
		t.Fatalf("PRAGMA foreign_keys after rollback = %d, want 1", got)
	}
}

func TestSQLiteMigrationRebuildParentPreservesCascadeChildren(t *testing.T) {
	ctx := t.Context()
	db := sqliteFKDB(t, "rebuild_cascade.db")

	m1 := Migration{
		Version: 1,
		Name:    "init",
		UpSQL: `
			CREATE TABLE parents (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				name TEXT NOT NULL
			);
			CREATE TABLE children (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				parent_id INTEGER NOT NULL REFERENCES parents(id) ON DELETE CASCADE,
				label TEXT NOT NULL
			);
		`,
	}
	m2 := Migration{
		Version: 2,
		Name:    "rebuild_parents",
		UpSQL: `
			CREATE TABLE parents_new (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				name TEXT NOT NULL CHECK (length(name) > 0)
			);
			INSERT INTO parents_new (id, name) SELECT id, name FROM parents;
			DROP TABLE parents;
			ALTER TABLE parents_new RENAME TO parents;
		`,
	}

	cfg := Config{Driver: DriverSQLite, AllowDestructive: true}
	must(t, newRunner(t, db, cfg, SliceSource([]Migration{m1})).Apply(ctx))

	execSQL(t, db, "INSERT INTO parents (id, name) VALUES (1, 'ann'), (2, 'bob')")
	execSQL(t, db, "INSERT INTO children (parent_id, label) VALUES (1, 'c1'), (1, 'c2'), (2, 'c3')")

	must(t, newRunner(t, db, cfg, SliceSource([]Migration{m1, m2})).Apply(ctx))

	if got := count(t, db, "SELECT count(*) FROM children"); got != 3 {
		t.Fatalf("child rows after parent rebuild = %d, want 3 (must not cascade-delete)", got)
	}
	if got := count(t, db, "PRAGMA foreign_keys"); got != 1 {
		t.Fatalf("PRAGMA foreign_keys after rebuild = %d, want 1", got)
	}
	// Verify the rebuilt constraint and restored FK enforcement both work.
	if _, err := db.ExecContext(ctx, "INSERT INTO parents (name) VALUES ('')"); err == nil {
		t.Fatal("expected CHECK constraint error on empty parent name")
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO children (parent_id, label) VALUES (999, 'orphan')"); err == nil {
		t.Fatal("expected foreign key error on orphan insert after migration")
	}
	execSQL(t, db, "DELETE FROM parents WHERE id = 1")
	if got := count(t, db, "SELECT count(*) FROM children"); got != 1 {
		t.Fatalf("child rows after normal parent delete = %d, want 1", got)
	}
}

func TestSQLiteMigrationDanglingForeignKeyFailsCheck(t *testing.T) {
	cases := []struct {
		name      string
		upSQL     string
		wantCount int
	}{
		{
			name:      "dangling child insert",
			upSQL:     "INSERT INTO children (parent_id) VALUES (999);",
			wantCount: 1,
		},
		{
			name:      "parent deleted leaving orphan child",
			upSQL:     "DELETE FROM parents WHERE id = 1;",
			wantCount: 1,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			db := sqliteFKDB(t, "dangling_fk.db")

			m1 := Migration{
				Version: 1,
				Name:    "init",
				UpSQL: `
					CREATE TABLE parents (
						id INTEGER PRIMARY KEY AUTOINCREMENT,
						name TEXT NOT NULL
					);
					CREATE TABLE children (
						id INTEGER PRIMARY KEY AUTOINCREMENT,
						parent_id INTEGER NOT NULL REFERENCES parents(id)
					);
				`,
			}
			m2 := Migration{
				Version: 2,
				Name:    "break_fk",
				UpSQL:   tc.upSQL,
			}

			cfg := Config{Driver: DriverSQLite, AllowDestructive: true}
			must(t, newRunner(t, db, cfg, SliceSource([]Migration{m1})).Apply(ctx))
			execSQL(t, db, "INSERT INTO parents (id, name) VALUES (1, 'p1')")
			execSQL(t, db, "INSERT INTO children (id, parent_id) VALUES (10, 1)")

			err := newRunner(t, db, cfg, SliceSource([]Migration{m1, m2})).Apply(ctx)
			wantError(t, err, ErrForeignKeyViolation)
			for _, wantSubstr := range []string{"foreign_key_check", "children", "parents"} {
				if !strings.Contains(err.Error(), wantSubstr) {
					t.Fatalf("error %q missing %q", err.Error(), wantSubstr)
				}
			}

			// Migration must have been rolled back completely.
			if got := count(t, db, "SELECT count(*) FROM parents"); got != 1 {
				t.Fatalf("parents count after failed migration = %d, want 1", got)
			}
			if got := count(t, db, "SELECT count(*) FROM children"); got != tc.wantCount {
				t.Fatalf("children count after failed migration = %d, want %d", got, tc.wantCount)
			}
			if got := count(t, db, "SELECT count(*) FROM gosaz_migrations"); got != 1 {
				t.Fatalf("ledger rows after failed migration = %d, want 1", got)
			}
			// PRAGMA foreign_keys must be restored to ON even on error paths.
			if got := count(t, db, "PRAGMA foreign_keys"); got != 1 {
				t.Fatalf("PRAGMA foreign_keys after failed migration = %d, want 1", got)
			}
		})
	}
}
