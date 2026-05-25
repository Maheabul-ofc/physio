package treatment

import (
	"net/http"

	"github.com/elvis902/physio-backend/internal/modules/user"
	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r chi.Router, h *TreatmentHandler, auth func(http.Handler) http.Handler) {
	r.Route("/treatments", func(r chi.Router) {
		r.Use(auth)
		
		r.Group(func(r chi.Router) {
			r.Use(user.RequireRole(user.RolePatient))
			r.Get("/{id}", h.GetTreatmentPlan)
			r.Post("/{id}/pause", h.PauseTreatment)
			r.Post("/{id}/resume", h.ResumeTreatment)
			r.Post("/{id}/cancel", h.CancelTreatment)
			r.Post("/{id}/extensions", h.CreateExtensionRequest)
		})

		r.Group(func(r chi.Router) {
			r.Use(user.RequireRole(user.RoleTherapist))
			r.Post("/extensions/{extensionId}/respond", h.RespondToExtensionRequest)
		})
	})
}
