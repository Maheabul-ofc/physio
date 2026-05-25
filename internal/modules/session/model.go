package session

import (
	"time"
)

type SessionStatus string

const (
	StatusScheduled SessionStatus = "SCHEDULED"
	StatusStarted   SessionStatus = "STARTED"
	StatusCompleted SessionStatus = "COMPLETED"
	StatusCancelled SessionStatus = "CANCELLED"
)

type Session struct {
	ID              string        `json:"id"`
	TreatmentPlanID string        `json:"treatment_plan_id"`
	PatientID       string        `json:"patient_id"`
	TherapistID     string        `json:"therapist_id"`
	SessionNumber   int           `json:"session_number"`
	IsFirstSession  bool          `json:"is_first_session"`
	Status          SessionStatus `json:"status"`
	ScheduledAt     time.Time     `json:"scheduled_at"`
	StartedAt       *time.Time    `json:"started_at"`
	EndedAt         *time.Time    `json:"ended_at"`
	StartOTP        *string       `json:"-"` // Hidden from JSON
	EndOTP          *string       `json:"-"` // Hidden from JSON
	TherapistNotes  *string       `json:"therapist_notes"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
}
