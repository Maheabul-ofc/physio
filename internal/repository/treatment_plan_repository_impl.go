package repository

import (
	"context"
	"time"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type treatmentPlanRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewTreatmentPlanRepository(db *pgxpool.Pool) TreatmentPlanRepository {
	return &treatmentPlanRepositoryImpl{db: db}
}

// Create inserts a new treatment plan within the provided transaction.
func (r *treatmentPlanRepositoryImpl) Create(ctx context.Context, tx pgx.Tx, plan *domain.TreatmentPlan) (*domain.TreatmentPlan, error) {
	query := `
		INSERT INTO treatment_plans
			(booking_request_id, patient_id, therapist_id, therapy_type, start_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, sessions_completed, status, created_at`

	row := tx.QueryRow(ctx, query,
		plan.BookingRequestID,
		plan.PatientID,
		plan.TherapistID,
		plan.TherapyType,
		plan.StartDate,
	)

	err := row.Scan(&plan.ID, &plan.SessionsCompleted, &plan.Status, &plan.CreatedAt)
	if err != nil {
		return nil, err
	}

	return plan, nil
}

// GetByIDForPatient returns a treatment plan only if it belongs to the given patient.
func (r *treatmentPlanRepositoryImpl) GetByIDForPatient(ctx context.Context, id, patientID string) (*domain.TreatmentPlan, error) {
	query := `
		SELECT id, booking_request_id, patient_id, therapist_id, therapy_type,
		       total_sessions, sessions_completed, frequency_interval_days,
		       start_date, end_date, status, paused_at, pause_until, created_at
		FROM   treatment_plans
		WHERE  id = $1 AND patient_id = $2`

	row := r.db.QueryRow(ctx, query, id, patientID)

	var p domain.TreatmentPlan
	err := row.Scan(
		&p.ID,
		&p.BookingRequestID,
		&p.PatientID,
		&p.TherapistID,
		&p.TherapyType,
		&p.TotalSessions,
		&p.SessionsCompleted,
		&p.FrequencyIntervalDays,
		&p.StartDate,
		&p.EndDate,
		&p.Status,
		&p.PausedAt,
		&p.PauseUntil,
		&p.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &p, nil
}

// Pause marks the plan as PAUSED. Only works if plan is currently ACTIVE.
func (r *treatmentPlanRepositoryImpl) Pause(ctx context.Context, id, patientID string, pauseUntil *time.Time) error {
	query := `
		UPDATE treatment_plans
		SET    status     = 'PAUSED',
		       paused_at  = NOW(),
		       pause_until = $3
		WHERE  id = $1 AND patient_id = $2 AND status = 'ACTIVE'`

	tag, err := r.db.Exec(ctx, query, id, patientID, pauseUntil)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrTreatmentPlanNotEligible
	}
	return nil
}

// Resume marks the plan as ACTIVE and returns the updated plan (so the service can compute the shift duration).
func (r *treatmentPlanRepositoryImpl) Resume(ctx context.Context, id, patientID string) (*domain.TreatmentPlan, error) {
	query := `
		UPDATE treatment_plans
		SET    status      = 'ACTIVE',
		       pause_until = NULL
		WHERE  id = $1 AND patient_id = $2 AND status = 'PAUSED'
		RETURNING id, paused_at, pause_until`

	row := r.db.QueryRow(ctx, query, id, patientID)

	var p domain.TreatmentPlan
	err := row.Scan(&p.ID, &p.PausedAt, &p.PauseUntil)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return nil, ErrTreatmentPlanNotEligible
		}
		return nil, err
	}
	return &p, nil
}

// Cancel marks the plan as CANCELLED. Allowed from ACTIVE or PAUSED.
func (r *treatmentPlanRepositoryImpl) Cancel(ctx context.Context, id, patientID string) error {
	query := `
		UPDATE treatment_plans
		SET    status = 'CANCELLED'
		WHERE  id = $1 AND patient_id = $2 AND status IN ('ACTIVE', 'PAUSED')`

	tag, err := r.db.Exec(ctx, query, id, patientID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrTreatmentPlanNotEligible
	}
	return nil
}

// GetActivePlansByTherapistID fetches lightweight details of active plans and joins the users table to get the patient name.
func (r *treatmentPlanRepositoryImpl) GetActivePlansByTherapistID(ctx context.Context, therapistID string) ([]*domain.ActiveTreatmentPlanDTO, error) {
	query := `
		SELECT tp.id, COALESCE(u.name, 'Unknown Patient'), tp.therapy_type, tp.total_sessions, tp.sessions_completed
		FROM treatment_plans tp
		JOIN users u ON tp.patient_id = u.id
		WHERE tp.therapist_id = $1 AND tp.status = 'ACTIVE'
		ORDER BY tp.created_at DESC`

	rows, err := r.db.Query(ctx, query, therapistID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var plans []*domain.ActiveTreatmentPlanDTO
	for rows.Next() {
		var p domain.ActiveTreatmentPlanDTO
		if err := rows.Scan(
			&p.PlanID,
			&p.PatientName,
			&p.TherapyType,
			&p.TotalSessions,
			&p.SessionsCompleted,
		); err != nil {
			return nil, err
		}
		plans = append(plans, &p)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Return an empty array instead of null if there are no active plans
	if plans == nil {
		plans = []*domain.ActiveTreatmentPlanDTO{}
	}

	return plans, nil
}
