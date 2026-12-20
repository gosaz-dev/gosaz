// Package migrations applies the built-in audit schema.
package migrations

import (
	"context"
	"embed"

	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/internal/embeddedmigrate"
)

//go:embed postgres sqlite3
var files embed.FS

// Table records which built-in audit migrations are applied.
const Table = "gosaz_audit_migrations"

// ErrNotMigrated is returned by CheckMigrated when the built-in audit table has
// not been migrated yet.
var ErrNotMigrated = embeddedmigrate.ErrNotMigrated

var migrationSet = embeddedmigrate.Set{
	Name:           "audit",
	FS:             files,
	Table:          Table,
	ErrNotMigrated: ErrNotMigrated,
}

// Migrate applies the built-in audit migrations.
func Migrate(ctx context.Context, database *db.DB) error {
	return embeddedmigrate.Migrate(ctx, database, migrationSet)
}

// MigrateWithOptions applies the built-in audit migrations using opts.
func MigrateWithOptions(ctx context.Context, database *db.DB, opts embeddedmigrate.Options) error {
	return embeddedmigrate.MigrateWithOptions(ctx, database, migrationSet, opts)
}

// CheckMigrated verifies read-only that the built-in audit migrations are applied.
func CheckMigrated(ctx context.Context, database *db.DB) error {
	return embeddedmigrate.CheckMigrated(ctx, database, migrationSet)
}
