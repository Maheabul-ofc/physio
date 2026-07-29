package main

import (
	"log"
	"strings"

	"github.com/elvis902/physio-backend/internal/app"
	"github.com/elvis902/physio-backend/internal/config"
	"github.com/elvis902/physio-backend/internal/db"
	"github.com/elvis902/physio-backend/internal/logger"
	auth "github.com/elvis902/physio-backend/internal/modules/auth"
	fileupload "github.com/elvis902/physio-backend/internal/modules/filemedia"
	health "github.com/elvis902/physio-backend/internal/modules/health"
	support "github.com/elvis902/physio-backend/internal/modules/support"
	therapist "github.com/elvis902/physio-backend/internal/modules/therapist"
	booking "github.com/elvis902/physio-backend/internal/modules/booking"
	dashboard "github.com/elvis902/physio-backend/internal/modules/dashboard"
	patient "github.com/elvis902/physio-backend/internal/modules/patient"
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

	// Initialize Repositories
	modularAuthRepo := auth.NewRepository(pool)
	modularTherapistRepo := therapist.NewTherapistRepository(pool)
	modularSupportRepo := support.NewSupportRepository(pool)
	adminPatientRepo := patient.NewAdminRepository(pool)
	adminBookingRepo := booking.NewAdminBookingRepository(pool)
	adminDashboardRepo := dashboard.NewAdminRepository(pool)

	// Initialize OTP Provider (use mock in development, MSG91 in production)
	var otpProvider auth.OTPProvider
	if cfg.App.Env == "production" {
		otpProvider = auth.NewMSG91Provider(cfg.MSG91.AuthKey)
	} else {
		otpProvider = auth.NewMockOTPProvider("123456")
	}

	// Startup check: ensure that mock OTP provider is not wired up in production
	if cfg.App.Env == "production" {
		if _, ok := otpProvider.(*auth.MSG91Provider); !ok {
			log.Fatalf("Fatal: mock OTP provider is not allowed in production environment")
		}
	}

	// Initialize Rate Limiter (noop for now — swap with Redis-backed when ready)
	rateLimiter := auth.NewNoopRateLimiter()

	// Initialize general S3/Local Client Wrapper for unified upload
	var storageClient fileupload.S3Client
	if cfg.Storage.StorageProvider == "S3" {
		var s3err error
		storageClient, s3err = fileupload.NewS3Client(cfg.Storage.AWSRegion, cfg.Storage.AWSBucketName, cfg.Storage.AWSAccessKeyID, cfg.Storage.AWSSecretAccessKey)
		if s3err != nil {
			log.Fatalf("Failed to initialize S3 Storage Client: %v", s3err)
		}
	} else {
		var localErr error
		storageClient, localErr = fileupload.NewLocalClient(cfg.Storage.LocalStorageDir, cfg.Storage.LocalStorageURL)
		if localErr != nil {
			log.Fatalf("Failed to initialize Local Storage Client: %v", localErr)
		}
	}

	// Initialize File Upload Module Components
	fileUploadRepo := fileupload.NewRepository(pool)
	fileUploadService := fileupload.NewService(fileUploadRepo, storageClient, fileupload.ServiceConfig{
		BucketName:           cfg.Storage.AWSBucketName,
		Environment:          cfg.Storage.Environment,
		PresignExpiryMinutes: cfg.Storage.PresignExpiryMinutes,
	})
	fileUploadHandler := fileupload.NewHandler(fileUploadService)

	// Initialize Services
	modularAuthService := auth.NewService(
		modularAuthRepo,
		otpProvider,
		tokenManager,
		rateLimiter,
		cfg.MSG91.OTPTemplateID,
		cfg.MSG91.OTPTemplateID,
		cfg.Auth.RefreshTokenTTL(),
	)
	modularTherapistService := therapist.NewTherapistService(modularTherapistRepo)
	modularSupportService := support.NewSupportService(modularSupportRepo)
	adminPatientService := patient.NewAdminService(adminPatientRepo)
	adminBookingService := booking.NewAdminBookingService(adminBookingRepo)
	adminDashboardService := dashboard.NewAdminService(adminDashboardRepo)

	// Initialize Handlers
	healthHandler := health.NewHealthHandler(pool)
	modularAuthHandler := auth.NewHandler(modularAuthService)
	modularTherapistHandler := therapist.NewTherapistHandler(modularTherapistService)
	modularSupportHandler := support.NewSupportHandler(modularSupportService)
	adminPatientHandler := patient.NewAdminHandler(adminPatientService)
	adminBookingHandler := booking.NewAdminHandler(adminBookingService)
	adminDashboardHandler := dashboard.NewAdminHandler(adminDashboardService)

	// Initialize Router
	r := app.NewRouter(&app.Dependencies{
		HealthHandler:            healthHandler,
		ModularAuthHandler:       modularAuthHandler,
		ModularTherapistHandler:  modularTherapistHandler,
		ModularSupportHandler:    modularSupportHandler,
		AdminPatientHandler:      adminPatientHandler,
		AdminBookingHandler:      adminBookingHandler,
		AdminDashboardHandler:    adminDashboardHandler,
		GeneralFileUploadHandler: fileUploadHandler,
		TokenManager:             tokenManager,
		AllowedOrigins:           strings.Join(cfg.HTTP.AllowedOrigins, ","),
		LocalStorageDir:          cfg.Storage.LocalStorageDir,
	})

	// Start HTTP server with graceful shutdown
	srv := app.New(":"+cfg.HTTP.Port, r)
	srv.Start()
}
