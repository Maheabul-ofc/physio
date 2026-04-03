package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

type therapistRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewTherapistRepository(db *pgxpool.Pool) TherapistRepository {
	return &therapistRepositoryImpl{db: db}
}

// Method 1: For the Balance API
func (r *therapistRepositoryImpl) GetBalanceByTherapistID(ctx context.Context, therapistID string) (decimal.Decimal, error) {
	var balance decimal.Decimal
	err := r.db.QueryRow(ctx, "SELECT balance FROM therapist_balances WHERE therapist_id = $1", therapistID).Scan(&balance)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return decimal.Zero, nil // Return 0 for new therapist
		}
		return decimal.Decimal{}, err
	}
	return balance, nil
}

// Method 2: For the Stats API (Missed Sessions)
func (r *therapistRepositoryImpl) GetMissedSessionsCount(ctx context.Context, therapistID string) (int, error) {
	var missedCount int
	err := r.db.QueryRow(ctx, "SELECT unfulfilled_count FROM therapists WHERE id = $1", therapistID).Scan(&missedCount)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, err
	}
	return missedCount, nil
}
