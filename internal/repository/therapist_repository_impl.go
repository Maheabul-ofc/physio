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
	err := r.db.QueryRow(ctx, "SELECT unfulfilled_count FROM therapist_profiles WHERE user_id = $1", therapistID).Scan(&missedCount)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, err
	}
	return missedCount, nil
}

func (r *therapistRepositoryImpl) GetProfileByUserID(ctx context.Context, userID string) (*domain.TherapistProfile, error) {
	var profile domain.TherapistProfile
	var specs, langs []string
	var status string

	err := r.db.QueryRow(ctx, `
		SELECT 
			id, user_id, COALESCE(registration_number, ''), 
			COALESCE(years_of_experience, 0), COALESCE(qualification_level, ''), 
			COALESCE(specializations, '[]'::jsonb), COALESCE(bio, ''), 
			COALESCE(languages_spoken, '[]'::jsonb), consultation_mode, 
			COALESCE(default_service_radius_km, 0), approval_status, is_verified, 
			is_visible_for_matching, is_accepting_new_patients, 
			created_at, updated_at
		FROM therapist_profiles 
		WHERE user_id = $1
	`, userID).Scan(
		&profile.ID, &profile.UserID, &profile.RegistrationNumber, &profile.YearsOfExperience, &profile.QualificationLevel,
		&specs, &profile.Bio, &langs, &profile.ConsultationMode,
		&profile.DefaultServiceRadiusKM, &status, &profile.IsVerified,
		&profile.IsVisibleForMatching, &profile.IsAcceptingNewPatients,
		&profile.CreatedAt, &profile.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("therapist profile not found")
		}
		return nil, err
	}

	// Map collections and enums
	profile.Specializations = specs
	profile.LanguagesSpoken = langs
	profile.ApprovalStatus = domain.TherapistStatus(status)


	// Fetch Service Areas
	rows, err := r.db.Query(ctx, `
		SELECT id, city, locality, postal_code, latitude, longitude, radius_km
		FROM therapist_service_areas
		WHERE therapist_profile_id = $1
	`, profile.ID)
	if err == nil {
		defer rows.Close()
		profile.ServiceAreas = []domain.ServiceArea{}
		for rows.Next() {
			var sa domain.ServiceArea
			if err := rows.Scan(&sa.ID, &sa.City, &sa.Locality, &sa.PostalCode, &sa.Latitude, &sa.Longitude, &sa.RadiusKM); err == nil {
				profile.ServiceAreas = append(profile.ServiceAreas, sa)
			}
		}
	}

	// Fetch Availability Templates
	rows, err = r.db.Query(ctx, `
		SELECT id, day_of_week, start_time::text, end_time::text, is_active
		FROM therapist_availability_templates
		WHERE therapist_profile_id = $1
	`, profile.ID)
	if err == nil {
		defer rows.Close()
		profile.AvailabilityTemplates = []domain.AvailabilityTmp{}
		for rows.Next() {
			var at domain.AvailabilityTmp
			if err := rows.Scan(&at.ID, &at.DayOfWeek, &at.StartTime, &at.EndTime, &at.IsActive); err == nil {
				profile.AvailabilityTemplates = append(profile.AvailabilityTemplates, at)
			}
		}
	}

	return &profile, nil
}

func (r *therapistRepositoryImpl) UpsertProfile(ctx context.Context, userID string, req *domain.UpdateTherapistProfileRequest) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var profileID string
	// 1. Upsert therapist_profiles
	// Using INSERT ... ON CONFLICT (user_id) DO UPDATE
	err = tx.QueryRow(ctx, `
		INSERT INTO therapist_profiles (
			user_id, registration_number, years_of_experience, qualification_level, 
			specializations, bio, languages_spoken, default_service_radius_km, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, NOW()
		)
		ON CONFLICT (user_id) DO UPDATE SET
			registration_number = EXCLUDED.registration_number,
			years_of_experience = EXCLUDED.years_of_experience,
			qualification_level = EXCLUDED.qualification_level,
			specializations = EXCLUDED.specializations,
			bio = EXCLUDED.bio,
			languages_spoken = EXCLUDED.languages_spoken,
			default_service_radius_km = EXCLUDED.default_service_radius_km,
			updated_at = NOW()
		RETURNING id
	`, userID, req.RegistrationNumber, req.YearsOfExperience, req.QualificationLevel,
		req.Specializations, req.Bio, req.LanguagesSpoken, req.DefaultServiceRadiusKM,
	).Scan(&profileID)

	if err != nil {
		return err
	}

	// 2. Replace Service Areas
	_, err = tx.Exec(ctx, "DELETE FROM therapist_service_areas WHERE therapist_profile_id = $1", profileID)
	if err != nil {
		return err
	}

	for _, sa := range req.ServiceAreas {
		_, err = tx.Exec(ctx, `
			INSERT INTO therapist_service_areas (
				therapist_profile_id, city, locality, postal_code, latitude, longitude, radius_km, is_primary
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`, profileID, sa.City, sa.Locality, sa.PostalCode, sa.Latitude, sa.Longitude, sa.RadiusKM, sa.IsPrimary)
		if err != nil {
			return err
		}
	}

	// 3. Replace Availability Templates
	_, err = tx.Exec(ctx, "DELETE FROM therapist_availability_templates WHERE therapist_profile_id = $1", profileID)
	if err != nil {
		return err
	}

	for _, at := range req.AvailabilityTemplates {
		_, err = tx.Exec(ctx, `
			INSERT INTO therapist_availability_templates (
				therapist_profile_id, day_of_week, start_time, end_time, is_active
			) VALUES ($1, $2, $3, $4, $5)
		`, profileID, at.DayOfWeek, at.StartTime, at.EndTime, at.IsActive)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *therapistRepositoryImpl) SubmitProfile(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE therapist_profiles 
		SET approval_status = 'PENDING_REVIEW', updated_at = NOW() 
		WHERE user_id = $1 AND approval_status = 'DRAFT'
	`, userID)
	return err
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
