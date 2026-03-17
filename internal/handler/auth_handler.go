package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/elvis902/physio-backend/internal/service"
	"github.com/gin-gonic/gin"
)

const sessionCookieName = "session"
const sessionCookieMaxAge = int(time.Hour / time.Second) // 1 hour

type AuthHandler struct {
	authService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

type sessionRequest struct {
	IDToken string `json:"id_token" binding:"required"`
}

func (h *AuthHandler) setSessionCookie(c *gin.Context, token string) {
	c.SetCookie(
		sessionCookieName,
		token,
		sessionCookieMaxAge,
		"/",
		"",    // domain — empty means current domain
		false, // secure — set to true in production (HTTPS only)
		true,  // httpOnly — not accessible via JS
	)
}

// PatientSession handles POST /api/auth/patient/session
func (h *AuthHandler) PatientSession(c *gin.Context) {
	var req sessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id_token is required"})
		return
	}

	user, err := h.authService.CreatePatientSession(c.Request.Context(), req.IDToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	h.setSessionCookie(c, req.IDToken)
	c.JSON(http.StatusOK, gin.H{
		"id":   user.ID,
		"role": user.Role,
	})
}

// TherapistSession handles POST /api/auth/therapist/session
func (h *AuthHandler) TherapistSession(c *gin.Context) {
	var req sessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id_token is required"})
		return
	}

	user, err := h.authService.CreateTherapistSession(c.Request.Context(), req.IDToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	h.setSessionCookie(c, req.IDToken)
	c.JSON(http.StatusOK, gin.H{
		"id":   user.ID,
		"role": user.Role,
	})
}

// AdminSession handles POST /api/auth/admin/session
func (h *AuthHandler) AdminSession(c *gin.Context) {
	var req sessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id_token is required"})
		return
	}

	user, err := h.authService.CreateAdminSession(c.Request.Context(), req.IDToken)
	if err != nil {
		if errors.Is(err, service.ErrForbidden) {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
		return
	}

	h.setSessionCookie(c, req.IDToken)
	c.JSON(http.StatusOK, gin.H{
		"id":   user.ID,
		"role": user.Role,
	})
}

// Logout handles POST /api/auth/logout
// Clears the session cookie — works for all roles.
func (h *AuthHandler) Logout(c *gin.Context) {
	c.SetCookie(
		sessionCookieName,
		"", // empty value
		-1, // MaxAge -1 tells the browser to delete the cookie immediately
		"/",
		"",
		false,
		true,
	)
	c.JSON(http.StatusOK, gin.H{"message": "logged out"})
}
