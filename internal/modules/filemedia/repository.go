// Package fileupload — data-access layer for file_uploads and therapist_documents tables.
package fileupload

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/elvis902/physio-backend/internal/logger"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

// ─── General-Purpose File Upload Repository ──────────────────────────────────

// Repository defines all DB operations for the file upload module.
type Repository interface {
	// Create inserts a new file_uploads row.
	Create(ctx context.Context, f FileUpload) error

	// GetByID retrieves a single file_uploads row by ID.
	GetByID(ctx context.Context, id string) (*FileUpload, error)

	// UpdateStatus sets the status (and optionally deleted_by/deleted_at) of a file.
	UpdateStatus(ctx context.Context, id string, status FileStatus, deletedBy *string, deletedAt *time.Time) error

	// ListByEntity returns all ACTIVE files for a given entity.
	ListByEntity(ctx context.Context, entityType string, entityID string) ([]FileUpload, error)

	// ListExpiredDeleted returns files that were soft-deleted more than
	// retentionDays ago and are ready for permanent removal from S3.
	ListExpiredDeleted(ctx context.Context, retentionDays int) ([]FileUpload, error)

	// HardDelete permanently removes a file_uploads row.
	HardDelete(ctx context.Context, id string) error
}

type repository struct {
	pool *pgxpool.Pool
}

// NewRepository returns a concrete Repository backed by pgxpool.
func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{pool: pool}
}

func (r *repository) Create(ctx context.Context, f FileUpload) error {
	const q = `
		INSERT INTO file_uploads (
			id, owner_user_id, entity_type, entity_id, file_category,
			original_file_name, stored_file_name,
			storage_provider, bucket_name, storage_key,
			mime_type, file_extension, size_bytes, checksum_sha256,
			status, uploaded_by
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7,
			$8, $9, $10,
			$11, $12, $13, $14,
			$15, $16
		)`

	_, err := r.pool.Exec(ctx, q,
		f.ID, f.OwnerUserID, f.EntityType, f.EntityID, f.FileCategory,
		f.OriginalFileName, f.StoredFileName,
		f.StorageProvider, f.BucketName, f.StorageKey,
		f.MimeType, f.FileExtension, f.SizeBytes, f.ChecksumSHA256,
		f.Status, f.UploadedBy,
	)
	if err != nil {
		return fmt.Errorf("fileRepo.Create: %w", err)
	}
	return nil
}

func (r *repository) GetByID(ctx context.Context, id string) (*FileUpload, error) {
	const q = `
		SELECT id, owner_user_id, entity_type, entity_id, file_category,
		       original_file_name, stored_file_name,
		       storage_provider, bucket_name, storage_key,
		       mime_type, file_extension, size_bytes, checksum_sha256,
		       status, uploaded_by, deleted_by,
		       created_at, updated_at, deleted_at
		FROM   file_uploads
		WHERE  id = $1`

	f := &FileUpload{}
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&f.ID, &f.OwnerUserID, &f.EntityType, &f.EntityID, &f.FileCategory,
		&f.OriginalFileName, &f.StoredFileName,
		&f.StorageProvider, &f.BucketName, &f.StorageKey,
		&f.MimeType, &f.FileExtension, &f.SizeBytes, &f.ChecksumSHA256,
		&f.Status, &f.UploadedBy, &f.DeletedBy,
		&f.CreatedAt, &f.UpdatedAt, &f.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrFileNotFound
		}
		return nil, fmt.Errorf("fileRepo.GetByID: %w", err)
	}
	return f, nil
}

func (r *repository) UpdateStatus(ctx context.Context, id string, status FileStatus, deletedBy *string, deletedAt *time.Time) error {
	const q = `
		UPDATE file_uploads
		SET    status     = $1,
		       deleted_by = $2,
		       deleted_at = $3,
		       updated_at = NOW()
		WHERE  id = $4`

	tag, err := r.pool.Exec(ctx, q, string(status), deletedBy, deletedAt, id)
	if err != nil {
		return fmt.Errorf("fileRepo.UpdateStatus: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrFileNotFound
	}
	return nil
}

func (r *repository) ListByEntity(ctx context.Context, entityType string, entityID string) ([]FileUpload, error) {
	const q = `
		SELECT id, owner_user_id, entity_type, entity_id, file_category,
		       original_file_name, stored_file_name,
		       storage_provider, bucket_name, storage_key,
		       mime_type, file_extension, size_bytes, checksum_sha256,
		       status, uploaded_by, deleted_by,
		       created_at, updated_at, deleted_at
		FROM   file_uploads
		WHERE  entity_type = $1 AND entity_id = $2 AND status = 'ACTIVE'
		ORDER  BY created_at DESC`

	rows, err := r.pool.Query(ctx, q, entityType, entityID)
	if err != nil {
		return nil, fmt.Errorf("fileRepo.ListByEntity: %w", err)
	}
	defer rows.Close()

	var files []FileUpload
	for rows.Next() {
		var f FileUpload
		if err := rows.Scan(
			&f.ID, &f.OwnerUserID, &f.EntityType, &f.EntityID, &f.FileCategory,
			&f.OriginalFileName, &f.StoredFileName,
			&f.StorageProvider, &f.BucketName, &f.StorageKey,
			&f.MimeType, &f.FileExtension, &f.SizeBytes, &f.ChecksumSHA256,
			&f.Status, &f.UploadedBy, &f.DeletedBy,
			&f.CreatedAt, &f.UpdatedAt, &f.DeletedAt,
		); err != nil {
			return nil, fmt.Errorf("fileRepo.ListByEntity scan: %w", err)
		}
		files = append(files, f)
	}
	return files, rows.Err()
}

func (r *repository) ListExpiredDeleted(ctx context.Context, retentionDays int) ([]FileUpload, error) {
	const q = `
		SELECT id, owner_user_id, entity_type, entity_id, file_category,
		       original_file_name, stored_file_name,
		       storage_provider, bucket_name, storage_key,
		       mime_type, file_extension, size_bytes, checksum_sha256,
		       status, uploaded_by, deleted_by,
		       created_at, updated_at, deleted_at
		FROM   file_uploads
		WHERE  status = 'DELETED'
		  AND  deleted_at IS NOT NULL
		  AND  deleted_at < NOW() - MAKE_INTERVAL(days => $1)
		ORDER  BY deleted_at ASC`

	rows, err := r.pool.Query(ctx, q, retentionDays)
	if err != nil {
		return nil, fmt.Errorf("fileRepo.ListExpiredDeleted: %w", err)
	}
	defer rows.Close()

	var files []FileUpload
	for rows.Next() {
		var f FileUpload
		if err := rows.Scan(
			&f.ID, &f.OwnerUserID, &f.EntityType, &f.EntityID, &f.FileCategory,
			&f.OriginalFileName, &f.StoredFileName,
			&f.StorageProvider, &f.BucketName, &f.StorageKey,
			&f.MimeType, &f.FileExtension, &f.SizeBytes, &f.ChecksumSHA256,
			&f.Status, &f.UploadedBy, &f.DeletedBy,
			&f.CreatedAt, &f.UpdatedAt, &f.DeletedAt,
		); err != nil {
			return nil, fmt.Errorf("fileRepo.ListExpiredDeleted scan: %w", err)
		}
		files = append(files, f)
	}
	return files, rows.Err()
}

func (r *repository) HardDelete(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM file_uploads WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("fileRepo.HardDelete: %w", err)
	}
	return nil
}

// ─── Therapist Specialized Document Repository ───────────────────────────────

type DocumentRepository interface {
	Create(ctx context.Context, doc *Document) error
	ListByProfileID(ctx context.Context, profileID string) ([]*Document, error)
	DeleteByID(ctx context.Context, id string) error
	SaveFile(ctx context.Context, fileName string, content []byte) (string, error)
}

type documentRepositoryImpl struct {
	db          *pgxpool.Pool
	s3Client    *BasicS3Client
	localClient *LocalClient
}

func NewDocumentRepository(db *pgxpool.Pool) DocumentRepository {
	return &documentRepositoryImpl{
		db:          db,
		s3Client:    NewBasicS3Client(),
		localClient: NewBasicLocalClient(),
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
