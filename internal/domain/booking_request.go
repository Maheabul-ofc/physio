package domain

import "time"

// BookingRequest represents a physiotherapy booking made by a patient.
type BookingRequest struct {
	ID                 string
	PatientID          string
	AddressID          string
	PatientName        string
	TherapyType        string
	PatientGender      string
	AllowMaleTherapist *bool
	PreferredDate      time.Time
	TimeSlot           string
	Symptoms           *string
	Status             string

	// Match result — populated after a therapist is assigned
	MatchedTherapistID *string
	TreatmentPlanID    *string
	MatchedAt          *time.Time

	CreatedAt time.Time
}
