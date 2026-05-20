package matching

import "errors"

var (
	ErrNoTherapistFound = errors.New("no available therapist found for matching")
	ErrMatchingFailed   = errors.New("matching process failed")
	ErrInvalidBooking   = errors.New("invalid booking request for matching")
	ErrWorkerConflict   = errors.New("another matching process is already running for this request")
)
