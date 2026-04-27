package router

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/handler"
	"github.com/elvis902/physio-backend/internal/middleware"
	"github.com/elvis902/physio-backend/internal/repository"
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// Dependencies holds all handlers and shared dependencies for the router.
// Add new handlers here as the app grows — no function signature changes needed.
type Dependencies struct {
	HealthHandler           *handler.HealthHandler
	AuthHandler             *handler.AuthHandler
	PatientHandler          *handler.PatientHandler
	BookingHandler          *handler.BookingHandler
	TreatmentPlanHandler    *handler.TreatmentPlanHandler
	TherapistHandler        *handler.TherapistHandler
	UserRepo                repository.UserRepository
	AllowedOrigins          string
	ExtensionRequestHandler *handler.ExtensionRequestHandler
	GrievanceHandler        *handler.GrievanceHandler
	DocumentHandler         *handler.DocumentHandler
}

func NewRouter(deps *Dependencies) *chi.Mux {
	r := chi.NewRouter()

	// Built-in chi middleware
	r.Use(chiMiddleware.Recoverer)
	r.Use(chiMiddleware.RequestID)

	// Parse allowed origins from comma-separated string
	origins := []string{"http://localhost:3000"} // safe default for local dev
	if deps.AllowedOrigins != "" {
		origins = strings.Split(deps.AllowedOrigins, ",")
	}

	// CORS — required for admin web portal (browser-based)
	// Mobile apps (patient, therapist) are unaffected by CORS
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   origins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Origin", "Content-Type", "Authorization"},
		ExposedHeaders:   []string{"Content-Length"},
		AllowCredentials: true, // required for cookies to work cross-origin
		MaxAge:           int((12 * time.Hour).Seconds()),
	}))

	RegisterRoutes(r, deps)
	return r
}

func RegisterRoutes(r *chi.Mux, deps *Dependencies) {
	// Health check (public) — kept at root level
	r.Get("/health", deps.HealthHandler.Check)

	// Version 1 API group
	r.Route("/v1", func(r chi.Router) {
		// Public auth endpoints — no middleware
		r.Route("/auth", func(r chi.Router) {
			r.Post("/patient/session", deps.AuthHandler.PatientSession)
			r.Post("/therapist/session", deps.AuthHandler.TherapistSession)
			r.Post("/admin/session", deps.AuthHandler.AdminSession)
			r.Post("/logout", deps.AuthHandler.Logout) // works for all roles
		})

		auth := middleware.AuthMiddleware(deps.UserRepo)

		// Patient routes
		r.Route("/patient", func(r chi.Router) {
			r.Use(auth)
			r.Use(middleware.RequireRole(domain.RolePatient))

			r.Get("/me", deps.PatientHandler.Me)
			r.Put("/profile", deps.PatientHandler.UpdateProfile)
			r.Get("/saved-addresses", deps.PatientHandler.GetSavedAddresses)
			r.Get("/booking-requests", deps.BookingHandler.ListBookingRequests)
			r.Post("/booking-requests", deps.BookingHandler.CreateBookingRequest)
			r.Get("/booking-requests/{id}", deps.BookingHandler.GetBooking)
			r.Get("/treatment-plans/{id}", deps.TreatmentPlanHandler.GetTreatmentPlan)
			r.Post("/treatment-plans/{id}/pause", deps.TreatmentPlanHandler.PauseTreatmentPlan)
			r.Post("/treatment-plans/{id}/resume", deps.TreatmentPlanHandler.ResumeTreatmentPlan)
			r.Post("/treatment-plans/{id}/cancel", deps.TreatmentPlanHandler.CancelTreatmentPlan)
			r.Post("/treatment-plans/{id}/extension-request", deps.TreatmentPlanHandler.CreateExtensionRequest)
		})

		// Therapist routes
		r.Route("/therapist", func(r chi.Router) {
			r.Use(auth)
			r.Use(middleware.RequireRole(domain.RoleTherapist))

			r.Get("/me/balance", deps.TherapistHandler.GetBalance)
			r.Get("/treatment-plans/stats", deps.TreatmentPlanHandler.GetStats)
			r.Post("/extension-requests/{id}/respond", deps.ExtensionRequestHandler.RespondToRequest)
			r.Get("/treatment-plans/active", deps.TreatmentPlanHandler.GetActivePlans)
			r.Get("/grievances", deps.GrievanceHandler.List)
			r.Post("/grievances", deps.GrievanceHandler.Create)
		})

		// Therapist Profile routes
		r.Route("/therapist-profile", func(r chi.Router) {
			r.Use(auth)
			r.Use(middleware.RequireRole(domain.RoleTherapist))

			r.Get("/me", deps.TherapistHandler.GetProfile)
			r.Patch("/me", deps.TherapistHandler.UpdateProfile)
			r.Post("/me/submit", deps.TherapistHandler.SubmitProfile)

			r.Route("/me/documents", func(r chi.Router) {
				r.Get("/", deps.DocumentHandler.List)
				r.Post("/", deps.DocumentHandler.Upload)
				r.Delete("/{documentId}", deps.DocumentHandler.Delete)
			})
		})

		// Admin routes
		r.Route("/admin", func(r chi.Router) {
			r.Use(auth)
			r.Use(middleware.RequireRole(domain.RoleAdmin))

			r.Get("/me", func(w http.ResponseWriter, r *http.Request) {
				user := r.Context().Value(middleware.UserContextKey).(*domain.User)
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]any{"id": user.ID, "role": user.Role, "email": user.Email}) //nolint:errcheck
			})
		})
	})
}
