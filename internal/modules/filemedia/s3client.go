// Package fileupload — AWS S3 client wrapper for file storage operations.
package fileupload

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/elvis902/physio-backend/internal/logger"
	"go.uber.org/zap"
)

// ─── General-Purpose S3Client Interface & Implementation ──────────────────────

// S3Client defines the contract for object-storage operations.
type S3Client interface {
	// Upload stores a file in S3 at the given key.
	Upload(ctx context.Context, key string, body io.Reader, sizeBytes int64, contentType string) error

	// PresignDownload generates a pre-signed GET URL valid for the given duration.
	PresignDownload(ctx context.Context, key string, expiry time.Duration) (string, error)

	// Delete removes an object from S3.
	Delete(ctx context.Context, key string) error

	// ProviderName returns a human-readable identifier for the storage backend
	// (e.g. "S3" or "LOCAL"). Used when recording the storage_provider in the DB.
	ProviderName() string
}

type s3client struct {
	client  *s3.Client
	presign *s3.PresignClient
	bucket  string
}

// ProviderName identifies this client as the real AWS S3 backend.
func (c *s3client) ProviderName() string { return "S3" }

// NewS3Client creates an S3Client configured with static credentials.
func NewS3Client(region, bucket, accessKeyID, secretAccessKey string) (S3Client, error) {
	cfg, err := awsconfig.LoadDefaultConfig(context.Background(),
		awsconfig.WithRegion(region),
		awsconfig.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(accessKeyID, secretAccessKey, ""),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("s3client: load config: %w", err)
	}

	client := s3.NewFromConfig(cfg)

	return &s3client{
		client:  client,
		presign: s3.NewPresignClient(client),
		bucket:  bucket,
	}, nil
}

// Upload stores a file in S3.
func (c *s3client) Upload(ctx context.Context, key string, body io.Reader, sizeBytes int64, contentType string) error {
	_, err := c.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(c.bucket),
		Key:           aws.String(key),
		Body:          body,
		ContentLength: aws.Int64(sizeBytes),
		ContentType:   aws.String(contentType),
	})
	if err != nil {
		return fmt.Errorf("s3client.Upload: %w", err)
	}
	return nil
}

// PresignDownload generates a pre-signed download URL.
func (c *s3client) PresignDownload(ctx context.Context, key string, expiry time.Duration) (string, error) {
	req, err := c.presign.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(expiry))
	if err != nil {
		return "", fmt.Errorf("s3client.PresignDownload: %w", err)
	}
	return req.URL, nil
}

// Delete removes an object from S3.
func (c *s3client) Delete(ctx context.Context, key string) error {
	_, err := c.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(c.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("s3client.Delete: %w", err)
	}
	return nil
}

// ─── Therapist Specialized BasicS3Client ─────────────────────────────────────

type BasicS3Client struct {
	client *s3.Client
	bucket string
}

func NewBasicS3Client() *BasicS3Client {
	bucket := os.Getenv("AWS_BUCKET_NAME")
	if bucket == "" {
		return nil
	}

	cfg, err := awsconfig.LoadDefaultConfig(context.TODO(), awsconfig.WithRegion(os.Getenv("AWS_REGION")))
	if err != nil {
		logger.Error("Failed to load AWS config", zap.Error(err))
		return nil
	}

	return &BasicS3Client{
		client: s3.NewFromConfig(cfg),
		bucket: bucket,
	}
}

func (s *BasicS3Client) Upload(ctx context.Context, fileName string, content []byte) (string, error) {
	if s == nil || s.client == nil {
		return "", fmt.Errorf("s3 client not initialized")
	}

	uploader := manager.NewUploader(s.client)
	input := &s3.PutObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(fmt.Sprintf("therapist-verification/%s", fileName)),
		Body:   bytes.NewReader(content),
	}

	result, err := uploader.Upload(ctx, input)
	if err != nil {
		return "", err
	}

	return result.Location, nil
}
