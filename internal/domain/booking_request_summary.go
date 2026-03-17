package domain

import "time"

// BookingRequestSummary is the lightweight view returned in the list endpoint.
// It includes only what's needed to render a home-page card.
type BookingRequestSummary struct {
	ID              string
	Status          string
	TherapyType     string
	PreferredDate   time.Time
	TimeSlot        string
	TreatmentPlanID *string // non-nil when status is ASSIGNED — FE navigates directly to plan
	TherapistName   *string // non-nil when status is ASSIGNED
	CreatedAt       time.Time
}
