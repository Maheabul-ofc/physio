package treatment

import (
	"time"

	session "github.com/elvis902/physio-backend/internal/modules/session"
	user "github.com/elvis902/physio-backend/internal/modules/user"
)

type TreatmentPlanResponse struct {
	ID                    string            `json:"id"`
	Status                string            `json:"status"`
	TherapyType           string            `json:"therapyType"`
	Therapist             *user.User        `json:"therapist,omitempty"`
	TotalSessions         int               `json:"totalSessions"`
	SessionsCompleted     int               `json:"sessionsCompleted"`
	FrequencyIntervalDays int               `json:"frequencyIntervalDays"`
	StartDate             string            `json:"startDate"`
	EndDate               *string           `json:"endDate,omitempty"`
	PausedAt              *time.Time        `json:"pausedAt,omitempty"`
	PauseUntil            *string           `json:"pauseUntil,omitempty"`
	CreatedAt             time.Time         `json:"createdAt"`
	Sessions              []*session.Session `json:"sessions,omitempty"`
}

type PauseTreatmentRequest struct {
	PauseUntil *time.Time `json:"pauseUntil"`
}

type ExtensionRequestDTO struct {
	RequestedSessions     int    `json:"requestedSessions"`
	FrequencyIntervalDays int    `json:"frequencyIntervalDays"`
	FirstSessionStartDate string `json:"firstSessionStartDate"`
	Reason                string `json:"reason"`
}

type RespondExtensionRequestDTO struct {
	Status       string  `json:"status"`
	RejectReason *string `json:"rejectReason,omitempty"`
}
