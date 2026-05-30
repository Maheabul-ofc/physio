package storage

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	filemedia "github.com/elvis902/physio-backend/internal/modules/filemedia"
)

// FileStorage defines the interface for file storage operations.
type FileStorage interface {
	Upload(ctx context.Context, fileName string, content []byte) (string, error)
}

// LocalStorage implements the FileStorage interface using the local filesystem.
type LocalStorage struct{}

// NewLocalStorage creates a new instance of LocalStorage.
func NewLocalStorage() *LocalStorage {
	return &LocalStorage{}
}

// Upload saves the content to a local folder named ./uploads.
func (s *LocalStorage) Upload(ctx context.Context, fileName string, content []byte) (string, error) {
	uploadDir := "./uploads"

	// Ensure the folder is created if it doesn't exist.
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create upload directory: %w", err)
	}

	// Construct the full file path.
	filePath := filepath.Join(uploadDir, fileName)

	// Save the content to the file.
	if err := os.WriteFile(filePath, content, 0644); err != nil {
		return "", fmt.Errorf("failed to write file to local storage: %w", err)
	}

	// Return a dummy URL representing the local path.
	return fmt.Sprintf("/uploads/%s", fileName), nil
}

// BridgeStorage bridges legacy uploader byte-slices to the new unified storage client.
type BridgeStorage struct {
	client filemedia.S3Client
	bucket string
	env    string
}

// NewBridgeStorage creates a new FileStorage bridge.
func NewBridgeStorage(client filemedia.S3Client, bucket, env string) FileStorage {
	return &BridgeStorage{
		client: client,
		bucket: bucket,
		env:    env,
	}
}

// Upload implements FileStorage by calling the modular S3/Local Client Upload method.
func (s *BridgeStorage) Upload(ctx context.Context, fileName string, content []byte) (string, error) {
	key := fmt.Sprintf("%s/therapist-verification/legacy/%s", s.env, fileName)

	err := s.client.Upload(ctx, key, bytes.NewReader(content), int64(len(content)), "application/pdf")
	if err != nil {
		return "", fmt.Errorf("bridgeStorage: failed S3/Local client upload: %w", err)
	}

	// Verification documents need a download URL. We generate a 7-day presigned URL.
	url, err := s.client.PresignDownload(ctx, key, 7*24*time.Hour)
	if err != nil {
		return "", fmt.Errorf("bridgeStorage: failed S3/Local presigned download generation: %w", err)
	}

	return url, nil
}

