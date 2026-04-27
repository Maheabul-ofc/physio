package domain

import "time"

type Role string

const (
	RolePatient   Role = "PATIENT"
	RoleTherapist Role = "THERAPIST"
	RoleAdmin     Role = "ADMIN"
)

type User struct {
	ID                       string
	FirebaseUID              string
	Name                     *string // nullable — set after registration
	Phone                    string
	Email                    string
	Gender                   *string    // nullable — set after registration
	DateOfBirth              *time.Time // nullable
	ProfilePicURL            *string    // nullable — set when user uploads a photo
	Role                     Role
	Status                   string
	IsProfileCompleted       bool
	ProfileCompletionPercent int
	IsActive                 bool
	CreatedAt                time.Time
	UpdatedAt                time.Time
}

// UserProfile represents the response for GET /v1/me
type UserProfile struct {
	UserID                   string    `json:"user_id"`
	Role                     string    `json:"role"`
	FullName                 string    `json:"full_name"`
	PhoneE164                string    `json:"phone_e164"`
	Email                    string    `json:"email"`
	Gender                   string    `json:"gender"`
	DateOfBirth              *string   `json:"date_of_birth"`
	ProfilePhotoURL          string    `json:"profile_photo_url"`
	Status                   string    `json:"status"`
	IsProfileCompleted       bool      `json:"is_profile_completed"`
	ProfileCompletionPercent int       `json:"profile_completion_percent"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}

// UpdateUserProfileRequest represents the payload for PATCH /v1/me
type UpdateUserProfileRequest struct {
	FullName        *string `json:"full_name"`
	Email           *string `json:"email"`
	Gender          *string `json:"gender"`
	DateOfBirth     *string `json:"date_of_birth"`
	ProfilePhotoURL *string `json:"profile_photo_url"`
}

// AdminUpdateUserRequest represents the payload for PATCH /v1/admin/users/{userId}
type AdminUpdateUserRequest struct {
	FullName           *string `json:"full_name"`
	Email              *string `json:"email"`
	Role               *Role   `json:"role"`
	Status             *string `json:"status"`
	IsProfileCompleted *bool   `json:"is_profile_completed"`
}

func (u *User) IsTherapist() bool {
	return u.Role == RoleTherapist
}

func (u *User) IsPatient() bool {
	return u.Role == RolePatient
}

func (u *User) CanAcceptBooking() bool {
	return u.Role == RoleTherapist && u.IsActive
}
