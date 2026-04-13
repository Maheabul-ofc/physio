package domain

import "time"

type GrievanceCategory string
type GrievanceStatus string

const (
	// Grievance Categories
	GrievanceCategoryPaymentIssue   GrievanceCategory = "PAYMENT_ISSUE"
	GrievanceCategoryBookingProblem GrievanceCategory = "BOOKING_PROBLEM"
	GrievanceCategoryTechnicalIssue GrievanceCategory = "TECHNICAL_ISSUE"

	// Grievance Statuses
	GrievanceStatusOpen     GrievanceStatus = "OPEN"
	GrievanceStatusResolved GrievanceStatus = "RESOLVED"
)

type Grievance struct {
	ID          string            `json:"id"`
	TherapistID string            `json:"therapistId"`
	Category    GrievanceCategory `json:"category"`
	Subject     string            `json:"subject"`
	Description string            `json:"description"`
	Status      GrievanceStatus   `json:"status"`
	CreatedAt   time.Time         `json:"createdAt"`
	UpdatedAt   time.Time         `json:"updatedAt"`
}
