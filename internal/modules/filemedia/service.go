// Package fileupload — business logic for general file upload operations.
package fileupload

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ─── General-Purpose File Upload Service ─────────────────────────────────────

// Service defines the contract for the file upload module.
type Service interface {
	// Upload validates, stores, and records a new file upload.
	Upload(ctx context.Context, userID, role string, file multipart.File, header *multipart.FileHeader, category string) (*FileMetadataResponse, error)

	// GetMetadata returns metadata for a single file (access-controlled).
	GetMetadata(ctx context.Context, userID, role, fileID string) (*FileMetadataResponse, error)

	// GenerateDownloadURL creates a pre-signed S3 URL (access-controlled).
	GenerateDownloadURL(ctx context.Context, userID, role, fileID string) (*DownloadURLResponse, error)

	// Replace marks the old file as 'deleted' and uploads a new one in its place.
	Replace(ctx context.Context, userID, role, fileID string, file multipart.File, header *multipart.FileHeader) (*FileMetadataResponse, error)

	// SoftDelete marks a file as 'deleted' (access-controlled).
	SoftDelete(ctx context.Context, userID, role, fileID string) error
}

// ServiceConfig holds configurable parameters for the service.
type ServiceConfig struct {
	BucketName           string
	Environment          string // "prod", "staging", "development"
	PresignExpiryMinutes int
}

type service struct {
	repo Repository
	s3   S3Client
	cfg  ServiceConfig
}

// NewService creates a file upload Service.
func NewService(repo Repository, s3 S3Client, cfg ServiceConfig) Service {
	return &service{repo: repo, s3: s3, cfg: cfg}
}

func (s *service) Upload(
	ctx context.Context,
	userID, role string,
	file multipart.File,
	header *multipart.FileHeader,
	category string,
) (*FileMetadataResponse, error) {

	log.Printf("[fileupload] upload initiated: userID=%s, category=%s, fileName=%s",
		userID, category, header.Filename,
	)

	// Validate category
	cat := FileCategory(category)
	if !ValidFileCategories[cat] {
		return nil, fmt.Errorf("%w: %s", ErrInvalidCategory, category)
	}

	// Validate role-category permissions
	if err := s.checkUploadPermission(role, cat); err != nil {
		log.Printf("[fileupload] upload permission denied: userID=%s, role=%s, category=%s",
			userID, role, category,
		)
		return nil, err
	}

	// Detect MIME type from file content (first 512 bytes)
	mimeType, err := detectMIMEType(file, header)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUploadFailed, err)
	}

	// Validate file type + size
	if err := ValidateFile(cat, mimeType, header.Size); err != nil {
		return nil, err
	}

	// Generate storage identifiers
	fileID := uuid.New().String()
	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext == "" {
		ext = mimeToExtension(mimeType)
	}
	storedName := fileID + ext
	// Build S3 object key: env/category-folder/userID/filename
	objectKey := buildObjectKey(s.cfg.Environment, cat, userID, storedName)

	// Reset file reader position after MIME detection
	if seeker, ok := file.(io.Seeker); ok {
		if _, err := seeker.Seek(0, io.SeekStart); err != nil {
			return nil, fmt.Errorf("%w: cannot reset file reader", ErrUploadFailed)
		}
	}

	// Compute SHA-256 checksum while reading the file
	hasher := sha256.New()
	tee := io.TeeReader(file, hasher)

	// Upload to S3 / local storage
	if err := s.s3.Upload(ctx, objectKey, tee, header.Size, mimeType); err != nil {
		log.Printf("[fileupload] upload failed: userID=%s, fileID=%s, error=%v",
			userID, fileID, err,
		)
		return nil, fmt.Errorf("%w: %v", ErrUploadFailed, err)
	}

	checksum := fmt.Sprintf("%x", hasher.Sum(nil))

	// Build DB record — columns match uploaded_files exactly
	record := UploadedFile{
		ID:               fileID,
		UploadedByUserID: userID,
		OwnerUserID:      userID,
		FileCategory:     category,
		StorageProvider:  s.s3.ProviderName(),
		BucketName:       s.cfg.BucketName,
		ObjectKey:        objectKey,
		OriginalFilename: header.Filename,
		MimeType:         mimeType,
		SizeBytes:        header.Size,
		Checksum:         &checksum,
		AccessScope:      string(AccessScopePrivate),
		Status:           string(FileStatusUploaded),
	}

	if err := s.repo.Create(ctx, record); err != nil {
		log.Printf("[fileupload] DB insert failed: userID=%s, fileID=%s, error=%v",
			userID, fileID, err,
		)
		return nil, fmt.Errorf("%w: %v", ErrUploadFailed, err)
	}

	log.Printf("[fileupload] upload success: userID=%s, fileID=%s, sizeBytes=%d",
		userID, fileID, header.Size,
	)

	// Re-read from DB to get server-generated timestamps
	saved, err := s.repo.GetByID(ctx, fileID)
	if err != nil {
		return nil, err
	}

	return toFileMetadataResponse(saved), nil
}

func (s *service) GetMetadata(ctx context.Context, userID, role, fileID string) (*FileMetadataResponse, error) {
	f, err := s.repo.GetByID(ctx, fileID)
	if err != nil {
		return nil, err
	}

	if err := s.checkReadPermission(userID, role, f); err != nil {
		log.Printf("[fileupload] metadata access denied: userID=%s, fileID=%s",
			userID, fileID,
		)
		return nil, err
	}

	return toFileMetadataResponse(f), nil
}

func (s *service) GenerateDownloadURL(ctx context.Context, userID, role, fileID string) (*DownloadURLResponse, error) {
	f, err := s.repo.GetByID(ctx, fileID)
	if err != nil {
		return nil, err
	}

	if err := s.checkReadPermission(userID, role, f); err != nil {
		log.Printf("[fileupload] download access denied: userID=%s, fileID=%s",
			userID, fileID,
		)
		return nil, err
	}

	expiry := time.Duration(s.cfg.PresignExpiryMinutes) * time.Minute
	url, err := s.s3.PresignDownload(ctx, f.ObjectKey, expiry)
	if err != nil {
		return nil, fmt.Errorf("fileSvc.GenerateDownloadURL: %w", err)
	}

	log.Printf("[fileupload] download URL generated: userID=%s, fileID=%s",
		userID, fileID,
	)

	return &DownloadURLResponse{
		URL:       url,
		ExpiresAt: time.Now().UTC().Add(expiry).Format(time.RFC3339),
	}, nil
}

func (s *service) Replace(
	ctx context.Context,
	userID, role, fileID string,
	file multipart.File,
	header *multipart.FileHeader,
) (*FileMetadataResponse, error) {

	// Fetch existing file
	existing, err := s.repo.GetByID(ctx, fileID)
	if err != nil {
		return nil, err
	}

	// Only the owner or an admin can replace
	if err := s.checkWritePermission(userID, role, existing); err != nil {
		return nil, err
	}

	// Mark old file as deleted
	if err := s.repo.UpdateStatus(ctx, fileID, FileStatusDeleted); err != nil {
		return nil, fmt.Errorf("fileSvc.Replace: mark old: %w", err)
	}

	log.Printf("[fileupload] file marked deleted for replacement: userID=%s, oldFileID=%s",
		userID, fileID,
	)

	// Upload new file with the same category
	return s.Upload(ctx, userID, role, file, header, existing.FileCategory)
}

func (s *service) SoftDelete(ctx context.Context, userID, role, fileID string) error {
	f, err := s.repo.GetByID(ctx, fileID)
	if err != nil {
		return err
	}

	if err := s.checkWritePermission(userID, role, f); err != nil {
		log.Printf("[fileupload] delete permission denied: userID=%s, fileID=%s",
			userID, fileID,
		)
		return err
	}

	if err := s.repo.UpdateStatus(ctx, fileID, FileStatusDeleted); err != nil {
		return fmt.Errorf("fileSvc.SoftDelete: %w", err)
	}

	log.Printf("[fileupload] file soft-deleted: userID=%s, fileID=%s",
		userID, fileID,
	)
	return nil
}

// ─── Access Control Helpers ──────────────────────────────────────────────────

func (s *service) checkUploadPermission(role string, category FileCategory) error {
	switch role {
	case "PATIENT":
		allowed := map[FileCategory]bool{
			FileCategoryProfileImage:         true,
			FileCategoryPatientMedicalReport: true,
			FileCategoryPrescription:         true,
		}
		if !allowed[category] {
			return fmt.Errorf("%w: patients cannot upload %s", ErrPermissionDenied, category)
		}

	case "THERAPIST":
		allowed := map[FileCategory]bool{
			FileCategoryProfileImage:                  true,
			FileCategoryTherapistVerificationDocument: true,
			FileCategorySessionDocument:               true,
		}
		if !allowed[category] {
			return fmt.Errorf("%w: therapists cannot upload %s", ErrPermissionDenied, category)
		}

	case "ADMIN":
		// Admins can upload any category
		return nil

	default:
		return fmt.Errorf("%w: unknown role %s", ErrPermissionDenied, role)
	}

	return nil
}

func (s *service) checkReadPermission(userID, role string, f *UploadedFile) error {
	// Admins and super-admins can access all files
	if role == "ADMIN" || role == "SUPER_ADMIN" {
		return nil
	}

	// Owners can access their own files
	if f.OwnerUserID == userID || f.UploadedByUserID == userID {
		return nil
	}

	// Therapists cannot access patient medical records/prescriptions
	if role == "THERAPIST" && (f.FileCategory == string(FileCategoryPatientMedicalReport) || f.FileCategory == string(FileCategoryPrescription)) {
		return fmt.Errorf("%w: therapists cannot access patient medical records", ErrPermissionDenied)
	}

	return fmt.Errorf("%w: you do not have access to this file", ErrPermissionDenied)
}

func (s *service) checkWritePermission(userID, role string, f *UploadedFile) error {
	// Admins and super-admins can modify any file
	if role == "ADMIN" || role == "SUPER_ADMIN" {
		return nil
	}

	// Only the owner can modify their own file
	if f.OwnerUserID == userID || f.UploadedByUserID == userID {
		return nil
	}

	return fmt.Errorf("%w: you do not have permission to modify this file", ErrPermissionDenied)
}

// ─── Utility Helpers ─────────────────────────────────────────────────────────

// buildObjectKey constructs the S3/local object key path.
// Format: env/category-folder/userID/filename
func buildObjectKey(env string, category FileCategory, userID, storedName string) string {
	var folder string
	switch category {
	case FileCategoryProfileImage:
		folder = "profile-images"
	case FileCategoryPatientMedicalReport, FileCategoryPrescription:
		folder = "medical-files"
	case FileCategoryTherapistVerificationDocument:
		folder = "therapist-verification"
	case FileCategorySessionDocument:
		folder = "session-files"
	default:
		folder = "other"
	}
	return fmt.Sprintf("%s/%s/%s/%s", env, folder, userID, storedName)
}

// s3ProviderName is kept as a thin wrapper for backward compatibility.
// Prefer calling c.ProviderName() directly.
// Deprecated: call c.ProviderName() directly.

func detectMIMEType(file multipart.File, header *multipart.FileHeader) (string, error) {
	ct := header.Header.Get("Content-Type")
	if ct != "" && ct != "application/octet-stream" {
		if idx := strings.IndexByte(ct, ';'); idx != -1 {
			ct = strings.TrimSpace(ct[:idx])
		}
		return ct, nil
	}

	buf := make([]byte, 512)
	n, err := file.Read(buf)
	if err != nil && err != io.EOF {
		return "", fmt.Errorf("detectMIMEType: %w", err)
	}

	detected := http.DetectContentType(buf[:n])
	if idx := strings.IndexByte(detected, ';'); idx != -1 {
		detected = strings.TrimSpace(detected[:idx])
	}

	if seeker, ok := file.(io.Seeker); ok {
		if _, err := seeker.Seek(0, io.SeekStart); err != nil {
			return "", fmt.Errorf("detectMIMEType: seek reset: %w", err)
		}
	}

	return detected, nil
}

func mimeToExtension(mimeType string) string {
	switch mimeType {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	case "application/pdf":
		return ".pdf"
	default:
		return ".bin"
	}
}
