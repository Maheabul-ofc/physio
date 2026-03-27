package handler

import (
	"net/http"
	"strconv"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/middleware"
	"github.com/elvis902/physio-backend/internal/service"
	"github.com/gin-gonic/gin"
)

type therapistHandler struct {
	svc service.TherapistService
}

func NewTherapistHandler(svc service.TherapistService) *therapistHandler {
	return &therapistHandler{
		svc: svc,
	}
}

func (h *therapistHandler) GetBalance(c *gin.Context) {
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

	// Convert the user.ID (string) to a uint64
	userID, err := strconv.ParseUint(user.ID, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID format in context"})
		return
	}

	// NOW WE PASS 'userID' INSTEAD OF 'user.ID'
	balance, err := h.svc.GetTherapistBalance(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, balance)
}
