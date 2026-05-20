package patient

import (
	"net/http"

	"github.com/elvis902/physio-backend/internal/modules/user"
	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r chi.Router, h *PatientHandler, auth func(http.Handler) http.Handler) {
	r.Route("/patients", func(r chi.Router) {
		r.Use(auth)
		r.Use(user.RequireRole(user.RolePatient))
		
		r.Get("/saved-addresses", h.GetSavedAddresses)
		r.Get("/profile/me", h.GetProfile)
		r.Patch("/profile/me", h.UpdateProfileDetails)
		
		r.Route("/admin", func(r chi.Router) {
			r.Use(user.RequireRole(user.RoleAdmin))
			r.Get("/profiles/{userId}", h.AdminGetProfile)
		})
	})
}
