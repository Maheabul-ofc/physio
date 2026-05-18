package session

type StartSessionRequest struct {
	OTP string `json:"otp"`
}

type EndSessionRequest struct {
	OTP   string  `json:"otp"`
	Notes *string `json:"notes,omitempty"`
}

type SessionResponse struct {
	ID              string  `json:"id"`
	TreatmentPlanID string  `json:"treatmentPlanId"`
	SessionNumber   int     `json:"sessionNumber"`
	Status          string  `json:"status"`
	ScheduledAt     string  `json:"scheduledAt"`
	StartedAt       *string `json:"startedAt,omitempty"`
	EndedAt         *string `json:"endedAt,omitempty"`
}
