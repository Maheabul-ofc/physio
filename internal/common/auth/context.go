package auth

import (
	"context"
	"errors"
	"net/http"
)

type contextKey string

const authUserContextKey contextKey = "auth_user"

type UserType string

const (
	UserTypePatient   UserType = "PATIENT"
	UserTypeTherapist UserType = "THERAPIST"
	UserTypeAdmin     UserType = "ADMIN"
)

const (
	RolePatient    = "PATIENT"
	RoleTherapist  = "THERAPIST"
	RoleAdmin      = "ADMIN"
	RoleSuperAdmin = "SUPER_ADMIN"
)

type AuthUser struct {
	UserID      string   `json:"user_id"`
	UserType    UserType `json:"user_type"`
	SessionID   string   `json:"session_id,omitempty"`
	Roles       []string `json:"roles,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
}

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

func (u *AuthUser) HasRole(role string) bool {
	if u == nil {
		return false
	}

	for _, userRole := range u.Roles {
		if userRole == role {
			return true
		}
	}

	return false
}

func (u *AuthUser) HasAnyRole(roles ...string) bool {
	if u == nil {
		return false
	}

	for _, role := range roles {
		if u.HasRole(role) {
			return true
		}
	}

	return false
}

func (u *AuthUser) HasPermission(permission string) bool {
	if u == nil {
		return false
	}

	for _, userPermission := range u.Permissions {
		if userPermission == permission {
			return true
		}
	}

	return false
}

func (u *AuthUser) HasAnyPermission(permissions ...string) bool {
	if u == nil {
		return false
	}

	for _, permission := range permissions {
		if u.HasPermission(permission) {
			return true
		}
	}

	return false
}