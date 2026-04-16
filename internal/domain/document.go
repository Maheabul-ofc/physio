package domain

import "time"

const MaxFileSize = 5 * 1024 * 1024 // 5MB limit

type TherapistDocument struct {
	ID           string    `json:"id"`
	TherapistID  string    `json:"therapistId"`
	DocumentType string    `json:"documentType"`
	FileName     string    `json:"fileName"`
	FileURL      string    `json:"fileUrl"`
	FileSize     int64     `json:"fileSize"`
	Verified     bool      `json:"verified"`
	UploadedAt   time.Time `json:"uploadedAt"`
	CreatedAt    time.Time `json:"createdAt"`
}
