package user

import "time"

type UserProfileResponse struct {
	UserID                   string    `json:"user_id"`
	FullName                 string    `json:"full_name"`
	PhoneE164                string    `json:"phone_e164"`
	Email                    string    `json:"email"`
	Gender                   string    `json:"gender"`
	DateOfBirth              *string   `json:"date_of_birth,omitempty"`
	ProfilePhotoURL          string    `json:"profile_photo_url,omitempty"`
	Role                     string    `json:"role"`
	Status                   string    `json:"status"`
	IsProfileCompleted       bool      `json:"is_profile_completed"`
	ProfileCompletionPercent int       `json:"profile_completion_percent"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}

type UpdateUserProfileRequest struct {
	FullName        *string `json:"full_name"`
	Email           *string `json:"email"`
	Gender          *string `json:"gender"`
	DateOfBirth     *string `json:"date_of_birth"`
	ProfilePhotoURL *string `json:"profile_photo_url"`
}

type AdminUpdateUserRequest struct {
	FullName           *string `json:"full_name"`
	Email              *string `json:"email"`
	Role               *string `json:"role"`
	Status             *string `json:"status"`
	IsProfileCompleted *bool   `json:"is_profile_completed"`
}
