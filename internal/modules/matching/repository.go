package matching

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MatchingRepository interface {
	CreateAttempt(ctx context.Context, attempt *MatchingAttempt) (*MatchingAttempt, error)
	GetAttempt(ctx context.Context, id string) (*MatchingAttempt, error)
	UpdateAttemptStatus(ctx context.Context, id string, status MatchingAttemptStatus) error
}

type matchingRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewMatchingRepository(db *pgxpool.Pool) MatchingRepository {
	return &matchingRepositoryImpl{db: db}
}

func (r *matchingRepositoryImpl) CreateAttempt(ctx context.Context, attempt *MatchingAttempt) (*MatchingAttempt, error) {
	query := `INSERT INTO booking_attempts (booking_request_id, therapist_id, status, expires_at) VALUES ($1, $2, $3, $4) RETURNING id, created_at`
	err := r.db.QueryRow(ctx, query, attempt.BookingRequestID, attempt.TherapistID, string(attempt.Status), attempt.ExpiresAt).Scan(&attempt.ID, &attempt.CreatedAt)
	if err != nil {
		return nil, err
	}
	return attempt, nil
}

func (r *matchingRepositoryImpl) GetAttempt(ctx context.Context, id string) (*MatchingAttempt, error) {
	query := `SELECT id, booking_request_id, therapist_id, status, expires_at, created_at, updated_at FROM booking_attempts WHERE id=$1`
	var a MatchingAttempt
	var status string
	err := r.db.QueryRow(ctx, query, id).Scan(&a.ID, &a.BookingRequestID, &a.TherapistID, &status, &a.ExpiresAt, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("matching attempt not found")
		}
		return nil, err
	}
	a.Status = MatchingAttemptStatus(status)
	return &a, nil
}

func (r *matchingRepositoryImpl) UpdateAttemptStatus(ctx context.Context, id string, status MatchingAttemptStatus) error {
	query := `UPDATE booking_attempts SET status=$2, updated_at=NOW() WHERE id=$1`
	_, err := r.db.Exec(ctx, query, id, string(status))
	return err
}
