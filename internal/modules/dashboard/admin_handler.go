package dashboard

import (
	"net/http"

	"github.com/elvis902/physio-backend/internal/common/response"
)

type AdminHandler struct {
	service AdminService
}

func NewAdminHandler(service AdminService) *AdminHandler {
	return &AdminHandler{service: service}
}

func (h *AdminHandler) GetDashboardOverview(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	
	resp, err := h.service.GetDashboardOverview(ctx)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, resp, "Dashboard overview retrieved successfully")
}

func (h *AdminHandler) GetOperationsQueue(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	
	resp, err := h.service.GetOperationsQueue(ctx)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, resp, "Operations queue retrieved successfully")
}
