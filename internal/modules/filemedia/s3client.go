package fileupload

import (
	"bytes"
	"context"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/elvis902/physio-backend/internal/logger"
	"go.uber.org/zap"
)

type S3Client struct {
	client *s3.Client
	bucket string
}

func NewS3Client() *S3Client {
	bucket := os.Getenv("AWS_BUCKET_NAME")
	if bucket == "" {
		return nil
	}

	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion(os.Getenv("AWS_REGION")))
	if err != nil {
		logger.Error("Failed to load AWS config", zap.Error(err))
		return nil
	}

	return &S3Client{
		client: s3.NewFromConfig(cfg),
		bucket: bucket,
	}
}

func (s *S3Client) Upload(ctx context.Context, fileName string, content []byte) (string, error) {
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
