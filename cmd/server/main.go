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
	"github.com/elvis902/physio-backend/internal/infrastructure/database"
	"github.com/elvis902/physio-backend/internal/infrastructure/firebase"
	"github.com/elvis902/physio-backend/internal/logger"
	"github.com/elvis902/physio-backend/internal/router"

	auth "github.com/elvis902/physio-backend/internal/modules/auth"
	booking "github.com/elvis902/physio-backend/internal/modules/booking"
	fileupload "github.com/elvis902/physio-backend/internal/modules/fileupload"
	health "github.com/elvis902/physio-backend/internal/modules/health"
	matching "github.com/elvis902/physio-backend/internal/modules/matching"
	patient "github.com/elvis902/physio-backend/internal/modules/patient"
	session "github.com/elvis902/physio-backend/internal/modules/session"
	support "github.com/elvis902/physio-backend/internal/modules/support"
	therapist "github.com/elvis902/physio-backend/internal/modules/therapist"
	treatment "github.com/elvis902/physio-backend/internal/modules/treatment"
	user "github.com/elvis902/physio-backend/internal/modules/user"
)

func main() {
	// Initialize logger first so that all components can safely log
	logger.Init()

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

	// Initialize Modular Repositories
	modularUserRepo := user.NewUserRepository(pool)
	modularPatientRepo := patient.NewPatientRepository(pool)
	modularAddressRepo := patient.NewAddressRepository(pool)
	modularTherapistRepo := therapist.NewTherapistRepository(pool)
	modularBookingRepo := booking.NewBookingRepository(pool)
	modularMatchingRepo := matching.NewMatchingRepository(pool)
	modularTreatmentRepo := treatment.NewTreatmentRepository(pool)
	modularSessionRepo := session.NewSessionRepository(pool)
	modularSupportRepo := support.NewSupportRepository(pool)
	modularFileUploadRepo := fileupload.NewDocumentRepository(pool)

	// Initialize general S3/Local Client Wrapper for CMGC unified upload
	var storageClient fileupload.S3Client
	if cfg.StorageProvider == "S3" {
		var s3err error
		storageClient, s3err = fileupload.NewS3Client(cfg.AWSRegion, cfg.AWSBucketName, cfg.AWSAccessKeyID, cfg.AWSSecretAccessKey)
		if s3err != nil {
			log.Fatalf("Failed to initialize S3 Storage Client: %v", s3err)
		}
	} else {
		var localErr error
		storageClient, localErr = fileupload.NewLocalClient(cfg.LocalStorageDir, cfg.LocalStorageURL)
		if localErr != nil {
			log.Fatalf("Failed to initialize Local Storage Client: %v", localErr)
		}
	}

	// Initialize File Upload Module Components
	fileUploadRepo := fileupload.NewRepository(pool)
	fileUploadService := fileupload.NewService(fileUploadRepo, storageClient, fileupload.ServiceConfig{
		BucketName:           cfg.AWSBucketName,
		Environment:          cfg.Environment,
		PresignExpiryMinutes: cfg.PresignExpiryMinutes,
		RetentionDays:        cfg.RetentionDays,
	})
	fileUploadHandler := fileupload.NewHandler(fileUploadService)

	// Initialize Modular Services
	modularAuthService := auth.NewAuthService(modularUserRepo)
	modularUserService := user.NewUserService(modularUserRepo)
	modularPatientService := patient.NewPatientService(modularPatientRepo, modularAddressRepo)
	modularTherapistService := therapist.NewTherapistService(modularTherapistRepo)
	modularBookingService := booking.NewBookingService(pool, modularBookingRepo, modularAddressRepo)
	modularMatchingService := matching.NewMatchingService(pool, modularMatchingRepo, modularBookingRepo, modularTreatmentRepo, modularSessionRepo)
	modularSessionService := session.NewSessionService(modularSessionRepo)
	modularTreatmentService := treatment.NewTreatmentService(modularTreatmentRepo, modularSessionRepo, modularUserRepo)
	modularSupportService := support.NewSupportService(modularSupportRepo)
	modularFileUploadService := fileupload.NewDocumentService(modularFileUploadRepo, modularTherapistRepo)

	// Initialize Modular Handlers
	healthHandler := health.NewHealthHandler(pool)
	modularAuthHandler := auth.NewAuthHandler(modularAuthService)
	modularUserHandler := user.NewUserHandler(modularUserService)
	modularPatientHandler := patient.NewPatientHandler(modularPatientService)
	modularTherapistHandler := therapist.NewTherapistHandler(modularTherapistService)
	modularBookingHandler := booking.NewBookingHandler(modularBookingService)
	modularTreatmentHandler := treatment.NewTreatmentHandler(modularTreatmentService)
	modularSessionHandler := session.NewSessionHandler(modularSessionService)
	modularSupportHandler := support.NewSupportHandler(modularSupportService)
	modularFileUploadHandler := fileupload.NewDocumentHandler(modularFileUploadService)

	// Initialize Router
	r := router.NewRouter(&router.Dependencies{
		HealthHandler:            healthHandler,
		ModularAuthHandler:       modularAuthHandler,
		ModularUserHandler:       modularUserHandler,
		ModularPatientHandler:    modularPatientHandler,
		ModularTherapistHandler:  modularTherapistHandler,
		ModularBookingHandler:    modularBookingHandler,
		ModularTreatmentHandler:  modularTreatmentHandler,
		ModularSessionHandler:    modularSessionHandler,
		ModularSupportHandler:    modularSupportHandler,
		FileUploadHandler:        modularFileUploadHandler,
		GeneralFileUploadHandler: fileUploadHandler,
		UserRepo:                 modularUserRepo,
		AllowedOrigins:           cfg.AllowedOrigins,
		LocalStorageDir:          cfg.LocalStorageDir,
	})

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	// Start matching worker in background goroutine
	workerCtx, workerCancel := context.WithCancel(context.Background())
	defer workerCancel()

	modularMatchingWorker := matching.NewMatchingWorker(modularMatchingService, 10*time.Second)
	go modularMatchingWorker.Run(workerCtx)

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
