package user

import (
	"context"
	"encoding/json"
	"net/http"

	commonauth "github.com/elvis902/physio-backend/internal/common/auth"
)

// contextKey is a private type to avoid context key collisions.
type contextKey string

const UserContextKey contextKey = "user"

// InjectUser retrieves the authenticated user from the database and stores it in the context.
func InjectUser(repo UserRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authUser, err := commonauth.RequireAuthUserFromRequest(r)
			if err != nil {
				// No authenticated user in context, proceed (RequireRole will block if protected)
				next.ServeHTTP(w, r)
				return
			}

			u, err := repo.GetByID(r.Context(), authUser.UserID)
			if err != nil {
				// Proceed (RequireRole will fail because u is nil)
				next.ServeHTTP(w, r)
				return
			}

			ctx := context.WithValue(r.Context(), UserContextKey, u)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole enforces that the authenticated user has the specified role.
func RequireRole(role Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, ok := r.Context().Value(UserContextKey).(*User)
			if !ok || u == nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
				return
			}

			if u.Role != role {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusForbidden)
				json.NewEncoder(w).Encode(map[string]string{"error": "forbidden"})
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
