package handler

import (
	"net/http"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/middleware"
	"github.com/elvis902/physio-backend/internal/service"
	"github.com/gin-gonic/gin"
)

type GrievanceHandler struct {
	svc service.GrievanceService
}

func NewGrievanceHandler(svc service.GrievanceService) *GrievanceHandler {
	return &GrievanceHandler{
		svc: svc,
	}
}

func (h *GrievanceHandler) Create(c *gin.Context) {
	val, exists := c.Get(middleware.UserContextKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "error": "Unauthorized: user context not found"})
		return
	}

	user, ok := val.(*domain.User)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "error": "Unauthorized: user context not found"})
		return
	}

	var req struct {
		Category    domain.GrievanceCategory `json:"category" binding:"required"`
		Subject     string                   `json:"subject" binding:"required"`
		Description string                   `json:"description" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "error": err.Error()})
		return
	}

	grievance := domain.Grievance{
		TherapistID: user.ID,
		Category:    req.Category,
		Subject:     req.Subject,
		Description: req.Description,
	}

	result, err := h.svc.CreateGrievance(c.Request.Context(), &grievance)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Grievance submitted successfully",
		"data":    result,
	})
}

func (h *GrievanceHandler) List(c *gin.Context) {
	val, exists := c.Get(middleware.UserContextKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "error": "Unauthorized: user context not found"})
		return
	}

	user, ok := val.(*domain.User)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "error": "Unauthorized: user context not found"})
		return
	}

	status := c.Query("status")

	result, err := h.svc.GetGrievances(c.Request.Context(), user.ID, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   result,
	})
}
