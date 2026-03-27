package domain

import "time"

type Therapist struct {
	ID                uint64    `json:"id" gorm:"primaryKey"`
	UserID            uint64    `json:"user_id"`
	Name              string    `json:"name"`
	Gender            string    `json:"gender"`
	AddressText       string    `json:"address_text"`
	Latitude          *float64  `json:"latitude"`
	Longitude         *float64  `json:"longitude"`
	Qualification     string    `json:"qualification"`
	TherapyType       string    `json:"therapy_type"`
	CommissionProfile string    `json:"commission_profile"`
	UnfulfilledCount  int       `json:"unfulfilled_count"`
	ProfilePictureURL *string   `json:"profile_picture_url"`
	ExperienceYears   int       `json:"experience_years"`
	Status            string    `json:"status"`
	RejectReason      *string   `json:"reject_reason"`
	Availability      string    `json:"availability"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

type TherapistBalance struct {
	TherapistID uint64    `json:"therapist_id" gorm:"primaryKey"`
	Balance     float64   `json:"balance" gorm:"type:decimal"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type BalanceResponse struct {
	Balance float64 `json:"balance"`
	Status  string  `json:"status"`
}
