package support

import (
	"encoding/json"
	"net/http"

	"github.com/elvis902/physio-backend/internal/modules/user"
	"github.com/elvis902/physio-backend/internal/response"
	"github.com/go-chi/chi/v5"
)

type SupportHandler struct {
	svc SupportService
}

func NewSupportHandler(svc SupportService) *SupportHandler {
	return &SupportHandler{svc: svc}
}

func (h *SupportHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(user.UserContextKey).(*user.User)
	
	var req CreateGrievanceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	g, err := h.svc.CreateGrievance(r.Context(), ctxUser.ID, req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusCreated, g, nil)
}

func (h *SupportHandler) List(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(user.UserContextKey).(*user.User)
	status := r.URL.Query().Get("status")

	grievances, err := h.svc.GetGrievances(r.Context(), ctxUser.ID, status)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, grievances, nil)
}

func (h *SupportHandler) AdminRespond(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	
	var req AdminRespondRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.svc.RespondToGrievance(r.Context(), id, req); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]string{"message": "responded to grievance"}, nil)
}
