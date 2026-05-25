package support

import (
	"time"
)

type GrievanceStatus string

const (
	StatusOpen       GrievanceStatus = "OPEN"
	StatusInProgress GrievanceStatus = "IN_PROGRESS"
	StatusResolved   GrievanceStatus = "RESOLVED"
	StatusClosed     GrievanceStatus = "CLOSED"
)

type GrievanceCategory string

const (
	CategoryPayment  GrievanceCategory = "PAYMENT"
	CategoryBooking  GrievanceCategory = "BOOKING"
	CategoryBehavior GrievanceCategory = "BEHAVIOR"
	CategoryTechnical GrievanceCategory = "TECHNICAL"
	CategoryOther    GrievanceCategory = "OTHER"
)

type Grievance struct {
	ID          string            `json:"id"`
	TherapistID string            `json:"therapist_id"`
	Category    GrievanceCategory `json:"category"`
	Subject     string            `json:"subject"`
	Description string            `json:"description"`
	Status      GrievanceStatus   `json:"status"`
	AdminNotes  *string           `json:"admin_notes"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}
