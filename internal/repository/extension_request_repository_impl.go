package repository

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type extensionRequestRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewExtensionRequestRepository(db *pgxpool.Pool) ExtensionRequestRepository {
	return &extensionRequestRepositoryImpl{db: db}
}

// Create inserts a new extension request for a treatment plan.
func (r *extensionRequestRepositoryImpl) Create(ctx context.Context, req *domain.ExtensionRequest) (*domain.ExtensionRequest, error) {
	query := `
		INSERT INTO extension_requests
			(treatment_plan_id, type, requested_sessions,
			 frequency_interval_days, first_session_start_date,
			 therapist_recommended_sessions, reason)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, status, created_at`

	row := r.db.QueryRow(ctx, query,
		req.TreatmentPlanID,
		req.Type,
		req.RequestedSessions,
		req.FrequencyIntervalDays,
		req.FirstSessionStartDate,
		req.TherapistRecommendedSessions,
		req.Reason,
	)

	err := row.Scan(&req.ID, &req.Status, &req.CreatedAt)
	if err != nil {
		return nil, err
	}

	return req, nil
}
