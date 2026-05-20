package therapist

import (
	"net/http"

	"github.com/elvis902/physio-backend/internal/modules/user"
	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r chi.Router, h *TherapistHandler, auth func(http.Handler) http.Handler) {
	r.Route("/therapists", func(r chi.Router) {
		r.Use(auth)
		
		// Therapist routes
		r.Group(func(r chi.Router) {
			r.Use(user.RequireRole(user.RoleTherapist))
			r.Get("/me/balance", h.GetBalance)
			r.Get("/profile/me", h.GetProfile)
			r.Post("/profile/me", h.UpdateProfile)
			r.Post("/profile/submit", h.SubmitProfile)
		})
		
		// Admin routes
		r.Route("/admin", func(r chi.Router) {
			r.Use(user.RequireRole(user.RoleAdmin))
			r.Get("/profiles/{userId}", h.AdminGetProfile)
			r.Patch("/profiles/{userId}", h.AdminUpdateProfileDetails)
			r.Post("/profiles/{userId}/approve", h.AdminApprove)
			r.Post("/profiles/{userId}/reject", h.AdminReject)
			r.Post("/profiles/{userId}/suspend", h.AdminSuspend)
		})
	})
}
