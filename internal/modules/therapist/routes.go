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

		// Onboarding status
		r.Get("/onboarding/status", h.GetOnboardingStatus)
		r.Post("/onboarding/submit", h.SubmitProfile)

		// Profile
		r.Get("/profile", h.GetProfile)
		r.Put("/profile", h.UpdateProfile)

		// Therapy types
		r.Put("/therapy-types", h.UpdateTherapyTypes)

		// Documents — POST /api/v1/therapist/documents
		//             GET  /api/v1/therapist/documents
		//             PATCH /api/v1/therapist/documents/{document_id}/replace
		r.Route("/documents", func(r chi.Router) {
			r.Post("/", h.AddDocument)
			r.Get("/", h.ListDocuments)
			r.Patch("/{document_id}/replace", h.ReplaceDocument)
		})
		r.Get("/availability", h.GetAvailability)
		r.Put("/availability", h.UpdateAvailability)
		r.Post("/onboarding/submit", h.SubmitOnboarding)
	})

	// Admin routes under /api/v1/therapists/admin
	r.Route("/therapists", func(r chi.Router) {
		r.Use(auth)

		// Therapist self-service compatibility routes
		r.Group(func(r chi.Router) {
			r.Use(commonmiddleware.RequireRole(commonauth.RoleTherapist))
			r.Get("/me/balance", h.GetBalance)
			r.Get("/profile/me", h.GetProfile)
			r.Post("/profile/me", h.UpdateProfile)
			r.Post("/profile/submit", h.SubmitProfile)
		})
		// Admin routes will be mounted separately
	})

	// Admin routes
	r.Route("/admin/therapists", func(r chi.Router) {
		r.Use(auth)
		r.Use(commonmiddleware.RequireRole(commonauth.RoleAdmin))

		r.Get("/", h.AdminListTherapists)
		r.Get("/{therapist_profile_id}", h.AdminGetTherapistByProfileID)
		r.Post("/{therapist_profile_id}/approve", h.AdminApproveByProfileID)
		r.Post("/{therapist_profile_id}/reject", h.AdminRejectByProfileID)
		r.Post("/{therapist_profile_id}/request-resubmission", h.AdminRequestResubmissionByProfileID)
		r.Patch("/{therapist_profile_id}/operational-status", h.AdminUpdateOperationalStatus)
		r.Get("/{therapist_profile_id}/reviews", h.AdminGetTherapistReviewHistory)
		r.Get("/{therapist_profile_id}/status-history", h.AdminGetTherapistStatusHistory)
	})
}
