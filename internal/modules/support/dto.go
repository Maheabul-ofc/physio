package support

import "time"

type CreateGrievanceRequest struct {
	Category    string `json:"category"`
	Subject     string `json:"subject"`
	Description string `json:"description"`
}

type AdminRespondRequest struct {
	Status     string `json:"status"`
	AdminNotes string `json:"admin_notes"`
}

type GrievanceResponse struct {
	ID          string    `json:"id"`
	TherapistID string    `json:"therapist_id"`
	Category    string    `json:"category"`
	Subject     string    `json:"subject"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	AdminNotes  *string   `json:"admin_notes,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
