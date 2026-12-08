// Package identity provides user management, password hashing, session and
// token authentication, groups, and permissions.
//
// Callers apply the identity schema with Migrate or MigrateWithOptions (and
// verify state with CheckMigrated), then initialize repositories, backends,
// and services through SetupIdentitySystem, which returns an IdentitySystem.
// Password helpers include HashPassword, CheckPassword, and NeedsRehash, and
// PrincipalFromUser adapts a user record for authorization checks.
//
// Persistence uses a *db.DB connection from package db,
// IdentitySystem.RegisterRoutes mounts HTTP endpoints onto a server.Router,
// and package admin can use identity user records for admin authentication.
//
// See https://gosaz-dev.github.io/gosaz/docs/identity for the guide.
package identity
