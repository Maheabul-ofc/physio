package repository

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type bookingRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewBookingRepository(db *pgxpool.Pool) BookingRepository {
	return &bookingRepositoryImpl{db: db}
}

// Create inserts a new booking request row and returns the full persisted record.
func (r *bookingRepositoryImpl) Create(ctx context.Context, req *domain.BookingRequest) (*domain.BookingRequest, error) {
	query := `
		INSERT INTO booking_requests
			(patient_id, address_id, patient_name, therapy_type, patient_gender, allow_male_therapist,
			 preferred_date, time_slot, symptoms)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, status, created_at`

	row := r.db.QueryRow(ctx, query,
		req.PatientID,
		req.AddressID,
		req.PatientName,
		req.TherapyType,
		req.PatientGender,
		req.AllowMaleTherapist,
		req.PreferredDate,
		req.TimeSlot,
		req.Symptoms,
	)

	err := row.Scan(&req.ID, &req.Status, &req.CreatedAt)
	if err != nil {
		return nil, err
	}

	return req, nil
}

// GetByID returns a booking only if it belongs to the given patient.
func (r *bookingRepositoryImpl) GetByID(ctx context.Context, id, patientID string) (*domain.BookingRequest, error) {
	query := `
		SELECT id, patient_id, address_id, patient_name,
		       therapy_type, patient_gender, allow_male_therapist,
		       preferred_date, time_slot, symptoms, status,
		       matched_therapist_id, treatment_plan_id, matched_at,
		       created_at
		FROM   booking_requests
		WHERE  id = $1 AND patient_id = $2`

	row := r.db.QueryRow(ctx, query, id, patientID)

	var b domain.BookingRequest
	err := row.Scan(
		&b.ID,
		&b.PatientID,
		&b.AddressID,
		&b.PatientName,
		&b.TherapyType,
		&b.PatientGender,
		&b.AllowMaleTherapist,
		&b.PreferredDate,
		&b.TimeSlot,
		&b.Symptoms,
		&b.Status,
		&b.MatchedTherapistID,
		&b.TreatmentPlanID,
		&b.MatchedAt,
		&b.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &b, nil
}

// GetByIDInternal returns a booking request by id only (no patient ownership check).
// For internal use by the matching service.
func (r *bookingRepositoryImpl) GetByIDInternal(ctx context.Context, id string) (*domain.BookingRequest, error) {
	query := `
		SELECT id, patient_id, address_id, patient_name,
		       therapy_type, patient_gender, allow_male_therapist,
		       preferred_date, time_slot, symptoms, status,
		       matched_therapist_id, treatment_plan_id, matched_at,
		       created_at
		FROM   booking_requests
		WHERE  id = $1`

	row := r.db.QueryRow(ctx, query, id)

	var b domain.BookingRequest
	err := row.Scan(
		&b.ID,
		&b.PatientID,
		&b.AddressID,
		&b.PatientName,
		&b.TherapyType,
		&b.PatientGender,
		&b.AllowMaleTherapist,
		&b.PreferredDate,
		&b.TimeSlot,
		&b.Symptoms,
		&b.Status,
		&b.MatchedTherapistID,
		&b.TreatmentPlanID,
		&b.MatchedAt,
		&b.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &b, nil
}

// ListByPatientID returns all booking request summaries for a patient, newest first.
// LEFT JOINs users to include therapist name for ASSIGNED bookings.
func (r *bookingRepositoryImpl) ListByPatientID(ctx context.Context, patientID string) ([]*domain.BookingRequestSummary, error) {
	query := `
		SELECT br.id, br.status, br.therapy_type, br.preferred_date, br.time_slot,
		       br.treatment_plan_id, br.created_at,
		       u.name AS therapist_name
		FROM   booking_requests br
		LEFT JOIN users u ON u.id = br.matched_therapist_id
		WHERE  br.patient_id = $1
		ORDER  BY br.created_at DESC`

	rows, err := r.db.Query(ctx, query, patientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*domain.BookingRequestSummary
	for rows.Next() {
		var s domain.BookingRequestSummary
		if err := rows.Scan(
			&s.ID,
			&s.Status,
			&s.TherapyType,
			&s.PreferredDate,
			&s.TimeSlot,
			&s.TreatmentPlanID,
			&s.CreatedAt,
			&s.TherapistName,
		); err != nil {
			return nil, err
		}
		results = append(results, &s)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return results, nil
}

// AssignTherapist updates the booking request with matched therapist info within a transaction.
func (r *bookingRepositoryImpl) AssignTherapist(ctx context.Context, tx pgx.Tx, bookingID, therapistID, treatmentPlanID string) error {
	query := `
		UPDATE booking_requests
		SET    status               = 'ASSIGNED',
		       matched_therapist_id = $2,
		       treatment_plan_id    = $3,
		       matched_at           = NOW()
		WHERE  id = $1 AND status = 'PENDING'`

	tag, err := tx.Exec(ctx, query, bookingID, therapistID, treatmentPlanID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrBookingNotPending
	}
	return nil
}
