package booking

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BookingRepository interface {
	Create(ctx context.Context, req *BookingRequest) (*BookingRequest, error)
	GetByID(ctx context.Context, id string, patientID string) (*BookingRequest, error)
	ListByPatientID(ctx context.Context, patientID string) ([]*BookingRequestSummary, error)
	GetByIDInternal(ctx context.Context, id string) (*BookingRequest, error)
	AssignTherapist(ctx context.Context, tx pgx.Tx, id string, therapistID string, planID string) error
}

type bookingRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewBookingRepository(db *pgxpool.Pool) BookingRepository {
	return &bookingRepositoryImpl{db: db}
}

func (r *bookingRepositoryImpl) Create(ctx context.Context, req *BookingRequest) (*BookingRequest, error) {
	query := `
		INSERT INTO booking_requests (
			patient_id, address_id, patient_name, therapy_type, patient_gender, 
			allow_male_therapist, preferred_date, time_slot, symptoms
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, status, created_at`

	err := r.db.QueryRow(ctx, query,
		req.PatientID, req.AddressID, req.PatientName, req.TherapyType, req.PatientGender,
		req.AllowMaleTherapist, req.PreferredDate, req.TimeSlot, req.Symptoms,
	).Scan(&req.ID, &req.Status, &req.CreatedAt)

	if err != nil {
		return nil, err
	}
	return req, nil
}

func (r *bookingRepositoryImpl) GetByID(ctx context.Context, id string, patientID string) (*BookingRequest, error) {
	query := `
		SELECT 
			id, patient_id, address_id, patient_name, therapy_type, patient_gender, 
			allow_male_therapist, preferred_date, time_slot, symptoms, status, 
			matched_therapist_id, treatment_plan_id, matched_at, created_at, updated_at
		FROM booking_requests
		WHERE id = $1 AND patient_id = $2`

	var req BookingRequest
	err := r.db.QueryRow(ctx, query, id, patientID).Scan(
		&req.ID, &req.PatientID, &req.AddressID, &req.PatientName, &req.TherapyType, &req.PatientGender,
		&req.AllowMaleTherapist, &req.PreferredDate, &req.TimeSlot, &req.Symptoms, &req.Status,
		&req.MatchedTherapistID, &req.TreatmentPlanID, &req.MatchedAt, &req.CreatedAt, &req.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("booking request not found")
		}
		return nil, err
	}
	return &req, nil
}

func (r *bookingRepositoryImpl) ListByPatientID(ctx context.Context, patientID string) ([]*BookingRequestSummary, error) {
	query := `
		SELECT id, therapy_type, status, preferred_date, created_at
		FROM booking_requests
		WHERE patient_id = $1
		ORDER BY created_at DESC`

	rows, err := r.db.Query(ctx, query, patientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var summaries []*BookingRequestSummary
	for rows.Next() {
		var s BookingRequestSummary
		if err := rows.Scan(&s.ID, &s.TherapyType, &s.Status, &s.PreferredDate, &s.CreatedAt); err != nil {
			return nil, err
		}
		summaries = append(summaries, &s)
	}
	return summaries, nil
}

func (r *bookingRepositoryImpl) GetByIDInternal(ctx context.Context, id string) (*BookingRequest, error) {
	query := `
		SELECT 
			id, patient_id, address_id, patient_name, therapy_type, patient_gender, 
			allow_male_therapist, preferred_date, time_slot, symptoms, status, 
			matched_therapist_id, treatment_plan_id, matched_at, created_at, updated_at
		FROM booking_requests
		WHERE id = $1`

	var req BookingRequest
	err := r.db.QueryRow(ctx, query, id).Scan(
		&req.ID, &req.PatientID, &req.AddressID, &req.PatientName, &req.TherapyType, &req.PatientGender,
		&req.AllowMaleTherapist, &req.PreferredDate, &req.TimeSlot, &req.Symptoms, &req.Status,
		&req.MatchedTherapistID, &req.TreatmentPlanID, &req.MatchedAt, &req.CreatedAt, &req.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}
	return &req, nil
}

func (r *bookingRepositoryImpl) AssignTherapist(ctx context.Context, tx pgx.Tx, id string, therapistID string, planID string) error {
	query := `
		UPDATE booking_requests
		SET 
			matched_therapist_id = $2,
			treatment_plan_id = $3,
			status = 'MATCHED',
			matched_at = NOW(),
			updated_at = NOW()
		WHERE id = $1`

	_, err := tx.Exec(ctx, query, id, therapistID, planID)
	return err
}
