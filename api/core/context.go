package core

import (
	"context"

	apierrors "github.com/gosaz-dev/gosaz/api/errors"
	"github.com/gosaz-dev/gosaz/identity/models"
	"github.com/gosaz-dev/gosaz/identity/principal"
)

// Context keys for storing API-specific values
type contextKey string

const (
	// UserKey is the context key for the authenticated user
	UserKey contextKey = "api_user"
	// AuthKey is the context key for authentication credentials
	AuthKey contextKey = "api_auth"
	// ViewSetKey is the context key for the current viewset
	ViewSetKey contextKey = "api_viewset"
	// ActionKey is the context key for the current action
	ActionKey contextKey = "api_action"
	// CSRFCheckedKey marks a request as having passed CSRF verification.
	CSRFCheckedKey contextKey = "api_csrf_checked"
)

// WithUser adds a user to the context
func WithUser(ctx context.Context, user interface{}) context.Context {
	ctx = context.WithValue(ctx, UserKey, user)
	switch p := user.(type) {
	case principal.Principal:
		return WithPrincipal(ctx, p)
	case *principal.Principal:
		if p != nil {
			return WithPrincipal(ctx, *p)
		}
	}
	if modelUser, ok := user.(*models.User); ok {
		if p, err := principal.FromUser(modelUser); err == nil {
			return WithPrincipal(ctx, p)
		}
		return principal.WithPrincipal(ctx, principal.Anonymous())
	}
	if p, ok := principal.FromBackend(user); ok {
		return WithPrincipal(ctx, p)
	}
	if existing, ok := principal.PrincipalFromContext(ctx); ok && existing.Kind != principal.KindAnonymous {
		return WithPrincipal(ctx, existing)
	}
	return principal.WithPrincipal(ctx, principal.Anonymous())
}

// WithPrincipal adds a principal to the request context.
func WithPrincipal(ctx context.Context, p principal.Principal) context.Context {
	ctx = principal.WithPrincipal(ctx, p)
	if p.Kind != principal.KindAnonymous && p.ID != "" {
		ctx = apierrors.WithIdempotencyScope(ctx, string(p.Kind)+":"+p.ID)
	}
	return ctx
}

// PrincipalFromContext retrieves the request principal.
func PrincipalFromContext(ctx context.Context) (principal.Principal, bool) {
	return principal.PrincipalFromContext(ctx)
}

// UserFromContext retrieves the user from context
func UserFromContext(ctx context.Context) (interface{}, bool) {
	user := ctx.Value(UserKey)
	return user, user != nil
}

// WithAuth adds authentication credentials to the context
func WithAuth(ctx context.Context, auth interface{}) context.Context {
	return context.WithValue(ctx, AuthKey, auth)
}

// AuthFromContext retrieves authentication credentials from context
func AuthFromContext(ctx context.Context) (interface{}, bool) {
	auth := ctx.Value(AuthKey)
	return auth, auth != nil
}

// WithViewSet adds a viewset to the context
func WithViewSet(ctx context.Context, viewset interface{}) context.Context {
	return context.WithValue(ctx, ViewSetKey, viewset)
}

// ViewSetFromContext retrieves the viewset from context
func ViewSetFromContext(ctx context.Context) (interface{}, bool) {
	viewset := ctx.Value(ViewSetKey)
	return viewset, viewset != nil
}

// WithAction adds an action name to the context
func WithAction(ctx context.Context, action string) context.Context {
	return context.WithValue(ctx, ActionKey, action)
}

// ActionFromContext retrieves the action name from context
func ActionFromContext(ctx context.Context) (string, bool) {
	action := ctx.Value(ActionKey)
	if action == nil {
		return "", false
	}
	if s, ok := action.(string); ok {
		return s, true
	}
	return "", false
}

// WithCSRFChecked marks ctx as having passed CSRF verification.
func WithCSRFChecked(ctx context.Context) context.Context {
	return context.WithValue(ctx, CSRFCheckedKey, true)
}

// CSRFChecked reports whether ctx was marked as having passed CSRF verification.
func CSRFChecked(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	checked, _ := ctx.Value(CSRFCheckedKey).(bool)
	return checked
}
