package user

import "errors"

var (
	ErrUserNotFound    = errors.New("user not found")
	ErrInvalidInput    = errors.New("invalid input")
	ErrUnauthorized    = errors.New("unauthorized access")
	ErrUpdateFailed    = errors.New("failed to update user")
	ErrProfileIncomplete = errors.New("user profile is incomplete")
)
