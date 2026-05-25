package treatment

import (
	"time"
)

type TreatmentStatus string

const (
	StatusActive    TreatmentStatus = "ACTIVE"
	StatusPaused    TreatmentStatus = "PAUSED"
	StatusCompleted TreatmentStatus = "COMPLETED"
	StatusCancelled TreatmentStatus = "CANCELLED"
)

type TreatmentPlan struct {
	ID                    string          `json:"id"`
	BookingRequestID      string          `json:"booking_request_id"`
	PatientID             string          `json:"patient_id"`
	TherapistID           string          `json:"therapist_id"`
	TherapyType           string          `json:"therapy_type"`
	Status                TreatmentStatus `json:"status"`
	TotalSessions         int             `json:"total_sessions"`
	SessionsCompleted     int             `json:"sessions_completed"`
	FrequencyIntervalDays int             `json:"frequency_interval_days"`
	StartDate             time.Time       `json:"start_date"`
	EndDate               *time.Time      `json:"end_date"`
	PausedAt              *time.Time      `json:"paused_at"`
	PauseUntil            *time.Time      `json:"pause_until"`
	CreatedAt             time.Time       `json:"created_at"`
	UpdatedAt             time.Time       `json:"updated_at"`
}

type ExtensionStatus string

const (
	ExtensionPending  ExtensionStatus = "PENDING"
	ExtensionApproved ExtensionStatus = "APPROVED"
	ExtensionRejected ExtensionStatus = "REJECTED"
)

type ExtensionRequest struct {
	ID                    string          `json:"id"`
	TreatmentPlanID       string          `json:"treatment_plan_id"`
	RequestedSessions     int             `json:"requested_sessions"`
	FrequencyIntervalDays int             `json:"frequency_interval_days"`
	FirstSessionStartDate time.Time       `json:"first_session_start_date"`
	Status                ExtensionStatus `json:"status"`
	Reason                string          `json:"reason"`
	RejectReason          *string         `json:"reject_reason"`
	CreatedAt             time.Time       `json:"created_at"`
	UpdatedAt             time.Time       `json:"updated_at"`
}
