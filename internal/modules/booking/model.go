package booking

import (
	"time"
)

type BookingStatus string

const (
	StatusPending          BookingStatus = "PENDING"
	StatusMatched          BookingStatus = "MATCHED"
	StatusTreatmentStarted BookingStatus = "TREATMENT_STARTED"
	StatusCompleted        BookingStatus = "COMPLETED"
	StatusCancelled        BookingStatus = "CANCELLED"
	StatusExpired          BookingStatus = "EXPIRED"
)

type BookingRequest struct {
	ID                 string         `json:"id"`
	PatientID          string         `json:"patient_id"`
	AddressID          string         `json:"address_id"`
	PatientName        string         `json:"patient_name"`
	TherapyType        string         `json:"therapy_type"`
	PatientGender      string         `json:"patient_gender"`
	AllowMaleTherapist *bool          `json:"allow_male_therapist"`
	PreferredDate      time.Time      `json:"preferred_date"`
	TimeSlot           string         `json:"time_slot"`
	Symptoms           *string        `json:"symptoms"`
	Status             BookingStatus  `json:"status"`
	MatchedTherapistID *string        `json:"matched_therapist_id"`
	TreatmentPlanID    *string        `json:"treatment_plan_id"`
	MatchedAt          *time.Time     `json:"matched_at"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
}

type BookingRequestSummary struct {
	ID            string        `json:"id"`
	TherapyType   string        `json:"therapyType"`
	Status        BookingStatus `json:"status"`
	PreferredDate time.Time     `json:"preferredDate"`
	CreatedAt     time.Time     `json:"createdAt"`
}
