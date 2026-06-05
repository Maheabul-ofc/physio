package app

import (
	"net/http"

	commonmiddleware "github.com/elvis902/physio-backend/internal/common/middleware"
	auth "github.com/elvis902/physio-backend/internal/modules/auth"
	booking "github.com/elvis902/physio-backend/internal/modules/booking"
	fileupload "github.com/elvis902/physio-backend/internal/modules/filemedia"
	health "github.com/elvis902/physio-backend/internal/modules/health"
	patient "github.com/elvis902/physio-backend/internal/modules/patient"
	session "github.com/elvis902/physio-backend/internal/modules/session"
	support "github.com/elvis902/physio-backend/internal/modules/support"
	therapist "github.com/elvis902/physio-backend/internal/modules/therapist"
	treatment "github.com/elvis902/physio-backend/internal/modules/treatment"
	user "github.com/elvis902/physio-backend/internal/modules/user"
	"github.com/go-chi/chi/v5"
)

// Dependencies holds all handlers and shared dependencies for the router.
// Add new handlers here as the app grows — no function signature changes needed.
type Dependencies struct {
	HealthHandler           *health.HealthHandler
	ModularAuthHandler      *auth.Handler
	FileUploadHandler       *fileupload.DocumentHandler
	GeneralFileUploadHandler *fileupload.Handler
	ModularUserHandler      *user.UserHandler
	ModularPatientHandler   *patient.PatientHandler
	ModularTherapistHandler *therapist.TherapistHandler
	ModularBookingHandler   *booking.BookingHandler
	ModularTreatmentHandler *treatment.TreatmentHandler
	ModularSessionHandler   *session.SessionHandler
	ModularSupportHandler   *support.SupportHandler
	UserRepo                user.UserRepository
	TokenManager            *auth.TokenManager
	AllowedOrigins          string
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
	r.Route("/v1", func(r chi.Router) {
		authMiddleware := auth.AuthMiddleware(deps.TokenManager)
		userMiddleware := user.InjectUser(deps.UserRepo)

		// Combined authentication and DB user context injection middleware
		combinedAuthMiddleware := func(next http.Handler) http.Handler {
			return authMiddleware(userMiddleware(next))
		}

		// Auth module routes
		auth.RegisterRoutes(r, deps.ModularAuthHandler, authMiddleware)

		// Modular Module Routes
		user.RegisterRoutes(r, deps.ModularUserHandler, combinedAuthMiddleware)
		patient.RegisterRoutes(r, deps.ModularPatientHandler, combinedAuthMiddleware)
		therapist.RegisterRoutes(r, deps.ModularTherapistHandler, combinedAuthMiddleware)
		booking.RegisterRoutes(r, deps.ModularBookingHandler, combinedAuthMiddleware)
		treatment.RegisterRoutes(r, deps.ModularTreatmentHandler, combinedAuthMiddleware)
		session.RegisterRoutes(r, deps.ModularSessionHandler, combinedAuthMiddleware)
		support.RegisterRoutes(r, deps.ModularSupportHandler, combinedAuthMiddleware)

		// Unified and specialized document file upload module routes
		fileupload.RegisterRoutes(
			r,
			deps.GeneralFileUploadHandler,
			deps.FileUploadHandler,
			combinedAuthMiddleware,
			deps.LocalStorageDir,
		)
	})
}
