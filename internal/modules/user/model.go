package user

import "time"

type Role string
type Status string

const (
	RolePatient   Role = "patient"
	RoleTherapist Role = "therapist"
	RoleAdmin     Role = "admin"
)

const (
	StatusActive    Status = "active"
	StatusInactive  Status = "inactive"
	StatusSuspended Status = "suspended"
)

type User struct {
	ID                       string     `json:"id"`
	FirebaseUID              string     `json:"firebase_uid"`
	Name                     *string    `json:"name"`
	Phone                    string     `json:"phone"`
	Email                    string     `json:"email"`
	Gender                   *string    `json:"gender"`
	DateOfBirth              *time.Time `json:"date_of_birth"`
	ProfilePicURL            *string    `json:"profile_pic_url"`
	Role                     Role       `json:"role"`
	Status                   string     `json:"status"`
	IsProfileCompleted       bool       `json:"is_profile_completed"`
	ProfileCompletionPercent int        `json:"profile_completion_percent"`
	IsActive                 bool       `json:"is_active"`
	CreatedAt                time.Time  `json:"created_at"`
	UpdatedAt                time.Time  `json:"updated_at"`
}
