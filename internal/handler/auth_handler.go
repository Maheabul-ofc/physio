package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/elvis902/physio-backend/internal/service"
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
	IDToken string `json:"id_token"`
}

func (h *AuthHandler) setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		MaxAge:   sessionCookieMaxAge,
		Path:     "/",
		Domain:   "",    // empty means current domain
		Secure:   false, // set to true in production (HTTPS only)
		HttpOnly: true,  // not accessible via JS
	})
}

// PatientSession handles POST /api/auth/patient/session
func (h *AuthHandler) PatientSession(w http.ResponseWriter, r *http.Request) {
	var req sessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.IDToken == "" {
		writeJSON(w, http.StatusBadRequest, H{"error": "id_token is required"})
		return
	}

	user, err := h.authService.CreatePatientSession(r.Context(), req.IDToken)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, H{"error": "invalid token"})
		return
	}

	h.setSessionCookie(w, req.IDToken)
	writeJSON(w, http.StatusOK, H{
		"id":   user.ID,
		"role": user.Role,
	})
}

// TherapistSession handles POST /api/auth/therapist/session
func (h *AuthHandler) TherapistSession(w http.ResponseWriter, r *http.Request) {
	var req sessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.IDToken == "" {
		writeJSON(w, http.StatusBadRequest, H{"error": "id_token is required"})
		return
	}

	user, err := h.authService.CreateTherapistSession(r.Context(), req.IDToken)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, H{"error": "invalid token"})
		return
	}

	h.setSessionCookie(w, req.IDToken)
	writeJSON(w, http.StatusOK, H{
		"id":   user.ID,
		"role": user.Role,
	})
}

// AdminSession handles POST /api/auth/admin/session
func (h *AuthHandler) AdminSession(w http.ResponseWriter, r *http.Request) {
	var req sessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.IDToken == "" {
		writeJSON(w, http.StatusBadRequest, H{"error": "id_token is required"})
		return
	}

	user, err := h.authService.CreateAdminSession(r.Context(), req.IDToken)
	if err != nil {
		if errors.Is(err, service.ErrForbidden) {
			writeJSON(w, http.StatusForbidden, H{"error": "forbidden"})
			return
		}
		writeJSON(w, http.StatusUnauthorized, H{"error": "invalid token"})
		return
	}

	h.setSessionCookie(w, req.IDToken)
	writeJSON(w, http.StatusOK, H{
		"id":   user.ID,
		"role": user.Role,
	})
}

// Logout handles POST /api/auth/logout
// Clears the session cookie — works for all roles.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		MaxAge:   -1, // tells the browser to delete the cookie immediately
		Path:     "/",
		HttpOnly: true,
	})
	writeJSON(w, http.StatusOK, H{"message": "logged out"})
}
