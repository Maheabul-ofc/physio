package patient

import (
	"net/http"

	commonauth "github.com/elvis902/physio-backend/internal/common/auth"
	commonmiddleware "github.com/elvis902/physio-backend/internal/common/middleware"
	"github.com/go-chi/chi/v5"
)

func RegisterAdminRoutes(r chi.Router, h *AdminHandler, authMiddleware func(http.Handler) http.Handler) {
	r.Route("/admin/patients", func(r chi.Router) {
		r.Use(authMiddleware)
		
		r.Use(commonmiddleware.RequireRole(commonauth.RoleAdmin, commonauth.RoleSuperAdmin))

		r.Get("/", h.ListPatients)
		r.Get("/{id}", h.GetPatientDetail)
		r.Patch("/{id}/status", h.UpdatePatientStatus)
	})
}
