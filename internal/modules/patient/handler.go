package patient

import (
	"encoding/json"
	"net/http"

	"github.com/elvis902/physio-backend/internal/modules/user"
	"github.com/elvis902/physio-backend/internal/response"
	"github.com/go-chi/chi/v5"
)

type PatientHandler struct {
	svc PatientService
}

func NewPatientHandler(svc PatientService) *PatientHandler {
	return &PatientHandler{svc: svc}
}

func (h *PatientHandler) GetSavedAddresses(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(user.UserContextKey).(*user.User)

	addresses, err := h.svc.GetSavedAddresses(r.Context(), ctxUser.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to fetch saved addresses")
		return
	}

	if addresses == nil {
		addresses = []*Address{}
	}

	response.Success(w, http.StatusOK, map[string]interface{}{"addresses": addresses}, nil)
}

func (h *PatientHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(user.UserContextKey).(*user.User)

	profile, err := h.svc.GetPatientProfile(r.Context(), ctxUser.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to fetch patient profile")
		return
	}

	response.Success(w, http.StatusOK, profile, nil)
}

func (h *PatientHandler) UpdateProfileDetails(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(user.UserContextKey).(*user.User)

	var req UpdatePatientProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	updated, err := h.svc.UpdatePatientProfileDetails(r.Context(), ctxUser.ID, &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, updated, nil)
}

func (h *PatientHandler) AdminGetProfile(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userId")
	if userID == "" {
		response.Error(w, http.StatusBadRequest, "user id is required")
		return
	}

	profile, err := h.svc.GetPatientProfile(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, profile, nil)
}
