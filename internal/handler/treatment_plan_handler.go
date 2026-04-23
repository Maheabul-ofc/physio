package handler

import (
	"net/http"
	"time"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/middleware"
	"github.com/elvis902/physio-backend/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type TreatmentPlanHandler struct {
	treatmentPlanService service.TreatmentPlanService
}

func NewTreatmentPlanHandler(treatmentPlanService service.TreatmentPlanService) *TreatmentPlanHandler {
	return &TreatmentPlanHandler{treatmentPlanService: treatmentPlanService}
}

// GetTreatmentPlan handles GET /api/patient/treatment-plans/{id}
func (h *TreatmentPlanHandler) GetTreatmentPlan(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(middleware.UserContextKey).(*domain.User)
	planID := chi.URLParam(r, "id")

	result, err := h.treatmentPlanService.GetTreatmentPlan(r.Context(), planID, ctxUser.ID)
	if err != nil {
		if err == pgx.ErrNoRows {
			writeJSON(w, http.StatusNotFound, H{"error": "treatment plan not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, H{"error": "failed to fetch treatment plan"})
		return
	}

	p := result.Plan

	// Map sessions to response shape
	type sessionItem struct {
		ID             string  `json:"id"`
		SessionNumber  int     `json:"sessionNumber"`
		IsFirstSession bool    `json:"isFirstSession"`
		Status         string  `json:"status"`
		ScheduledAt    string  `json:"scheduledAt"`
		StartedAt      *string `json:"startedAt"`
		CompletedAt    *string `json:"completedAt"`
		TherapistNotes *string `json:"therapistNotes"`
	}

	sessions := make([]sessionItem, len(result.Sessions))
	for i, s := range result.Sessions {
		item := sessionItem{
			ID:             s.ID,
			SessionNumber:  s.SessionNumber,
			IsFirstSession: s.IsFirstSession,
			Status:         s.Status,
			ScheduledAt:    s.ScheduledAt.Format(time.RFC3339),
			TherapistNotes: s.TherapistNotes,
		}
		if s.StartedAt != nil {
			t := s.StartedAt.Format(time.RFC3339)
			item.StartedAt = &t
		}
		if s.CompletedAt != nil {
			t := s.CompletedAt.Format(time.RFC3339)
			item.CompletedAt = &t
		}
		sessions[i] = item
	}

	// Format nullable plan dates
	var endDate *string
	if p.EndDate != nil {
		d := p.EndDate.Format("2006-01-02")
		endDate = &d
	}
	var pauseUntil *string
	if p.PauseUntil != nil {
		t := p.PauseUntil.Format(time.RFC3339)
		pauseUntil = &t
	}

	writeJSON(w, http.StatusOK, H{
		"id":          p.ID,
		"status":      p.Status,
		"therapyType": p.TherapyType,
		"therapist": H{
			"id":            result.Therapist.ID,
			"name":          result.Therapist.Name,
			"profilePicUrl": result.Therapist.ProfilePicURL,
		},
		"totalSessions":         p.TotalSessions,
		"sessionsCompleted":     p.SessionsCompleted,
		"frequencyIntervalDays": p.FrequencyIntervalDays,
		"startDate":             p.StartDate.Format("2006-01-02"),
		"endDate":               endDate,
		"pauseUntil":            pauseUntil,
		"createdAt":             p.CreatedAt.Format(time.RFC3339),
		"sessions":              sessions,
	})
}

// PauseTreatmentPlan handles POST /api/patient/treatment-plans/{id}/pause
func (h *TreatmentPlanHandler) PauseTreatmentPlan(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(middleware.UserContextKey).(*domain.User)
	planID := chi.URLParam(r, "id")

	var body struct {
		PauseUntil *string `json:"pauseUntil"` // optional, RFC3339
	}
	_ = decodeJSON(r, &body)

	var pauseUntil *time.Time
	if body.PauseUntil != nil {
		t, err := time.Parse(time.RFC3339, *body.PauseUntil)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, H{"error": "pauseUntil must be RFC3339 format"})
			return
		}
		pauseUntil = &t
	}

	if err := h.treatmentPlanService.Pause(r.Context(), planID, ctxUser.ID, pauseUntil); err != nil {
		writeJSON(w, http.StatusConflict, H{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, H{"message": "treatment plan paused"})
}

// ResumeTreatmentPlan handles POST /api/patient/treatment-plans/{id}/resume
func (h *TreatmentPlanHandler) ResumeTreatmentPlan(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(middleware.UserContextKey).(*domain.User)
	planID := chi.URLParam(r, "id")

	if err := h.treatmentPlanService.Resume(r.Context(), planID, ctxUser.ID); err != nil {
		writeJSON(w, http.StatusConflict, H{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, H{"message": "treatment plan resumed"})
}

// CancelTreatmentPlan handles POST /api/patient/treatment-plans/{id}/cancel
func (h *TreatmentPlanHandler) CancelTreatmentPlan(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(middleware.UserContextKey).(*domain.User)
	planID := chi.URLParam(r, "id")

	if err := h.treatmentPlanService.Cancel(r.Context(), planID, ctxUser.ID); err != nil {
		writeJSON(w, http.StatusConflict, H{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, H{"message": "treatment plan cancelled"})
}

// CreateExtensionRequest handles POST /api/patient/treatment-plans/{id}/extension-request
func (h *TreatmentPlanHandler) CreateExtensionRequest(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(middleware.UserContextKey).(*domain.User)
	planID := chi.URLParam(r, "id")

	var body struct {
		RequestedSessions     int     `json:"requestedSessions"`
		FrequencyIntervalDays int     `json:"frequencyIntervalDays"`
		FirstSessionStartDate string  `json:"firstSessionStartDate"`
		Reason                *string `json:"reason"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, H{"error": err.Error()})
		return
	}

	if body.RequestedSessions < 1 || body.FrequencyIntervalDays < 1 || body.FirstSessionStartDate == "" {
		writeJSON(w, http.StatusBadRequest, H{"error": "requestedSessions, frequencyIntervalDays, and firstSessionStartDate are required"})
		return
	}

	startDate, err := time.Parse("2006-01-02", body.FirstSessionStartDate)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, H{"error": "firstSessionStartDate must be YYYY-MM-DD"})
		return
	}

	req := &domain.ExtensionRequest{
		TreatmentPlanID:       planID,
		RequestedSessions:     body.RequestedSessions,
		FrequencyIntervalDays: body.FrequencyIntervalDays,
		FirstSessionStartDate: startDate,
		Reason:                body.Reason,
	}

	result, err := h.treatmentPlanService.CreateExtensionRequest(r.Context(), req, ctxUser.ID)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, H{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, H{
		"id":                    result.ID,
		"treatmentPlanId":       result.TreatmentPlanID,
		"status":                result.Status,
		"requestedSessions":     result.RequestedSessions,
		"frequencyIntervalDays": result.FrequencyIntervalDays,
		"firstSessionStartDate": result.FirstSessionStartDate.Format("2006-01-02"),
		"reason":                result.Reason,
		"createdAt":             result.CreatedAt.Format(time.RFC3339),
	})
}

// GetStats handles the request to fetch treatment plan statistics for a therapist.
func (h *TreatmentPlanHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserContextKey).(*domain.User)
	if !ok || user == nil {
		writeJSON(w, http.StatusUnauthorized, H{"error": "unauthorized"})
		return
	}

	stats, err := h.treatmentPlanService.GetStats(r.Context(), user.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": "failed to fetch treatment plan stats"})
		return
	}

	writeJSON(w, http.StatusOK, stats)
}

// GetActivePlans handles GET /api/therapist/treatment-plans/active
func (h *TreatmentPlanHandler) GetActivePlans(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserContextKey).(*domain.User)
	if !ok || user == nil {
		writeJSON(w, http.StatusUnauthorized, H{"error": "unauthorized"})
		return
	}

	plans, err := h.treatmentPlanService.GetActivePlans(r.Context(), user.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": "failed to fetch active treatment plans"})
		return
	}

	writeJSON(w, http.StatusOK, plans)
}
