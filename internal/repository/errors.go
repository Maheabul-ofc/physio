package repository

import "errors"

// ErrBookingNotPending is returned when AssignTherapist is called on a booking
// that is no longer in PENDING status (already matched, cancelled, etc.).
var ErrBookingNotPending = errors.New("booking request is not in PENDING status")

// ErrTreatmentPlanNotEligible is returned when a state-transition action (pause/resume/cancel)
// is attempted on a plan that is not in the required state, or does not belong to the patient.
var ErrTreatmentPlanNotEligible = errors.New("treatment plan is not eligible for this action")
