package handler

import (
	"net/http"
	"time"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/middleware"
	"github.com/elvis902/physio-backend/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type TreatmentPlanHandler struct {
	treatmentPlanService service.TreatmentPlanService
}

func NewTreatmentPlanHandler(treatmentPlanService service.TreatmentPlanService) *TreatmentPlanHandler {
	return &TreatmentPlanHandler{treatmentPlanService: treatmentPlanService}
}

// GetTreatmentPlan handles GET /api/patient/treatment-plans/:id
func (h *TreatmentPlanHandler) GetTreatmentPlan(c *gin.Context) {
	ctxUser := c.MustGet(middleware.UserContextKey).(*domain.User)
	planID := c.Param("id")

	result, err := h.treatmentPlanService.GetTreatmentPlan(c.Request.Context(), planID, ctxUser.ID)
	if err != nil {
		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "treatment plan not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch treatment plan"})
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

	c.JSON(http.StatusOK, gin.H{
		"id":          p.ID,
		"status":      p.Status,
		"therapyType": p.TherapyType,
		"therapist": gin.H{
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

// PauseTreatmentPlan handles POST /api/patient/treatment-plans/:id/pause
func (h *TreatmentPlanHandler) PauseTreatmentPlan(c *gin.Context) {
	ctxUser := c.MustGet(middleware.UserContextKey).(*domain.User)
	planID := c.Param("id")

	var body struct {
		PauseUntil *string `json:"pauseUntil"` // optional, RFC3339
	}
	_ = c.ShouldBindJSON(&body)

	var pauseUntil *time.Time
	if body.PauseUntil != nil {
		t, err := time.Parse(time.RFC3339, *body.PauseUntil)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "pauseUntil must be RFC3339 format"})
			return
		}
		pauseUntil = &t
	}

	if err := h.treatmentPlanService.Pause(c.Request.Context(), planID, ctxUser.ID, pauseUntil); err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "treatment plan paused"})
}

// ResumeTreatmentPlan handles POST /api/patient/treatment-plans/:id/resume
func (h *TreatmentPlanHandler) ResumeTreatmentPlan(c *gin.Context) {
	ctxUser := c.MustGet(middleware.UserContextKey).(*domain.User)
	planID := c.Param("id")

	if err := h.treatmentPlanService.Resume(c.Request.Context(), planID, ctxUser.ID); err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "treatment plan resumed"})
}

// CancelTreatmentPlan handles POST /api/patient/treatment-plans/:id/cancel
func (h *TreatmentPlanHandler) CancelTreatmentPlan(c *gin.Context) {
	ctxUser := c.MustGet(middleware.UserContextKey).(*domain.User)
	planID := c.Param("id")

	if err := h.treatmentPlanService.Cancel(c.Request.Context(), planID, ctxUser.ID); err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "treatment plan cancelled"})
}

// CreateExtensionRequest handles POST /api/patient/treatment-plans/:id/extension-request
func (h *TreatmentPlanHandler) CreateExtensionRequest(c *gin.Context) {
	ctxUser := c.MustGet(middleware.UserContextKey).(*domain.User)
	planID := c.Param("id")

	var body struct {
		RequestedSessions     int     `json:"requestedSessions" binding:"required,min=1"`
		FrequencyIntervalDays int     `json:"frequencyIntervalDays" binding:"required,min=1"`
		FirstSessionStartDate string  `json:"firstSessionStartDate" binding:"required"`
		Reason                *string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	startDate, err := time.Parse("2006-01-02", body.FirstSessionStartDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "firstSessionStartDate must be YYYY-MM-DD"})
		return
	}

	req := &domain.ExtensionRequest{
		TreatmentPlanID:       planID,
		RequestedSessions:     body.RequestedSessions,
		FrequencyIntervalDays: body.FrequencyIntervalDays,
		FirstSessionStartDate: startDate,
		Reason:                body.Reason,
	}

	result, err := h.treatmentPlanService.CreateExtensionRequest(c.Request.Context(), req, ctxUser.ID)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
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
func (h *TreatmentPlanHandler) GetStats(c *gin.Context) {
	// Safely retrieve the authenticated user from the middleware context
	ctxUser, exists := c.Get(middleware.UserContextKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	user := ctxUser.(*domain.User)

	// Call the service layer (using the correct method name we defined)
	stats, err := h.treatmentPlanService.GetStats(c.Request.Context(), user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch treatment plan stats"})
		return
	}

	// Return the lightweight JSON
	c.JSON(http.StatusOK, stats)
}

// GetActivePlans handles GET /api/therapist/treatment-plans/active
func (h *TreatmentPlanHandler) GetActivePlans(c *gin.Context) {
	// Safely retrieve the authenticated user from the middleware context
	ctxUser, exists := c.Get(middleware.UserContextKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	user := ctxUser.(*domain.User)

	// Call the Service layer
	plans, err := h.treatmentPlanService.GetActivePlans(c.Request.Context(), user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch active treatment plans"})
		return
	}

	// Return the array as JSON
	c.JSON(http.StatusOK, plans)
}
