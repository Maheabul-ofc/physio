package main

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/elvis902/physio-backend/internal/app"
	"github.com/elvis902/physio-backend/internal/config"
	"github.com/elvis902/physio-backend/internal/db"

	auth "github.com/elvis902/physio-backend/internal/modules/auth"
	booking "github.com/elvis902/physio-backend/internal/modules/booking"
	fileupload "github.com/elvis902/physio-backend/internal/modules/filemedia"
	health "github.com/elvis902/physio-backend/internal/modules/health"
	matching "github.com/elvis902/physio-backend/internal/modules/matching"
	patient "github.com/elvis902/physio-backend/internal/modules/patient"
	patient "github.com/elvis902/physio-backend/internal/modules/patient"
	session "github.com/elvis902/physio-backend/internal/modules/session"
	support "github.com/elvis902/physio-backend/internal/modules/support"
	therapist "github.com/elvis902/physio-backend/internal/modules/therapist"
	treatment "github.com/elvis902/physio-backend/internal/modules/treatment"
	user "github.com/elvis902/physio-backend/internal/modules/user"
	therapist "github.com/elvis902/physio-backend/internal/modules/therapist"
	treatment "github.com/elvis902/physio-backend/internal/modules/treatment"
	user "github.com/elvis902/physio-backend/internal/modules/user"
)

func main() {
	// Initialize logger first so that all components can safely log
	logger.Init()

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	log.Println("starting server on port", cfg.HTTP.Port)

	// Initialize database
	pool, err := db.NewPostgresPool(cfg.Database.URL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	// Initialize Auth infrastructure
	tokenManager := auth.NewTokenManager(cfg.Auth.JWTSecret, cfg.Auth.AccessTokenTTLMinutes)

	// Initialize Modular Repositories
	modularAuthRepo := auth.NewRepository(pool)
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

	// Initialize OTP Provider (use mock in development, MSG91 in production)
	var otpProvider auth.OTPProvider
	if cfg.App.Env == "production" {
		otpProvider = auth.NewMSG91Provider(cfg.MSG91.AuthKey)
	} else {
		otpProvider = auth.NewMockOTPProvider("123456")
	}

	// Initialize Rate Limiter (noop for now — swap with Redis-backed when ready)
	rateLimiter := auth.NewNoopRateLimiter()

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
	modularAuthService := auth.NewService(
		modularAuthRepo,
		otpProvider,
		tokenManager,
		rateLimiter,
		cfg.MSG91.OTPTemplateID,
		cfg.MSG91.OTPTemplateID,
		cfg.Auth.RefreshTokenTTL(),
	)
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
	modularAuthHandler := auth.NewHandler(modularAuthService)
	modularUserHandler := user.NewUserHandler(modularUserService)
	modularPatientHandler := patient.NewPatientHandler(modularPatientService)
	modularTherapistHandler := therapist.NewTherapistHandler(modularTherapistService)
	modularBookingHandler := booking.NewBookingHandler(modularBookingService)
	modularTreatmentHandler := treatment.NewTreatmentHandler(modularTreatmentService)
	modularSessionHandler := session.NewSessionHandler(modularSessionService)
	modularSupportHandler := support.NewSupportHandler(modularSupportService)
	modularFileUploadHandler := fileupload.NewDocumentHandler(modularFileUploadService)

	// Initialize Router
	r := app.NewRouter(&app.Dependencies{
		HealthHandler:           healthHandler,
		ModularAuthHandler:      modularAuthHandler,
		ModularUserHandler:      modularUserHandler,
		ModularPatientHandler:   modularPatientHandler,
		ModularTherapistHandler: modularTherapistHandler,
		ModularBookingHandler:   modularBookingHandler,
		ModularTreatmentHandler: modularTreatmentHandler,
		ModularSessionHandler:   modularSessionHandler,
		ModularSupportHandler:   modularSupportHandler,
		FileUploadHandler:       modularFileUploadHandler,
		GeneralFileUploadHandler: fileUploadHandler,
		UserRepo:                 modularUserRepo,
		TokenManager:            tokenManager,
		AllowedOrigins:          strings.Join(cfg.HTTP.AllowedOrigins, ","),
	})

	// Start matching worker in background goroutine
	workerCtx, workerCancel := context.WithCancel(context.Background())
	defer workerCancel()

	modularMatchingWorker := matching.NewMatchingWorker(modularMatchingService, 10*time.Second)
	go modularMatchingWorker.Run(workerCtx)

	// Start HTTP server with graceful shutdown
	srv := app.New(":"+cfg.HTTP.Port, r)
	srv.Start()
}
