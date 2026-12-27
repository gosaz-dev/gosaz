// Package migrate provides SQL and Go database migration generation, linting,
// state inspection, and execution for PostgreSQL and SQLite in Gosaz.
//
// Subpackages organize the migration pipeline:
//
//   - core: shared migration, change, and schema state types
//   - generate: AST model diffing and migration file generation
//   - parse: SQL DDL parsing for schema state reconstruction
//   - runner: single-file SQL and Go migration execution against native ledgers
//   - sql: dialect-specific SQL DDL generation
//   - sqlfile: single-file up/down SQL migration splitting
//   - state: schema state diffing and serialization
//   - verify: migration lint and checksum verification
//   - appcli: embedded migration CLI helpers for application binaries
//
// See https://gosaz-dev.github.io/gosaz/docs/migrations for the guide.
package migrate
