// Package fileupload — data-access layer for the file_uploads table.
//
// Layer rules:
//   - No business logic — only SQL and data mapping.
//   - Return module-local types, not raw pgx rows.
//   - Use ErrFileNotFound when pgx.ErrNoRows is hit.
//   - Always accept context.Context as the first argument.
package fileupload

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ─── Interface ───────────────────────────────────────────────────────────────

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

// ─── Implementation ──────────────────────────────────────────────────────────

type repository struct {
	pool *pgxpool.Pool
}

// NewRepository returns a concrete Repository backed by pgxpool.
func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{pool: pool}
}

// ── Create ────────────────────────────────────────────────────────────────────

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

// ── GetByID ───────────────────────────────────────────────────────────────────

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

// ── UpdateStatus ──────────────────────────────────────────────────────────────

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

// ── ListByEntity ──────────────────────────────────────────────────────────────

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

// ── ListExpiredDeleted ────────────────────────────────────────────────────────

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

// ── HardDelete ────────────────────────────────────────────────────────────────

func (r *repository) HardDelete(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM file_uploads WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("fileRepo.HardDelete: %w", err)
	}
	return nil
}
