package router

import (
	"strings"
	"time"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/handler"
	"github.com/elvis902/physio-backend/internal/middleware"
	"github.com/elvis902/physio-backend/internal/repository"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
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

func NewRouter(deps *Dependencies) *gin.Engine {
	r := gin.Default()

	// Parse allowed origins from comma-separated string
	origins := []string{"http://localhost:3000"} // safe default for local dev
	if deps.AllowedOrigins != "" {
		origins = strings.Split(deps.AllowedOrigins, ",")
	}

	// CORS — required for admin web portal (browser-based)
	// Mobile apps (patient, therapist) are unaffected by CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     origins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true, // required for cookies to work cross-origin
		MaxAge:           12 * time.Hour,
	}))

	RegisterRoutes(r, deps)
	return r
}

func RegisterRoutes(r *gin.Engine, deps *Dependencies) {
	// Health check (public)
	r.GET("/health", deps.HealthHandler.Check)

	// Public auth endpoints — no middleware
	authRoutes := r.Group("/api/auth")
	{
		authRoutes.POST("/patient/session", deps.AuthHandler.PatientSession)
		authRoutes.POST("/therapist/session", deps.AuthHandler.TherapistSession)
		authRoutes.POST("/admin/session", deps.AuthHandler.AdminSession)
		authRoutes.POST("/logout", deps.AuthHandler.Logout) // works for all roles
	}

	auth := middleware.AuthMiddleware(deps.UserRepo)

	// Patient routes
	patientGroup := r.Group("/api/patient")
	patientGroup.Use(auth, middleware.RequireRole(domain.RolePatient))
	{
		patientGroup.GET("/me", deps.PatientHandler.Me)
		patientGroup.PUT("/profile", deps.PatientHandler.UpdateProfile)
		patientGroup.GET("/saved-addresses", deps.PatientHandler.GetSavedAddresses)
		patientGroup.GET("/booking-requests", deps.BookingHandler.ListBookingRequests)
		patientGroup.POST("/booking-requests", deps.BookingHandler.CreateBookingRequest)
		patientGroup.GET("/booking-requests/:id", deps.BookingHandler.GetBooking)
		patientGroup.GET("/treatment-plans/:id", deps.TreatmentPlanHandler.GetTreatmentPlan)
		patientGroup.POST("/treatment-plans/:id/pause", deps.TreatmentPlanHandler.PauseTreatmentPlan)
		patientGroup.POST("/treatment-plans/:id/resume", deps.TreatmentPlanHandler.ResumeTreatmentPlan)
		patientGroup.POST("/treatment-plans/:id/cancel", deps.TreatmentPlanHandler.CancelTreatmentPlan)
		patientGroup.POST("/treatment-plans/:id/extension-request", deps.TreatmentPlanHandler.CreateExtensionRequest)
	}

	// Therapist routes
	therapistGroup := r.Group("/api/therapist")
	therapistGroup.Use(auth, middleware.RequireRole(domain.RoleTherapist))
	{
		therapistGroup.GET("/me", func(c *gin.Context) {
			user := c.MustGet(middleware.UserContextKey).(*domain.User)
			c.JSON(200, gin.H{"id": user.ID, "role": user.Role, "phone": user.Phone})
		})
		therapistGroup.GET("/me/balance", deps.TherapistHandler.GetBalance)
		therapistGroup.GET("/treatment-plans/stats", deps.TreatmentPlanHandler.GetStats)
		therapistGroup.POST("/extension-requests/:id/respond", deps.ExtensionRequestHandler.RespondToRequest)
		therapistGroup.GET("/treatment-plans/active", deps.TreatmentPlanHandler.GetActivePlans)
		therapistGroup.GET("/grievances", deps.GrievanceHandler.List)
		therapistGroup.POST("/grievances", deps.GrievanceHandler.Create)
		therapistGroup.POST("/documents", deps.DocumentHandler.Upload)
	}

	// Admin routes
	adminGroup := r.Group("/api/admin")
	adminGroup.Use(auth, middleware.RequireRole(domain.RoleAdmin))
	{
		adminGroup.GET("/me", func(c *gin.Context) {
			user := c.MustGet(middleware.UserContextKey).(*domain.User)
			c.JSON(200, gin.H{"id": user.ID, "role": user.Role, "email": user.Email})
		})
	}

	// Some more routers
}
