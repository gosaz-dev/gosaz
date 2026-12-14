package api

import (
	"errors"
	"net/http"

	"github.com/gosaz-dev/gosaz/api/authentication"
	"github.com/gosaz-dev/gosaz/api/core"
	apierrors "github.com/gosaz-dev/gosaz/api/errors"
	"github.com/gosaz-dev/gosaz/api/exceptions"
)

// APIMiddleware creates middleware for API requests
func APIMiddleware() core.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Request is already wrapped by core if needed
			_ = core.NewRequest(r)

			// Recover from panics
			defer func() {
				if err := recover(); err != nil {
					// Convert panic to exception
					if apiErr, ok := err.(*exceptions.APIException); ok {
						apierrors.WriteError(w, r, apiErr)
					} else {
						apierrors.WriteError(w, r, exceptions.NewAPIException(
							http.StatusInternalServerError,
							"internal_error",
							"Internal server error",
							nil,
						))
					}
				}
			}()

			// Call next handler
			next.ServeHTTP(w, r)
		})
	}
}

// AuthenticationMiddleware creates middleware for authentication
func AuthenticationMiddleware(authClasses []authentication.Authentication) core.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if len(authClasses) > 0 {
				result, err := authentication.AuthenticateRequest(r, authClasses)
				if err != nil {
					if errors.Is(err, authentication.ErrCSRFCheckFailed) {
						apierrors.WriteError(w, r, exceptions.NewPermissionDenied(err.Error()))
						return
					}
					if authClasses[0] != nil {
						if challenge := authClasses[0].AuthenticateHeader(r); challenge != "" {
							w.Header().Set("WWW-Authenticate", challenge)
						}
					}
					apierrors.WriteError(w, r, exceptions.NewAuthenticationFailed(err.Error()))
					return
				}

				if result != nil {
					authentication.SetUserOnRequest(r, result.User)
					authentication.SetAuthOnRequest(r, result.Auth)
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}
