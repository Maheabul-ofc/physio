package storage

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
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
