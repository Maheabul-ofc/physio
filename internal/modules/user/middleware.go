package user

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"github.com/elvis902/physio-backend/internal/infrastructure/firebase"
)

// contextKey is a private type to avoid context key collisions.
type contextKey string

const UserContextKey contextKey = "user"

func AuthMiddleware(userRepo UserRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// --- MOCK AUTH BYPASS (FOR LOCAL TESTING ONLY) ---
			mockUserID := r.Header.Get("X-Mock-User-ID")
			if mockUserID != "" {
				user, err := userRepo.GetByID(context.Background(), mockUserID)
				if err != nil || user == nil {
					log.Printf("Mock Auth failed for ID %s: err=%v", mockUserID, err)
				} else {
					next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), UserContextKey, user)))
					return
				}
			}
			
			cookie, err := r.Cookie("session")
			if err != nil || cookie.Value == "" {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(map[string]string{"error": "missing session cookie"})
				return
			}

			tokenString := cookie.Value
			ctx := r.Context()

			// Verify Firebase token
			token, err := firebase.AuthClient.VerifyIDToken(ctx, tokenString)
			if err != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(map[string]string{"error": "invalid or expired session"})
				return
			}

			// Load internal user
			user, err := userRepo.GetByFirebaseUID(ctx, token.UID)
			if err != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(map[string]string{"error": "user not registered"})
				return
			}

			// Attach user to context
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), UserContextKey, user)))
		})
	}
}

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
