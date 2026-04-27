package repository

import (
	"context"
	"errors"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type patientRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewPatientRepository(db *pgxpool.Pool) PatientRepository {
	return &patientRepositoryImpl{db: db}
}

func (r *patientRepositoryImpl) GetByID(ctx context.Context, userID string) (*domain.PatientProfile, error) {
	query := `
		SELECT 
			user_id, COALESCE(address_line1, ''), COALESCE(address_line2, ''), 
			COALESCE(landmark, ''), COALESCE(city, ''), COALESCE(state, ''), 
			COALESCE(postal_code, ''), COALESCE(latitude, 0), COALESCE(longitude, 0), 
			COALESCE(medical_notes, ''), COALESCE(emergency_contact_name, ''), 
			COALESCE(emergency_contact_phone_e164, ''), COALESCE(preferred_therapist_gender, ''),
			created_at, updated_at
		FROM patient_profiles
		WHERE user_id = $1
	`

	var p domain.PatientProfile
	err := r.db.QueryRow(ctx, query, userID).Scan(
		&p.UserID, &p.AddressLine1, &p.AddressLine2,
		&p.Landmark, &p.City, &p.State,
		&p.PostalCode, &p.Latitude, &p.Longitude,
		&p.MedicalHistory, &p.EmergencyContactName,
		&p.EmergencyContactPhoneE164, &p.PreferredTherapistGender,
		&p.CreatedAt, &p.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("patient profile not found")
		}
		return nil, err
	}

	return &p, nil
}

func (r *patientRepositoryImpl) Upsert(ctx context.Context, p *domain.PatientProfile) error {
	query := `
		INSERT INTO patient_profiles (
			user_id, address_line1, address_line2, landmark, city, state, 
			postal_code, latitude, longitude, medical_notes, 
			emergency_contact_name, emergency_contact_phone_e164, preferred_therapist_gender,
			updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, NOW())
		ON CONFLICT (user_id) DO UPDATE SET
			address_line1 = EXCLUDED.address_line1,
			address_line2 = EXCLUDED.address_line2,
			landmark = EXCLUDED.landmark,
			city = EXCLUDED.city,
			state = EXCLUDED.state,
			postal_code = EXCLUDED.postal_code,
			latitude = EXCLUDED.latitude,
			longitude = EXCLUDED.longitude,
			medical_notes = EXCLUDED.medical_notes,
			emergency_contact_name = EXCLUDED.emergency_contact_name,
			emergency_contact_phone_e164 = EXCLUDED.emergency_contact_phone_e164,
			preferred_therapist_gender = EXCLUDED.preferred_therapist_gender,
			updated_at = NOW()
	`

	_, err := r.db.Exec(ctx, query,
		p.UserID, p.AddressLine1, p.AddressLine2, p.Landmark, p.City, p.State,
		p.PostalCode, p.Latitude, p.Longitude, p.MedicalHistory,
		p.EmergencyContactName, p.EmergencyContactPhoneE164, p.PreferredTherapistGender,
	)

	return err
}
