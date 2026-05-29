package middleware

import (
	"log"
	"net/http"
	"runtime/debug"

	apperrors "github.com/elvis902/physio-backend/internal/common/errors"
	"github.com/elvis902/physio-backend/internal/common/response"
)

// Recover catches panic from downstream handlers/middleware,
// logs the panic internally, and returns a safe 500 response.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				requestID := GetRequestID(r)

				log.Printf(
					"panic recovered request_id=%s method=%s path=%s panic=%v stack=%s",
					requestID,
					r.Method,
					r.URL.Path,
					rec,
					string(debug.Stack()),
				)

				response.Error(w, apperrors.InternalServerError())
			}
		}()

		next.ServeHTTP(w, r)
	})
}