package patient

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PatientRepository interface {
	GetByID(ctx context.Context, userID string) (*PatientProfile, error)
	Upsert(ctx context.Context, profile *PatientProfile) error
}

type AddressRepository interface {
	GetSavedAddresses(ctx context.Context, userID string) ([]*Address, error)
	Create(ctx context.Context, address *Address) error
	Delete(ctx context.Context, id string) error
}

type patientRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewPatientRepository(db *pgxpool.Pool) PatientRepository {
	return &patientRepositoryImpl{db: db}
}

func (r *patientRepositoryImpl) GetByID(ctx context.Context, userID string) (*PatientProfile, error) {
	query := `SELECT user_id, address_line1, address_line2, landmark, city, state, postal_code, latitude, longitude, medical_history, emergency_contact_name, emergency_contact_phone_e164, preferred_therapist_gender, created_at, updated_at
	          FROM patient_profiles WHERE user_id=$1`

	row := r.db.QueryRow(ctx, query, userID)

	var p PatientProfile
	err := row.Scan(
		&p.UserID, &p.AddressLine1, &p.AddressLine2, &p.Landmark, &p.City, &p.State, &p.PostalCode,
		&p.Latitude, &p.Longitude, &p.MedicalHistory, &p.EmergencyContactName, &p.EmergencyContactPhoneE164,
		&p.PreferredTherapistGender, &p.CreatedAt, &p.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("patient profile not found")
		}
		return nil, err
	}

	return &p, nil
}

func (r *patientRepositoryImpl) Upsert(ctx context.Context, p *PatientProfile) error {
	query := `
		INSERT INTO patient_profiles (user_id, address_line1, address_line2, landmark, city, state, postal_code, latitude, longitude, medical_history, emergency_contact_name, emergency_contact_phone_e164, preferred_therapist_gender)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (user_id) DO UPDATE SET
			address_line1 = EXCLUDED.address_line1,
			address_line2 = EXCLUDED.address_line2,
			landmark = EXCLUDED.landmark,
			city = EXCLUDED.city,
			state = EXCLUDED.state,
			postal_code = EXCLUDED.postal_code,
			latitude = EXCLUDED.latitude,
			longitude = EXCLUDED.longitude,
			medical_history = EXCLUDED.medical_history,
			emergency_contact_name = EXCLUDED.emergency_contact_name,
			emergency_contact_phone_e164 = EXCLUDED.emergency_contact_phone_e164,
			preferred_therapist_gender = EXCLUDED.preferred_therapist_gender,
			updated_at = NOW()`

	_, err := r.db.Exec(ctx, query,
		p.UserID, p.AddressLine1, p.AddressLine2, p.Landmark, p.City, p.State, p.PostalCode,
		p.Latitude, p.Longitude, p.MedicalHistory, p.EmergencyContactName, p.EmergencyContactPhoneE164,
		p.PreferredTherapistGender,
	)
	return err
}

type addressRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewAddressRepository(db *pgxpool.Pool) AddressRepository {
	return &addressRepositoryImpl{db: db}
}

func (r *addressRepositoryImpl) GetSavedAddresses(ctx context.Context, userID string) ([]*Address, error) {
	query := `SELECT id, user_id, label, full_address, landmark, city, postal_code, latitude, longitude, is_default, created_at, updated_at
	          FROM user_addresses WHERE user_id=$1 AND is_active=TRUE`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var addresses []*Address
	for rows.Next() {
		var a Address
		err := rows.Scan(
			&a.ID, &a.UserID, &a.Label, &a.FullAddress, &a.Landmark, &a.City, &a.PostalCode,
			&a.Latitude, &a.Longitude, &a.IsDefault, &a.CreatedAt, &a.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		addresses = append(addresses, &a)
	}

	return addresses, nil
}

func (r *addressRepositoryImpl) Create(ctx context.Context, a *Address) error {
	query := `INSERT INTO user_addresses (user_id, label, full_address, landmark, city, postal_code, latitude, longitude, is_default)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := r.db.Exec(ctx, query, a.UserID, a.Label, a.FullAddress, a.Landmark, a.City, a.PostalCode, a.Latitude, a.Longitude, a.IsDefault)
	return err
}

func (r *addressRepositoryImpl) Delete(ctx context.Context, id string) error {
	query := `UPDATE user_addresses SET is_active=FALSE, updated_at=NOW() WHERE id=$1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}
