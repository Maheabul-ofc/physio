package treatment

import "errors"

var (
	ErrTreatmentPlanNotFound = errors.New("treatment plan not found")
	ErrInvalidInput          = errors.New("invalid input for treatment plan")
	ErrUpdateFailed          = errors.New("failed to update treatment plan")
	ErrNotEligible           = errors.New("treatment plan not eligible for this operation")
	ErrExtensionConflict     = errors.New("an extension request is already pending")
)
