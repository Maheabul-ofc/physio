package handler

import (
	"net/http"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/middleware"
	"github.com/elvis902/physio-backend/internal/service"
	"github.com/gin-gonic/gin"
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

// Capitalized the receiver
func (h *TherapistHandler) GetBalance(c *gin.Context) {
	val, exists := c.Get(middleware.UserContextKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: user context not found"})
		return
	}

	user, ok := val.(*domain.User)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: invalid user context format"})
		return
	}

	res, err := h.svc.GetTherapistBalance(c.Request.Context(), user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Convert integer balance to float and use standard lowercase JSON keys
	c.JSON(http.StatusOK, gin.H{
		"balance": float64(res.Balance) / 100.0,
		"status":  res.Status,
	})
}
