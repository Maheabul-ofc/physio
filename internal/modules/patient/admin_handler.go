package patient

import (
	"encoding/json"
	"net/http"
	"strconv"

	commonauth "github.com/elvis902/physio-backend/internal/common/auth"
	"github.com/elvis902/physio-backend/internal/common/response"
	"github.com/go-chi/chi/v5"
)

type AdminHandler struct {
	service AdminService
}

func NewAdminHandler(service AdminService) *AdminHandler {
	return &AdminHandler{service: service}
}

func (h *AdminHandler) ListPatients(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	status := r.URL.Query().Get("status")
	
	page := 1
	if p := r.URL.Query().Get("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil {
			page = v
		}
	}
	
	pageSize := 20
	if ps := r.URL.Query().Get("page_size"); ps != "" {
		if v, err := strconv.Atoi(ps); err == nil {
			pageSize = v
		}
	}

	resp, err := h.service.ListPatients(r.Context(), search, status, page, pageSize)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, resp, "Patients listed successfully")
}

func (h *AdminHandler) GetPatientDetail(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	resp, err := h.service.GetPatientDetail(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, resp, "Patient details retrieved successfully")
}

func (h *AdminHandler) UpdatePatientStatus(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req AdminUpdatePatientStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, err)
		return
	}

	authUser, ok := commonauth.GetAuthUserFromRequest(r)
	var adminUserID string
	if ok {
		adminUserID = authUser.UserID
	}

	resp, err := h.service.UpdatePatientStatus(r.Context(), adminUserID, id, req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, resp, "Patient status updated successfully")
}
