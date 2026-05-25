package auth

import "errors"

var (
	ErrInvalidToken    = errors.New("invalid or expired token")
	ErrUserNotRegistered = errors.New("user not registered")
	ErrForbidden       = errors.New("forbidden")
	ErrUnauthorized    = errors.New("unauthorized")
	ErrMissingSession  = errors.New("missing session cookie")
)
