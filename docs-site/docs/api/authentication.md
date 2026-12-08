---
title: Authentication
description: Configure REST API authenticators, read authenticated principals in handlers, and rotate JWT signing keys.
---

# Authentication

REST API authentication identifies the caller on each request before permissions and throttles run. Package `github.com/gosaz-dev/gosaz/api/authentication` ships five authenticators: token, JWT, session, HTTP Basic, and API key.

## Attach authenticators

Set authenticators on one viewset or as the global default for viewsets whose `Authentication` field is `nil`:

```go
package catalog

import (
	"github.com/gosaz-dev/gosaz/api"
	"github.com/gosaz-dev/gosaz/api/authentication"
)

func configureAuth(vs *api.BaseViewSet, secret []byte, lookup func(authentication.JWTClaims) (interface{}, error)) {
	// Global default for viewsets that leave Authentication nil.
	api.SetDefaultAuthentication(
		authentication.NewJWTAuthentication(secret, lookup),
	)

	// Override on a single viewset.
	vs.Authentication = []authentication.Authentication{
		authentication.NewJWTAuthentication(secret, lookup),
		authentication.NewAPIKeyAuthentication(lookupAPIKey),
	}
}
```

A `nil` slice on `vs.Authentication` inherits the global defaults from `api.SetDefaultAuthentication`. A non-nil empty slice (`vs.Authentication = []authentication.Authentication{}`) disables authentication for that viewset even when defaults are configured.

For plain `http.Handler` routes outside a viewset, mount `api.AuthenticationMiddleware(authClasses)`. It runs the same `authentication.AuthenticateRequest` loop, attaches the user and credentials to the request context on success, and writes a `401` problem response via `api/errors.WriteError` when credentials fail.

## Resolution order and failures

`authentication.AuthenticateRequest` tries each configured authenticator in order:

- Returning `(*AuthResult, nil)` stops the loop and authenticates the request.
- Returning `(nil, nil)` means the request did not carry credentials for that scheme, so the loop tries the next authenticator.
- Returning `(nil, err)` stops the loop immediately and answers `401` (`AUTHENTICATION_FAILED`) before permissions run. Invalid credentials never fall through to later authenticators.

If no authenticator matches, the request continues as unauthenticated and the permission layer decides whether to allow it or reject it with `401` or `403`. See [Permissions](./permissions.md) for how `WWW-Authenticate` headers affect that status code.

## Built-in authenticators

| Authenticator | Constructor | Credential source | `WWW-Authenticate` |
|---|---|---|---|
| `TokenAuthentication` | `NewTokenAuthentication(tokenLookup)` | `Authorization: Token <token>` | `Token` |
| `JWTAuthentication` | `NewJWTAuthentication(secretKey, userLookup)` | `Authorization: Bearer <token>` | `Bearer` |
| `SessionAuthentication` | `NewSessionAuthentication(sessionManager)` | `sessionManager.GetUser(r)` | *(none)* |
| `BasicAuthentication` | `NewBasicAuthentication(userLookup)` | `Authorization: Basic <base64>` | `Basic realm="api"` | <!-- check-style: ok -->
| `APIKeyAuthentication` | `NewAPIKeyAuthentication(keyLookup)` | `X-API-Key` header, then `api_key` query param | *(none)* |

### Token authentication

`TokenAuthentication` reads `Authorization: Token <token>` (the scheme name is matched case-insensitively) and calls `TokenLookup(token)`. If a token is present and `TokenLookup` returns `(nil, nil)`, `TokenAuthentication` returns `authentication.ErrInvalidToken` (`401`) rather than falling through.

### JWT authentication

`JWTAuthentication` reads `Authorization: Bearer <token>` and verifies HS256 signatures with `github.com/golang-jwt/jwt/v5`. A malformed `Bearer` header returns an error (`401`) without falling through.

`SignToken(claims authentication.JWTClaims) (string, error)` signs a token with `SecretKey` and sets the `kid` header when `CurrentKeyID` is non-empty. To use a different signing algorithm or custom verification logic, assign `ValidateToken func(tokenString string, secretKey []byte) (JWTClaims, error)` on the struct.

If `UserLookup` returns `(nil, nil)`, `JWTAuthentication` returns `(nil, nil)` (unauthenticated) so permissions reject the request.

### Session authentication

`SessionAuthentication` wraps any value implementing `GetUser(r *http.Request) (interface{}, error)`. It emits no `WWW-Authenticate` challenge.

### HTTP Basic authentication

`BasicAuthentication` decodes `Authorization: Basic <base64(username:password)>` and calls `UserLookup(username, password)`. Invalid base64 or a missing colon returns an error (`401`). An empty username or password returns `(nil, nil)`.

### API key authentication

`APIKeyAuthentication` checks `HeaderName` (default `"X-API-Key"`) first and falls back to `QueryParamName` (default `"api_key"`). Set either field to `""` to disable that source. It emits no `WWW-Authenticate` challenge.

```go
apiKeyAuth := authentication.NewAPIKeyAuthentication(lookupAPIKey)
apiKeyAuth.QueryParamName = "" // require the X-API-Key header only
```

### Account state checks

All five authenticators reject disabled or locked accounts after lookup. If the user value implements `AccountStateError() error` (as `*identity/models.User` does) and returns a non-nil error, authentication fails with `401`.

## Reading the principal in handlers

When authentication succeeds, `BaseViewSet` calls `authentication.SetUserOnRequest` and `authentication.SetAuthOnRequest`. Inside `api/core.WithUser`, Gosaz stores the raw user value and adapts it into a `principal.Principal` from `github.com/gosaz-dev/gosaz/identity/principal`:

- `*identity/models.User` is adapted with `principal.FromUser`, populating `ID`, `KindUser`, `DisplayName`, and the `"staff"` / `"superuser"` roles.
- Any other user type is adapted with `principal.FromBackend`, which reads `GetID() string`, `GetID() int64`, or struct field `ID` / `Id`; reads `GetDisplayName() string` or `Username`; extracts `"staff"`, `"superuser"`, and `"admin"` roles from `IsStaff`, `IsSuperuser`, and `IsAdmin` bool methods or fields; and rejects values with a non-nil `AccountStateError()`, `IsActive == false`, or `IsLocked == true`.
- Values that cannot be adapted fall back to `principal.Anonymous()`.

Read the principal, raw user, or credential from the request in a handler:

```go
import (
	"net/http"

	"github.com/gosaz-dev/gosaz/api/authentication"
	"github.com/gosaz-dev/gosaz/identity/principal"
)

func handleCurrentOrder(w http.ResponseWriter, r *http.Request) {
	// api/core.PrincipalFromContext is a wrapper for principal.PrincipalFromContext.
	actor, ok := principal.PrincipalFromContext(r.Context())
	if !ok || actor.Kind != principal.KindUser {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	rawUser, _ := authentication.GetUserFromRequest(r)
	rawToken, _ := authentication.GetAuthFromRequest(r)
	_, _ = rawUser, rawToken
}
```

## Rotating JWT signing keys

`JWTAuthentication` supports rotating HS256 signing keys without invalidating existing tokens before they expire. Set the active signing key through the `GOSAZ_SECURITY_SECRET_KEY` environment variable (do not use `${...}` placeholders in YAML; Viper does not expand them and treats literal `${...}` strings as signing keys). Configure the current key ID and rotation window in `config.yaml`:

```yaml
security:
  secret_key_id: "key-2026-04"
  token_max_lifetime: 24h
  previous_secret_keys:
    - id: "key-2026-01"
      key: "replace-with-previous-secret-or-wire-in-go"
      verify_until: "2026-05-01T00:00:00Z"
```

Values in `security.previous_secret_keys` are read literally from YAML; in production, load previous key material from your secret manager or environment variables in Go when constructing `authentication.JWTVerificationKey` values.

Wire those settings into `authentication.NewJWTAuthenticationWithKeys`:

```go
prev := make([]authentication.JWTVerificationKey, 0, len(settings.Security.PreviousSecretKeys))
for _, k := range settings.Security.PreviousSecretKeys {
	prev = append(prev, authentication.JWTVerificationKey{
		ID:          k.ID,
		Key:         []byte(k.Key),
		VerifyUntil: k.VerifyUntil,
	})
}

jwtAuth := authentication.NewJWTAuthenticationWithKeys(
	settings.Security.SecretKeyID,
	[]byte(settings.Security.SecretKey),
	prev,
	lookupUser,
)
```

Key rotation rules enforced by `JWTAuthentication`:

- `SignToken` always signs with `SecretKey` and writes `CurrentKeyID` into the JWT `kid` header. Previous keys are never used to sign tokens.
- Verification matches the token's `kid` against `CurrentKeyID`, then against `VerificationKeys`. A previous key is accepted only while `time.Now().Before(key.VerifyUntil)`; at and after `VerifyUntil`, tokens signed with that key fail with `JWT signing key has expired`.
- When `CurrentKeyID` or `VerificationKeys` is non-empty, tokens missing a `kid` header are rejected (`JWT key ID is required`).
- `verify_until` in config files is parsed as RFC 3339.

:::note
If you scaffold authentication with `saz auth`, the generated `app/auth/api.go` exposes `RegisterAuthAPIWithSecuritySettings`, which builds `NewJWTAuthenticationWithKeys` from `config.SecuritySettings`. It requires `security.secret_key` to be at least 32 bytes and requires `security.secret_key_id` whenever `previous_secret_keys` is non-empty.
:::

## Writing a custom authenticator

Implement the `authentication.Authentication` interface:

```go
type Authentication interface {
	Authenticate(r *http.Request) (*AuthResult, error)
	AuthenticateHeader(r *http.Request) string
}
```

Return `(nil, nil)` when your scheme does not apply to the request, `(authentication.NewAuthResult(user, creds), nil)` on success, and `(nil, err)` when the client sent invalid credentials for your scheme.

## See also

- [Permissions](./permissions.md)
- [Throttling](./throttling.md)
- [Identity](../identity.md)
- [Security](../security.md)
