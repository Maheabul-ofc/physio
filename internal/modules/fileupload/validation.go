// Package fileupload — per-category file validation rules.
//
// Validates MIME types and file sizes according to rules.
package fileupload

import "fmt"

// ─── Category Rules ──────────────────────────────────────────────────────────

// categoryRule defines allowed MIME types and max file size for a category.
type categoryRule struct {
	AllowedMIME map[string]bool
	MaxBytes    int64
}

// maxBytesLabel returns a human-readable size label for error messages.
func (r categoryRule) maxBytesLabel() string {
	mb := r.MaxBytes / (1024 * 1024)
	return fmt.Sprintf("%d MB", mb)
}

// categoryRules maps each file category to its validation constraints.
var categoryRules = map[FileCategory]categoryRule{
	// Profile Images: jpeg, png, webp — max 2 MB
	FileCategoryProfileImage: {
		AllowedMIME: map[string]bool{
			"image/jpeg": true,
			"image/png":  true,
			"image/webp": true,
		},
		MaxBytes: 2 * 1024 * 1024, // 2 MB
	},

	// Medical Documents (reports + prescriptions): pdf, jpeg, png, webp — max 10 MB
	FileCategoryPatientMedicalReport: {
		AllowedMIME: map[string]bool{
			"application/pdf": true,
			"image/jpeg":      true,
			"image/png":       true,
			"image/webp":      true,
		},
		MaxBytes: 10 * 1024 * 1024, // 10 MB
	},
	FileCategoryPrescription: {
		AllowedMIME: map[string]bool{
			"application/pdf": true,
			"image/jpeg":      true,
			"image/png":       true,
			"image/webp":      true,
		},
		MaxBytes: 10 * 1024 * 1024, // 10 MB
	},

	// Verification Documents: pdf, jpeg, png — max 5 MB
	FileCategoryTherapistVerificationDocument: {
		AllowedMIME: map[string]bool{
			"application/pdf": true,
			"image/jpeg":      true,
			"image/png":       true,
		},
		MaxBytes: 5 * 1024 * 1024, // 5 MB
	},

	// Session Documents: pdf, jpeg, png, webp — max 10 MB
	FileCategorySessionDocument: {
		AllowedMIME: map[string]bool{
			"application/pdf": true,
			"image/jpeg":      true,
			"image/png":       true,
			"image/webp":      true,
		},
		MaxBytes: 10 * 1024 * 1024, // 10 MB
	},

	// Other: pdf, images — max 5 MB
	FileCategoryOther: {
		AllowedMIME: map[string]bool{
			"application/pdf": true,
			"image/jpeg":      true,
			"image/png":       true,
			"image/webp":      true,
		},
		MaxBytes: 5 * 1024 * 1024, // 5 MB
	},
}

// ─── Validation Functions ────────────────────────────────────────────────────

// ValidateFile checks whether the given MIME type and file size are acceptable
// for the specified file category.
func ValidateFile(category FileCategory, mimeType string, sizeBytes int64) error {
	rule, ok := categoryRules[category]
	if !ok {
		return fmt.Errorf("%w: unknown category %q", ErrInvalidCategory, category)
	}

	if !rule.AllowedMIME[mimeType] {
		return fmt.Errorf("%w: MIME type %q is not allowed for category %s", ErrInvalidFileType, mimeType, category)
	}

	if sizeBytes > rule.MaxBytes {
		return fmt.Errorf("%w: file size exceeds %s limit for category %s", ErrFileTooLarge, rule.maxBytesLabel(), category)
	}

	return nil
}

// MaxUploadBytes returns the max allowed file size across all categories.
// Used to set the HTTP body size limit.
const MaxUploadBytes = 10 * 1024 * 1024 // 10 MB — largest category limit
