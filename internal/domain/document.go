package domain

import "time"

const MaxFileSize = 5 * 1024 * 1024 // 5MB limit

type TherapistDocument struct {
	ID                 string    `json:"id"`
	TherapistProfileID string    `json:"therapist_profile_id"`
	DocumentType       string    `json:"document_type"`
	FileName           string    `json:"file_name"`
	FileURL            string    `json:"file_url"`
	FileSize           int64     `json:"file_size"`
	VerificationStatus string    `json:"verification_status"`
	UploadedAt         time.Time `json:"uploaded_at"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}
