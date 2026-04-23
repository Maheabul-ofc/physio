package handler

import (
	"net/http"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/middleware"
	"github.com/elvis902/physio-backend/internal/service"
)

type GrievanceHandler struct {
	svc service.GrievanceService
}

func NewGrievanceHandler(svc service.GrievanceService) *GrievanceHandler {
	return &GrievanceHandler{
		svc: svc,
	}
}

func (h *GrievanceHandler) Create(w http.ResponseWriter, r *http.Request) {
	val := r.Context().Value(middleware.UserContextKey)
	if val == nil {
		writeJSON(w, http.StatusUnauthorized, H{"status": "error", "error": "Unauthorized: user context not found"})
		return
	}

	user, ok := val.(*domain.User)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, H{"status": "error", "error": "Unauthorized: user context not found"})
		return
	}

	var req struct {
		Category    domain.GrievanceCategory `json:"category"`
		Subject     string                   `json:"subject"`
		Description string                   `json:"description"`
	}

	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, H{"status": "error", "error": err.Error()})
		return
	}

	if req.Category == "" || req.Subject == "" || req.Description == "" {
		writeJSON(w, http.StatusBadRequest, H{"status": "error", "error": "category, subject, and description are required"})
		return
	}

	grievance := domain.Grievance{
		TherapistID: user.ID,
		Category:    req.Category,
		Subject:     req.Subject,
		Description: req.Description,
	}

	result, err := h.svc.CreateGrievance(r.Context(), &grievance)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"status": "error", "error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, H{
		"status":  "success",
		"message": "Grievance submitted successfully",
		"data":    result,
	})
}

func (h *GrievanceHandler) List(w http.ResponseWriter, r *http.Request) {
	val := r.Context().Value(middleware.UserContextKey)
	if val == nil {
		writeJSON(w, http.StatusUnauthorized, H{"status": "error", "error": "Unauthorized: user context not found"})
		return
	}

	user, ok := val.(*domain.User)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, H{"status": "error", "error": "Unauthorized: user context not found"})
		return
	}

	status := r.URL.Query().Get("status")

	result, err := h.svc.GetGrievances(r.Context(), user.ID, status)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"status": "error", "error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, H{
		"status": "success",
		"data":   result,
	})
}
