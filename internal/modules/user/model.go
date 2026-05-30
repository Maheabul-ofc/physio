package user

import "time"

type Role string
type Status string

const (
	RolePatient   Role = "PATIENT"
	RoleTherapist Role = "THERAPIST"
	RoleAdmin     Role = "ADMIN"
)

const (
	StatusActive    Status = "ACTIVE"
	StatusInactive  Status = "INACTIVE"
	StatusSuspended Status = "SUSPENDED"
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
