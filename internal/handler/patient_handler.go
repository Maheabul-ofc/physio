package handler

import (
	"net/http"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/middleware"
	"github.com/elvis902/physio-backend/internal/service"
	"github.com/go-chi/chi/v5"
)

type PatientHandler struct {
	patientService service.PatientService
}

func NewPatientHandler(patientService service.PatientService) *PatientHandler {
	return &PatientHandler{patientService: patientService}
}

// GetSavedAddresses handles GET /api/patient/saved-addresses
func (h *PatientHandler) GetSavedAddresses(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(middleware.UserContextKey).(*domain.User)

	addresses, err := h.patientService.GetSavedAddresses(r.Context(), ctxUser.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": "failed to fetch saved addresses"})
		return
	}

	// Return an empty array instead of null when no addresses exist
	if addresses == nil {
		addresses = []*domain.Address{}
	}

	writeJSON(w, http.StatusOK, H{"addresses": addresses})
}

// GetProfile handles GET /v1/patient-profile/me
func (h *PatientHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(middleware.UserContextKey).(*domain.User)

	profile, err := h.patientService.GetPatientProfile(r.Context(), ctxUser.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": "failed to fetch patient profile"})
		return
	}

	writeJSON(w, http.StatusOK, profile)
}

// UpdateProfileHandles PATCH /v1/patient-profile/me
func (h *PatientHandler) UpdateProfileDetails(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(middleware.UserContextKey).(*domain.User)

	var req domain.UpdatePatientProfileRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, H{"error": "invalid request body"})
		return
	}

	updated, err := h.patientService.UpdatePatientProfileDetails(r.Context(), ctxUser.ID, &req)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, updated)
}

func (h *PatientHandler) AdminGetProfile(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userId")
	if userID == "" {
		writeJSON(w, http.StatusBadRequest, H{"error": "user id is required"})
		return
	}

	profile, err := h.patientService.GetPatientProfile(r.Context(), userID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, profile)
}
