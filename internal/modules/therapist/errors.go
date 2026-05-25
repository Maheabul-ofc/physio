package therapist

import "errors"

var (
	ErrTherapistNotFound = errors.New("therapist profile not found")
	ErrInvalidInput      = errors.New("invalid input")
	ErrUpdateFailed      = errors.New("failed to update therapist profile")
	ErrForbidden         = errors.New("forbidden")
)
