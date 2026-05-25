package user

import (
	"encoding/json"
	"net/http"

	"github.com/elvis902/physio-backend/internal/response"
	"github.com/go-chi/chi/v5"
)

type UserHandler struct {
	svc UserService
}

func NewUserHandler(svc UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

func (h *UserHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(UserContextKey).(*User)

	profile, err := h.svc.GetUserProfile(r.Context(), ctxUser.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to fetch profile")
		return
	}

	response.Success(w, http.StatusOK, profile, nil)
}

func (h *UserHandler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(UserContextKey).(*User)

	var req UpdateUserProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	updated, err := h.svc.UpdateUserProfile(r.Context(), ctxUser.ID, &req)
	if err != nil {
		response.Error(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	response.Success(w, http.StatusOK, updated, nil)
}

func (h *UserHandler) AdminGetByID(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userId")
	if userID == "" {
		response.Error(w, http.StatusBadRequest, "user id is required")
		return
	}

	profile, err := h.svc.GetUserProfile(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "user not found")
		return
	}

	response.Success(w, http.StatusOK, profile, nil)
}

func (h *UserHandler) AdminUpdate(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userId")
	if userID == "" {
		response.Error(w, http.StatusBadRequest, "user id is required")
		return
	}

	var req AdminUpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	updated, err := h.svc.AdminUpdateUser(r.Context(), userID, &req)
	if err != nil {
		response.Error(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	response.Success(w, http.StatusOK, updated, nil)
}
