package repository

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type addressRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewAddressRepository(db *pgxpool.Pool) AddressRepository {
	return &addressRepositoryImpl{db: db}
}

// GetSavedAddresses returns all saved addresses for a patient, newest first.
func (r *addressRepositoryImpl) GetSavedAddresses(ctx context.Context, patientID string) ([]*domain.Address, error) {
	query := `
		SELECT id, patient_id, line1, line2, city, state, pincode, lat, lng, created_at
		FROM   patient_saved_addresses
		WHERE  patient_id = $1
		ORDER  BY created_at DESC`

	rows, err := r.db.Query(ctx, query, patientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var addresses []*domain.Address
	for rows.Next() {
		var a domain.Address
		if err := rows.Scan(
			&a.ID,
			&a.PatientID,
			&a.Line1,
			&a.Line2,
			&a.City,
			&a.State,
			&a.Pincode,
			&a.Lat,
			&a.Lng,
			&a.CreatedAt,
		); err != nil {
			return nil, err
		}
		addresses = append(addresses, &a)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return addresses, nil
}

// GetAddressByID returns a saved address only if it belongs to the given patient.
// Returns an error if the address doesn't exist or belongs to a different patient.
func (r *addressRepositoryImpl) GetAddressByID(ctx context.Context, patientID, addressID string) (*domain.Address, error) {
	query := `
		SELECT id, patient_id, line1, line2, city, state, pincode, lat, lng, created_at
		FROM   patient_saved_addresses
		WHERE  id = $1 AND patient_id = $2`

	row := r.db.QueryRow(ctx, query, addressID, patientID)

	var a domain.Address
	err := row.Scan(
		&a.ID,
		&a.PatientID,
		&a.Line1,
		&a.Line2,
		&a.City,
		&a.State,
		&a.Pincode,
		&a.Lat,
		&a.Lng,
		&a.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &a, nil
}

// CreateAddress inserts a new saved address and returns the full persisted record.
func (r *addressRepositoryImpl) CreateAddress(ctx context.Context, patientID string, a *domain.Address) (*domain.Address, error) {
	query := `
		INSERT INTO patient_saved_addresses (patient_id, line1, line2, city, state, pincode, lat, lng)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, patient_id, line1, line2, city, state, pincode, lat, lng, created_at`

	row := r.db.QueryRow(ctx, query,
		patientID, a.Line1, a.Line2, a.City, a.State, a.Pincode, a.Lat, a.Lng,
	)

	var saved domain.Address
	err := row.Scan(
		&saved.ID,
		&saved.PatientID,
		&saved.Line1,
		&saved.Line2,
		&saved.City,
		&saved.State,
		&saved.Pincode,
		&saved.Lat,
		&saved.Lng,
		&saved.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &saved, nil
}
