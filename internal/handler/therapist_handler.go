package handler

import (
	"net/http"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/middleware"
	"github.com/elvis902/physio-backend/internal/service"
	"github.com/go-chi/chi/v5"
)

// Capitalized TherapistHandler to export it for the router
type TherapistHandler struct {
	svc service.TherapistService
}

// Capitalized the return type
func NewTherapistHandler(svc service.TherapistService) *TherapistHandler {
	return &TherapistHandler{
		svc: svc,
	}
}

func (h *TherapistHandler) GetBalance(w http.ResponseWriter, r *http.Request) {
	val := r.Context().Value(middleware.UserContextKey)
	if val == nil {
		writeJSON(w, http.StatusUnauthorized, H{"error": "Unauthorized: user context not found"})
		return
	}

	user, ok := val.(*domain.User)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, H{"error": "Unauthorized: invalid user context format"})
		return
	}

	res, err := h.svc.GetTherapistBalance(r.Context(), user.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, H{
		"balance": res.Balance,
		"status":  res.Status,
	})
}

func (h *TherapistHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	val := r.Context().Value(middleware.UserContextKey)
	if val == nil {
		writeJSON(w, http.StatusUnauthorized, H{"error": "Unauthorized: user context not found"})
		return
	}

	user, ok := val.(*domain.User)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, H{"error": "Unauthorized: invalid user context format"})
		return
	}

	profile, err := h.svc.GetTherapistProfile(r.Context(), user.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, profile)
}

func (h *TherapistHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	val := r.Context().Value(middleware.UserContextKey)
	if val == nil {
		writeJSON(w, http.StatusUnauthorized, H{"error": "Unauthorized: user context not found"})
		return
	}

	user, ok := val.(*domain.User)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, H{"error": "Unauthorized: invalid user context format"})
		return
	}

	var req domain.UpdateTherapistProfileRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, H{"error": "invalid request body: " + err.Error()})
		return
	}

	err := h.svc.UpdateTherapistProfile(r.Context(), user.ID, &req)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, H{"message": "profile updated successfully"})
}

func (h *TherapistHandler) SubmitProfile(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserContextKey).(*domain.User)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, H{"error": "Unauthorized"})
		return
	}

	err := h.svc.SubmitProfile(r.Context(), user.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, H{
		"message": "profile submitted successfully for review",
		"status":  "PENDING_REVIEW",
	})
}

func (h *TherapistHandler) AdminGetProfile(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userId")
	if userID == "" {
		writeJSON(w, http.StatusBadRequest, H{"error": "user id is required"})
		return
	}

	profile, err := h.svc.GetTherapistProfile(r.Context(), userID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, profile)
}

func (h *TherapistHandler) AdminUpdateProfileDetails(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userId")
	if userID == "" {
		writeJSON(w, http.StatusBadRequest, H{"error": "user id is required"})
		return
	}

	var req domain.AdminUpdateTherapistRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, H{"error": "invalid request body"})
		return
	}

	updated, err := h.svc.AdminUpdateTherapistProfile(r.Context(), userID, &req)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, updated)
}

func (h *TherapistHandler) AdminApprove(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userId")
	if userID == "" {
		writeJSON(w, http.StatusBadRequest, H{"error": "user id is required"})
		return
	}

	if err := h.svc.Approve(r.Context(), userID); err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, H{"message": "therapist approved successfully"})
}

func (h *TherapistHandler) AdminReject(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userId")
	if userID == "" {
		writeJSON(w, http.StatusBadRequest, H{"error": "user id is required"})
		return
	}

	var req domain.AdminRejectTherapistRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, H{"error": "invalid request body"})
		return
	}

	if err := h.svc.Reject(r.Context(), userID, req.Reason); err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, H{"message": "therapist rejected successfully"})
}

func (h *TherapistHandler) AdminSuspend(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userId")
	if userID == "" {
		writeJSON(w, http.StatusBadRequest, H{"error": "user id is required"})
		return
	}

	var req domain.AdminSuspendTherapistRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, H{"error": "invalid request body"})
		return
	}

	if err := h.svc.Suspend(r.Context(), userID, req.Reason); err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, H{"message": "therapist suspended successfully"})
}
