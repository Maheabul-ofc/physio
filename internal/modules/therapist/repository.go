package therapist

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

type TherapistRepository interface {
	GetBalanceByTherapistID(ctx context.Context, therapistID string) (decimal.Decimal, error)
	GetProfileByUserID(ctx context.Context, userID string) (*TherapistProfile, error)
	UpsertProfile(ctx context.Context, userID string, req *UpdateTherapistProfileRequest) error
	SubmitProfile(ctx context.Context, userID string) error
	GetByUserID(ctx context.Context, userID string) (*Therapist, error)
	UpdateStatus(ctx context.Context, userID string, status TherapistStatus, reason *string) error
	AdminUpdate(ctx context.Context, userID string, req *AdminUpdateTherapistRequest) (*Therapist, error)
}

type therapistRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewTherapistRepository(db *pgxpool.Pool) TherapistRepository {
	return &therapistRepositoryImpl{db: db}
}

func (r *therapistRepositoryImpl) GetBalanceByTherapistID(ctx context.Context, therapistID string) (decimal.Decimal, error) {
	var balance decimal.Decimal
	err := r.db.QueryRow(ctx, "SELECT balance FROM therapist_balances WHERE therapist_id = $1", therapistID).Scan(&balance)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return decimal.Zero, nil
		}
		return decimal.Decimal{}, err
	}
	return balance, nil
}

func (r *therapistRepositoryImpl) GetProfileByUserID(ctx context.Context, userID string) (*TherapistProfile, error) {
	var p TherapistProfile
	var status string

	err := r.db.QueryRow(ctx, `
		SELECT 
			id, user_id, COALESCE(registration_number, ''), 
			COALESCE(years_of_experience, 0), COALESCE(qualification_level, ''), 
			COALESCE(specializations, '[]'::jsonb), COALESCE(bio, ''), 
			COALESCE(languages_spoken, '[]'::jsonb), consultation_mode, 
			COALESCE(default_service_radius_km, 0), approval_status, is_verified, 
			created_at, updated_at
		FROM therapist_profiles 
		WHERE user_id = $1
	`, userID).Scan(
		&p.ID, &p.UserID, &p.RegistrationNumber, &p.YearsOfExperience, &p.QualificationLevel,
		&p.Specializations, &p.Bio, &p.LanguagesSpoken, &p.ConsultationMode,
		&p.DefaultServiceRadiusKM, &status, &p.IsVerified,
		&p.CreatedAt, &p.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("therapist profile not found")
		}
		return nil, err
	}

	p.ApprovalStatus = TherapistStatus(status)

	// Fetch Service Areas
	rows, err := r.db.Query(ctx, `
		SELECT id, city, locality, postal_code, latitude, longitude, radius_km, is_primary
		FROM therapist_service_areas
		WHERE therapist_profile_id = $1
	`, p.ID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var sa ServiceArea
			if err := rows.Scan(&sa.ID, &sa.City, &sa.Locality, &sa.PostalCode, &sa.Latitude, &sa.Longitude, &sa.RadiusKM, &sa.IsPrimary); err == nil {
				p.ServiceAreas = append(p.ServiceAreas, sa)
			}
		}
	}

	// Fetch Availability Templates
	rows, err = r.db.Query(ctx, `
		SELECT id, day_of_week, start_time::text, end_time::text, is_active
		FROM therapist_availability_templates
		WHERE therapist_profile_id = $1
	`, p.ID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var at AvailabilityTmp
			if err := rows.Scan(&at.ID, &at.DayOfWeek, &at.StartTime, &at.EndTime, &at.IsActive); err == nil {
				p.AvailabilityTemplates = append(p.AvailabilityTemplates, at)
			}
		}
	}

	return &p, nil
}

func (r *therapistRepositoryImpl) UpsertProfile(ctx context.Context, userID string, req *UpdateTherapistProfileRequest) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var profileID string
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

	// Replace Service Areas
	_, err = tx.Exec(ctx, "DELETE FROM therapist_service_areas WHERE therapist_profile_id = $1", profileID)
	if err != nil {
		return err
	}
	for _, sa := range req.ServiceAreas {
		_, err = tx.Exec(ctx, `
			INSERT INTO therapist_service_areas (therapist_profile_id, city, locality, postal_code, latitude, longitude, radius_km, is_primary)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`, profileID, sa.City, sa.Locality, sa.PostalCode, sa.Latitude, sa.Longitude, sa.RadiusKM, sa.IsPrimary)
		if err != nil {
			return err
		}
	}

	// Replace Availability Templates
	_, err = tx.Exec(ctx, "DELETE FROM therapist_availability_templates WHERE therapist_profile_id = $1", profileID)
	if err != nil {
		return err
	}
	for _, at := range req.AvailabilityTemplates {
		_, err = tx.Exec(ctx, `
			INSERT INTO therapist_availability_templates (therapist_profile_id, day_of_week, start_time, end_time, is_active)
			VALUES ($1, $2, $3, $4, $5)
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

func (r *therapistRepositoryImpl) GetByUserID(ctx context.Context, userID string) (*Therapist, error) {
	var t Therapist
	var status string
	err := r.db.QueryRow(ctx, `
		SELECT user_id, status, is_verified, is_visible_for_matching, is_accepting_new_patients, internal_notes, created_at, updated_at
		FROM therapist_profiles
		WHERE user_id = $1
	`, userID).Scan(
		&t.UserID, &status, &t.IsVerified, &t.IsVisibleForMatching, &t.IsAcceptingNewPatients, &t.InternalNotes,
		&t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("therapist profile not found")
		}
		return nil, err
	}
	t.Status = TherapistStatus(status)
	t.ID = t.UserID

	// Fetch balance
	balance, _ := r.GetBalanceByTherapistID(ctx, userID)
	t.Balance = balance

	return &t, nil
}

func (r *therapistRepositoryImpl) UpdateStatus(ctx context.Context, userID string, status TherapistStatus, reason *string) error {
	_, err := r.db.Exec(ctx, "UPDATE therapist_profiles SET approval_status = $2, updated_at = NOW() WHERE user_id = $1", userID, string(status))
	return err
}

func (r *therapistRepositoryImpl) AdminUpdate(ctx context.Context, userID string, req *AdminUpdateTherapistRequest) (*Therapist, error) {
	query := `
		UPDATE therapist_profiles
		SET
			approval_status          = COALESCE($2, approval_status),
			is_verified              = COALESCE($3, is_verified),
			is_visible_for_matching  = COALESCE($4, is_visible_for_matching),
			is_accepting_new_patients = COALESCE($5, is_accepting_new_patients),
			internal_notes           = COALESCE($6, internal_notes),
			updated_at               = NOW()
		WHERE user_id = $1
	`
	_, err := r.db.Exec(ctx, query, userID, req.Status, req.IsVerified, req.IsVisibleForMatching, req.IsAcceptingNewPatients, req.InternalNotes)
	if err != nil {
		return nil, err
	}
	return r.GetByUserID(ctx, userID)
}
