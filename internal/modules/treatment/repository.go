package treatment

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TreatmentRepository interface {
	GetByIDForPatient(ctx context.Context, id, patientID string) (*TreatmentPlan, error)
	Pause(ctx context.Context, id, patientID string, pauseUntil *time.Time) error
	Resume(ctx context.Context, id, patientID string) (*TreatmentPlan, error)
	Cancel(ctx context.Context, id, patientID string) error
	CreateExtension(ctx context.Context, req *ExtensionRequest) error
	UpdateExtensionStatus(ctx context.Context, id string, status ExtensionStatus, rejectReason *string) error
	Create(ctx context.Context, tx pgx.Tx, plan *TreatmentPlan) (*TreatmentPlan, error)
}

type treatmentRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewTreatmentRepository(db *pgxpool.Pool) TreatmentRepository {
	return &treatmentRepositoryImpl{db: db}
}

func (r *treatmentRepositoryImpl) GetByIDForPatient(ctx context.Context, id, patientID string) (*TreatmentPlan, error) {
	query := `
		SELECT 
			id, booking_request_id, patient_id, therapist_id, therapy_type, status,
			total_sessions, sessions_completed, frequency_interval_days,
			start_date, end_date, paused_at, pause_until, created_at, updated_at
		FROM treatment_plans
		WHERE id = $1 AND patient_id = $2`

	var p TreatmentPlan
	var status string
	err := r.db.QueryRow(ctx, query, id, patientID).Scan(
		&p.ID, &p.BookingRequestID, &p.PatientID, &p.TherapistID, &p.TherapyType, &status,
		&p.TotalSessions, &p.SessionsCompleted, &p.FrequencyIntervalDays,
		&p.StartDate, &p.EndDate, &p.PausedAt, &p.PauseUntil, &p.CreatedAt, &p.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("treatment plan not found")
		}
		return nil, err
	}
	p.Status = TreatmentStatus(status)
	return &p, nil
}

func (r *treatmentRepositoryImpl) Pause(ctx context.Context, id, patientID string, pauseUntil *time.Time) error {
	query := `
		UPDATE treatment_plans 
		SET status = 'PAUSED', paused_at = NOW(), pause_until = $3, updated_at = NOW()
		WHERE id = $1 AND patient_id = $2 AND status = 'ACTIVE'`
	
	_, err := r.db.Exec(ctx, query, id, patientID, pauseUntil)
	return err
}

func (r *treatmentRepositoryImpl) Resume(ctx context.Context, id, patientID string) (*TreatmentPlan, error) {
	query := `
		UPDATE treatment_plans 
		SET status = 'ACTIVE', pause_until = NULL, updated_at = NOW()
		WHERE id = $1 AND patient_id = $2 AND status = 'PAUSED'
		RETURNING id, paused_at`

	var p TreatmentPlan
	err := r.db.QueryRow(ctx, query, id, patientID).Scan(&p.ID, &p.PausedAt)
	if err != nil {
		return nil, err
	}
	
	// Reset paused_at in DB
	_, _ = r.db.Exec(ctx, "UPDATE treatment_plans SET paused_at = NULL WHERE id = $1", id)

	return &p, nil
}

func (r *treatmentRepositoryImpl) Cancel(ctx context.Context, id, patientID string) error {
	query := `
		UPDATE treatment_plans 
		SET status = 'CANCELLED', updated_at = NOW()
		WHERE id = $1 AND patient_id = $2 AND status IN ('ACTIVE', 'PAUSED')`
	
	_, err := r.db.Exec(ctx, query, id, patientID)
	return err
}

func (r *treatmentRepositoryImpl) CreateExtension(ctx context.Context, req *ExtensionRequest) error {
	query := `
		INSERT INTO extension_requests (
			treatment_plan_id, requested_sessions, frequency_interval_days, 
			first_session_start_date, reason
		) VALUES ($1, $2, $3, $4, $5)`
	
	_, err := r.db.Exec(ctx, query, 
		req.TreatmentPlanID, req.RequestedSessions, req.FrequencyIntervalDays, 
		req.FirstSessionStartDate, req.Reason)
	return err
}

func (r *treatmentRepositoryImpl) UpdateExtensionStatus(ctx context.Context, id string, status ExtensionStatus, rejectReason *string) error {
	query := `
		UPDATE extension_requests 
		SET status = $2, reject_reason = $3, updated_at = NOW()
		WHERE id = $1`
	
	_, err := r.db.Exec(ctx, query, id, string(status), rejectReason)
	return err
}

func (r *treatmentRepositoryImpl) Create(ctx context.Context, tx pgx.Tx, plan *TreatmentPlan) (*TreatmentPlan, error) {
	query := `
		INSERT INTO treatment_plans (
			booking_request_id, patient_id, therapist_id, therapy_type, status,
			total_sessions, sessions_completed, frequency_interval_days,
			start_date
		) VALUES ($1, $2, $3, $4, 'ACTIVE', $5, 0, $6, $7)
		RETURNING id, created_at, updated_at`

	err := tx.QueryRow(ctx, query,
		plan.BookingRequestID, plan.PatientID, plan.TherapistID, plan.TherapyType,
		plan.TotalSessions, plan.FrequencyIntervalDays, plan.StartDate,
	).Scan(&plan.ID, &plan.CreatedAt, &plan.UpdatedAt)

	if err != nil {
		return nil, err
	}
	plan.Status = "ACTIVE"
	return plan, nil
}
