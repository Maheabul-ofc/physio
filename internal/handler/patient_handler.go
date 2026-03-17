package handler

import (
	"net/http"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/middleware"
	"github.com/elvis902/physio-backend/internal/service"
	"github.com/gin-gonic/gin"
)

type PatientHandler struct {
	patientService service.PatientService
}

func NewPatientHandler(patientService service.PatientService) *PatientHandler {
	return &PatientHandler{patientService: patientService}
}

// Me handles GET /api/patient/me
func (h *PatientHandler) Me(c *gin.Context) {
	user := c.MustGet(middleware.UserContextKey).(*domain.User)
	c.JSON(http.StatusOK, gin.H{
		"id":        user.ID,
		"name":      user.Name,
		"phone":     user.Phone,
		"gender":    user.Gender,
		"createdAt": user.CreatedAt,
	})
}

// updateProfileRequest holds the optional fields a patient can update.
// Pointer types so we can distinguish "not provided" from "set to empty string".
type updateProfileRequest struct {
	Name   *string `json:"name"`
	Gender *string `json:"gender"`
}

// UpdateProfile handles PUT /api/patient/profile
func (h *PatientHandler) UpdateProfile(c *gin.Context) {
	ctxUser := c.MustGet(middleware.UserContextKey).(*domain.User)

	var req updateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if req.Name == nil && req.Gender == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "provide at least one of: name, gender"})
		return
	}

	updated, err := h.patientService.UpdatePatientProfile(c.Request.Context(), ctxUser.ID, req.Name, req.Gender)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update profile"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":        updated.ID,
		"name":      updated.Name,
		"phone":     updated.Phone,
		"gender":    updated.Gender,
		"createdAt": updated.CreatedAt,
	})
}

// GetSavedAddresses handles GET /api/patient/saved-addresses
func (h *PatientHandler) GetSavedAddresses(c *gin.Context) {
	ctxUser := c.MustGet(middleware.UserContextKey).(*domain.User)

	addresses, err := h.patientService.GetSavedAddresses(c.Request.Context(), ctxUser.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch saved addresses"})
		return
	}

	// Return an empty array instead of null when no addresses exist
	if addresses == nil {
		addresses = []*domain.Address{}
	}

	c.JSON(http.StatusOK, gin.H{"addresses": addresses})
}
