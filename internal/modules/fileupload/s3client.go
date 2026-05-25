// Package fileupload — AWS S3 client wrapper for file storage operations.
//
// Provides Upload, PresignDownload, and Delete operations.
// Accepts static credentials so the backend fully controls authentication.
package fileupload

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// ─── Interface ───────────────────────────────────────────────────────────────

// S3Client defines the contract for object-storage operations.
type S3Client interface {
	// Upload stores a file in S3 at the given key.
	Upload(ctx context.Context, key string, body io.Reader, sizeBytes int64, contentType string) error

	// PresignDownload generates a pre-signed GET URL valid for the given duration.
	PresignDownload(ctx context.Context, key string, expiry time.Duration) (string, error)

	// Delete removes an object from S3.
	Delete(ctx context.Context, key string) error
}

// ─── Implementation ──────────────────────────────────────────────────────────

type s3client struct {
	client  *s3.Client
	presign *s3.PresignClient
	bucket  string
}

// NewS3Client creates an S3Client configured with static credentials.
//
// Returns an error if the AWS SDK cannot be initialised.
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
