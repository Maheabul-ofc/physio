// Package fileupload — domain models and enums.
//
// Keep this file dependency-free: no DB, no HTTP imports.
package fileupload

import "time"

// ─── Enums ───────────────────────────────────────────────────────────────────

// FileCategory identifies the purpose of an uploaded file.
type FileCategory string

const (
	FileCategoryProfileImage                  FileCategory = "PROFILE_IMAGE"
	FileCategoryPatientMedicalReport          FileCategory = "PATIENT_MEDICAL_REPORT"
	FileCategoryPrescription                  FileCategory = "PRESCRIPTION"
	FileCategoryTherapistVerificationDocument FileCategory = "THERAPIST_VERIFICATION_DOCUMENT"
	FileCategorySessionDocument               FileCategory = "SESSION_DOCUMENT"
	FileCategoryOther                         FileCategory = "OTHER"
)

// ValidFileCategories is the set of all valid file categories.
var ValidFileCategories = map[FileCategory]bool{
	FileCategoryProfileImage:                  true,
	FileCategoryPatientMedicalReport:          true,
	FileCategoryPrescription:                  true,
	FileCategoryTherapistVerificationDocument: true,
	FileCategorySessionDocument:               true,
	FileCategoryOther:                         true,
}

// EntityType identifies what kind of entity the file belongs to.
type EntityType string

const (
	EntityTypeUser          EntityType = "USER"
	EntityTypePatient       EntityType = "PATIENT"
	EntityTypeTherapist     EntityType = "THERAPIST"
	EntityTypeBooking       EntityType = "BOOKING"
	EntityTypeTreatmentPlan EntityType = "TREATMENT_PLAN"
	EntityTypeSession       EntityType = "SESSION"
	EntityTypeAdmin         EntityType = "ADMIN"
)

// ValidEntityTypes is the set of all valid entity types.
var ValidEntityTypes = map[EntityType]bool{
	EntityTypeUser:          true,
	EntityTypePatient:       true,
	EntityTypeTherapist:     true,
	EntityTypeBooking:       true,
	EntityTypeTreatmentPlan: true,
	EntityTypeSession:       true,
	EntityTypeAdmin:         true,
}

// FileStatus represents the lifecycle state of an uploaded file.
type FileStatus string

const (
	FileStatusActive   FileStatus = "ACTIVE"
	FileStatusReplaced FileStatus = "REPLACED"
	FileStatusDeleted  FileStatus = "DELETED"
	FileStatusFailed   FileStatus = "FAILED"
)

// ─── Domain Models ───────────────────────────────────────────────────────────

// FileUpload maps to the file_uploads table.
type FileUpload struct {
	ID               string
	OwnerUserID      string
	EntityType       string
	EntityID         *string
	FileCategory     string
	OriginalFileName string
	StoredFileName   string
	StorageProvider  string
	BucketName       string
	StorageKey       string
	MimeType         string
	FileExtension    string
	SizeBytes        int64
	ChecksumSHA256   *string
	Status           string
	UploadedBy       string
	DeletedBy        *string
	ReplacedByFileID *string
	CreatedAt        time.Time
	UpdatedAt        time.Time
	DeletedAt        *time.Time
}

// MaxFileSize represents the 5MB limit for therapist documents.
const MaxFileSize = 5 * 1024 * 1024 // 5MB limit

// Document maps to the therapist_documents table.
type Document struct {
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
