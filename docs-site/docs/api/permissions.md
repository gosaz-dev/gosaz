---
title: Go REST API and object permissions
sidebar_label: Permissions
description: Control Go REST viewset and per-object access with built-in permission classes, default authorization rules, and custom permission checks.
keywords: [go api permissions, go object level permissions, go authorization, gosaz permissions]
---

# Permissions

Permissions run on every `BaseViewSet` action after authentication and before throttling. Package `github.com/gosaz-dev/gosaz/api/permissions` provides six built-in permission classes.

## Attach permissions

Set permissions on a single viewset or globally as defaults:

```go
package catalog

import (
	"github.com/gosaz-dev/gosaz/api"
	"github.com/gosaz-dev/gosaz/api/permissions"
)

func configurePermissions(vs *api.BaseViewSet) {
	// Default for viewsets that leave Permissions nil.
	api.SetDefaultPermissions(permissions.NewIsAuthenticated())

	// Override on one viewset: every permission in the slice must pass.
	vs.Permissions = []permissions.Permission{
		permissions.NewIsAuthenticated(),
		permissions.NewIsOwnerOrReadOnly("owner_id"),
	}
}
```

By default, `api.DefaultSettings().DefaultPermissions` is empty, which allows all requests. Always configure explicit defaults or per-viewset permissions on non-public endpoints.

- `vs.Permissions == nil` inherits the global defaults from `api.SetDefaultPermissions`.
- `vs.Permissions = []permissions.Permission{}` (non-nil empty slice) disables permission checks on that viewset even when global defaults are set.
- Every built-in permission uses pointer receivers, so pass constructors such as `permissions.NewIsAuthenticated()` or `&permissions.IsAuthenticated{}` rather than value literals.

## Combining permissions

`BaseViewSet` evaluates `vs.Permissions` with logical AND (`permissions.CheckPermissions` and `permissions.CheckObjectPermissions`). Every permission in the slice must return `true`; the first failing permission supplies the error message.

There is no built-in OR combinator. To allow access when either of two rules passes, implement a custom `permissions.Permission` type that checks both.

## Built-in permission classes

| Class | Constructor | View check (`HasPermission`) | Object check (`HasObjectPermission`) |
|---|---|---|---|
| `AllowAny` | `NewAllowAny()` | Always `true` | Always `true` |
| `IsAuthenticated` | `NewIsAuthenticated()` | Authenticated `KindUser` principal, or active legacy user (`IsActive == true`) | Same as view check |
| `IsAuthenticatedOrReadOnly` | `NewIsAuthenticatedOrReadOnly()` | `true` for `GET`, `HEAD`, `OPTIONS`; otherwise requires authentication | Same as view check |
| `IsAdminUser` | `NewIsAdminUser()` | Authenticated user with `staff`, `superuser`, or `admin` role (or `IsAdmin`/`IsStaff`/`IsSuperuser` bool member) | Same as view check |
| `IsStaffUser` | `NewIsStaffUser()` | Same check as `IsAdminUser` | Same as view check |
| `IsOwnerOrReadOnly` | `NewIsOwnerOrReadOnly(ownerField)` | `true` for `GET`, `HEAD`, `OPTIONS`; otherwise requires authentication | `true` for safe methods; on writes, user ID must equal object owner ID |

Safe methods are `GET`, `HEAD`, and `OPTIONS` (`permissions.SAFE_METHODS`, checked with `permissions.IsSafeMethod(r.Method)`).

### `IsOwnerOrReadOnly` field resolution

`IsOwnerOrReadOnly` exposes two configuration fields:

- `OwnerField`: field name on the target object. When empty, Gosaz tries `user_id`, `owner_id`, `UserID`, and `OwnerID` in order. Lookup checks the exact Go field name, then `db` and `json` struct tags (including fields promoted from embedded `<Model>Generated` structs), then a case-insensitive Go field name.
- `UserIDField`: field name on the authenticated user (default `"id"`). `IsOwnerOrReadOnly` calls `GetID()` on the user first if present, then falls back to `UserIDField`.

Owner and user IDs are compared with `reflect.DeepEqual`, so both values must share the same Go type (for example `int64` on both sides).

## Object-level permissions and `List`

On `Retrieve`, `Update`, `PartialUpdate`, and `Destroy`, `BaseViewSet` loads the record and runs `checkObjectPermissions(r, obj)` before returning or modifying it.

On `List`, `BaseViewSet` checks whether any active permission can filter individual rows. It tests each permission for the optional `permissions.ObjectRuleReporter` interface:

```go
type ObjectRuleReporter interface {
	HasObjectRules(r *http.Request) bool
}
```

If every permission implements `ObjectRuleReporter` and returns `false`, `List` runs SQL `COUNT`, `OFFSET`, and `LIMIT` in the database. If any permission does not implement `ObjectRuleReporter` or returns `true`, `List` loads all filtered rows into memory, keeps only rows that pass `checkObjectPermissions`, and slices the requested page from the visible rows so `count` and pagination links do not leak hidden records.

All five view-only built-in permissions return `false` from `HasObjectRules`. `IsOwnerOrReadOnly` returns `!IsSafeMethod(r.Method)` (`false` on `GET`).

:::warning
Any custom permission that omits `HasObjectRules` forces `BaseViewSet.List` to load the entire filtered table into memory before slicing the page. Implement `HasObjectRules(*http.Request) bool` returning `false` on custom permissions that only inspect the request.
:::

## Denied responses (`401` vs `403`)

Invalid credentials fail during authentication with `401` (`AUTHENTICATION_FAILED`) before permissions run. When a request reaches permissions and is denied, `BaseViewSet` chooses the status code as follows:

- Unauthenticated request, first authenticator returns a non-empty `AuthenticateHeader(r)` (`Token`, `Bearer`, or `Basic realm="api"`): returns `401` (`TOKEN_MISSING`, title `Not Authenticated`) and sets the `WWW-Authenticate` header. Only the first configured authenticator is consulted. <!-- check-style: ok -->
- Unauthenticated request, no authenticators configured or first authenticator returns `""` (`SessionAuthentication`, `APIKeyAuthentication`): returns `403` (`PERMISSION_DENIED`).
- Authenticated caller lacking the permission: always returns `403` (`PERMISSION_DENIED`).

## Writing a custom permission

Implement `permissions.Permission` (and `ObjectRuleReporter` when your permission does not vary per row):

```go
package catalog

import (
	"net/http"

	"github.com/gosaz-dev/gosaz/api/permissions"
	"github.com/gosaz-dev/gosaz/identity/principal"
)

type CanPublish struct{}

func (*CanPublish) HasObjectRules(*http.Request) bool { return false }

func (*CanPublish) HasPermission(r *http.Request, view permissions.ViewSet) bool {
	if view.GetAction() == "list" || view.GetAction() == "retrieve" {
		return true
	}
	actor, ok := principal.PrincipalFromContext(r.Context())
	if !ok || actor.Kind != principal.KindUser {
		return false
	}
	for _, perm := range actor.Permissions() {
		if perm == "catalog.publish" {
			return true
		}
	}
	return false
}

func (p *CanPublish) HasObjectPermission(r *http.Request, view permissions.ViewSet, _ interface{}) bool {
	return p.HasPermission(r, view)
}

func (*CanPublish) GetMessage() string { return "Publish permission required" }
func (*CanPublish) GetCode() string    { return "permission_denied" }
```

## See also

- [Authentication](./authentication.md)
- [Throttling](./throttling.md)
- [Errors](./errors.md)
- [Security](../security.md)
