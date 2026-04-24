package handler

import (
	"net/http"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/middleware"
	"github.com/elvis902/physio-backend/internal/service"
)

type UserHandler struct {
	userService service.UserService
}

func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(middleware.UserContextKey).(*domain.User)

	profile, err := h.userService.GetUserProfile(r.Context(), ctxUser.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": "failed to fetch profile"})
		return
	}

	writeJSON(w, http.StatusOK, profile)
}

func (h *UserHandler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(middleware.UserContextKey).(*domain.User)

	var req domain.UpdateUserProfileRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, H{"error": "invalid request body"})
		return
	}

	updated, err := h.userService.UpdateUserProfile(r.Context(), ctxUser.ID, &req)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, H{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, updated)
}
