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

// FileStatus represents the lifecycle state of an uploaded file.
// Values match the DB CHECK constraint on uploaded_files.status.
type FileStatus string

const (
	FileStatusUploaded FileStatus = "uploaded"
	FileStatusVerified FileStatus = "verified"
	FileStatusRejected FileStatus = "rejected"
	FileStatusDeleted  FileStatus = "deleted"
)

// AccessScope represents the visibility scope of an uploaded file.
type AccessScope string

const (
	AccessScopePrivate  AccessScope = "private"
	AccessScopeAdminOnly AccessScope = "admin_only"
	AccessScopePublic   AccessScope = "public"
)

// ─── Domain Model ─────────────────────────────────────────────────────────────

// UploadedFile maps to the uploaded_files table in the database.
// Column mapping (code field → DB column):
//   ID                → id
//   UploadedByUserID  → uploaded_by_user_id
//   OwnerUserID       → owner_user_id
//   FileCategory      → file_category
//   StorageProvider   → storage_provider
//   BucketName        → bucket_name
//   ObjectKey         → object_key
//   OriginalFilename  → original_filename
//   MimeType          → mime_type
//   SizeBytes         → size_bytes
//   Checksum          → checksum
//   AccessScope       → access_scope
//   Status            → status
//   Metadata          → metadata (JSONB, optional)
//   CreatedAt         → created_at
//   UpdatedAt         → updated_at
type UploadedFile struct {
	ID               string
	UploadedByUserID string
	OwnerUserID      string
	FileCategory     string
	StorageProvider  string
	BucketName       string
	ObjectKey        string
	OriginalFilename string
	MimeType         string
	SizeBytes        int64
	Checksum         *string
	AccessScope      string
	Status           string
	Metadata         *string // JSONB stored as string; nil if not set
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// MaxFileSize represents the 5 MB limit for therapist documents.
const MaxFileSize = 5 * 1024 * 1024 // 5 MB
