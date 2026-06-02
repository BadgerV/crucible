package middleware

import (
	"context"
	"net/http"

	"github.com/crucible/crucible/internal/app/auth"
	"github.com/crucible/crucible/internal/domain/user"
	"github.com/crucible/crucible/internal/httpapi/respond"
	"github.com/crucible/crucible/internal/security/sessioncookie"
)

type ctxKey string

const userKey ctxKey = "authenticated_user"

// AuthenticatedUser returns the authenticated user from the request context.
func AuthenticatedUser(r *http.Request) *user.User {
	u, _ := r.Context().Value(userKey).(*user.User)
	return u
}

// RequireAuth returns middleware that validates the session cookie and injects the user into the context.
func RequireAuth(svc *auth.Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, err := sessioncookie.Get(r)
			if err != nil {
				respond.Error(w, http.StatusUnauthorized, "unauthenticated", "no_session")
				return
			}

			tokenHash := sessioncookie.HashToken(token)
			result, err := svc.Me(r.Context(), tokenHash)
			if err != nil {
				sessioncookie.Clear(w)
				respond.Error(w, http.StatusUnauthorized, "unauthenticated", "invalid_session")
				return
			}

			ctx := context.WithValue(r.Context(), userKey, result.User)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
