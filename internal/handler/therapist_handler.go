package handler

import (
	"net/http"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/middleware"
	"github.com/elvis902/physio-backend/internal/service"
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
