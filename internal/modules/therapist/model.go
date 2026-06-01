package therapist

import (
	"time"

	"github.com/shopspring/decimal"
)

type OnboardingStatus string

const (
	OnboardingStatusProfileIncomplete OnboardingStatus = "profile_incomplete"
	OnboardingStatusPendingReview     OnboardingStatus = "pending_review"
	OnboardingStatusApproved          OnboardingStatus = "approved"
	OnboardingStatusRejected          OnboardingStatus = "rejected"
	OnboardingStatusPendingReReview   OnboardingStatus = "pending_re_review"
)

type OperationalStatus string

const (
	OperationalStatusActive    OperationalStatus = "active"
	OperationalStatusInactive  OperationalStatus = "inactive"
	OperationalStatusSuspended OperationalStatus = "suspended"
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
	ID                       string            `json:"id"`
	UserID                   string            `json:"user_id"`
	FullName                 string            `json:"full_name"`
	Gender                   string            `json:"gender"`
	DateOfBirth              time.Time         `json:"date_of_birth"`
	Email                    *string           `json:"email"`
	ProfilePhotoFileID       *string           `json:"profile_photo_file_id"`
	Qualification            string            `json:"qualification"`
	YearsOfExperience        int               `json:"years_of_experience"`
	RegistrationNumber       *string           `json:"registration_number"`
	Bio                      *string           `json:"bio"`
	LanguagesKnown           []string          `json:"languages_known"`
	CurrentAddressLine1      string            `json:"current_address_line1"`
	CurrentAddressLine2      *string           `json:"current_address_line2"`
	City                     *string           `json:"city"`
	State                    *string           `json:"state"`
	Pincode                  *string           `json:"pincode"`
	BaseLocationAddress      string            `json:"base_location_address"`
	BaseLatitude             float64           `json:"base_latitude"`
	BaseLongitude            float64           `json:"base_longitude"`
	PreferredServiceRadiusKM int               `json:"preferred_service_radius_km"`
	OnboardingStatus         OnboardingStatus  `json:"onboarding_status"`
	OperationalStatus        OperationalStatus `json:"operational_status"`
	IsProfileComplete        bool              `json:"is_profile_complete"`
	ApprovedAt               *time.Time        `json:"approved_at"`
	ApprovedByUserID         *string           `json:"approved_by_user_id"`
	RejectedAt               *time.Time        `json:"rejected_at"`
	RejectionReason          *string           `json:"rejection_reason"`
	CreatedAt                time.Time         `json:"created_at"`
	UpdatedAt                time.Time         `json:"updated_at"`
}

type TherapistAvailabilityWindow struct {
	ID                 string    `json:"id"`
	TherapistProfileID string    `json:"therapist_profile_id"`
	DayOfWeek          int       `json:"day_of_week"`
	StartTime          string    `json:"start_time"`
	EndTime            string    `json:"end_time"`
	IsActive           bool      `json:"is_active"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type TherapistDocument struct {
	ID                 string     `json:"id"`
	TherapistProfileID string     `json:"therapist_profile_id"`
	UploadedFileID     string     `json:"uploaded_file_id"`
	DocumentType       string     `json:"document_type"`
	DocumentNumber     *string    `json:"document_number"`
	IssuingAuthority   *string    `json:"issuing_authority"`
	IssuedDate         *time.Time `json:"issued_date"`
	ExpiryDate         *time.Time `json:"expiry_date"`
	Status             string     `json:"status"`
	UploadedAt         time.Time  `json:"uploaded_at"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

func CalculateNextStep(status OnboardingStatus, isProfileComplete, hasTherapyTypes, hasRequiredDocuments, hasAvailability bool) string {
	switch status {
	case OnboardingStatusApproved:
		return "approved"
	case OnboardingStatusPendingReview:
		return "wait_for_admin_review"
	case OnboardingStatusPendingReReview:
		return "pending_re_review"
	case OnboardingStatusRejected:
		return "rejected_update_and_resubmit"
	default:
		if !isProfileComplete {
			return "complete_profile"
		} else if !hasTherapyTypes {
			return "select_therapy_types"
		} else if !hasRequiredDocuments {
			return "upload_documents"
		} else if !hasAvailability {
			return "add_availability"
		} else {
			return "submit_for_review"
		}
	}
}

