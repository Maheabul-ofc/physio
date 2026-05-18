package session

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SessionRepository interface {
	Create(ctx context.Context, session *Session) (*Session, error)
	CreateWithTx(ctx context.Context, tx pgx.Tx, session *Session) (*Session, error)
	GetByID(ctx context.Context, id string) (*Session, error)
	ListByTreatmentPlanID(ctx context.Context, treatmentPlanID string) ([]*Session, error)
	UpdateStatus(ctx context.Context, id string, status SessionStatus) error
	VerifyStartOTP(ctx context.Context, id, otp string) error
	VerifyEndOTP(ctx context.Context, id, otp string, notes *string) error
	ShiftFutureSessions(ctx context.Context, treatmentPlanID string, shiftDays int) error
	CancelFutureSessions(ctx context.Context, treatmentPlanID string) error
}

type sessionRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewSessionRepository(db *pgxpool.Pool) SessionRepository {
	return &sessionRepositoryImpl{db: db}
}

func (r *sessionRepositoryImpl) Create(ctx context.Context, s *Session) (*Session, error) {
	query := `
		INSERT INTO sessions (
			treatment_plan_id, patient_id, therapist_id, session_number, 
			is_first_session, scheduled_at, start_otp, end_otp
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, status, created_at`
	
	err := r.db.QueryRow(ctx, query, 
		s.TreatmentPlanID, s.PatientID, s.TherapistID, s.SessionNumber, 
		s.IsFirstSession, s.ScheduledAt, s.StartOTP, s.EndOTP).Scan(&s.ID, &s.Status, &s.CreatedAt)
	
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (r *sessionRepositoryImpl) CreateWithTx(ctx context.Context, tx pgx.Tx, s *Session) (*Session, error) {
	query := `
		INSERT INTO sessions (
			treatment_plan_id, patient_id, therapist_id, session_number, 
			is_first_session, scheduled_at, start_otp, end_otp
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, status, created_at`

	err := tx.QueryRow(ctx, query,
		s.TreatmentPlanID, s.PatientID, s.TherapistID, s.SessionNumber,
		s.IsFirstSession, s.ScheduledAt, s.StartOTP, s.EndOTP).Scan(&s.ID, &s.Status, &s.CreatedAt)

	if err != nil {
		return nil, err
	}
	return s, nil
}

func (r *sessionRepositoryImpl) GetByID(ctx context.Context, id string) (*Session, error) {
	query := `SELECT id, treatment_plan_id, patient_id, therapist_id, session_number, status, scheduled_at, started_at, ended_at, therapist_notes FROM sessions WHERE id = $1`
	var s Session
	var status string
	err := r.db.QueryRow(ctx, query, id).Scan(
		&s.ID, &s.TreatmentPlanID, &s.PatientID, &s.TherapistID, &s.SessionNumber, &status, 
		&s.ScheduledAt, &s.StartedAt, &s.EndedAt, &s.TherapistNotes,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("session not found")
		}
		return nil, err
	}
	s.Status = SessionStatus(status)
	return &s, nil
}

func (r *sessionRepositoryImpl) ListByTreatmentPlanID(ctx context.Context, treatmentPlanID string) ([]*Session, error) {
	query := `SELECT id, session_number, status, scheduled_at, started_at, ended_at FROM sessions WHERE treatment_plan_id = $1 ORDER BY session_number ASC`
	rows, err := r.db.Query(ctx, query, treatmentPlanID)
	if err != nil { return nil, err }
	defer rows.Close()

	var sessions []*Session
	for rows.Next() {
		var s Session
		var status string
		if err := rows.Scan(&s.ID, &s.SessionNumber, &status, &s.ScheduledAt, &s.StartedAt, &s.EndedAt); err != nil {
			return nil, err
		}
		s.Status = SessionStatus(status)
		sessions = append(sessions, &s)
	}
	return sessions, nil
}

func (r *sessionRepositoryImpl) UpdateStatus(ctx context.Context, id string, status SessionStatus) error {
	_, err := r.db.Exec(ctx, "UPDATE sessions SET status = $2, updated_at = NOW() WHERE id = $1", id, string(status))
	return err
}

func (r *sessionRepositoryImpl) VerifyStartOTP(ctx context.Context, id, otp string) error {
	query := `UPDATE sessions SET status = 'STARTED', started_at = NOW(), updated_at = NOW() WHERE id = $1 AND start_otp = $2 AND status = 'SCHEDULED'`
	tag, err := r.db.Exec(ctx, query, id, otp)
	if err != nil { return err }
	if tag.RowsAffected() == 0 { return errors.New("invalid OTP or session already started") }
	return nil
}

func (r *sessionRepositoryImpl) VerifyEndOTP(ctx context.Context, id, otp string, notes *string) error {
	query := `UPDATE sessions SET status = 'COMPLETED', ended_at = NOW(), therapist_notes = $3, updated_at = NOW() WHERE id = $1 AND end_otp = $2 AND status = 'STARTED'`
	tag, err := r.db.Exec(ctx, query, id, otp, notes)
	if err != nil { return err }
	if tag.RowsAffected() == 0 { return errors.New("invalid OTP or session status") }
	return nil
}

func (r *sessionRepositoryImpl) ShiftFutureSessions(ctx context.Context, treatmentPlanID string, shiftDays int) error {
	query := `UPDATE sessions SET scheduled_at = scheduled_at + ($2 || ' days')::interval WHERE treatment_plan_id = $1 AND status = 'SCHEDULED'`
	_, err := r.db.Exec(ctx, query, treatmentPlanID, shiftDays)
	return err
}

func (r *sessionRepositoryImpl) CancelFutureSessions(ctx context.Context, treatmentPlanID string) error {
	query := `UPDATE sessions SET status = 'CANCELLED', updated_at = NOW() WHERE treatment_plan_id = $1 AND status = 'SCHEDULED'`
	_, err := r.db.Exec(ctx, query, treatmentPlanID)
	return err
}
