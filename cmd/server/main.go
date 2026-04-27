package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/elvis902/physio-backend/internal/config"
	"github.com/elvis902/physio-backend/internal/handler"
	"github.com/elvis902/physio-backend/internal/infrastructure/database"
	"github.com/elvis902/physio-backend/internal/infrastructure/firebase"
	"github.com/elvis902/physio-backend/internal/repository"
	"github.com/elvis902/physio-backend/internal/router"
	"github.com/elvis902/physio-backend/internal/service"
	"github.com/elvis902/physio-backend/internal/storage"
	"github.com/elvis902/physio-backend/internal/worker"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize database
	pool, err := database.NewPostgresPool(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	// Initialize Firebase (must be before services that use it)
	firebase.InitFirebase("configs/firebase-service-account.json")

	// Initialize repositories
	userRepo := repository.NewUserRepository(pool)
	addressRepo := repository.NewAddressRepository(pool)
	bookingRepo := repository.NewBookingRepository(pool)
	treatmentPlanRepo := repository.NewTreatmentPlanRepository(pool)
	sessionRepo := repository.NewSessionRepository(pool)
	extensionRequestRepo := repository.NewExtensionRequestRepository(pool)
	therapistRepo := repository.NewTherapistRepository(pool)
	grievanceRepo := repository.NewGrievanceRepository(pool)
	documentRepo := repository.NewDocumentRepository(pool)
	patientRepo := repository.NewPatientRepository(pool)

	// Initialize services
	authService := service.NewAuthService(userRepo)
	patientService := service.NewPatientService(userRepo, addressRepo, patientRepo)
	bookingService := service.NewBookingService(pool, bookingRepo, addressRepo)
	matchingService := service.NewMatchingService(pool, bookingRepo, treatmentPlanRepo, sessionRepo)
	therapistService := service.NewTherapistService(therapistRepo)
	treatmentPlanService := service.NewTreatmentPlanService(treatmentPlanRepo, sessionRepo, userRepo, extensionRequestRepo, therapistRepo)
	grievanceService := service.NewGrievanceService(grievanceRepo)
	extensionRequestService := service.NewExtensionRequestService(extensionRequestRepo, treatmentPlanRepo)
	documentService := service.NewDocumentService(documentRepo, therapistRepo, storage.NewLocalStorage())

	userService := service.NewUserService(userRepo)

	// Initialize handlers
	healthHandler := handler.NewHealthHandler(pool)
	authHandler := handler.NewAuthHandler(authService)
	patientHandler := handler.NewPatientHandler(patientService)
	bookingHandler := handler.NewBookingHandler(bookingService)
	treatmentPlanHandler := handler.NewTreatmentPlanHandler(treatmentPlanService)
	therapistHandler := handler.NewTherapistHandler(therapistService)
	grievanceHandler := handler.NewGrievanceHandler(grievanceService)
	extensionRequestHandler := handler.NewExtensionRequestHandler(extensionRequestService)
	documentHandler := handler.NewDocumentHandler(documentService)
	userHandler := handler.NewUserHandler(userService)

	r := router.NewRouter(&router.Dependencies{
		HealthHandler:           healthHandler,
		AuthHandler:             authHandler,
		PatientHandler:          patientHandler,
		BookingHandler:          bookingHandler,
		TreatmentPlanHandler:    treatmentPlanHandler,
		TherapistHandler:        therapistHandler,
		GrievanceHandler:        grievanceHandler,
		ExtensionRequestHandler: extensionRequestHandler,
		DocumentHandler:         documentHandler,
		UserHandler:             userHandler,
		UserRepo:                userRepo,
	})

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	// Start matching worker in background goroutine
	workerCtx, workerCancel := context.WithCancel(context.Background())
	defer workerCancel()
	matchingWorker := worker.NewMatchingWorker(matchingService, 10*time.Second)
	go matchingWorker.Run(workerCtx)

	// Run HTTP server in goroutine
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited properly")
}
