package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	App      AppConfig
	HTTP     HTTPConfig
	Database DatabaseConfig
	Auth     AuthConfig
	OTP      OTPConfig
	MSG91    MSG91Config
	Storage  StorageConfig
}

type AppConfig struct {
	Name string
	Env  string
}

type HTTPConfig struct {
	Port           string
	AllowedOrigins []string
}

type DatabaseConfig struct {
	URL string
}

type AuthConfig struct {
	JWTSecret              string
	AccessTokenTTLMinutes int
	RefreshTokenTTLDays   int
}

type OTPConfig struct {
	Length                int
	TTLMinutes            int
	MaxAttempts           int
	ResendCooldownSeconds int
}

type MSG91Config struct {
	AuthKey       string
	OTPTemplateID string
}

type StorageConfig struct {
	UseLocalStorage bool
	LocalStoragePath string

	S3Region          string
	S3Bucket          string
	S3AccessKeyID     string
	S3SecretAccessKey string

	AWSBucketName        string
	AWSRegion            string
	AWSAccessKeyID       string
	AWSSecretAccessKey   string
	StorageProvider      string // "S3" or "LOCAL"
	LocalStorageDir      string
	LocalStorageURL      string // e.g. "http://localhost:8080"
	PresignExpiryMinutes int
	RetentionDays        int
	Environment          string
}

func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading from system environment")
	}

	cfg := &Config{
		App: AppConfig{
			Name: getEnv("APP_NAME", "home-visit-physio-backend"),
			Env:  getEnv("APP_ENV", "development"),
		},
		HTTP: HTTPConfig{
			Port:           getEnv("PORT", "8080"),
			AllowedOrigins: splitCSV(getEnv("ALLOWED_ORIGINS", "http://localhost:3000")),
		},
		Database: DatabaseConfig{
			URL: os.Getenv("DATABASE_URL"),
		},
		Auth: AuthConfig{
			JWTSecret:              os.Getenv("JWT_SECRET"),
			AccessTokenTTLMinutes: getEnvAsInt("JWT_ACCESS_TOKEN_TTL_MINUTES", 15),
			RefreshTokenTTLDays:   getEnvAsInt("JWT_REFRESH_TOKEN_TTL_DAYS", 7),
		},
		OTP: OTPConfig{
			Length:                getEnvAsInt("OTP_LENGTH", 6),
			TTLMinutes:            getEnvAsInt("OTP_TTL_MINUTES", 5),
			MaxAttempts:           getEnvAsInt("OTP_MAX_ATTEMPTS", 5),
			ResendCooldownSeconds: getEnvAsInt("OTP_RESEND_COOLDOWN_SECONDS", 60),
		},
		MSG91: MSG91Config{
			AuthKey:       os.Getenv("MSG91_AUTH_KEY"),
			OTPTemplateID: os.Getenv("MSG91_OTP_TEMPLATE_ID"),
		},
		Storage: StorageConfig{
			UseLocalStorage:  getEnvAsBool("USE_LOCAL_STORAGE", true),
			LocalStoragePath: getEnv("LOCAL_STORAGE_PATH", "./uploads"),

			S3Region:          os.Getenv("AWS_S3_REGION"),
			S3Bucket:          os.Getenv("AWS_S3_BUCKET"),
			S3AccessKeyID:     os.Getenv("AWS_ACCESS_KEY_ID"),
			S3SecretAccessKey: os.Getenv("AWS_SECRET_ACCESS_KEY"),

			AWSBucketName:        getEnv("AWS_BUCKET_NAME", ""),
			AWSRegion:            getEnv("AWS_REGION", "ap-south-1"),
			AWSAccessKeyID:       getEnv("AWS_ACCESS_KEY_ID", ""),
			AWSSecretAccessKey:   getEnv("AWS_SECRET_ACCESS_KEY", ""),
			StorageProvider:      getEnv("STORAGE_PROVIDER", "LOCAL"),
			LocalStorageDir:      getEnv("LOCAL_STORAGE_PATH", "./uploads"),
			LocalStorageURL:      getEnv("LOCAL_STORAGE_URL", "http://localhost:8080"),
			PresignExpiryMinutes: getEnvAsInt("PRESIGN_EXPIRY_MINUTES", 15),
			RetentionDays:        getEnvAsInt("RETENTION_DAYS", 30),
			Environment:          getEnv("APP_ENV", "development"),
		},
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.Database.URL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}

	if c.Auth.JWTSecret == "" {
		return fmt.Errorf("JWT_SECRET is required")
	}

	if c.Auth.AccessTokenTTLMinutes <= 0 {
		return fmt.Errorf("JWT_ACCESS_TOKEN_TTL_MINUTES must be greater than 0")
	}

	if c.Auth.RefreshTokenTTLDays <= 0 {
		return fmt.Errorf("JWT_REFRESH_TOKEN_TTL_DAYS must be greater than 0")
	}

	if c.OTP.Length <= 0 {
		return fmt.Errorf("OTP_LENGTH must be greater than 0")
	}

	if c.OTP.TTLMinutes <= 0 {
		return fmt.Errorf("OTP_TTL_MINUTES must be greater than 0")
	}

	if c.OTP.MaxAttempts <= 0 {
		return fmt.Errorf("OTP_MAX_ATTEMPTS must be greater than 0")
	}

	if c.Storage.UseLocalStorage && c.Storage.LocalStoragePath == "" {
		return fmt.Errorf("LOCAL_STORAGE_PATH is required when USE_LOCAL_STORAGE=true")
	}

	if !c.Storage.UseLocalStorage {
		if c.Storage.S3Region == "" {
			return fmt.Errorf("AWS_S3_REGION is required when USE_LOCAL_STORAGE=false")
		}
		if c.Storage.S3Bucket == "" {
			return fmt.Errorf("AWS_S3_BUCKET is required when USE_LOCAL_STORAGE=false")
		}
		if c.Storage.S3AccessKeyID == "" {
			return fmt.Errorf("AWS_ACCESS_KEY_ID is required when USE_LOCAL_STORAGE=false")
		}
		if c.Storage.S3SecretAccessKey == "" {
			return fmt.Errorf("AWS_SECRET_ACCESS_KEY is required when USE_LOCAL_STORAGE=false")
		}
	}

	if c.App.Env == "production" {
		if c.MSG91.AuthKey == "" {
			return fmt.Errorf("MSG91_AUTH_KEY is required in production")
		}
		if c.MSG91.OTPTemplateID == "" {
			return fmt.Errorf("MSG91_OTP_TEMPLATE_ID is required in production")
		}
	}

	return nil
}

func (c AuthConfig) AccessTokenTTL() time.Duration {
	return time.Duration(c.AccessTokenTTLMinutes) * time.Minute
}

func (c AuthConfig) RefreshTokenTTL() time.Duration {
	return time.Duration(c.RefreshTokenTTLDays) * 24 * time.Hour
}

func (c OTPConfig) TTL() time.Duration {
	return time.Duration(c.TTLMinutes) * time.Minute
}

func (c OTPConfig) ResendCooldown() time.Duration {
	return time.Duration(c.ResendCooldownSeconds) * time.Second
}

func getEnv(key string, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func getEnvAsInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	intValue, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}

	return intValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	boolValue, err := strconv.ParseBool(value)
	if err != nil {
		return defaultValue
	}

	return boolValue
}

func splitCSV(value string) []string {
	if value == "" {
		return []string{}
	}

	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))

	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}

	return result
}