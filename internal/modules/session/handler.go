package session

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/elvis902/physio-backend/internal/response"
	"github.com/go-chi/chi/v5"
)

type SessionHandler struct {
	svc SessionService
}

func NewSessionHandler(svc SessionService) *SessionHandler {
	return &SessionHandler{svc: svc}
}

func (h *SessionHandler) GetSession(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	s, err := h.svc.GetSession(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusNotFound, "session not found")
		return
	}

	res := SessionResponse{
		ID:              s.ID,
		TreatmentPlanID: s.TreatmentPlanID,
		SessionNumber:   s.SessionNumber,
		Status:          string(s.Status),
		ScheduledAt:     s.ScheduledAt.Format(time.RFC3339),
	}
	if s.StartedAt != nil {
		t := s.StartedAt.Format(time.RFC3339)
		res.StartedAt = &t
	}
	if s.EndedAt != nil {
		t := s.EndedAt.Format(time.RFC3339)
		res.EndedAt = &t
	}

	response.Success(w, http.StatusOK, res, nil)
}

func (h *SessionHandler) StartSession(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req StartSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.svc.StartSession(r.Context(), id, req.OTP); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]string{"message": "session started"}, nil)
}

func (h *SessionHandler) EndSession(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req EndSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.svc.EndSession(r.Context(), id, req.OTP, req.Notes); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]string{"message": "session completed"}, nil)
}
