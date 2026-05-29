package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

const RequestIDHeader = "X-Request-ID"

type contextKey string

const requestIDContextKey contextKey = "request_id"

// RequestID adds a unique request ID to every request.
//
// Behavior:
// 1. If client sends X-Request-ID, reuse it.
// 2. If not present, generate a new UUID.
// 3. Store it in request context.
// 4. Add it to response header.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := strings.TrimSpace(r.Header.Get(RequestIDHeader))

		if requestID == "" || isInvalidRequestID(requestID) {
			requestID = uuid.NewString()
		}

		w.Header().Set(RequestIDHeader, requestID)

		ctx := context.WithValue(r.Context(), requestIDContextKey, requestID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetRequestID returns request_id from request context.
// Useful for logger, recover middleware, error responses, etc.
func GetRequestID(r *http.Request) string {
	value := r.Context().Value(requestIDContextKey)
	if value == nil {
		return ""
	}

	requestID, ok := value.(string)
	if !ok {
		return ""
	}

	return requestID
}

// isInvalidRequestID protects against very large or malformed incoming headers.
func isInvalidRequestID(requestID string) bool {
	if len(requestID) > 128 {
		return true
	}

	if strings.ContainsAny(requestID, "\r\n") {
		return true
	}

	return false
}