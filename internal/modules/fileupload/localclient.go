package fileupload

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// localClient implements S3Client using the local filesystem.
// This is strictly for local development without AWS credentials.
type localClient struct {
	baseDir string
	baseURL string
}

// NewLocalClient creates an S3Client that writes to the local disk.
func NewLocalClient(baseDir, baseURL string) (S3Client, error) {
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, fmt.Errorf("localclient: failed to create base dir: %w", err)
	}
	return &localClient{baseDir: baseDir, baseURL: baseURL}, nil
}

func (c *localClient) Upload(ctx context.Context, key string, body io.Reader, sizeBytes int64, contentType string) error {
	fullPath := filepath.Join(c.baseDir, key)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
		return fmt.Errorf("localclient.Upload: create dir: %w", err)
	}

	out, err := os.Create(fullPath)
	if err != nil {
		return fmt.Errorf("localclient.Upload: create file: %w", err)
	}
	defer out.Close()

	if _, err := io.Copy(out, body); err != nil {
		return fmt.Errorf("localclient.Upload: copy body: %w", err)
	}

	return nil
}

func (c *localClient) PresignDownload(ctx context.Context, key string, expiry time.Duration) (string, error) {
	// For local testing, we return a direct URL to the static file server route.
	// We append an expires query param to simulate a presigned URL.
	expiresAt := time.Now().Add(expiry).Unix()
	url := fmt.Sprintf("%s/files/local/%s?expires=%d", c.baseURL, key, expiresAt)
	return url, nil
}

func (c *localClient) Delete(ctx context.Context, key string) error {
	fullPath := filepath.Join(c.baseDir, key)
	err := os.Remove(fullPath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("localclient.Delete: %w", err)
	}
	return nil
}
