package repository

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type sessionRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewSessionRepository(db *pgxpool.Pool) SessionRepository {
	return &sessionRepositoryImpl{db: db}
}

// Create inserts a new session within the provided transaction.
func (r *sessionRepositoryImpl) Create(ctx context.Context, tx pgx.Tx, session *domain.Session) (*domain.Session, error) {
	query := `
		INSERT INTO sessions
			(treatment_plan_id, patient_id, therapist_id,
			 session_number, is_first_session, scheduled_at,
			 start_otp, end_otp)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, status, created_at`

	row := tx.QueryRow(ctx, query,
		session.TreatmentPlanID,
		session.PatientID,
		session.TherapistID,
		session.SessionNumber,
		session.IsFirstSession,
		session.ScheduledAt,
		session.StartOTP,
		session.EndOTP,
	)

	err := row.Scan(&session.ID, &session.Status, &session.CreatedAt)
	if err != nil {
		return nil, err
	}

	return session, nil
}

// ListByTreatmentPlanID returns all sessions for a treatment plan, ordered by session number.
func (r *sessionRepositoryImpl) ListByTreatmentPlanID(ctx context.Context, treatmentPlanID string) ([]*domain.Session, error) {
	query := `
		SELECT id, treatment_plan_id, patient_id, therapist_id,
		       session_number, is_first_session, status, scheduled_at,
		       start_otp, end_otp, otp_verified_start_at, otp_verified_end_at,
		       started_at, completed_at,
		       therapist_notes, cancellation_reason,
		       rescheduled_from_session_id, created_at
		FROM   sessions
		WHERE  treatment_plan_id = $1
		ORDER  BY session_number ASC`

	rows, err := r.db.Query(ctx, query, treatmentPlanID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []*domain.Session
	for rows.Next() {
		var s domain.Session
		if err := rows.Scan(
			&s.ID,
			&s.TreatmentPlanID,
			&s.PatientID,
			&s.TherapistID,
			&s.SessionNumber,
			&s.IsFirstSession,
			&s.Status,
			&s.ScheduledAt,
			&s.StartOTP,
			&s.EndOTP,
			&s.OTPVerifiedStartAt,
			&s.OTPVerifiedEndAt,
			&s.StartedAt,
			&s.CompletedAt,
			&s.TherapistNotes,
			&s.CancellationReason,
			&s.RescheduledFromSessionID,
			&s.CreatedAt,
		); err != nil {
			return nil, err
		}
		sessions = append(sessions, &s)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return sessions, nil
}

// ShiftFutureSessions shifts all future SCHEDULED sessions forward by shiftDays.
// Called on treatment plan resume to move sessions past the pause duration.
func (r *sessionRepositoryImpl) ShiftFutureSessions(ctx context.Context, treatmentPlanID string, shiftDays int) error {
	query := `
		UPDATE sessions
		SET    scheduled_at = scheduled_at + ($2 * INTERVAL '1 day')
		WHERE  treatment_plan_id = $1
		  AND  status = 'SCHEDULED'
		  AND  scheduled_at > NOW()`

	_, err := r.db.Exec(ctx, query, treatmentPlanID, shiftDays)
	return err
}

// CancelFutureSessions marks all future SCHEDULED sessions as CANCELLED.
// Called when the treatment plan itself is cancelled.
func (r *sessionRepositoryImpl) CancelFutureSessions(ctx context.Context, treatmentPlanID string) error {
	query := `
		UPDATE sessions
		SET    status              = 'CANCELLED',
		       cancellation_reason = 'Treatment plan cancelled'
		WHERE  treatment_plan_id = $1
		  AND  status = 'SCHEDULED'
		  AND  scheduled_at > NOW()`

	_, err := r.db.Exec(ctx, query, treatmentPlanID)
	return err
}
