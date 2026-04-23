package middleware

import (
	"encoding/json"
	"net/http"

	"github.com/elvis902/physio-backend/internal/domain"
)

// RequireRole is a composable middleware that must be used after AuthMiddleware.
// It checks the role of the already-loaded user and aborts with 403 if it doesn't match.
func RequireRole(role domain.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := r.Context().Value(UserContextKey).(*domain.User)
			if !ok || user == nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"}) //nolint:errcheck
				return
			}

			if user.Role != role {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusForbidden)
				json.NewEncoder(w).Encode(map[string]string{"error": "forbidden"}) //nolint:errcheck
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
