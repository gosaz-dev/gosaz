# Identity Architecture (`identity/`)

## Database Tables & Migrations

`identity.SetupIdentitySystem` reads and writes nine tables:

- `users`, `user_sessions`
- `permissions`, `groups`, `user_permissions`, `user_groups`, `group_permissions`
- `email_verification_tokens`, `password_reset_tokens`

Embedded PostgreSQL and SQLite migrations are tracked in `gosaz_identity_migrations` (separate from `gosaz_migrations` and `gosaz_framework_migrations`):

- **CLI**: `saz migrate up` applies built-in identity migrations when `identity.enabled` is `true` (override with `--identity` or `--identity=false`). Run `saz migrate identity` to apply them standalone; `saz migrate status` reports the identity version once `gosaz_identity_migrations` exists.
- **Go API**: `identity.Migrate(ctx, database)`, `identity.Version(ctx, database)`, `identity.LatestVersion(driver)`, and `identity.CheckMigrated(ctx, database)`.
- **`saz auth` projects**: Use their own generated `users` model and migrations instead and leave `identity.enabled` off.

## Components Created by `identity.SetupIdentitySystem(database, cfg)`

- **Repositories (`identity/repository/`)**: `UserRepo`, `SessionRepo`, `TokenRepo`, `PermissionRepo`, `GroupRepo`
- **Services (`identity/service/`)**: `UserService`, `AuthService`, `PasswordService` (password reset is a service API via `RequestPasswordReset`, requiring a `service.PasswordResetNotifier` from `service.NewPasswordServiceWithNotifier`), `PermissionService`
- **Backends (`identity/backends/`)**: `PasswordBackend`, `TokenBackend` registered on `BackendRegistry`
- **HTTP Handlers & Middleware (`identity/handlers/`, `identity/middleware/`)**: Auth routes (`/api/auth/register`, `/login`, `/logout`, `/me`), user CRUD routes (`/api/users`), authentication middleware, and `RequirePermission` (there is no built-in HTTP password-reset handler)

## Integration with Admin & API

- **Admin**: Add a custom authenticator via `adminSite.SetLoginAuthenticator(...)` (runs first, then falls back to `GOSAZ_ADMIN_USERNAME`/`GOSAZ_ADMIN_PASSWORD` on `rest.ErrInvalidLogin` if those env vars are set).
- **REST API**: Configure `ViewSetConfig.Authentication` (`api/authentication`) and `ViewSetConfig.Permissions` (`api/permissions`).
