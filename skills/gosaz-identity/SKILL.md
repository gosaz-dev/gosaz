---
name: gosaz-identity
description: Implement authentication, password hashing, users, groups, permissions, sessions, and tokens in Gosaz using `github.com/gosaz-dev/gosaz/identity` and `saz auth`. Use when setting up user auth, password resets, `RequirePermission`, or `SetupIdentitySystem`. Do NOT use for REST API ViewSet serializer fields (use `gosaz-api`) or admin `ListDisplay` config (use `gosaz-admin`).
license: MIT
compatibility: Go 1.26.11+, PostgreSQL 15
metadata:
  author: gosaz-dev
  version: "0.2"
---

# Gosaz Identity & Authentication

`github.com/gosaz-dev/gosaz/identity` implements a repository + service + backend architecture for users, bcrypt password hashing, sessions, tokens, password resets, groups, and permissions.

## Golden Path

Scaffold auth into a project:

```bash
saz auth
```

Or wire `identity.SetupIdentitySystem` programmatically (after creating the
identity tables via `saz migrate identity` or `identity.Migrate`):

```go
if err := identity.Migrate(ctx, database); err != nil {
	return err
}
idSys, err := identity.SetupIdentitySystem(database, nil)
if err != nil {
	return err
}
```

Apply built-in identity tables from the CLI (tracked in `gosaz_identity_migrations`):

```bash
saz migrate identity
```

Password hashing & verification (`identity/password.go`):

```go
hashed, err := identity.HashPassword("s3cr3t-password")
ok := identity.CheckPassword("s3cr3t-password", hashed) // or identity.CheckPasswordHash("s3cr3t-password", hashed)
```

## Hard Guardrails

- **Identity tables are opt-in**: `identity.SetupIdentitySystem` requires 9 tables (`users`, `user_sessions`, `permissions`, `groups`, `user_permissions`, `user_groups`, `group_permissions`, `email_verification_tokens`, `password_reset_tokens`), tracked in `gosaz_identity_migrations`. `saz migrate up` applies them when `identity.enabled` is `true` (override with `--identity` or `--identity=false`); run `saz migrate identity` or `identity.Migrate(ctx, database)` to apply them standalone. Projects scaffolded with `saz auth` use their own generated `users` model and table instead and leave `identity.enabled` off.

- **No OAuth/OIDC, social login, or field-level permissions**: Only password/token/session auth and user/group/model permissions are implemented (`docs-site/docs/status.md`).
- **No custom user model**: `identity/repository/user.go` uses `identity/models.User`.
- **Avoid double-hashing**: `identity` guards against re-hashing strings with `$2a$`, `$2b$`, or `$2y$` bcrypt prefixes. `saz auth` scaffolds an editable `app/auth/api.go`, which subsequent `saz generate --api` runs preserve untouched.
- **`RequirePermission`**: Enforces `PermissionService.CheckPermission` with superuser (`IsSuperuser`) bypass and staff fallback.

## References

- [Identity repositories, services & backends](references/identity.md)
