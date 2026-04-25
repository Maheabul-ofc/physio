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

	// Therapist Statuses
	StatusPending   TherapistStatus = "PENDING"
	StatusSubmitted TherapistStatus = "SUBMITTED"
	StatusApproved  TherapistStatus = "APPROVED"
	StatusRejected  TherapistStatus = "REJECTED"
	StatusSuspended TherapistStatus = "SUSPENDED"
	StatusBlocked   TherapistStatus = "BLOCKED"
	StatusLowBal    TherapistStatus = "LOW_BAL"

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

type TherapistBalance struct {
	TherapistID string
	Balance     decimal.Decimal
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type BalanceResponse struct {
	Balance decimal.Decimal  `json:"balance"`
	Status  string `json:"status"`
}
