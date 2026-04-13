package repository

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type grievanceRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewGrievanceRepository(db *pgxpool.Pool) GrievanceRepository {
	return &grievanceRepositoryImpl{db: db}
}

func (r *grievanceRepositoryImpl) Create(ctx context.Context, grievance *domain.Grievance) (*domain.Grievance, error) {
	query := `
		INSERT INTO therapist_grievances (therapist_id, category, subject, description, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query,
		grievance.TherapistID,
		grievance.Category,
		grievance.Subject,
		grievance.Description,
		grievance.Status,
	).Scan(&grievance.ID, &grievance.CreatedAt, &grievance.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return grievance, nil
}
