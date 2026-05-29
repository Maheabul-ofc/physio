package fileupload

import (
	"context"

	"github.com/elvis902/physio-backend/internal/logger"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type DocumentRepository interface {
	Create(ctx context.Context, doc *Document) error
	ListByProfileID(ctx context.Context, profileID string) ([]*Document, error)
	DeleteByID(ctx context.Context, id string) error
	SaveFile(ctx context.Context, fileName string, content []byte) (string, error)
}

type documentRepositoryImpl struct {
	db          *pgxpool.Pool
	s3Client    *S3Client
	localClient *LocalClient
}

func NewDocumentRepository(db *pgxpool.Pool) DocumentRepository {
	return &documentRepositoryImpl{
		db:          db,
		s3Client:    NewS3Client(),
		localClient: NewLocalClient(),
	}
}

func (r *documentRepositoryImpl) Create(ctx context.Context, doc *Document) error {
	query := `
		INSERT INTO therapist_documents (id, therapist_profile_id, document_type, file_name, file_url, file_size, verification_status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING uploaded_at, created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query,
		doc.ID,
		doc.TherapistProfileID,
		doc.DocumentType,
		doc.FileName,
		doc.FileURL,
		doc.FileSize,
		doc.VerificationStatus,
	).Scan(&doc.UploadedAt, &doc.CreatedAt, &doc.UpdatedAt)

	if err != nil {
		logger.Error("Failed to create document record", zap.Error(err), zap.String("docID", doc.ID))
		return err
	}

	return nil
}

func (r *documentRepositoryImpl) ListByProfileID(ctx context.Context, profileID string) ([]*Document, error) {
	query := `
		SELECT id, therapist_profile_id, document_type, file_name, file_url, file_size, verification_status, uploaded_at, created_at, updated_at
		FROM therapist_documents
		WHERE therapist_profile_id = $1 AND is_active = TRUE
	`

	rows, err := r.db.Query(ctx, query, profileID)
	if err != nil {
		logger.Error("Failed to list documents", zap.Error(err), zap.String("profileID", profileID))
		return nil, err
	}
	defer rows.Close()

	var docs []*Document
	for rows.Next() {
		doc := &Document{}
		err := rows.Scan(
			&doc.ID, &doc.TherapistProfileID, &doc.DocumentType, &doc.FileName, &doc.FileURL, &doc.FileSize, &doc.VerificationStatus,
			&doc.UploadedAt, &doc.CreatedAt, &doc.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		docs = append(docs, doc)
	}

	return docs, nil
}

func (r *documentRepositoryImpl) DeleteByID(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, "UPDATE therapist_documents SET is_active = FALSE, updated_at = NOW() WHERE id = $1", id)
	if err != nil {
		logger.Error("Failed to delete document", zap.Error(err), zap.String("docID", id))
		return err
	}
	return nil
}

func (r *documentRepositoryImpl) SaveFile(ctx context.Context, fileName string, content []byte) (string, error) {
	// Try S3 first if configured
	if r.s3Client != nil {
		url, err := r.s3Client.Upload(ctx, fileName, content)
		if err != nil {
			logger.Error("S3 upload failed, falling back to local", zap.Error(err))
		} else {
			logger.Info("File uploaded to S3", zap.String("url", url))
			return url, nil
		}
	}

	// Fallback to local storage
	return r.localClient.Save(fileName, content)
}
