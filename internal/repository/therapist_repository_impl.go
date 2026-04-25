package repository

import (
	"context"
	"errors"

	"github.com/elvis902/physio-backend/internal/domain"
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

func (r *therapistRepositoryImpl) GetByUserID(ctx context.Context, userID string) (*domain.Therapist, error) {
	query := `
		SELECT 
			tp.user_id, u.name, COALESCE(u.profile_pic_url, ''), 
			COALESCE(tp.gender, ''), COALESCE(tp.address_text, ''), 
			tp.latitude, tp.longitude, COALESCE(tp.qualification, ''), tp.experience_years, 
			tp.is_verified, tp.status, tp.commission_profile, tp.unfulfilled_count,
			tp.is_visible_for_matching, tp.is_accepting_new_patients, COALESCE(tp.internal_notes, ''),
			tp.created_at, tp.updated_at
		FROM therapist_profiles tp
		JOIN users u ON tp.user_id = u.id
		WHERE tp.user_id = $1
	`

	var t domain.Therapist
	err := r.db.QueryRow(ctx, query, userID).Scan(
		&t.UserID, &t.Name, &t.ProfilePictureURL, &t.Gender, &t.AddressText,
		&t.Latitude, &t.Longitude, &t.Qualification, &t.ExperienceYears,
		&t.IsVerified, &t.Status, &t.CommissionProfile, &t.UnfulfilledCount,
		&t.IsVisibleForMatching, &t.IsAcceptingNewPatients, &t.InternalNotes,
		&t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("therapist profile not found")
		}
		return nil, err
	}
	t.ID = t.UserID // Using UserID as ID since it's the PK
	return &t, nil
}

func (r *therapistRepositoryImpl) AdminUpdate(ctx context.Context, userID string, req *domain.AdminUpdateTherapistRequest) (*domain.Therapist, error) {
	query := `
		UPDATE therapist_profiles
		SET
			status                     = COALESCE($2, status),
			is_verified                = COALESCE($3, is_verified),
			commission_profile         = COALESCE($4, commission_profile),
			is_visible_for_matching    = COALESCE($5, is_visible_for_matching),
			is_accepting_new_patients  = COALESCE($6, is_accepting_new_patients),
			internal_notes             = COALESCE($7, internal_notes),
			updated_at                 = NOW()
		WHERE user_id = $1
		RETURNING user_id
	`
	_, err := r.db.Exec(ctx, query, 
		userID, 
		req.Status, 
		req.IsVerified, 
		req.CommissionProfile,
		req.IsVisibleForMatching,
		req.IsAcceptingNewPatients,
		req.InternalNotes,
	)
	if err != nil {
		return nil, err
	}

	return r.GetByUserID(ctx, userID)
}

func (r *therapistRepositoryImpl) UpdateStatus(ctx context.Context, userID string, status domain.TherapistStatus, reason *string) error {
	query := `
		UPDATE therapist_profiles
		SET
			status       = $2,
			updated_at   = NOW()
		WHERE user_id = $1
	`
	_, err := r.db.Exec(ctx, query, userID, status)
	return err
}
