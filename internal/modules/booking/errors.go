package booking

import "errors"

var (
	ErrBookingNotFound = errors.New("booking not found")
	ErrInvalidInput    = errors.New("invalid input")
	ErrUpdateFailed    = errors.New("failed to update booking")
	ErrUnauthorized    = errors.New("unauthorized access to booking")
)
