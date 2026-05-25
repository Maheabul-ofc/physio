package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                 string
	DatabaseURL          string
	AllowedOrigins       string // comma-separated list, e.g. "http://localhost:3000,https://admin.yourapp.com"
	AWSBucketName        string
	AWSRegion            string
	AWSAccessKeyID       string
	AWSSecretAccessKey   string
	StorageProvider      string // "S3" or "LOCAL"
	LocalStorageDir      string
	LocalStorageURL      string // e.g. "http://localhost:8080"
	PresignExpiryMinutes int
	RetentionDays        int
	Environment          string // "development", "staging", "production"
}

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	storageProvider := os.Getenv("STORAGE_PROVIDER")
	if storageProvider == "" {
		storageProvider = "LOCAL"
	}

	localStorageDir := os.Getenv("LOCAL_STORAGE_DIR")
	if localStorageDir == "" {
		localStorageDir = "uploads"
	}

	localStorageURL := os.Getenv("LOCAL_STORAGE_URL")
	if localStorageURL == "" {
		localStorageURL = "http://localhost:" + port
	}

	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}

	return &Config{
		Port:                 port,
		DatabaseURL:          os.Getenv("DATABASE_URL"),
		AllowedOrigins:       os.Getenv("ALLOWED_ORIGINS"),
		AWSBucketName:        os.Getenv("AWS_BUCKET_NAME"),
		AWSRegion:            os.Getenv("AWS_REGION"),
		AWSAccessKeyID:       os.Getenv("AWS_ACCESS_KEY_ID"),
		AWSSecretAccessKey:   os.Getenv("AWS_SECRET_ACCESS_KEY"),
		StorageProvider:      storageProvider,
		LocalStorageDir:      localStorageDir,
		LocalStorageURL:      localStorageURL,
		PresignExpiryMinutes: 5,
		RetentionDays:        30,
		Environment:          env,
	}
}
