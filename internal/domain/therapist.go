package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

// Define custom types for your enums
type TherapyType string
type CommissionProfile string
type TherapistStatus string
type Availability string

// the actual enum values)
const (
	// Therapy Types
	TherapyTypeBPT TherapyType = "BPT"
	TherapyTypeMPT TherapyType = "MPT"
	// we can add more here as we want

	// Commission Profiles
	CommissionProfileRegular CommissionProfile = "Regular"
	CommissionProfileGold    CommissionProfile = "Gold"

	// Therapist Statuses (Aligned with LLD)
	StatusDraft         TherapistStatus = "DRAFT"
	StatusPendingReview TherapistStatus = "PENDING_REVIEW"
	StatusApproved      TherapistStatus = "APPROVED"
	StatusRejected      TherapistStatus = "REJECTED"
	StatusSuspended     TherapistStatus = "SUSPENDED"

	// Legacy/Internal Statuses
	StatusActive   TherapistStatus = "ACTIVE"
	StatusInactive TherapistStatus = "INACTIVE"
	StatusBlocked  TherapistStatus = "BLOCKED"
	StatusLowBal   TherapistStatus = "LOW_BAL"

	// Availability
	AvailabilityActive   Availability = "Active"
	AvailabilityInactive Availability = "Inactive"
)

type Therapist struct {
	ID                     string
	UserID                 string
	Name                   string
	Gender                 string
	AddressText            string
	Latitude               *float64
	Longitude              *float64
	Qualification          string
	TherapyType            TherapyType
	CommissionProfile      CommissionProfile
	UnfulfilledCount       int
	ProfilePictureURL      *string
	ExperienceYears        int
	Status                 TherapistStatus
	RejectReason           *string
	Availability           Availability
	IsVerified             bool
	IsVisibleForMatching   bool
	IsAcceptingNewPatients bool
	InternalNotes          *string
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

type AdminUpdateTherapistRequest struct {
	Status                 *TherapistStatus `json:"status"`
	IsVerified             *bool            `json:"is_verified"`
	IsVisibleForMatching   *bool            `json:"is_visible_for_matching"`
	IsAcceptingNewPatients *bool            `json:"is_accepting_new_patients"`
	InternalNotes          *string          `json:"internal_notes"`
	CommissionProfile      *string          `json:"commission_profile"`
}

type AdminRejectTherapistRequest struct {
	Reason string `json:"reason"`
}

type AdminSuspendTherapistRequest struct {
	Reason string `json:"reason"`
}

// TherapistProfile represents the detailed profile response required by the LLD
type TherapistProfile struct {
	ID                       string            `json:"id"`
	UserID                   string            `json:"user_id"`
	RegistrationNumber      string            `json:"registration_number"`
	YearsOfExperience       int               `json:"years_of_experience"`
	QualificationLevel      string            `json:"qualification_level"`
	Specializations         []string          `json:"specializations"`
	Bio                      string            `json:"bio"`
	LanguagesSpoken         []string          `json:"languages_spoken"`
	ConsultationMode        string            `json:"consultation_mode"`
	DefaultServiceRadiusKM  float64           `json:"default_service_radius_km"`
	ApprovalStatus          TherapistStatus   `json:"approval_status"`
	IsVerified               bool              `json:"is_verified"`
	IsVisibleForMatching    bool              `json:"is_visible_for_matching"`
	IsAcceptingNewPatients  bool              `json:"is_accepting_new_patients"`
	BankAccountHolderName   *string           `json:"bank_account_holder_name"`
	BankAccountNumberMasked *string           `json:"bank_account_number_masked"`
	BankIFSC                 *string           `json:"bank_ifsc"`
	CreatedAt                time.Time         `json:"created_at"`
	UpdatedAt                time.Time         `json:"updated_at"`
	ServiceAreas             []ServiceArea     `json:"service_areas"`
	AvailabilityTemplates   []AvailabilityTmp `json:"availability_templates"`
}

type ServiceArea struct {
	ID         string  `json:"id"`
	City       string  `json:"city"`
	Locality   string  `json:"locality"`
	PostalCode string  `json:"postal_code"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	RadiusKM   float64 `json:"radius_km"`
	IsPrimary  bool    `json:"is_primary"`
}

type AvailabilityTmp struct {
	ID        string `json:"id"`
	DayOfWeek int    `json:"day_of_week"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	IsActive  bool   `json:"is_active"`
}

// UpdateTherapistProfileRequest represents the payload for PATCH /v1/therapist-profile/me
type UpdateTherapistProfileRequest struct {
	RegistrationNumber     *string           `json:"registration_number"`
	YearsOfExperience      *int              `json:"years_of_experience"`
	QualificationLevel     *string           `json:"qualification_level"`
	Specializations        []string          `json:"specializations"`
	Bio                    *string            `json:"bio"`
	LanguagesSpoken        []string          `json:"languages_spoken"`
	DefaultServiceRadiusKM *float64          `json:"default_service_radius_km"`
	ServiceAreas           []ServiceArea     `json:"service_areas"`
	AvailabilityTemplates  []AvailabilityTmp `json:"availability_templates"`
}

type TherapistBalance struct {
	TherapistID string
	Balance     decimal.Decimal
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type BalanceResponse struct {
	Balance decimal.Decimal `json:"balance"`
	Status  string          `json:"status"`
}

