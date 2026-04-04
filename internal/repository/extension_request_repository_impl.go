package repository

import (
	"context"
	"errors"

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

func (r *extensionRequestRepositoryImpl) Respond(ctx context.Context, requestID string, therapistID string, status string, denialReason *string) error {
	query := `
		UPDATE extension_requests 
		SET status = $1, 
		    denial_reason = $2, 
		    reviewed_by = $3, 
		    reviewed_at = NOW()
		WHERE id = $4 
		  AND status = 'PENDING'
		  AND treatment_plan_id IN (
		      SELECT id FROM treatment_plans WHERE therapist_id = $3
		  )
	`

	// therapistID is used as both the 'reviewed_by' field and the security check
	tag, err := r.db.Exec(ctx, query, status, denialReason, therapistID, requestID)
	if err != nil {
		return err
	}

	// If no rows were affected, it means the request doesn't exist, isn't PENDING, or the therapist doesn't own it.
	if tag.RowsAffected() == 0 {
		return errors.New("extension request not found, already processed, or unauthorized")
	}

	return nil
}
func (r *extensionRequestRepositoryImpl) GetByID(ctx context.Context, id string) (*domain.ExtensionRequest, error) {
	query := `
		SELECT id, treatment_plan_id, requested_sessions, frequency_interval_days 
		FROM extension_requests 
		WHERE id = $1
	`

	var req domain.ExtensionRequest
	err := r.db.QueryRow(ctx, query, id).Scan(
		&req.ID,
		&req.TreatmentPlanID,
		&req.RequestedSessions,
		&req.FrequencyIntervalDays,
	)

	if err != nil {
		return nil, err
	}

	return &req, nil
}
