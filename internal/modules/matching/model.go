package matching

import (
	"time"
)

type MatchingAttemptStatus string

const (
	AttemptSent      MatchingAttemptStatus = "SENT"
	AttemptAccepted  MatchingAttemptStatus = "ACCEPTED"
	AttemptRejected  MatchingAttemptStatus = "REJECTED"
	AttemptTimedOut  MatchingAttemptStatus = "TIMED_OUT"
)

type MatchingAttempt struct {
	ID                 string                `json:"id"`
	BookingRequestID   string                `json:"booking_request_id"`
	TherapistID        string                `json:"therapist_id"`
	Status             MatchingAttemptStatus `json:"status"`
	ExpiresAt          time.Time             `json:"expires_at"`
	CreatedAt          time.Time             `json:"created_at"`
	UpdatedAt          time.Time             `json:"updated_at"`
}

type MatchResult struct {
	TreatmentPlanID string `json:"treatment_plan_id"`
	SessionID       string `json:"session_id"`
	StartOTP        string `json:"start_otp"`
	EndOTP          string `json:"end_otp"`
}
