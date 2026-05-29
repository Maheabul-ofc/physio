package fileupload

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/elvis902/physio-backend/internal/logger"
	"go.uber.org/zap"
)

type LocalClient struct {
	uploadDir string
}

func NewLocalClient() *LocalClient {
	return &LocalClient{
		uploadDir: "./uploads",
	}
}

func (l *LocalClient) Save(fileName string, content []byte) (string, error) {
	if err := os.MkdirAll(l.uploadDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create upload directory: %w", err)
	}

	filePath := filepath.Join(l.uploadDir, fileName)
	if err := os.WriteFile(filePath, content, 0644); err != nil {
		return "", fmt.Errorf("failed to write file to local storage: %w", err)
	}

	logger.Info("File saved to local storage", zap.String("path", filePath))
	return fmt.Sprintf("/uploads/%s", fileName), nil
}
