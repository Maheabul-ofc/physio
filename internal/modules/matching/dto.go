package matching

import "time"

type MatchRequest struct {
	BookingRequestID   string    `json:"booking_request_id"`
	TherapistID        string    `json:"therapist_id"`
	SessionScheduledAt time.Time `json:"session_scheduled_at"`
}

type MatchResponse struct {
	TreatmentPlanID string `json:"treatment_plan_id"`
	FirstSessionID  string `json:"first_session_id"`
	Status          string `json:"status"`
}
