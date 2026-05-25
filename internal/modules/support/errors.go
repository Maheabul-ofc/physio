package support

import "errors"

var (
	ErrGrievanceNotFound = errors.New("grievance not found")
	ErrInvalidInput      = errors.New("invalid input for grievance")
	ErrUpdateFailed      = errors.New("failed to update grievance")
	ErrUnauthorized      = errors.New("unauthorized to access this grievance")
)
