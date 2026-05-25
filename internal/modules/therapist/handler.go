package therapist

import (
	"encoding/json"
	"net/http"

	"github.com/elvis902/physio-backend/internal/modules/user"
	"github.com/elvis902/physio-backend/internal/response"
	"github.com/go-chi/chi/v5"
)

type TherapistHandler struct {
	svc TherapistService
}

func NewTherapistHandler(svc TherapistService) *TherapistHandler {
	return &TherapistHandler{svc: svc}
}

func (h *TherapistHandler) GetBalance(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(user.UserContextKey).(*user.User)

	res, err := h.svc.GetTherapistBalance(r.Context(), user.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, res, nil)
}

func (h *TherapistHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(user.UserContextKey).(*user.User)

	profile, err := h.svc.GetTherapistProfile(r.Context(), user.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, profile, nil)
}

func (h *TherapistHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(user.UserContextKey).(*user.User)

	var req UpdateTherapistProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	err := h.svc.UpdateTherapistProfile(r.Context(), user.ID, &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]string{"message": "profile updated successfully"}, nil)
}

func (h *TherapistHandler) SubmitProfile(w http.ResponseWriter, r *http.Request) {
	u := r.Context().Value(user.UserContextKey).(*user.User)

	err := h.svc.SubmitProfile(r.Context(), u.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]string{
		"message": "profile submitted successfully for review",
		"status":  "PENDING_REVIEW",
	}, nil)
}

func (h *TherapistHandler) AdminGetProfile(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userId")
	if userID == "" {
		response.Error(w, http.StatusBadRequest, "user id is required")
		return
	}

	profile, err := h.svc.GetTherapistProfile(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, profile, nil)
}

func (h *TherapistHandler) AdminUpdateProfileDetails(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userId")
	if userID == "" {
		response.Error(w, http.StatusBadRequest, "user id is required")
		return
	}

	var req AdminUpdateTherapistRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	updated, err := h.svc.AdminUpdateTherapistProfile(r.Context(), userID, &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, updated, nil)
}

func (h *TherapistHandler) AdminApprove(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userId")
	if userID == "" {
		response.Error(w, http.StatusBadRequest, "user id is required")
		return
	}

	if err := h.svc.Approve(r.Context(), userID); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]string{"message": "therapist approved successfully"}, nil)
}

func (h *TherapistHandler) AdminReject(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userId")
	if userID == "" {
		response.Error(w, http.StatusBadRequest, "user id is required")
		return
	}

	var req AdminRejectTherapistRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.svc.Reject(r.Context(), userID, req.Reason); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]string{"message": "therapist rejected successfully"}, nil)
}

func (h *TherapistHandler) AdminSuspend(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userId")
	if userID == "" {
		response.Error(w, http.StatusBadRequest, "user id is required")
		return
	}

	var req AdminSuspendTherapistRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.svc.Suspend(r.Context(), userID, req.Reason); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]string{"message": "therapist suspended successfully"}, nil)
}
