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

	return err
}

func (r *documentRepositoryImpl) ListByProfileID(ctx context.Context, profileID string) ([]*domain.TherapistDocument, error) {
	query := `
		SELECT id, therapist_profile_id, document_type, file_name, file_url, file_size, verification_status, uploaded_at, created_at, updated_at
		FROM therapist_documents
		WHERE therapist_profile_id = $1 AND is_active = TRUE
	`

	rows, err := r.db.Query(ctx, query, profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var docs []*domain.TherapistDocument
	for rows.Next() {
		doc := &domain.TherapistDocument{}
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

func (r *documentRepositoryImpl) DeleteById(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, "UPDATE therapist_documents SET is_active = FALSE, updated_at = NOW() WHERE id = $1", id)
	return err
}
