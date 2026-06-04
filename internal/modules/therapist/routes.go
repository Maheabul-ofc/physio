package therapist

import (
	"net/http"

	commonauth "github.com/elvis902/physio-backend/internal/common/auth"
	commonmiddleware "github.com/elvis902/physio-backend/internal/common/middleware"
	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r chi.Router, h *TherapistHandler, auth func(http.Handler) http.Handler) {
	// LLD specified paths under /api/v1/therapist
	r.Route("/therapist", func(r chi.Router) {
		r.Use(auth)
		r.Use(commonmiddleware.RequireRole(commonauth.RoleTherapist))

		r.Get("/onboarding/status", h.GetOnboardingStatus)
		r.Get("/profile", h.GetProfile)
		r.Put("/profile", h.UpdateProfile)
		r.Put("/therapy-types", h.UpdateTherapyTypes)
		r.Get("/availability", h.GetAvailability)
		r.Put("/availability", h.UpdateAvailability)
		r.Post("/onboarding/submit", h.SubmitOnboarding)
	})

	// Compatibility routes under /api/v1/therapists
	r.Route("/therapists", func(r chi.Router) {
		r.Use(auth)
		
		// Therapist routes
		r.Group(func(r chi.Router) {
			r.Use(commonmiddleware.RequireRole(commonauth.RoleTherapist))
			r.Get("/me/balance", h.GetBalance)
			r.Get("/profile/me", h.GetProfile)
			r.Post("/profile/me", h.UpdateProfile)
			r.Post("/profile/submit", h.SubmitProfile)
		})
		
		// Admin routes
		r.Route("/admin", func(r chi.Router) {
			r.Use(commonmiddleware.RequireRole(commonauth.RoleAdmin))
			r.Get("/profiles/{userId}", h.AdminGetProfile)
			r.Patch("/profiles/{userId}", h.AdminUpdateProfileDetails)
			r.Post("/profiles/{userId}/approve", h.AdminApprove)
			r.Post("/profiles/{userId}/reject", h.AdminReject)
			r.Post("/profiles/{userId}/suspend", h.AdminSuspend)
		})
	})
}
