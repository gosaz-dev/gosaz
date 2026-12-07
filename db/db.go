// Package db provides database functionality
package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gosaz-dev/gosaz/config"
	"github.com/gosaz-dev/gosaz/db/dialect"
	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"
)

// DB wraps database/sql.DB with additional functionality
type DB struct {
	*sql.DB
	Driver  string
	dialect dialect.Dialect
}

// Option is a functional option for DB configuration.
// Use options to customize database connection behavior.
type Option func(*DB)

// WithPoolConfig sets the connection pool configuration.
// This allows customizing MaxOpenConns, MaxIdleConns, ConnMaxLifetime, and ConnMaxIdleTime.
//
// Example:
//
//	cfg := db.PoolConfig{
//	    MaxOpenConns:    50,
//	    MaxIdleConns:    25,
//	    ConnMaxLifetime: 10 * time.Minute,
//	    ConnMaxIdleTime: 5 * time.Minute,
//	}
//	db, err := db.NewDB(dsn, db.WithPoolConfig(cfg))
func WithPoolConfig(config PoolConfig) Option {
	return func(db *DB) {
		config.Apply(db)
	}
}

// WithMaxOpenConns sets the maximum number of open connections.
// This is a convenience option for setting just MaxOpenConns.
func WithMaxOpenConns(n int) Option {
	return func(db *DB) {
		db.DB.SetMaxOpenConns(n)
	}
}

// WithMaxIdleConns sets the maximum number of idle connections.
// This is a convenience option for setting just MaxIdleConns.
func WithMaxIdleConns(n int) Option {
	return func(db *DB) {
		db.DB.SetMaxIdleConns(n)
	}
}

// WithConnMaxLifetime sets the maximum lifetime of connections.
// This is a convenience option for setting just ConnMaxLifetime.
func WithConnMaxLifetime(d time.Duration) Option {
	return func(db *DB) {
		db.DB.SetConnMaxLifetime(d)
	}
}

// WithConnMaxIdleTime sets the maximum idle time of connections.
// This is a convenience option for setting just ConnMaxIdleTime.
func WithConnMaxIdleTime(d time.Duration) Option {
	return func(db *DB) {
		db.DB.SetConnMaxIdleTime(d)
	}
}

// Dialect returns the SQL dialect for this database connection.
// Use this to generate database-agnostic SQL queries.
func (db *DB) Dialect() dialect.Dialect {
	return db.dialect
}

// SetDialect sets the SQL dialect for this database connection.
// This is useful for tests or when creating DB instances directly.
func (db *DB) SetDialect(d dialect.Dialect) {
	db.dialect = d
}

// PoolStats returns current connection pool statistics.
// Use this for monitoring database connection health and performance.
// The returned sql.DBStats contains information about open connections,
// in-use connections, idle connections, wait statistics, and more.
func (db *DB) PoolStats() *sql.DBStats {
	stats := db.DB.Stats()
	return &stats
}

// NewDBFromConfig creates a new database connection from config.
// It reads pool configuration from the config and applies it to the database connection.
// The following config keys are supported:
//   - database.max_open_conns: maximum open connections (default: 25)
//   - database.max_idle_conns: maximum idle connections (default: 10)
//   - database.conn_max_lifetime: connection max lifetime (default: 5m)
//   - database.conn_max_idle_time: connection max idle time (default: 2m)
func NewDBFromConfig(cfg *config.Config) (*DB, error) {
	if cfg == nil {
		return nil, errors.New("database config is nil")
	}

	driver := cfg.GetDriver()
	host := cfg.GetString("database.host", "localhost")
	port := cfg.GetInt("database.port", 5432)
	user := cfg.GetString("database.user", "postgres")
	password := cfg.GetString("database.password", "")
	name := cfg.GetString("database.name", "gosaz")
	sslmode := cfg.GetString("database.sslmode", "disable")

	var dsn string
	if driver == "postgres" || driver == "postgresql" {
		dsn = PostgresKeywordDSN(host, port, user, password, name, sslmode)
	} else if driver == "sqlite" || driver == "sqlite3" {
		dsn = name // For SQLite, name is the file path
	} else {
		return nil, fmt.Errorf("unsupported database driver: %s", driver)
	}

	// Get pool config from config and convert to db.PoolConfig
	cfgPool := cfg.GetPoolConfig()
	poolConfig := PoolConfig{
		MaxOpenConns:    cfgPool.MaxOpenConns,
		MaxIdleConns:    cfgPool.MaxIdleConns,
		ConnMaxLifetime: cfgPool.ConnMaxLifetime,
		ConnMaxIdleTime: cfgPool.ConnMaxIdleTime,
	}

	return NewDBWithDriver(driver, dsn, WithPoolConfig(poolConfig))
}

// NewDBWithDriver opens exactly one driver and never falls back.
func NewDBWithDriver(driver, dsn string, opts ...Option) (*DB, error) {
	var sqlDriver string
	var d dialect.Dialect
	var canonicalDriver string

	switch driver {
	case "postgres", "postgresql":
		sqlDriver = "postgres"
		canonicalDriver = "postgres"
		d = dialect.NewPostgreSQLDialect()
	case "sqlite", "sqlite3":
		sqlDriver = "sqlite3"
		canonicalDriver = "sqlite3"
		d = dialect.NewSQLiteDialect()
		dsn = ensureSQLiteForeignKeys(dsn)
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", driver)
	}

	sqlDB, err := sql.Open(sqlDriver, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db := &DB{
		DB:      sqlDB,
		Driver:  canonicalDriver,
		dialect: d,
	}

	// Apply default pool configuration
	defaultConfig := DefaultPoolConfig()
	defaultConfig.Apply(db)

	// Apply custom options (can override defaults)
	for _, opt := range opts {
		opt(db)
	}

	return db, nil
}

// NewDB creates a new database connection with optional configuration.
// For PostgreSQL, dsn should be a connection string.
// For SQLite, dsn should be a file path.
//
// By default, NewDB applies sensible production pool settings:
//   - MaxOpenConns: 25
//   - MaxIdleConns: 10
//   - ConnMaxLifetime: 5 minutes
//   - ConnMaxIdleTime: 2 minutes
//
// Use functional options to customize these settings:
//
//	db, err := db.NewDB(dsn,
//	    db.WithMaxOpenConns(50),
//	    db.WithMaxIdleConns(25),
//	)
//
// Or use WithPoolConfig for complete control:
//
//	cfg := db.PoolConfig{
//	    MaxOpenConns:    50,
//	    MaxIdleConns:    25,
//	    ConnMaxLifetime: 10 * time.Minute,
//	    ConnMaxIdleTime: 5 * time.Minute,
//	}
//	db, err := db.NewDB(dsn, db.WithPoolConfig(cfg))
func NewDB(dsn string, opts ...Option) (*DB, error) {
	return NewDBWithDriver(DetectDriverFromDSN(dsn), dsn, opts...)
}

// RebindPlaceholders converts PostgreSQL $N placeholders to SQLite ?N format.
// This is useful when writing database-agnostic code that generates SQL with
// PostgreSQL-style placeholders but needs to run on SQLite.
func (db *DB) RebindPlaceholders(query string) string {
	if db.Driver == "sqlite3" || db.Driver == "sqlite" {
		return rebindPostgresToSQLite(query)
	}
	return query
}

// Rebind modifies the query based on the driver
// specifically mapping Postgres $N placeholders to SQLite ?N
//
// Deprecated: Use RebindPlaceholders() for clarity. Rebind will be removed in v3.0.
// Migration:
//
//	// Old
//	sql := db.Rebind(query)
//	// New
//	sql := db.RebindPlaceholders(query)
func (db *DB) Rebind(query string) string {
	return db.RebindPlaceholders(query)
}

func isWordChar(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

func isILikeWord(query string, i int) bool {
	if i+5 > len(query) || !strings.EqualFold(query[i:i+5], "ILIKE") {
		return false
	}
	if i > 0 && isWordChar(query[i-1]) {
		return false
	}
	if i+5 < len(query) && isWordChar(query[i+5]) {
		return false
	}
	return true
}

func handleInString(query string, i int, b *strings.Builder) (int, bool) {
	ch := query[i]
	b.WriteByte(ch)
	if ch == '\'' {
		if i+1 < len(query) && query[i+1] == '\'' {
			b.WriteByte('\'')
			return i + 2, true
		}
		return i + 1, false
	}
	return i + 1, true
}

func handleDollarPlaceholder(query string, i int, b *strings.Builder) int {
	b.WriteByte('?')
	i++
	for i < len(query) && query[i] >= '0' && query[i] <= '9' {
		b.WriteByte(query[i])
		i++
	}
	return i
}

func rebindPostgresToSQLite(query string) string {
	var b strings.Builder
	b.Grow(len(query))
	inString := false
	n := len(query)

	for i := 0; i < n; {
		if inString {
			i, inString = handleInString(query, i, &b)
			continue
		}
		if query[i] == '\'' {
			inString = true
			b.WriteByte('\'')
			i++
			continue
		}
		if query[i] == '$' && i+1 < n && query[i+1] >= '0' && query[i+1] <= '9' {
			i = handleDollarPlaceholder(query, i, &b)
			continue
		}
		if isILikeWord(query, i) {
			b.WriteString("LIKE")
			i += 5
			continue
		}
		b.WriteByte(query[i])
		i++
	}

	return b.String()
}

// QueryContext executes a query that returns rows, rebinding placeholders and dialect for the driver.
func (db *DB) QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	if db.DB == nil {
		return nil, errors.New("database connection not initialized")
	}
	return db.DB.QueryContext(ctx, db.RebindPlaceholders(query), args...)
}

// QueryRowContext executes a query that is expected to return at most one row, rebinding placeholders and dialect for the driver.
func (db *DB) QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row {
	if db.DB == nil {
		return nil
	}
	return db.DB.QueryRowContext(ctx, db.RebindPlaceholders(query), args...)
}

// ExecContext executes a query without returning any rows, rebinding placeholders and dialect for the driver.
func (db *DB) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	if db.DB == nil {
		return nil, errors.New("database connection not initialized")
	}
	return db.DB.ExecContext(ctx, db.RebindPlaceholders(query), args...)
}

// Query executes a query that returns rows, rebinding placeholders and dialect for the driver.
func (db *DB) Query(query string, args ...interface{}) (*sql.Rows, error) {
	return db.QueryContext(context.Background(), query, args...)
}

// QueryRow executes a query that returns at most one row, rebinding placeholders and dialect for the driver.
func (db *DB) QueryRow(query string, args ...interface{}) *sql.Row {
	return db.QueryRowContext(context.Background(), query, args...)
}

// Exec executes a query without returning rows, rebinding placeholders and dialect for the driver.
func (db *DB) Exec(query string, args ...interface{}) (sql.Result, error) {
	return db.ExecContext(context.Background(), query, args...)
}

// Ping verifies the database connection is still alive.
// It returns an error if the connection is not initialized or cannot be reached.
func (db *DB) Ping(ctx context.Context) error {
	if db.DB == nil {
		return errors.New("database connection not initialized")
	}
	return db.DB.PingContext(ctx)
}

// IsConnected checks if the database connection is valid.
// It has a 5-second timeout for the ping operation.
func (db *DB) IsConnected() bool {
	if db.DB == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return db.Ping(ctx) == nil
}

// NewDBWithValidation creates a new database connection and validates it immediately.
// This is the recommended way to create a DB instance for production use, as it
// ensures the database is reachable before returning.
func NewDBWithValidation(dsn string) (*DB, error) {
	db, err := NewDB(dsn)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	return db, nil
}
