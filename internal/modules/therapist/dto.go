package therapist

import (
	"github.com/shopspring/decimal"
)

type BalanceResponse struct {
	Balance decimal.Decimal `json:"balance"`
	Status  string          `json:"status"`
}

type UpdateTherapistProfileRequest struct {
	RegistrationNumber    string                  `json:"registration_number"`
	YearsOfExperience     int                     `json:"years_of_experience"`
	QualificationLevel    string                  `json:"qualification_level"`
	Specializations       []string                `json:"specializations"`
	Bio                   string                  `json:"bio"`
	LanguagesSpoken       []string                `json:"languages_spoken"`
	ConsultationMode      string                  `json:"consultation_mode"`
	DefaultServiceRadiusKM int                    `json:"default_service_radius_km"`
	ServiceAreas          []ServiceAreaDTO        `json:"service_areas"`
	AvailabilityTemplates []AvailabilityTemplateDTO `json:"availability_templates"`
}

type ServiceAreaDTO struct {
	City       string  `json:"city"`
	Locality   string  `json:"locality"`
	PostalCode string  `json:"postal_code"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	RadiusKM   int     `json:"radius_km"`
	IsPrimary  bool    `json:"is_primary"`
}

type AvailabilityTemplateDTO struct {
	DayOfWeek int    `json:"day_of_week"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	IsActive  bool   `json:"is_active"`
}

type AdminUpdateTherapistRequest struct {
	Status                *string `json:"status"`
	IsVerified            *bool   `json:"is_verified"`
	IsVisibleForMatching  *bool   `json:"is_visible_for_matching"`
	IsAcceptingNewPatients *bool   `json:"is_accepting_new_patients"`
	InternalNotes         *string `json:"internal_notes"`
}

type AdminRejectTherapistRequest struct {
	Reason string `json:"reason" validate:"required"`
}

type AdminSuspendTherapistRequest struct {
	Reason string `json:"reason" validate:"required"`
}
