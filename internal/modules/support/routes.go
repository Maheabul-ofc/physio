package support

import (
	"net/http"

	commonauth "github.com/elvis902/physio-backend/internal/common/auth"
	commonmiddleware "github.com/elvis902/physio-backend/internal/common/middleware"
	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r chi.Router, h *SupportHandler, auth func(http.Handler) http.Handler) {
	r.Route("/support", func(r chi.Router) {
		r.Use(auth)

		r.Group(func(r chi.Router) {
			r.Use(commonmiddleware.RequireRole(commonauth.RoleTherapist))
			r.Post("/grievances", h.Create)
			r.Get("/grievances", h.List)
		})

		r.Group(func(r chi.Router) {
			r.Use(commonmiddleware.RequireRole(commonauth.RoleAdmin))
			r.Post("/grievances/{id}/respond", h.AdminRespond)
		})
	})
}
