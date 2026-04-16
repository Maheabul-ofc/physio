package repository

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type documentRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewDocumentRepository(db *pgxpool.Pool) DocumentRepository {
	return &documentRepositoryImpl{db: db}
}

func (r *documentRepositoryImpl) Create(ctx context.Context, doc *domain.TherapistDocument) error {
	query := `
		INSERT INTO therapist_documents (id, therapist_id, document_type, file_name, file_url, file_size, verified)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING uploaded_at, created_at
	`

	err := r.db.QueryRow(ctx, query,
		doc.ID,
		doc.TherapistID,
		doc.DocumentType,
		doc.FileName,
		doc.FileURL,
		doc.FileSize,
		doc.Verified,
	).Scan(&doc.UploadedAt, &doc.CreatedAt)

	return err
}
