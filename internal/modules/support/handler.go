package support

import (
	"encoding/json"
	"net/http"

	commonauth "github.com/elvis902/physio-backend/internal/common/auth"
	commonresponse "github.com/elvis902/physio-backend/internal/common/response"
	"github.com/go-chi/chi/v5"
)

type SupportHandler struct {
	svc SupportService
}

func NewSupportHandler(svc SupportService) *SupportHandler {
	return &SupportHandler{svc: svc}
}

func (h *SupportHandler) Create(w http.ResponseWriter, r *http.Request) {
	authUser, err := commonauth.RequireAuthUserFromRequest(r)
	if err != nil {
		commonresponse.Error(w, err)
		return
	}

	var req CreateGrievanceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	g, err := h.svc.CreateGrievance(r.Context(), authUser.UserID, req)
	if err != nil {
		commonresponse.Error(w, err)
		return
	}

	commonresponse.Created(w, g, "Grievance created successfully")
}

func (h *SupportHandler) List(w http.ResponseWriter, r *http.Request) {
	authUser, err := commonauth.RequireAuthUserFromRequest(r)
	if err != nil {
		commonresponse.Error(w, err)
		return
	}
	status := r.URL.Query().Get("status")

	grievances, err := h.svc.GetGrievances(r.Context(), authUser.UserID, status)
	if err != nil {
		commonresponse.Error(w, err)
		return
	}

	commonresponse.OK(w, grievances, "Grievances retrieved successfully")
}

func (h *SupportHandler) AdminRespond(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req AdminRespondRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.svc.RespondToGrievance(r.Context(), id, req); err != nil {
		commonresponse.Error(w, err)
		return
	}

	commonresponse.OK(w, map[string]string{"message": "responded to grievance"}, "Success")
}
