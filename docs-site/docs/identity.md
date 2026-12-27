---
title: Go user auth, sessions, and identity
sidebar_label: Identity
description: Built-in Go user models, bcrypt password hashing, session and token auth, lockout rate limits, groups, and permissions on PostgreSQL.
keywords: [go user authentication, go session auth, go bcrypt users, go rbac permissions, gosaz identity]
---

# Identity

Package `github.com/gosaz-dev/gosaz/identity` provides user accounts, sessions, permissions, groups, verification and reset tokens, bcrypt password helpers, and HTTP auth routes backed by a nine-table SQL schema.

Run `saz auth` to enable built-in authentication backed by `identity/models.User`, `admin/useradmin`, and `backends.NewStaffLoginAuthenticator`, or `saz auth --custom` to scaffold an extendable `app/auth` user model. For API authenticators and JWT signing-key rotation, see [API authentication](./api/authentication.md).

## Setup example

Call `identity.SetupIdentitySystem` with an open `*db.DB` and an optional `*identityconfig.IdentityConfig` from `github.com/gosaz-dev/gosaz/identity/config` (distinct from the root `github.com/gosaz-dev/gosaz/config` package):

```go
identitySystem, err := identity.SetupIdentitySystem(db, nil)
if err != nil {
	panic(err)
}
_ = identitySystem
```

Passing `nil` uses `identityconfig.DefaultIdentityConfig()` (imported from `github.com/gosaz-dev/gosaz/identity/config`). `SetupIdentitySystem` wires five SQL repositories (`UserRepo`, `SessionRepo`, `TokenRepo`, `PermissionRepo`, `GroupRepo`), four services (`UserService`, `AuthService`, `PasswordService`, `PermissionService`), a `BackendRegistry` with `PasswordBackend` and `TokenBackend`, and `Config`. HTTP handlers and `AuthenticationMiddleware` are created later when you call `identitySystem.RegisterRoutes(router)`.

`SetupIdentitySystem` wires `identityconfig.IdentityConfig` into the built-in services:

- `PasswordPolicy` length and character checks (`MinLength` default 12, `RequireUppercase`, `RequireLowercase`, `RequireNumbers`, `RequireSymbols`) in `PasswordService.ValidatePassword`
- `EmailVerificationRequired` (default `false`) in `AuthService.Authenticate`
- `LockoutConfig` (`MaxFailedAttempts` default 5, `LockoutDuration` default 15m, `PermanentLockout`, `ResetWindow` default 15m) in `AuthService.Authenticate`: locks accounts after repeated failed logins, lifts temporary locks after `LockoutDuration`, and clears failed counts on successful login
- `RateLimitConfig.Login` (default 5 attempts per 15m per IP and per username/email) in `AuthService.Authenticate`, returning `service.ErrRateLimited` (HTTP `429` in `AuthHandler.Login`)
- `SessionTimeout` (default 24h) and `RememberMeDuration` (default 30d) in `AuthService.CreateSession` and `AuthService.GetSession`

`RateLimitConfig` fields for `PasswordReset`, `EmailVerification`, and `Registration`, as well as `SessionCleanupInterval`, are not wired automatically by `SetupIdentitySystem`.

## Built-in models

The `identity/models` package defines six structs mapped to the identity tables:

- `User`: core identity fields (`ID`, `Username`, `Email`, `Password` tagged `json:"-"`), profile and preference fields, status flags (`IsActive`, `IsStaff`, `IsSuperuser`, `IsLocked`, `EmailVerified`), password and lockout metadata, and soft-delete `DeletedAt`. Calling `user.AccountStateError()` returns `models.ErrUserInactive` when `user == nil || !user.IsActive` and `models.ErrUserLocked` when `user.IsLocked`.
- `UserSession`: `SessionKey`, `UserID`, `IPAddress`, `UserAgent`, `LastActivity`, `CreatedAt`, `ExpiresAt`, and `IsRememberMe`, with `IsExpired()` and `IsActive()`.
- `EmailVerificationToken` and `PasswordResetToken`: hashed `Token`, `UserID`, `ExpiresAt`, and consumption timestamps (`VerifiedAt` / `UsedAt`), with `IsExpired()` and `IsUsed()`.
- `Permission`: `Name`, `Codename`, `ContentType`, `AppLabel`, and `GetFullCodename()` (`app_label.codename`).
- `Group`: `Name`, `Description`, and `Permissions` (loaded separately).

Inactive and locked users cannot authenticate through password login, `TokenBackend.GetUser`, `AuthService.GetSession` or `RefreshSession`, identity middleware, or API authenticators.

## Custom user model

To extend the built-in user with application fields, define a model struct that embeds `UserGenerated`, sets `Meta.Extends` to `schema.ExtendsIdentityUser`, and declares the extra columns in `Fields()` (see [Extending the built-in user](./models.md#extending-the-built-in-user)):

```go
package auth

import "github.com/gosaz-dev/gosaz/schema"

type User struct {
	UserGenerated
}

func (User) Meta() schema.Meta {
	return schema.Meta{Extends: schema.ExtendsIdentityUser}
}

func (User) Fields() []schema.Field {
	return []schema.Field{
		schema.StringField("phone", schema.Optional()),
	}
}
```

`saz generate` writes `UserGenerated`, which embeds `identitymodels.User` and adds the extra fields, along with the `users` table binding.

Register the type in `main.go` and verify it against your loaded settings at startup:

```go
identity.UseUserModel[auth.User]()

if err := identity.CheckUserModel(settings.Auth.UserModel); err != nil {
	return err
}
```

Select the custom model in `config.yaml`:

```yaml
auth:
  user_model: auth.User
```

Run `saz generate` and `saz makemigrations` after defining or updating an extending user model. Because `Meta.Extends` is set to `schema.ExtendsIdentityUser`, migrations emit `ALTER TABLE users ADD COLUMN` statements for the extra fields only instead of recreating `users`. Extra fields must be nullable (such as `schema.Optional()`) or declare a default because they are added to an existing table. Base fields inherited from `identity/models.User` cannot be removed, retyped, or redeclared in `Fields()`.

## User admin

Package `github.com/gosaz-dev/gosaz/admin/useradmin` provides a ready-to-use admin configuration for `identity/models.User` and custom user structs that embed it by value.

Register the built-in user model on the default admin site:

```go
if _, err := useradmin.Register[identitymodels.User](); err != nil {
	return err
}
```

For a custom user model, start from `useradmin.Config`, extend its list columns or fieldsets, and register it with `admin.Register` (or `admin.RegisterWithSite` for a dedicated site):

```go
cfg := useradmin.Config[auth.User]()
cfg.ListDisplay = append(cfg.ListDisplay, auth.UserFields.Phone)
if _, err := admin.Register(cfg); err != nil {
	return err
}
```

The user admin excludes `password` and `deleted_at` and disables adding users in the admin UI. Create users with `saz createsuperuser` or the identity `UserService` so passwords are hashed before storage.

## Identity migrations

Gosaz embeds PostgreSQL and SQLite SQL migrations for nine tables: `users`, `user_sessions`, `permissions`, `groups`, `user_permissions`, `user_groups`, `group_permissions`, `email_verification_tokens`, and `password_reset_tokens`. Applied versions are recorded in `gosaz_identity_migrations` (`identity.MigrationsTable`), separate from `gosaz_migrations` and `gosaz_framework_migrations`.

Apply them with the CLI:

```bash
saz migrate identity
```

Or apply them in Go before calling `identity.SetupIdentitySystem`:

```go
if err := identity.Migrate(ctx, database); err != nil {
	return err
}
identitySystem, err := identity.SetupIdentitySystem(database, nil)
if err != nil {
	return err
}
```

Both `saz migrate identity` and `identity.Migrate` are idempotent. You can also use `identity.MigrateWithOptions(ctx, database, opts)`, `identity.Version(ctx, database)`, `identity.LatestVersion(driver)`, and `identity.CheckMigrated(ctx, database)` (which returns an error wrapping `identity.ErrNotMigrated` if pending migrations remain). Once `gosaz_identity_migrations` exists, `saz migrate status` prints the identity migration version.

:::note
`saz migrate up` includes built-in identity migrations when `identity.enabled` is `true` in configuration (set automatically by `saz auth`), or when you pass `--identity` (`--identity=false` overrides the config for one run).
:::

## Password hashing

Package `identity` re-exports bcrypt helpers from `identity/utils` (`golang.org/x/crypto/bcrypt`):

- `HashPassword(password)` and `HashPasswordWithCost(password, cost)`: hash with `DefaultCost` (`10`) or an explicit cost between `MinCost` (`4`) and `MaxCost` (`31`).
- `CheckPassword(password, hash)` and `CheckPasswordHash(password, hash)`: constant-time bcrypt verification.
- `NeedsRehash(hash, cost)`: reports whether `hash` has a cost different from `cost` (or cannot be parsed).
- `IsHashed(value)`: checks for a `$2a$`, `$2b$`, or `$2y$` prefix.

Bcrypt accepts at most 72 bytes (`identity.MaxPasswordBytes`). `HashPassword` and `HashPasswordWithCost` return `identity.ErrPasswordTooLong` for inputs over 72 bytes instead of silently truncating them, and `CheckPassword` returns `false`.

`HashPassword` always hashes its input even if the string begins with a bcrypt prefix. Use `IsHashed` only when inspecting already-stored values, never to skip hashing user input.

## Authentication backends

`backends.AuthenticationBackend` defines `Authenticate(ctx, credentials)`, `GetUser(ctx, identifier)`, `Supports(credentialType)`, and `Name()`. `backends.BackendRegistry` holds registered backends and tries those matching the credential type first.

`SetupIdentitySystem` registers two backends:

- `backends.NewPasswordBackend(userRepo)` (`"password"`): reads `username` or `email` plus `password`. Identifiers containing `@` look up by email; others look up by username. Missing users still run a dummy bcrypt check before returning `backends.ErrInvalidCredentials`. Active and lock state are checked via `AccountStateError()`.
- `backends.NewTokenBackend(userRepo, sessionRepo)` (`"token"`, supports `"token"` and `"bearer"`): resolves a session key in `user_sessions`, rejects expired sessions, and verifies `AccountStateError()`. `backends.ExtractTokenFromHeader` parses `Authorization: Bearer <token>`.

For the admin panel, `backends.NewStaffLoginAuthenticator(backend)` adapts an `AuthenticationBackend` to `adminSite.SetLoginAuthenticator`. It requires an active, unlocked user with `IsStaff` or `IsSuperuser` and returns `*backends.AdminLoginDeniedError` on rejected credentials.

## HTTP handlers and routes

Calling `identitySystem.RegisterRoutes(router)` mounts these routes on a `*server.Router`:

| Method | Path | Access | Notes |
|---|---|---|---|
| `POST` | `/api/auth/register` | Public | Creates an active non-staff user (`username`, `email`, `password`; password min 8 chars in `RegisterSerializer`). |
| `POST` | `/api/auth/login` | Public | Accepts `username` or `email`, `password`, and optional `remember_me`. Returns user JSON plus `session_key`. |
| `POST` | `/api/auth/logout` | `RequireAuth` | Reads `X-Session-Key` header or JSON `session_key`. Only revokes a session owned by the caller; returns `204`. |
| `GET` | `/api/auth/me` | `RequireAuth` | Returns the authenticated user. |
| `GET` | `/api/users/` | `RequireAuth` + staff or superuser | Paginated (`page`, `page_size`) with filters `email`, `username`, `search`, `is_active`. |
| `POST` | `/api/users/` | `RequireAuth` + `RequireSuperuser` | Creates a user (`is_active`, `is_staff` allowed; `is_superuser` is not set on create). |
| `GET` | `/api/users/{id}` | `RequireAuth` | Self, staff, or superuser. |
| `PUT` | `/api/users/{id}` | `RequireAuth` | Self (`email`, `first_name`, `last_name`) or superuser (any user plus `is_active`, `is_staff`, `is_locked`). |
| `DELETE` | `/api/users/{id}` | `RequireAuth` + `RequireSuperuser` | Soft-deletes the user; returns `204`. |

On `PUT /api/users/{id}`, sending `is_active`, `is_staff`, or `is_locked` without superuser status returns `403` before any field is saved. Password reset and email verification are implemented in the service layer only; `RegisterRoutes` does not mount HTTP endpoints for them.

Inside authenticated handlers, call `handlers.GetUserFromContext(r.Context())` to retrieve `*models.User`.

## Middleware and principals

Construct standalone middleware with `middleware.NewAuthenticationMiddleware(registry, sessionRepo, userRepo)` or `middleware.NewAuthenticationMiddlewareWithPermissionService(registry, sessionRepo, userRepo, permissionSvc)`.

`RequireAuth` and `OptionalAuth` resolve credentials in this order:

1. `Authorization: Bearer <token>` header via `BackendRegistry.Authenticate`
2. `X-Session-Key` header via `sessionRepo` and `userRepo`
3. `session_key` cookie via `sessionRepo` and `userRepo`

On unsafe HTTP methods (anything other than `GET`, `HEAD`, or `OPTIONS`), `session_key` cookies are ignored unless `server.CSRFChecked(r)` is `true`. Mount Gosaz's [CSRF middleware](./security.md#csrf-protection) before routes that accept cookie-authenticated writes.

Authorization helpers on `AuthenticationMiddleware` expect `RequireAuth` to have populated the user:

- `RequireStaff`: requires `user.IsStaff` (`403` otherwise).
- `RequireSuperuser`: requires `user.IsSuperuser` (`403` otherwise).
- `RequirePermission(codename)`: allows active superusers (`user.IsSuperuser && user.IsActive`), denies inactive users with `403`, and checks `PermissionService.CheckPermission(ctx, user.ID, codename)`. If `PermissionService` is `nil`, it falls back to `user.IsStaff`.

`api/core.WithUser` stores the raw user in the context and also sets a `principal.Principal` (`identity/principal`). `*models.User` values are adapted with `principal.FromUser` (setting `KindUser` and `"staff"` / `"superuser"` roles). Custom backend user values are adapted with `principal.FromBackend`, which reads `GetID() string`, `GetID() int64`, or `ID`/`Id` fields, `GetDisplayName() string` or `Username`, boolean `IsStaff`/`IsSuperuser`/`IsAdmin` fields or methods, and rejects disabled or locked accounts via `AccountStateError()`, `IsActive`, or `IsLocked`. Unsupported, inactive, or locked values become `principal.Anonymous()`. Retrieve the principal with `principal.PrincipalFromContext(ctx)` or `api/core.PrincipalFromContext(ctx)`, and adapt it to an operation actor with `principal.Actor(p)`.

## Services and repositories

The service layer (`identity/service`) separates user lifecycle, sessions, passwords, and permissions:

- `UserService`: `CreateUser`, `UpdateUser`, `DeleteUser`, `GetUser`, `ListUsers`, `Register`, `VerifyEmail`, `ResendVerificationEmail`, and `CreateEmailVerificationToken`. Verification emails go through `service.EmailSender`; `SetupIdentitySystem` wires `service.LogEmailSender`, which logs with the token redacted (`service.NoOpEmailSender` is also provided).
- `AccountStateService`: implemented by the built-in user service with `DeactivateUser(ctx, id)` and `LockUser(ctx, id, reason)`. Both revoke existing sessions atomically when the repository supports `repository.AccountStateMutations`.
- `AuthService`: `Authenticate`, `CreateSession`, `GetSession`, `ListSessions`, `RefreshSession`, `Logout`, and `LogoutAll`. Pass `service.WithEmailVerificationRequired(true)` or set `IdentityConfig.EmailVerificationRequired` to reject unverified accounts at login.
- `PasswordService`: `ChangePassword`, `RequestPasswordReset`, `ResetPassword`, `ValidatePassword`, and `CheckPassword`. `ChangePassword` revokes all sessions for the user except `ChangePasswordRequest.CurrentSessionKey`; leave it empty to revoke every session. `SetupIdentitySystem` constructs `PasswordService` without a notifier, so `RequestPasswordReset` returns `service.ErrResetNotifierNotConfigured` until you replace `identitySystem.PasswordService` using `service.NewPasswordServiceWithNotifier`.
- `PermissionService`: `CheckPermission`, `CheckPermissions`, `CheckAnyPermission`, `GetUserPermissions`, `AssignPermission`, and `RemovePermission`. Active superusers pass all permission checks.

The repository layer (`identity/repository`) defines `UserRepository`, `SessionRepository`, `TokenRepository`, `PermissionRepository`, and `GroupRepository`, plus optional interfaces for atomic and column-targeted writes:

- `UserMutations` and `UserEmailMutations`: column-targeted updates for login timestamps, profile changes, password changes, and compare-and-swap email updates. Without them, services fall back to full-row `Update`, which can overwrite concurrent changes.
- `AccountStateMutations` and `PasswordSessionMutations`: atomic account-state or password updates paired with session revocation.
- `TokenCommitRepository`: lets a custom token repository commit token consumption and the matching user update in one transaction. The built-in SQL repositories share a transaction when backed by the same `*db.DB`; custom token repositories without `TokenCommitRepository` consume the token before writing the user (fail-closed).
- `SessionActivityRepository`: updates `last_activity` without rewriting expiry.

## Creating users and testing

Create a superuser interactively from the CLI:

```bash
saz createsuperuser
```

The command reads configuration, connects to the database, prompts for username, email, and password (without terminal echo), calls `UserService.CreateUser` with `IsStaff: true` and `IsActive: true`, and then sets `IsSuperuser: true` via `UpdateUser`. `CreateUser` always creates non-superusers; promoting an account in Go requires `UpdateUser` with `IsSuperuser`.

For tests against PostgreSQL, `identity/testutils.SetupTestDB(t)` creates a temporary database, applies the embedded identity migrations, and drops the database in `t.Cleanup`. It reads `GOSAZ_TEST_DATABASE_URL` and skips if PostgreSQL is unreachable unless `GOSAZ_REQUIRE_DB=1` is set.

For in-process unit tests without PostgreSQL, migrate an in-memory SQLite database and wire `SetupIdentitySystem`:

```go
database, err := db.NewDBWithDriver("sqlite3", ":memory:", db.WithMaxOpenConns(1))
if err != nil {
	t.Fatal(err)
}
t.Cleanup(func() { _ = database.Close() })

if err := identity.Migrate(ctx, database); err != nil {
	t.Fatal(err)
}
identitySystem, err := identity.SetupIdentitySystem(database, nil)
if err != nil {
	t.Fatal(err)
}
```

## See also

- [API authentication](./api/authentication.md): REST API authenticators and JWT signing-key rotation
- [Security](./security.md): CSRF, sessions, secure headers, CORS, and production secret validation
- [Migrations](./migrations.md): application, framework, identity, and audit migration streams
- [Admin overview](./admin/overview.md): wiring `StaffLoginAuthenticator` and admin permissions
