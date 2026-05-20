package support

import (
	"net/http"

	"github.com/elvis902/physio-backend/internal/modules/user"
	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r chi.Router, h *SupportHandler, auth func(http.Handler) http.Handler) {
	r.Route("/support", func(r chi.Router) {
		r.Use(auth)
		
		r.Group(func(r chi.Router) {
			r.Use(user.RequireRole(user.RoleTherapist))
			r.Post("/grievances", h.Create)
			r.Get("/grievances", h.List)
		})

		r.Group(func(r chi.Router) {
			r.Use(user.RequireRole(user.RoleAdmin))
			r.Post("/grievances/{id}/respond", h.AdminRespond)
		})
	})
}
