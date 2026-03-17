package domain

import "time"

type Role string

const (
	RolePatient   Role = "PATIENT"
	RoleTherapist Role = "THERAPIST"
	RoleAdmin     Role = "ADMIN"
)

type User struct {
	ID            string
	FirebaseUID   string
	Name          *string // nullable — set after registration
	Phone         string
	Email         string
	Gender        *string // nullable — set after registration
	ProfilePicURL *string // nullable — set when user uploads a photo
	Role          Role
	IsActive      bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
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
