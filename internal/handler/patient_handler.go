package handler

import (
	"net/http"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/middleware"
	"github.com/elvis902/physio-backend/internal/service"
)

type PatientHandler struct {
	patientService service.PatientService
}

func NewPatientHandler(patientService service.PatientService) *PatientHandler {
	return &PatientHandler{patientService: patientService}
}

// Me handles GET /api/patient/me
func (h *PatientHandler) Me(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(middleware.UserContextKey).(*domain.User)
	writeJSON(w, http.StatusOK, H{
		"id":        user.ID,
		"name":      user.Name,
		"phone":     user.Phone,
		"gender":    user.Gender,
		"createdAt": user.CreatedAt,
	})
}

// updateProfileRequest holds the optional fields a patient can update.
// Pointer types so we can distinguish "not provided" from "set to empty string".
type updateProfileRequest struct {
	Name   *string `json:"name"`
	Gender *string `json:"gender"`
}

// UpdateProfile handles PUT /api/patient/profile
func (h *PatientHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(middleware.UserContextKey).(*domain.User)

	var req updateProfileRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, H{"error": "invalid request body"})
		return
	}

	if req.Name == nil && req.Gender == nil {
		writeJSON(w, http.StatusBadRequest, H{"error": "provide at least one of: name, gender"})
		return
	}

	updated, err := h.patientService.UpdatePatientProfile(r.Context(), ctxUser.ID, req.Name, req.Gender)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": "failed to update profile"})
		return
	}

	writeJSON(w, http.StatusOK, H{
		"id":        updated.ID,
		"name":      updated.Name,
		"phone":     updated.Phone,
		"gender":    updated.Gender,
		"createdAt": updated.CreatedAt,
	})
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
