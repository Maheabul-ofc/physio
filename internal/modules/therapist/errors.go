package therapist

import (
	"net/http"

	apperrors "github.com/elvis902/physio-backend/internal/common/errors"
)

var (
	ErrTherapistNotFound = apperrors.New("THERAPIST_NOT_FOUND", "Therapist profile not found", http.StatusNotFound)
	ErrInvalidInput      = apperrors.New("INVALID_INPUT", "Invalid request input", http.StatusBadRequest)
	ErrUpdateFailed      = apperrors.New("UPDATE_FAILED", "Failed to update therapist profile", http.StatusInternalServerError)
	ErrForbidden         = apperrors.Forbidden("")
)

