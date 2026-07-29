package app

import (
	"net/http"

	commonmiddleware "github.com/elvis902/physio-backend/internal/common/middleware"
	auth "github.com/elvis902/physio-backend/internal/modules/auth"
	fileupload "github.com/elvis902/physio-backend/internal/modules/filemedia"
	health "github.com/elvis902/physio-backend/internal/modules/health"
	support "github.com/elvis902/physio-backend/internal/modules/support"
	therapist "github.com/elvis902/physio-backend/internal/modules/therapist"
	booking "github.com/elvis902/physio-backend/internal/modules/booking"
	dashboard "github.com/elvis902/physio-backend/internal/modules/dashboard"
	patient "github.com/elvis902/physio-backend/internal/modules/patient"
	"github.com/go-chi/chi/v5"
)

// Dependencies holds all handlers and shared dependencies for the router.
// Add new handlers here as the app grows — no function signature changes needed.
type Dependencies struct {
	HealthHandler            *health.HealthHandler
	ModularAuthHandler       *auth.Handler
	GeneralFileUploadHandler *fileupload.Handler
	ModularTherapistHandler  *therapist.TherapistHandler
	ModularSupportHandler    *support.SupportHandler
	AdminPatientHandler      *patient.AdminHandler
	AdminBookingHandler      *booking.AdminHandler
	AdminDashboardHandler    *dashboard.AdminHandler
	TokenManager             *auth.TokenManager
	AllowedOrigins           string
	LocalStorageDir          string
}

func NewRouter(deps *Dependencies) *chi.Mux {
	r := chi.NewRouter()

	r.Use(commonmiddleware.RequestID)
	r.Use(commonmiddleware.Recover)
	r.Use(commonmiddleware.Logger)
	r.Use(commonmiddleware.CORS(deps.AllowedOrigins))

	RegisterRoutes(r, deps)
	return r
}

func RegisterRoutes(r *chi.Mux, deps *Dependencies) {
	// Health check (public) — kept at root level
	r.Get("/health", deps.HealthHandler.Check)

	// Version 1 API group
	r.Route("/api/v1", func(r chi.Router) {
		authMiddleware := auth.AuthMiddleware(deps.TokenManager)

		// Combined authentication middleware
		combinedAuthMiddleware := func(next http.Handler) http.Handler {
			return authMiddleware(next)
		}

		// Auth module routes
		auth.RegisterRoutes(r, deps.ModularAuthHandler, authMiddleware)

		// Therapist module routes
		therapist.RegisterRoutes(r, deps.ModularTherapistHandler, combinedAuthMiddleware)

		// Support module routes
		support.RegisterRoutes(r, deps.ModularSupportHandler, combinedAuthMiddleware)

		// General file upload module routes
		fileupload.RegisterRoutes(
			r,
			deps.GeneralFileUploadHandler,
			combinedAuthMiddleware,
			deps.LocalStorageDir,
		)

		// Admin modules
		dashboard.RegisterAdminRoutes(r, deps.AdminDashboardHandler, combinedAuthMiddleware)
		patient.RegisterAdminRoutes(r, deps.AdminPatientHandler, combinedAuthMiddleware)
		booking.RegisterAdminRoutes(r, deps.AdminBookingHandler, combinedAuthMiddleware)
	})
}
