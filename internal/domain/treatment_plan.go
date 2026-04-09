package domain

import "time"

// TreatmentPlan represents a physiotherapy treatment plan created after a therapist is matched.
// total_sessions, frequency_interval_days, and end_date are nil until the first extension is approved.
type TreatmentPlan struct {
	ID               string
	BookingRequestID string
	PatientID        string
	TherapistID      string
	TherapyType      string

	// Populated after first extension request is approved
	TotalSessions         *int
	SessionsCompleted     int
	FrequencyIntervalDays *int // gap between sessions: 1=daily, 7=weekly, 14=biweekly, 30=monthly
	EndDate               *time.Time

	StartDate  time.Time
	Status     string // ACTIVE / PAUSED / COMPLETED / CANCELLED
	PausedAt   *time.Time
	PauseUntil *time.Time
	CreatedAt  time.Time
}

// TreatmentPlanStats holds the aggregate numbers for the therapist dashboard.
type TreatmentPlanStats struct {
	TherapistID    string `json:"therapistId"`
	ActiveCount    int    `json:"activeCount"`
	CompletedCount int    `json:"completedCount"`
	MissedCount    int    `json:"missedCount"`
}

// ActiveTreatmentPlanDTO represents a lightweight view of an active plan for the therapist dashboard.
type ActiveTreatmentPlanDTO struct {
	PlanID            string `json:"planId"`
	PatientName       string `json:"patientName"`
	TherapyType       string `json:"therapyType"`
	TotalSessions     *int   `json:"totalSessions"`
	SessionsCompleted int    `json:"sessionsCompleted"`
}
