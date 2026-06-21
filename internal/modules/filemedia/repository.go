// Package fileupload — data-access layer for the uploaded_files table.
package fileupload

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ─── Repository ──────────────────────────────────────────────────────────────

// Repository defines all DB operations for the file upload module.
type Repository interface {
	// Create inserts a new uploaded_files row.
	Create(ctx context.Context, f UploadedFile) error

	// GetByID retrieves a single uploaded_files row by primary key.
	GetByID(ctx context.Context, id string) (*UploadedFile, error)

	// UpdateStatus sets the status of an uploaded_files row.
	UpdateStatus(ctx context.Context, id string, status FileStatus) error
}

type repository struct {
	pool *pgxpool.Pool
}

// NewRepository returns a concrete Repository backed by pgxpool.
func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{pool: pool}
}

// Create inserts a new row into uploaded_files.
// Column names match the actual DB schema exactly.
func (r *repository) Create(ctx context.Context, f UploadedFile) error {
	const q = `
		INSERT INTO uploaded_files (
			id, uploaded_by_user_id, owner_user_id,
			file_category, storage_provider, bucket_name, object_key,
			original_filename, mime_type, size_bytes, checksum,
			access_scope, status, metadata
		) VALUES (
			$1, $2, $3,
			$4, $5, $6, $7,
			$8, $9, $10, $11,
			$12, $13, $14
		)`

	_, err := r.pool.Exec(ctx, q,
		f.ID, f.UploadedByUserID, f.OwnerUserID,
		f.FileCategory, f.StorageProvider, f.BucketName, f.ObjectKey,
		f.OriginalFilename, f.MimeType, f.SizeBytes, f.Checksum,
		f.AccessScope, f.Status, f.Metadata,
	)
	if err != nil {
		return fmt.Errorf("fileRepo.Create: %w", err)
	}
	return nil
}

// GetByID retrieves a single uploaded_files row by its primary key.
func (r *repository) GetByID(ctx context.Context, id string) (*UploadedFile, error) {
	const q = `
		SELECT id, uploaded_by_user_id, owner_user_id,
		       file_category, storage_provider, bucket_name, object_key,
		       original_filename, mime_type, size_bytes, checksum,
		       access_scope, status, metadata,
		       created_at, updated_at
		FROM   uploaded_files
		WHERE  id = $1`

	f := &UploadedFile{}
	err := r.pool.QueryRow(ctx, q, id).Scan(
		&f.ID, &f.UploadedByUserID, &f.OwnerUserID,
		&f.FileCategory, &f.StorageProvider, &f.BucketName, &f.ObjectKey,
		&f.OriginalFilename, &f.MimeType, &f.SizeBytes, &f.Checksum,
		&f.AccessScope, &f.Status, &f.Metadata,
		&f.CreatedAt, &f.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrFileNotFound
		}
		return nil, fmt.Errorf("fileRepo.GetByID: %w", err)
	}
	return f, nil
}

// UpdateStatus sets the status on an uploaded_files row.
func (r *repository) UpdateStatus(ctx context.Context, id string, status FileStatus) error {
	const q = `
		UPDATE uploaded_files
		SET    status     = $1,
		       updated_at = NOW()
		WHERE  id = $2`

	tag, err := r.pool.Exec(ctx, q, string(status), id)
	if err != nil {
		return fmt.Errorf("fileRepo.UpdateStatus: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrFileNotFound
	}
	return nil
}
