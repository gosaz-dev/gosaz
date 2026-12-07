// Package runner executes single-file SQL and Go migrations against a native ledger.
package runner

import (
	"cmp"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gosaz-dev/gosaz/db/migrate/sqlfile"
)

const (
	DriverPostgres = "postgres"
	DriverSQLite   = "sqlite3"
	// DefaultTable is the application migration ledger name.
	DefaultTable = "gosaz_migrations"
)

var (
	ErrChecksumMismatch    = errors.New("migration up checksum mismatch")
	ErrMigrationMissing    = errors.New("migration missing from source")
	ErrOutOfOrder          = errors.New("out-of-order migration")
	ErrDestructiveBlocked  = errors.New("destructive migration blocked")
	ErrLegacyLedger        = errors.New("legacy migration ledger")
	ErrReadOnlyDatabase    = errors.New("database is read-only")
	ErrDirtyState          = errors.New("migration ledger requires explicit recovery")
	ErrForwardOnly         = errors.New("migration is forward-only")
	ErrNotMigrated         = errors.New("database is not migrated")
	ErrForeignKeyViolation = errors.New("foreign key violation")
)

// DBTX is the active transaction or pinned connection supplied to a Go migration.
type DBTX interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// BatchHandle is passed to Go batch migrations (TxModeNone) to run non-transactional
// reads/statements alongside bounded per-batch transactions via InTx.
type BatchHandle interface {
	DBTX
	InTx(ctx context.Context, fn func(DBTX) error) error
}

// Migration describes the up and down operations for one version.
// Set UpChecksum to identify Go revisions (NewGoMigration / NewGoBatchMigration set it automatically).
type Migration struct {
	Version       uint64
	Name          string
	UpSQL         string
	DownSQL       string
	HasDown       bool
	TxMode        sqlfile.TxMode
	UpChecksum    string
	Destructive   bool
	UpFunc        func(context.Context, DBTX) error
	DownFunc      func(context.Context, DBTX) error
	UpBatchFunc   func(context.Context, BatchHandle) error
	DownBatchFunc func(context.Context, BatchHandle) error
}

// GoMigrationChecksum computes the identity SHA-256 checksum for a Go migration.
func GoMigrationChecksum(version uint64, name string, txMode sqlfile.TxMode) string {
	if txMode == "" {
		txMode = sqlfile.TxModeFile
	}
	sum := sha256.Sum256([]byte("go:v1\n" + strconv.FormatUint(version, 10) + "\n" + name + "\n" + string(txMode)))
	return hex.EncodeToString(sum[:])
}

// GoOption configures a Go data migration constructed by NewGoMigration or NewGoBatchMigration.
type GoOption func(*Migration)

// WithGoDown attaches a transactional rollback callback to a Go migration.
func WithGoDown(fn func(context.Context, DBTX) error) GoOption {
	return func(m *Migration) {
		if fn != nil {
			m.DownFunc = fn
			m.HasDown = true
		}
	}
}

// WithGoBatchDown attaches a batch rollback callback to a Go batch migration.
func WithGoBatchDown(fn func(context.Context, BatchHandle) error) GoOption {
	return func(m *Migration) {
		if fn != nil {
			m.DownBatchFunc = fn
			m.HasDown = true
		}
	}
}

// WithGoDestructive marks a Go migration as destructive so it requires AllowDestructive.
func WithGoDestructive() GoOption {
	return func(m *Migration) {
		m.Destructive = true
	}
}

// NewGoMigration constructs a transactional (TxModeFile) Go data migration with an identity checksum.
func NewGoMigration(version uint64, name string, up func(context.Context, DBTX) error, opts ...GoOption) Migration {
	m := Migration{
		Version:    version,
		Name:       name,
		TxMode:     sqlfile.TxModeFile,
		UpChecksum: GoMigrationChecksum(version, name, sqlfile.TxModeFile),
		UpFunc:     up,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&m)
		}
	}
	return m
}

// NewGoBatchMigration constructs a batched (TxModeNone) Go data migration with an identity checksum.
func NewGoBatchMigration(version uint64, name string, up func(context.Context, BatchHandle) error, opts ...GoOption) Migration {
	m := Migration{
		Version:     version,
		Name:        name,
		TxMode:      sqlfile.TxModeNone,
		UpChecksum:  GoMigrationChecksum(version, name, sqlfile.TxModeNone),
		UpBatchFunc: up,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&m)
		}
	}
	return m
}

// Source loads one catalog snapshot per runner operation.
type Source interface {
	Load() ([]Migration, error)
}

type loadFunc func() ([]Migration, error)

func (f loadFunc) Load() ([]Migration, error) { return f() }

// FSSource reads single-file SQL migrations from dir in fsys.
func FSSource(fsys fs.FS, dir string) Source {
	return loadFunc(func() ([]Migration, error) {
		files, err := sqlfile.ParseCatalog(fsys, dir)
		if err != nil {
			return nil, err
		}
		migrations := make([]Migration, len(files))
		for i, file := range files {
			migrations[i] = Migration{
				Version: file.Version, Name: file.Name, UpSQL: file.UpSQL,
				DownSQL: file.DownSQL, HasDown: file.HasDown,
				TxMode: file.TxMode, UpChecksum: file.UpChecksum,
			}
		}
		return migrations, nil
	})
}

// DirSource reads single-file SQL migrations from a local directory.
func DirSource(path string) Source { return FSSource(os.DirFS(path), ".") }

// SliceSource snapshots a slice of migrations.
func SliceSource(migrations []Migration) Source {
	snapshot := slices.Clone(migrations)
	return loadFunc(func() ([]Migration, error) { return slices.Clone(snapshot), nil })
}

// CompositeSource merges multiple migration sources into one catalog.
func CompositeSource(sources ...Source) Source {
	copied := slices.Clone(sources)
	return loadFunc(func() ([]Migration, error) {
		var all []Migration
		for _, src := range copied {
			if src == nil {
				continue
			}
			items, err := src.Load()
			if err != nil {
				return nil, err
			}
			all = append(all, items...)
		}
		return all, nil
	})
}

// Config controls the ledger, database lock, and migration policy.
type Config struct {
	Table              string // Ledger name (defaults to gosaz_migrations).
	Schema             string // PostgreSQL schema for ledger and lock key (defaults to current_schema(), or public if unset).
	Driver             string
	LockWait           time.Duration // Advisory lock / SQLite busy wait timeout (defaults to 15m).
	DDLLockTimeout     time.Duration // PostgreSQL SET LOCAL lock_timeout per migration (0 keeps session default).
	StatementTimeout   time.Duration // PostgreSQL only. Zero keeps the connection setting.
	AllowOutOfOrder    bool
	AllowDestructive   bool
	DestructiveChecker func(upSQL string) ([]string, error) // Defaults to sqlfile.DestructiveOperations.
}

// AppliedRecord is a ledger row, including progress for an incomplete migration.
type AppliedRecord struct {
	Version           uint64
	AppliedSeq        int64
	Name              string
	Direction         string
	Status            string
	UpChecksum        string
	AppliedStatements int
	TotalStatements   int
	ErrorMessage      string
	ExecutionMS       int64
	AppliedAt         time.Time
}

// StatusResult describes the current ledger and source without enforcing policy.
type StatusResult struct {
	LedgerExists      bool
	Applied           []AppliedRecord // All ledger rows, newest application first.
	Pending           []Migration     // Source versions absent from the ledger, in version order.
	MaxAppliedVersion uint64
	Dirty             bool
}

// PlanResult includes policy diagnostics for pending migrations.
type PlanResult struct {
	StatusResult
	OutOfOrder  []uint64
	Destructive map[uint64][]string
}

// ResolveAction describes the state an operator has verified after repairing a migration.
type ResolveAction string

const (
	ResolveMarkApplied  ResolveAction = "mark-applied"  // The up operation is complete.
	ResolveDeleteFailed ResolveAction = "delete-failed" // The up operation is absent or the down operation is complete.
)

var tableIdentifier = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// New creates a runner over a caller-owned database pool.
func New(db *sql.DB, cfg Config, source Source) (*Runner, error) {
	if db == nil || source == nil {
		return nil, errors.New("migration runner requires a database and source")
	}
	switch cfg.Driver {
	case "postgresql", DriverPostgres:
		cfg.Driver = DriverPostgres
	case "sqlite", DriverSQLite:
		cfg.Driver = DriverSQLite
	default:
		return nil, fmt.Errorf("unsupported migration driver %q", cfg.Driver)
	}
	if cfg.Table == "" {
		cfg.Table = DefaultTable
	}
	if !tableIdentifier.MatchString(cfg.Table) {
		return nil, fmt.Errorf("invalid migration ledger table %q: expected an ASCII identifier", cfg.Table)
	}
	if cfg.Driver == DriverPostgres && cfg.Schema != "" {
		if !tableIdentifier.MatchString(cfg.Schema) {
			return nil, fmt.Errorf("invalid migration ledger schema %q: expected an ASCII identifier", cfg.Schema)
		}
	}
	if cfg.LockWait < 0 || cfg.DDLLockTimeout < 0 || cfg.StatementTimeout < 0 {
		return nil, errors.New("migration timeouts cannot be negative")
	}
	if cfg.DestructiveChecker == nil {
		cfg.DestructiveChecker = sqlfile.DestructiveOperations
	}
	return &Runner{db: db, cfg: cfg, source: source}, nil
}

func loadCatalog(source Source) ([]Migration, error) {
	migrations, err := source.Load()
	if err != nil {
		return nil, fmt.Errorf("load migration source: %w", err)
	}
	migrations = slices.Clone(migrations)
	slices.SortFunc(migrations, func(a, b Migration) int {
		return cmp.Compare(a.Version, b.Version)
	})
	for i := range migrations {
		m := &migrations[i]
		if m.Version == 0 || m.Version > math.MaxInt64 {
			return nil, fmt.Errorf("migration version %d is outside the ledger's positive BIGINT range", m.Version)
		}
		if i > 0 && migrations[i-1].Version == m.Version {
			return nil, fmt.Errorf("duplicate migration version %d (%q and %q)", m.Version, migrations[i-1].Name, m.Name)
		}
		if m.TxMode == "" {
			m.TxMode = sqlfile.TxModeFile
		}
		if m.TxMode != sqlfile.TxModeFile && m.TxMode != sqlfile.TxModeNone {
			return nil, fmt.Errorf("migration %d has invalid transaction mode %q", m.Version, m.TxMode)
		}
		hasUpGo := m.UpFunc != nil || m.UpBatchFunc != nil
		hasDownGo := m.DownFunc != nil || m.DownBatchFunc != nil
		if m.UpFunc != nil && m.UpBatchFunc != nil {
			return nil, fmt.Errorf("migration %d (%s) cannot set both UpFunc and UpBatchFunc", m.Version, m.Name)
		}
		if m.DownFunc != nil && m.DownBatchFunc != nil {
			return nil, fmt.Errorf("migration %d (%s) cannot set both DownFunc and DownBatchFunc", m.Version, m.Name)
		}
		if hasUpGo && strings.TrimSpace(m.UpSQL) != "" {
			return nil, fmt.Errorf("migration %d (%s) cannot mix Go up callback and UpSQL", m.Version, m.Name)
		}
		if hasDownGo && strings.TrimSpace(m.DownSQL) != "" {
			return nil, fmt.Errorf("migration %d (%s) cannot mix Go down callback and DownSQL", m.Version, m.Name)
		}
		if m.UpFunc != nil && m.TxMode != sqlfile.TxModeFile {
			return nil, fmt.Errorf("migration %d (%s): UpFunc requires TxModeFile (use UpBatchFunc for TxModeNone)", m.Version, m.Name)
		}
		if m.DownFunc != nil && m.TxMode != sqlfile.TxModeFile {
			return nil, fmt.Errorf("migration %d (%s): DownFunc requires TxModeFile (use DownBatchFunc for TxModeNone)", m.Version, m.Name)
		}
		if m.UpBatchFunc != nil && m.TxMode != sqlfile.TxModeNone {
			return nil, fmt.Errorf("migration %d (%s): UpBatchFunc requires TxModeNone", m.Version, m.Name)
		}
		if m.DownBatchFunc != nil && m.TxMode != sqlfile.TxModeNone {
			return nil, fmt.Errorf("migration %d (%s): DownBatchFunc requires TxModeNone", m.Version, m.Name)
		}
		if hasDownGo {
			m.HasDown = true
		}
		if hasUpGo || hasDownGo {
			if m.UpChecksum == "" {
				return nil, fmt.Errorf("migration %d (%s): Go migration requires an explicit UpChecksum", m.Version, m.Name)
			}
		} else if m.UpChecksum == "" {
			m.UpChecksum = sqlfile.UpChecksum(m.TxMode, m.UpSQL)
		}
		if digest, err := hex.DecodeString(m.UpChecksum); err != nil || len(digest) != 32 {
			return nil, fmt.Errorf("migration %d has an invalid SHA-256 up checksum", m.Version)
		}
		m.UpChecksum = strings.ToLower(m.UpChecksum)
	}
	return migrations, nil
}
