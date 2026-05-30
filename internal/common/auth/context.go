package auth

import (
	"context"
	"errors"
	"net/http"
)

type contextKey string

const authUserContextKey contextKey = "auth_user"

// WithAuthUser stores authenticated user info inside request context.
// This should be called from Auth middleware after token/session validation.
func WithAuthUser(ctx context.Context, user *AuthUser) context.Context {
	return context.WithValue(ctx, authUserContextKey, user)
}

// GetAuthUser reads authenticated user info from context.
// Use this when auth may or may not exist.
func GetAuthUser(ctx context.Context) (*AuthUser, bool) {
	value := ctx.Value(authUserContextKey)
	if value == nil {
		return nil, false
	}

	user, ok := value.(*AuthUser)
	if !ok || user == nil {
		return nil, false
	}

	return user, true
}

// GetAuthUserFromRequest reads authenticated user info from http request.
func GetAuthUserFromRequest(r *http.Request) (*AuthUser, bool) {
	if r == nil {
		return nil, false
	}

	return GetAuthUser(r.Context())
}

// RequireAuthUser reads authenticated user info from context.
// Use this in protected handlers where auth is mandatory.
func RequireAuthUser(ctx context.Context) (*AuthUser, error) {
	user, ok := GetAuthUser(ctx)
	if !ok {
		return nil, errors.New("authenticated user not found in context")
	}

	return user, nil
}

// RequireAuthUserFromRequest reads authenticated user info from http request.
// Use this in controllers/handlers.
func RequireAuthUserFromRequest(r *http.Request) (*AuthUser, error) {
	if r == nil {
		return nil, errors.New("request is nil")
	}

	return RequireAuthUser(r.Context())
}