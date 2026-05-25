package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/elvis902/physio-backend/internal/logger"
	"github.com/elvis902/physio-backend/internal/response"
	"go.uber.org/zap"
)

const sessionCookieName = "session"
const sessionCookieMaxAge = int(time.Hour / time.Second)

type AuthHandler struct {
	svc AuthService
}

func NewAuthHandler(svc AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

func (h *AuthHandler) setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		MaxAge:   sessionCookieMaxAge,
		Path:     "/",
		HttpOnly: true,
		Secure:   false, // Change to true in production
	})
}

func (h *AuthHandler) PatientSession(w http.ResponseWriter, r *http.Request) {
	var req SessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.IDToken == "" {
		response.Error(w, http.StatusBadRequest, "id_token is required")
		return
	}

	user, err := h.svc.CreatePatientSession(r.Context(), req.IDToken)
	if err != nil {
		logger.Warn("Patient login failed", zap.Error(err))
		response.Error(w, http.StatusUnauthorized, "invalid token")
		return
	}

	h.setSessionCookie(w, req.IDToken)
	response.Success(w, http.StatusOK, SessionResponse{
		ID:   user.ID,
		Role: string(user.Role),
	}, nil)
}

func (h *AuthHandler) TherapistSession(w http.ResponseWriter, r *http.Request) {
	var req SessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.IDToken == "" {
		response.Error(w, http.StatusBadRequest, "id_token is required")
		return
	}

	user, err := h.svc.CreateTherapistSession(r.Context(), req.IDToken)
	if err != nil {
		logger.Warn("Therapist login failed", zap.Error(err))
		response.Error(w, http.StatusUnauthorized, "invalid token")
		return
	}

	h.setSessionCookie(w, req.IDToken)
	response.Success(w, http.StatusOK, SessionResponse{
		ID:   user.ID,
		Role: string(user.Role),
	}, nil)
}

func (h *AuthHandler) AdminSession(w http.ResponseWriter, r *http.Request) {
	var req SessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.IDToken == "" {
		response.Error(w, http.StatusBadRequest, "id_token is required")
		return
	}

	user, err := h.svc.CreateAdminSession(r.Context(), req.IDToken)
	if err != nil {
		if errors.Is(err, ErrForbidden) {
			logger.Warn("Admin login forbidden", zap.String("token", req.IDToken[:10]+"..."))
			response.Error(w, http.StatusForbidden, "forbidden")
			return
		}
		logger.Warn("Admin login failed", zap.Error(err))
		response.Error(w, http.StatusUnauthorized, "invalid token")
		return
	}

	h.setSessionCookie(w, req.IDToken)
	response.Success(w, http.StatusOK, SessionResponse{
		ID:   user.ID,
		Role: string(user.Role),
	}, nil)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		MaxAge:   -1,
		Path:     "/",
		HttpOnly: true,
	})
	response.Success(w, http.StatusOK, MessageResponse{Message: "logged out"}, nil)
}
