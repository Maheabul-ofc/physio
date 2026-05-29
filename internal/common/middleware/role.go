package middleware

import (
	"net/http"

	commonauth "github.com/elvis902/physio-backend/internal/common/auth"
	apperrors "github.com/elvis902/physio-backend/internal/common/errors"
	"github.com/elvis902/physio-backend/internal/common/response"
)

func RequireRole(allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authUser, err := commonauth.RequireAuthUserFromRequest(r)
			if err != nil {
				response.Error(w, apperrors.Unauthorized(""))
				return
			}

			if len(allowedRoles) == 0 {
				response.Error(w, apperrors.Forbidden("No role is allowed for this route"))
				return
			}

			if !authUser.HasAnyRole(allowedRoles...) {
				response.Error(w, apperrors.Forbidden("You do not have access to this resource"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}