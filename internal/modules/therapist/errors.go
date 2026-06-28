package therapist

import (
	"net/http"

	apperrors "github.com/elvis902/physio-backend/internal/common/errors"
)

var (
	ErrTherapistNotFound            = apperrors.New("THERAPIST_NOT_FOUND", "Therapist profile not found", http.StatusNotFound)
	ErrInvalidInput                 = apperrors.New("INVALID_INPUT", "Invalid request input", http.StatusBadRequest)
	ErrUpdateFailed                 = apperrors.New("UPDATE_FAILED", "Failed to update therapist profile", http.StatusInternalServerError)
	ErrForbidden                    = apperrors.Forbidden("")
	ErrDocumentNotFound             = apperrors.New("DOCUMENT_NOT_FOUND", "Therapist document not found", http.StatusNotFound)
	ErrInvalidDocumentType          = apperrors.New("INVALID_DOCUMENT_TYPE", "Document type is not allowed", http.StatusBadRequest)
	ErrFileNotOwned                 = apperrors.New("FILE_NOT_OWNED", "The uploaded file does not belong to this therapist or does not exist", http.StatusForbidden)
	ErrInvalidOnboardingStatus      = apperrors.New("INVALID_ONBOARDING_STATUS", "Action not allowed for the therapist's current onboarding status", http.StatusBadRequest)
	ErrProfileIncompleteForApproval = apperrors.New("PROFILE_INCOMPLETE_FOR_APPROVAL", "Cannot approve: therapist profile is incomplete, missing required documents, therapy types, or availability windows", http.StatusBadRequest)
	// BUG-005: super-admin-only status change errors
	ErrUnauthorizedStatusChange = apperrors.New("UNAUTHORIZED_STATUS_CHANGE", "Only super admins can perform this status change", http.StatusForbidden)
	ErrSameOperationalStatus    = apperrors.New("SAME_OPERATIONAL_STATUS", "Therapist is already in the requested operational status", http.StatusBadRequest)
)

// AllowedDocumentTypes defines the valid values for document_type in therapist_documents.
var AllowedDocumentTypes = map[string]bool{
	"government_id":                        true,
	"qualification_certificate":            true,
	"professional_registration_certificate": true,
	"profile_photo":                        true,
	"experience_certificate":               true,
	"specialization_certificate":           true,
	"other":                                true,
}

// CriticalDocumentTypes are those that trigger pending_re_review when replaced
// by an already-approved therapist.
var CriticalDocumentTypes = map[string]bool{
	"government_id":                        true,
	"qualification_certificate":            true,
	"professional_registration_certificate": true,
}
