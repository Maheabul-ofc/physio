// Package fileupload — response DTOs for file API endpoints.
package fileupload

import "time"

// ─── Response DTOs ───────────────────────────────────────────────────────────

// FileMetadataResponse is the standard response for upload, get-metadata,
// and replace operations.
// Fields map to the uploaded_files table columns.
type FileMetadataResponse struct {
	ID               string  `json:"id"`
	OwnerUserID      string  `json:"owner_user_id"`
	UploadedByUserID string  `json:"uploaded_by_user_id"`
	FileCategory     string  `json:"file_category"`
	ObjectKey        string  `json:"object_key"`
	OriginalFilename string  `json:"original_filename"`
	MimeType         string  `json:"mime_type"`
	SizeBytes        int64   `json:"size_bytes"`
	Checksum         *string `json:"checksum,omitempty"`
	AccessScope      string  `json:"access_scope"`
	Status           string  `json:"status"`
	CreatedAt        string  `json:"created_at"`
}

// DownloadURLResponse is returned by the generate-download-url endpoint.
type DownloadURLResponse struct {
	URL       string `json:"url"`
	ExpiresAt string `json:"expires_at"`
}

// ─── Mapper ──────────────────────────────────────────────────────────────────

// toFileMetadataResponse converts a domain UploadedFile to its API response DTO.
func toFileMetadataResponse(f *UploadedFile) *FileMetadataResponse {
	return &FileMetadataResponse{
		ID:               f.ID,
		OwnerUserID:      f.OwnerUserID,
		UploadedByUserID: f.UploadedByUserID,
		FileCategory:     f.FileCategory,
		ObjectKey:        f.ObjectKey,
		OriginalFilename: f.OriginalFilename,
		MimeType:         f.MimeType,
		SizeBytes:        f.SizeBytes,
		Checksum:         f.Checksum,
		AccessScope:      f.AccessScope,
		Status:           f.Status,
		CreatedAt:        f.CreatedAt.Format(time.RFC3339),
	}
}
