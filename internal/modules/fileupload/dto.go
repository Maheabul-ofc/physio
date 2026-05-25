// Package fileupload — response DTOs for file API endpoints.
package fileupload

import "time"

// ─── Response DTOs ───────────────────────────────────────────────────────────

// FileMetadataResponse is the standard response for upload, get-metadata,
// and replace operations.
type FileMetadataResponse struct {
	ID               string  `json:"id"`
	OwnerUserID      string  `json:"ownerUserId"`
	EntityType       string  `json:"entityType"`
	EntityID         *string `json:"entityId"`
	FileCategory     string  `json:"fileCategory"`
	OriginalFileName string  `json:"originalFileName"`
	MimeType         string  `json:"mimeType"`
	FileExtension    string  `json:"fileExtension"`
	SizeBytes        int64   `json:"sizeBytes"`
	Status           string  `json:"status"`
	UploadedBy       string  `json:"uploadedBy"`
	CreatedAt        string  `json:"createdAt"`
}

// DownloadURLResponse is returned by the generate-download-url endpoint.
type DownloadURLResponse struct {
	URL       string `json:"url"`
	ExpiresAt string `json:"expiresAt"`
}

// DocumentResponse is returned for therapist documents.
type DocumentResponse struct {
	ID                 string    `json:"id"`
	TherapistProfileID string    `json:"therapist_profile_id"`
	DocumentType       string    `json:"document_type"`
	FileName           string    `json:"file_name"`
	FileURL            string    `json:"file_url"`
	FileSize           int64     `json:"file_size"`
	VerificationStatus string    `json:"verification_status"`
	UploadedAt         time.Time `json:"uploaded_at"`
}

// MessageResponse is returned for simple message responses.
type MessageResponse struct {
	Message string `json:"message"`
}

// ─── Mapper ──────────────────────────────────────────────────────────────────

// toFileMetadataResponse converts a domain FileUpload to its API response DTO.
func toFileMetadataResponse(f *FileUpload) *FileMetadataResponse {
	return &FileMetadataResponse{
		ID:               f.ID,
		OwnerUserID:      f.OwnerUserID,
		EntityType:       f.EntityType,
		EntityID:         f.EntityID,
		FileCategory:     f.FileCategory,
		OriginalFileName: f.OriginalFileName,
		MimeType:         f.MimeType,
		FileExtension:    f.FileExtension,
		SizeBytes:        f.SizeBytes,
		Status:           f.Status,
		UploadedBy:       f.UploadedBy,
		CreatedAt:        f.CreatedAt.Format(time.RFC3339),
	}
}
