package auth

import (
	"net/http"
	"strings"

	commonauth "github.com/elvis902/physio-backend/internal/common/auth"
	"github.com/elvis902/physio-backend/internal/common/response"
)

func AuthMiddleware(tokenManager *TokenManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
			if authHeader == "" {
				response.Error(w, ErrAccessTokenMissing)
				return
			}

			parts := strings.Fields(authHeader)
			if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
				response.Error(w, ErrAccessTokenInvalid)
				return
			}

			tokenString := parts[1]

			claims, err := tokenManager.ValidateAccessToken(tokenString)
			if err != nil {
				response.Error(w, ErrAccessTokenInvalid)
				return
			}

			roles := claims.Roles
			if len(roles) == 0 && claims.PrimaryRole != "" {
				roles = []string{claims.PrimaryRole}
			}

			authUser := &commonauth.AuthUser{
				UserID:    claims.Subject,
				SessionID: claims.SessionID,
				UserType:  mapPrimaryRoleToUserType(claims.PrimaryRole),
				Roles:     roles,

				// Permissions can be populated later either:
				// 1. from token claims, or
				// 2. by loading from DB/cache inside auth middleware.
				Permissions: []string{},
			}

			ctx := commonauth.WithAuthUser(r.Context(), authUser)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func mapPrimaryRoleToUserType(primaryRole string) commonauth.UserType {
	switch primaryRole {
	case commonauth.RolePatient:
		return commonauth.UserTypePatient

	case commonauth.RoleTherapist:
		return commonauth.UserTypeTherapist

	case commonauth.RoleAdmin, commonauth.RoleSuperAdmin:
		return commonauth.UserTypeAdmin

	default:
		return commonauth.UserType(primaryRole)
	}
}