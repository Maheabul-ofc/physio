package middleware

import (
	"net/http"

	commonauth "github.com/elvis902/physio-backend/internal/common/auth"
	apperrors "github.com/elvis902/physio-backend/internal/common/errors"
	"github.com/elvis902/physio-backend/internal/common/response"
)

func RequirePermission(requiredPermission string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authUser, err := commonauth.RequireAuthUserFromRequest(r)
			if err != nil {
				response.Error(w, apperrors.Unauthorized(""))
				return
			}

			if requiredPermission == "" {
				response.Error(w, apperrors.Forbidden("Permission is required for this route"))
				return
			}

			if !authUser.HasPermission(requiredPermission) {
				response.Error(w, apperrors.Forbidden("You do not have permission to perform this action"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func RequireAnyPermission(requiredPermissions ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authUser, err := commonauth.RequireAuthUserFromRequest(r)
			if err != nil {
				response.Error(w, apperrors.Unauthorized(""))
				return
			}

			if len(requiredPermissions) == 0 {
				response.Error(w, apperrors.Forbidden("Permission is required for this route"))
				return
			}

			if !authUser.HasAnyPermission(requiredPermissions...) {
				response.Error(w, apperrors.Forbidden("You do not have permission to perform this action"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}