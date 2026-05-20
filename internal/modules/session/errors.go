package session

import "errors"

var (
	ErrSessionNotFound = errors.New("session not found")
	ErrInvalidOTP      = errors.New("invalid or expired OTP")
	ErrInvalidStatus   = errors.New("session is not in a valid state for this operation")
	ErrUpdateFailed    = errors.New("failed to update session")
)
