package handler

import (
	"net/http"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/middleware"
	"github.com/elvis902/physio-backend/internal/service"
	"github.com/gin-gonic/gin"
)

type ExtensionRequestHandler struct {
	extensionReqService service.ExtensionRequestService
}

func NewExtensionRequestHandler(extReqService service.ExtensionRequestService) *ExtensionRequestHandler {
	return &ExtensionRequestHandler{
		extensionReqService: extReqService,
	}
}

// RespondToRequest handles POST /api/therapist/extension-requests/:id/respond
func (h *ExtensionRequestHandler) RespondToRequest(c *gin.Context) {
	// Get the authenticated therapist from the context
	ctxUser, exists := c.Get(middleware.UserContextKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	therapist := ctxUser.(*domain.User)

	// Extract the Request ID from the URL path
	requestID := c.Param("id")
	if requestID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "extension request ID is required"})
		return
	}

	// Bind and validate the JSON payload
	var req domain.RespondExtensionRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body: " + err.Error()})
		return
	}

	// Call the Service layer
	err := h.extensionReqService.RespondToRequest(c.Request.Context(), requestID, therapist.ID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Success response
	c.JSON(http.StatusOK, gin.H{
		"message": "Extension request successfully " + req.Status,
	})
}
