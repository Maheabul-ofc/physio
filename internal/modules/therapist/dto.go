package therapist

import (
	"time"

	"github.com/shopspring/decimal"
)

type BalanceResponse struct {
	Balance decimal.Decimal `json:"balance"`
	Status  string          `json:"status"`
}

type UpdateTherapistProfileRequest struct {
	FullName                 string   `json:"full_name" validate:"required"`
	Gender                   string   `json:"gender" validate:"required,oneof=male female other"`
	DateOfBirth              string   `json:"date_of_birth" validate:"required"`
	Email                    *string  `json:"email"`
	Qualification            string   `json:"qualification" validate:"required"`
	YearsOfExperience        int      `json:"years_of_experience" validate:"gte=0"`
	RegistrationNumber       *string  `json:"registration_number"`
	LanguagesKnown           []string `json:"languages_known"`
	Bio                      *string  `json:"bio"`
	CurrentAddressLine1      string   `json:"current_address_line1" validate:"required"`
	CurrentAddressLine2      *string  `json:"current_address_line2"`
	City                     *string  `json:"city"`
	State                    *string  `json:"state"`
	Pincode                  *string  `json:"pincode"`
	BaseLocationAddress      string   `json:"base_location_address" validate:"required"`
	BaseLatitude             *float64 `json:"base_latitude" validate:"required"`
	BaseLongitude            *float64 `json:"base_longitude" validate:"required"`
	PreferredServiceRadiusKM int      `json:"preferred_service_radius_km" validate:"gt=0"`
}

type UpdateTherapistProfileResponse struct {
	TherapistProfileID string `json:"therapist_profile_id"`
	OnboardingStatus   string `json:"onboarding_status"`
	IsProfileComplete  bool   `json:"is_profile_complete"`
	NextStep           string `json:"next_step"`
}

type AdminUpdateTherapistRequest struct {
	Status                 *string `json:"status"`
	IsVerified             *bool   `json:"is_verified"`
	IsVisibleForMatching   *bool   `json:"is_visible_for_matching"`
	IsAcceptingNewPatients *bool   `json:"is_accepting_new_patients"`
	InternalNotes          *string `json:"internal_notes"`
}

type AdminRejectTherapistRequest struct {
	Reason string `json:"reason" validate:"required"`
}

type AdminSuspendTherapistRequest struct {
	Reason string `json:"reason" validate:"required"`
}

type OnboardingStatusResponseData struct {
	OnboardingStatus     string `json:"onboarding_status"`
	OperationalStatus    string `json:"operational_status"`
	IsProfileComplete    bool   `json:"is_profile_complete"`
	HasRequiredDocuments bool   `json:"has_required_documents"`
	HasAvailability      bool   `json:"has_availability"`
	HasTherapyTypes      bool   `json:"has_therapy_types"`
	CanSubmitForReview   bool   `json:"can_submit_for_review"`
	NextStep             string `json:"next_step"`
}

type UpdateTherapyTypesRequest struct {
	TherapyTypeCodes []string `json:"therapy_type_codes" validate:"required,min=1"`
}

type UpdateTherapyTypesResponse struct {
	TherapyTypeCodes []string `json:"therapy_type_codes"`
	NextStep         string   `json:"next_step"`
}

type AvailabilityWindowDto struct {
	DayOfWeek int    `json:"day_of_week" validate:"gte=0,lte=6"`
	StartTime string `json:"start_time" validate:"required"`
	EndTime   string `json:"end_time" validate:"required"`
}

type UpdateAvailabilityRequest struct {
	AvailabilityWindows []AvailabilityWindowDto `json:"availability_windows" validate:"required,min=1"`
}

type UpdateAvailabilityResponse struct {
	AvailabilityCount int    `json:"availability_count"`
	NextStep          string `json:"next_step"`
}

type SubmitOnboardingRequest struct {
	SubmissionNote string `json:"submission_note"`
}

type SubmitOnboardingResponse struct {
	OnboardingStatus string    `json:"onboarding_status"`
	SubmittedAt      time.Time `json:"submitted_at"`
	Message          string    `json:"message"`
}
