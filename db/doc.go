// Package db manages PostgreSQL and SQLite connections, SQL dialects, and
// transaction scopes for Gosaz applications.
//
// Callers open a pooled *DB with NewDBFromConfig or NewDBWithDriver, run
// atomic multi-step writes and nested savepoints through DB.WithTx, and pass
// the connection to server.WithDatabase or orm.SetDefaultDB. Schema migration
// tooling lives in subpackage db/migrate.
//
// See https://gosaz-dev.github.io/gosaz/docs/transactions and
// https://gosaz-dev.github.io/gosaz/docs/migrations for the guides.
package db
