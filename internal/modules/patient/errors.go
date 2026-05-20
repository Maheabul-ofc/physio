package patient

import "errors"

var (
	ErrPatientNotFound = errors.New("patient profile not found")
	ErrAddressNotFound = errors.New("address not found")
	ErrInvalidInput    = errors.New("invalid input")
	ErrUpdateFailed    = errors.New("failed to update patient profile")
)
