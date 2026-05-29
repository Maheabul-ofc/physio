package router

import (
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	auth "github.com/elvis902/physio-backend/internal/modules/auth"
	commonmiddleware "github.com/elvis902/physio-backend/internal/common/middleware"
	fileupload "github.com/elvis902/physio-backend/internal/modules/fileupload"
	health "github.com/elvis902/physio-backend/internal/modules/health"
	user "github.com/elvis902/physio-backend/internal/modules/user"
	patient "github.com/elvis902/physio-backend/internal/modules/patient"
	therapist "github.com/elvis902/physio-backend/internal/modules/therapist"
	booking "github.com/elvis902/physio-backend/internal/modules/booking"
	treatment "github.com/elvis902/physio-backend/internal/modules/treatment"
	session "github.com/elvis902/physio-backend/internal/modules/session"
	support "github.com/elvis902/physio-backend/internal/modules/support"
)

// Dependencies holds all handlers and shared dependencies for the router.
// Add new handlers here as the app grows — no function signature changes needed.
type Dependencies struct {
	HealthHandler           *health.HealthHandler
	ModularAuthHandler      *auth.AuthHandler
	FileUploadHandler       *fileupload.DocumentHandler
	ModularUserHandler      *user.UserHandler
	ModularPatientHandler   *patient.PatientHandler
	ModularTherapistHandler *therapist.TherapistHandler
	ModularBookingHandler   *booking.BookingHandler
	ModularTreatmentHandler *treatment.TreatmentHandler
	ModularSessionHandler   *session.SessionHandler
	ModularSupportHandler   *support.SupportHandler
	UserRepo                user.UserRepository
	AllowedOrigins          string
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
	r.Route("/v1", func(r chi.Router) {
		authMiddleware := user.AuthMiddleware(deps.UserRepo)

		// Modular Module Routes
		auth.RegisterRoutes(r, deps.ModularAuthHandler)
		user.RegisterRoutes(r, deps.ModularUserHandler, authMiddleware)
		patient.RegisterRoutes(r, deps.ModularPatientHandler, authMiddleware)
		therapist.RegisterRoutes(r, deps.ModularTherapistHandler, authMiddleware)
		booking.RegisterRoutes(r, deps.ModularBookingHandler, authMiddleware)
		treatment.RegisterRoutes(r, deps.ModularTreatmentHandler, authMiddleware)
		session.RegisterRoutes(r, deps.ModularSessionHandler, authMiddleware)
		support.RegisterRoutes(r, deps.ModularSupportHandler, authMiddleware)
		fileupload.RegisterRoutes(r, deps.FileUploadHandler, authMiddleware)
	})
}
