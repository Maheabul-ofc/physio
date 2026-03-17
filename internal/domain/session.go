package domain

import "time"

// Session represents a single physiotherapy appointment within a treatment plan.
type Session struct {
	ID              string
	TreatmentPlanID string
	PatientID       string
	TherapistID     string
	SessionNumber   int
	IsFirstSession  bool
	Status          string // SCHEDULED / IN_PROGRESS / COMPLETED / CANCELLED / RESCHEDULED / MISSED
	ScheduledAt     time.Time

	// OTP verification
	StartOTP           *string
	EndOTP             *string
	OTPVerifiedStartAt *time.Time
	OTPVerifiedEndAt   *time.Time

	// Actual timing (set when OTPs are verified)
	StartedAt   *time.Time
	CompletedAt *time.Time

	// Post-session
	TherapistNotes     *string
	CancellationReason *string

	// Reschedule trail
	RescheduledFromSessionID *string

	CreatedAt time.Time
}
