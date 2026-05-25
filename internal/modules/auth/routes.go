package auth

import (
	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r chi.Router, h *AuthHandler) {
	r.Route("/auth", func(r chi.Router) {
		r.Post("/patient/session", h.PatientSession)
		r.Post("/therapist/session", h.TherapistSession)
		r.Post("/admin/session", h.AdminSession)
		r.Post("/logout", h.Logout)
	})
}
