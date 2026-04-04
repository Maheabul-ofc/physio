package domain

import "time"

// ExtensionRequest represents a request to extend a treatment plan with more sessions.
type ExtensionRequest struct {
	ID              string
	TreatmentPlanID string
	Type            string // THERAPIST_RECOMMENDED / PATIENT_INITIATED
	Status          string // PENDING / APPROVED / DENIED

	// Schedule fields (set by requester)
	RequestedSessions     int
	FrequencyIntervalDays int
	FirstSessionStartDate time.Time

	// Therapist context
	TherapistRecommendedSessions *int

	// Patient context
	Reason *string

	// Review trail
	ReviewedBy   *string
	ReviewedAt   *time.Time
	DenialReason *string

	CreatedAt time.Time
}

// RespondExtensionRequestDTO defines the expected JSON payload when a therapist responds.
type RespondExtensionRequestDTO struct {
	Status       string  `json:"status" binding:"required,oneof=APPROVED DENIED"`
	DenialReason *string `json:"denialReason,omitempty"`
}
