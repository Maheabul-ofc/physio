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

func (r *grievanceRepositoryImpl) FindAll(ctx context.Context, therapistID string, status string) ([]*domain.Grievance, error) {
	query := `
		SELECT id, therapist_id, category, subject, description, status, created_at, updated_at
		FROM therapist_grievances
		WHERE therapist_id = $1
	`
	args := []interface{}{therapistID}

	if status != "" {
		query += " AND status = $2"
		args = append(args, status)
	}

	query += " ORDER BY created_at DESC"

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var grievances []*domain.Grievance
	for rows.Next() {
		g := &domain.Grievance{}
		err := rows.Scan(
			&g.ID,
			&g.TherapistID,
			&g.Category,
			&g.Subject,
			&g.Description,
			&g.Status,
			&g.CreatedAt,
			&g.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		grievances = append(grievances, g)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return grievances, nil
}
