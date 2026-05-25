// Package fileupload — business logic for general file and therapist document upload operations.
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

	"github.com/elvis902/physio-backend/internal/logger"
	"github.com/elvis902/physio-backend/internal/modules/therapist"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// ─── General-Purpose File Upload Service ─────────────────────────────────────

// Service defines the contract for the file upload module.
type Service interface {
	// Upload validates, stores, and records a new file upload.
	Upload(ctx context.Context, userID, role string, file multipart.File, header *multipart.FileHeader, category, entityType, entityID string) (*FileMetadataResponse, error)

	// GetMetadata returns metadata for a single file (access-controlled).
	GetMetadata(ctx context.Context, userID, role, fileID string) (*FileMetadataResponse, error)

	// GenerateDownloadURL creates a pre-signed S3 URL (access-controlled).
	GenerateDownloadURL(ctx context.Context, userID, role, fileID string) (*DownloadURLResponse, error)

	// Replace marks the old file as REPLACED and uploads a new one.
	Replace(ctx context.Context, userID, role, fileID string, file multipart.File, header *multipart.FileHeader) (*FileMetadataResponse, error)

	// SoftDelete marks a file as DELETED (access-controlled).
	SoftDelete(ctx context.Context, userID, role, fileID string) error

	// CleanupExpired deletes S3 objects for files soft-deleted beyond retention.
	// Returns the count of cleaned-up files.
	CleanupExpired(ctx context.Context) (int, error)
}

// ServiceConfig holds configurable parameters for the service.
type ServiceConfig struct {
	BucketName           string
	Environment          string // "prod", "staging", "development"
	PresignExpiryMinutes int
	RetentionDays        int // days to keep soft-deleted files before S3 cleanup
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
	category, entityType, entityID string,
) (*FileMetadataResponse, error) {

	log.Printf("[fileupload] upload initiated: userID=%s, category=%s, entityType=%s, fileName=%s",
		userID, category, entityType, header.Filename,
	)

	// Validate category
	cat := FileCategory(category)
	if !ValidFileCategories[cat] {
		return nil, fmt.Errorf("%w: %s", ErrInvalidCategory, category)
	}

	// Validate entity type
	et := EntityType(entityType)
	if !ValidEntityTypes[et] {
		return nil, fmt.Errorf("%w: %s", ErrInvalidEntityType, entityType)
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
	storageKey := buildStorageKey(s.cfg.Environment, cat, entityType, entityID, storedName)

	// Reset file reader position after MIME detection
	if seeker, ok := file.(io.Seeker); ok {
		if _, err := seeker.Seek(0, io.SeekStart); err != nil {
			return nil, fmt.Errorf("%w: cannot reset file reader", ErrUploadFailed)
		}
	}

	// Compute SHA-256 checksum while reading the file
	hasher := sha256.New()
	tee := io.TeeReader(file, hasher)

	// Upload to S3
	if err := s.s3.Upload(ctx, storageKey, tee, header.Size, mimeType); err != nil {
		log.Printf("[fileupload] upload failed: userID=%s, fileID=%s, error=%v",
			userID, fileID, err,
		)
		return nil, fmt.Errorf("%w: %v", ErrUploadFailed, err)
	}

	checksum := fmt.Sprintf("%x", hasher.Sum(nil))

	// Build DB record
	entityIDPtr := &entityID
	if entityID == "" {
		entityIDPtr = nil
	}

	record := FileUpload{
		ID:               fileID,
		OwnerUserID:      userID,
		EntityType:       entityType,
		EntityID:         entityIDPtr,
		FileCategory:     category,
		OriginalFileName: header.Filename,
		StoredFileName:   storedName,
		StorageProvider:  "S3",
		BucketName:       s.cfg.BucketName,
		StorageKey:       storageKey,
		MimeType:         mimeType,
		FileExtension:    ext,
		SizeBytes:        header.Size,
		ChecksumSHA256:   &checksum,
		Status:           string(FileStatusActive),
		UploadedBy:       userID,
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
	url, err := s.s3.PresignDownload(ctx, f.StorageKey, expiry)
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

	// Mark old file as REPLACED
	if err := s.repo.UpdateStatus(ctx, fileID, FileStatusReplaced, nil, nil); err != nil {
		return nil, fmt.Errorf("fileSvc.Replace: mark old: %w", err)
	}

	log.Printf("[fileupload] file marked REPLACED: userID=%s, oldFileID=%s",
		userID, fileID,
	)

	// Upload new file with the same category and entity context
	return s.Upload(ctx, userID, role, file, header,
		existing.FileCategory, existing.EntityType, derefString(existing.EntityID))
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

	now := time.Now().UTC()
	if err := s.repo.UpdateStatus(ctx, fileID, FileStatusDeleted, &userID, &now); err != nil {
		return fmt.Errorf("fileSvc.SoftDelete: %w", err)
	}

	log.Printf("[fileupload] file soft-deleted: userID=%s, fileID=%s",
		userID, fileID,
	)
	return nil
}

func (s *service) CleanupExpired(ctx context.Context) (int, error) {
	files, err := s.repo.ListExpiredDeleted(ctx, s.cfg.RetentionDays)
	if err != nil {
		return 0, fmt.Errorf("fileSvc.CleanupExpired: list: %w", err)
	}

	if len(files) == 0 {
		return 0, nil
	}

	log.Printf("[fileupload] cleanup: found expired deleted files: count=%d", len(files))

	cleaned := 0
	for _, f := range files {
		// Delete from S3
		if err := s.s3.Delete(ctx, f.StorageKey); err != nil {
			log.Printf("[fileupload] cleanup S3 delete failed: fileID=%s, key=%s, error=%v",
				f.ID, f.StorageKey, err,
			)
			continue // skip this file, try others
		}

		// Hard-delete from DB
		if err := s.repo.HardDelete(ctx, f.ID); err != nil {
			log.Printf("[fileupload] cleanup DB hard-delete failed: fileID=%s, error=%v",
				f.ID, err,
			)
			continue
		}

		cleaned++
	}

	log.Printf("[fileupload] cleanup completed: cleaned=%d, total=%d", cleaned, len(files))
	return cleaned, nil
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

func (s *service) checkReadPermission(userID, role string, f *FileUpload) error {
	// Admins can access all files
	if role == "ADMIN" {
		return nil
	}

	// Owners can access their own files
	if f.OwnerUserID == userID {
		return nil
	}

	// Therapists cannot access patient medical records/prescriptions
	if role == "THERAPIST" && (f.FileCategory == string(FileCategoryPatientMedicalReport) || f.FileCategory == string(FileCategoryPrescription)) {
		return fmt.Errorf("%w: therapists cannot access patient medical records", ErrPermissionDenied)
	}

	return fmt.Errorf("%w: you do not have access to this file", ErrPermissionDenied)
}

func (s *service) checkWritePermission(userID, role string, f *FileUpload) error {
	// Admins can modify any file
	if role == "ADMIN" {
		return nil
	}

	// Only the owner can modify their own file
	if f.OwnerUserID == userID {
		return nil
	}

	return fmt.Errorf("%w: you do not have permission to modify this file", ErrPermissionDenied)
}

// ─── Utility Helpers ─────────────────────────────────────────────────────────

func buildStorageKey(env string, category FileCategory, entityType, entityID, storedName string) string {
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

	entityPart := strings.ToLower(entityType) + "s"
	if entityID != "" {
		return fmt.Sprintf("%s/%s/%s/%s/%s", env, folder, entityPart, entityID, storedName)
	}
	return fmt.Sprintf("%s/%s/%s/%s", env, folder, entityPart, storedName)
}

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

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// ─── Therapist Specialized Document Service ──────────────────────────────────

type DocumentService interface {
	UploadDocument(ctx context.Context, userID string, docType string, fileName string, content []byte) (*Document, error)
	ListDocuments(ctx context.Context, userID string) ([]*Document, error)
	DeleteDocument(ctx context.Context, id string) error
}

type documentServiceImpl struct {
	repo          DocumentRepository
	therapistRepo therapist.TherapistRepository
}

func NewDocumentService(repo DocumentRepository, therapistRepo therapist.TherapistRepository) DocumentService {
	return &documentServiceImpl{
		repo:          repo,
		therapistRepo: therapistRepo,
	}
}

func (s *documentServiceImpl) UploadDocument(ctx context.Context, userID string, docType string, fileName string, content []byte) (*Document, error) {
	logger.Info("Uploading document", zap.String("userID", userID), zap.String("fileName", fileName))
	
	profile, err := s.therapistRepo.GetProfileByUserID(ctx, userID)
	if err != nil {
		logger.Error("Failed to get therapist profile", zap.Error(err), zap.String("userID", userID))
		return nil, err
	}

	fileURL, err := s.repo.SaveFile(ctx, fileName, content)
	if err != nil {
		logger.Error("Failed to save file", zap.Error(err), zap.String("fileName", fileName))
		return nil, err
	}

	doc := &Document{
		ID:                 uuid.New().String(),
		TherapistProfileID: profile.ID,
		DocumentType:       docType,
		FileName:           fileName,
		FileURL:            fileURL,
		FileSize:           int64(len(content)),
		VerificationStatus: "PENDING",
	}

	if err := s.repo.Create(ctx, doc); err != nil {
		logger.Error("Failed to create document record", zap.Error(err), zap.String("docID", doc.ID))
		return nil, err
	}

	logger.Info("Document uploaded successfully", zap.String("docID", doc.ID), zap.String("url", fileURL))
	return doc, nil
}

func (s *documentServiceImpl) ListDocuments(ctx context.Context, userID string) ([]*Document, error) {
	profile, err := s.therapistRepo.GetProfileByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.repo.ListByProfileID(ctx, profile.ID)
}

func (s *documentServiceImpl) DeleteDocument(ctx context.Context, id string) error {
	logger.Info("Deleting document", zap.String("docID", id))
	return s.repo.DeleteByID(ctx, id)
}
