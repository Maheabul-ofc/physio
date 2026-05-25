package therapist

import (
	"time"

	"github.com/shopspring/decimal"
)

type TherapistStatus string

const (
	StatusDraft         TherapistStatus = "DRAFT"
	StatusPendingReview TherapistStatus = "PENDING_REVIEW"
	StatusApproved      TherapistStatus = "APPROVED"
	StatusRejected      TherapistStatus = "REJECTED"
	StatusSuspended     TherapistStatus = "SUSPENDED"
	StatusLowBal       TherapistStatus = "LOW_BALANCE"
)

type Therapist struct {
	ID                     string          `json:"id"`
	UserID                 string          `json:"user_id"`
	Status                 TherapistStatus `json:"status"`
	IsVerified             bool            `json:"is_verified"`
	IsVisibleForMatching   bool            `json:"is_visible_for_matching"`
	IsAcceptingNewPatients bool            `json:"is_accepting_new_patients"`
	InternalNotes          *string         `json:"internal_notes"`
	Balance                decimal.Decimal `json:"balance"`
	CreatedAt              time.Time       `json:"created_at"`
	UpdatedAt              time.Time       `json:"updated_at"`
}

type TherapistProfile struct {
	ID                     string          `json:"id"`
	UserID                 string          `json:"user_id"`
	RegistrationNumber     string          `json:"registration_number"`
	YearsOfExperience      int             `json:"years_of_experience"`
	QualificationLevel     string          `json:"qualification_level"`
	Specializations        []string        `json:"specializations"`
	Bio                    string          `json:"bio"`
	LanguagesSpoken        []string        `json:"languages_spoken"`
	ConsultationMode       string          `json:"consultation_mode"`
	DefaultServiceRadiusKM int             `json:"default_service_radius_km"`
	ApprovalStatus         TherapistStatus `json:"approval_status"`
	IsVerified             bool            `json:"is_verified"`
	ServiceAreas           []ServiceArea   `json:"service_areas"`
	AvailabilityTemplates []AvailabilityTmp `json:"availability_templates"`
	CreatedAt              time.Time       `json:"created_at"`
	UpdatedAt              time.Time       `json:"updated_at"`
}

type ServiceArea struct {
	ID         string  `json:"id"`
	City       string  `json:"city"`
	Locality   string  `json:"locality"`
	PostalCode string  `json:"postal_code"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	RadiusKM   int     `json:"radius_km"`
	IsPrimary  bool    `json:"is_primary"`
}

type AvailabilityTmp struct {
	ID        string `json:"id"`
	DayOfWeek int    `json:"day_of_week"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	IsActive  bool   `json:"is_active"`
}
