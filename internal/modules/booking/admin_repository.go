package booking

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AdminBookingRepository interface {
	ListAdminBookings(ctx context.Context, status, therapyTypeCode, search string, page, pageSize int) ([]AdminBookingListItem, int, error)
	GetAdminBookingDetail(ctx context.Context, bookingID string) (*AdminBookingDetailResponse, error)
	AdminAssignTherapist(ctx context.Context, bookingID, therapistID, adminUserID, reason string) error
	AdminCancelBooking(ctx context.Context, bookingID, adminUserID, reason string) error
}

type adminBookingRepoImpl struct {
	db *pgxpool.Pool
}

func NewAdminBookingRepository(db *pgxpool.Pool) AdminBookingRepository {
	return &adminBookingRepoImpl{db: db}
}

func (r *adminBookingRepoImpl) ListAdminBookings(ctx context.Context, status, therapyTypeCode, search string, page, pageSize int) ([]AdminBookingListItem, int, error) {
	query := `
		SELECT 
			b.id, b.booking_code, 
			p.full_name as patient_name, u.phone_number as patient_phone, 
			b.therapy_type_code, b.preferred_session_date, b.preferred_start_time, 
			b.status, b.created_at
		FROM booking_requests b
		JOIN patient_profiles p ON b.patient_profile_id = p.id
		JOIN users u ON p.user_id = u.id
		WHERE 1=1
	`
	var args []interface{}
	argCount := 1

	if status != "" {
		query += fmt.Sprintf(` AND b.status = $%d`, argCount)
		args = append(args, status)
		argCount++
	}
	if therapyTypeCode != "" {
		query += fmt.Sprintf(` AND b.therapy_type_code = $%d`, argCount)
		args = append(args, therapyTypeCode)
		argCount++
	}
	if search != "" {
		query += fmt.Sprintf(` AND (b.booking_code ILIKE $%d OR p.full_name ILIKE $%d OR u.phone_number ILIKE $%d)`, argCount, argCount, argCount)
		searchPattern := "%" + search + "%"
		args = append(args, searchPattern)
		argCount++
	}

	countQuery := `SELECT count(*) FROM (` + query + `) AS c`
	var total int
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query += fmt.Sprintf(` ORDER BY b.created_at DESC LIMIT $%d OFFSET $%d`, argCount, argCount+1)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []AdminBookingListItem
	for rows.Next() {
		var i AdminBookingListItem
		var date time.Time
		var stime time.Time
		err := rows.Scan(
			&i.BookingRequestID, &i.BookingCode, 
			&i.PatientName, &i.PatientPhone, 
			&i.TherapyTypeCode, &date, &stime, 
			&i.Status, &i.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		i.PreferredSessionDate = date.Format("2006-01-02")
		i.PreferredStartTime = stime.Format("15:04:05")
		items = append(items, i)
	}
	
	if items == nil {
		items = []AdminBookingListItem{}
	}

	return items, total, nil
}

func (r *adminBookingRepoImpl) GetAdminBookingDetail(ctx context.Context, bookingID string) (*AdminBookingDetailResponse, error) {
	query := `
		SELECT 
			b.id, b.booking_code, b.status, b.therapy_type_code, b.therapy_fee_amount,
			b.preferred_session_date, b.preferred_start_time, b.symptoms,
			b.location_address_snapshot, b.location_latitude, b.location_longitude,
			p.id as patient_profile_id, p.full_name as patient_name, u.phone_number as patient_phone,
			t.id as therapist_profile_id, t.full_name as therapist_name
		FROM booking_requests b
		JOIN patient_profiles p ON b.patient_profile_id = p.id
		JOIN users u ON p.user_id = u.id
		LEFT JOIN therapist_profiles t ON b.assigned_therapist_profile_id = t.id
		WHERE b.id = $1
	`
	
	var res AdminBookingDetailResponse
	var date time.Time
	var stime time.Time
	var therapistID, therapistName *string
	var symptoms *string
	
	err := r.db.QueryRow(ctx, query, bookingID).Scan(
		&res.Booking.ID, &res.Booking.BookingCode, &res.Booking.Status,
		&res.Booking.TherapyTypeCode, &res.Booking.TherapyFeeAmount,
		&date, &stime, &symptoms,
		&res.Location.Address, &res.Location.Latitude, &res.Location.Longitude,
		&res.Patient.PatientProfileID, &res.Patient.FullName, &res.Patient.PhoneE164,
		&therapistID, &therapistName,
	)
	if err != nil {
		return nil, err
	}
	
	res.Booking.PreferredSessionDate = date.Format("2006-01-02")
	res.Booking.PreferredStartTime = stime.Format("15:04:05")
	if symptoms != nil {
		res.Booking.Symptoms = *symptoms
	}
	
	if therapistID != nil && therapistName != nil {
		res.AssignedTherapist = &struct {
			TherapistProfileID string `json:"therapist_profile_id"`
			FullName           string `json:"full_name"`
		}{
			TherapistProfileID: *therapistID,
			FullName:           *therapistName,
		}
	}
	
	return &res, nil
}

func (r *adminBookingRepoImpl) AdminAssignTherapist(ctx context.Context, bookingID, therapistID, adminUserID, reason string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var currentStatus string
	err = tx.QueryRow(ctx, `SELECT status FROM booking_requests WHERE id = $1 FOR UPDATE`, bookingID).Scan(&currentStatus)
	if err != nil {
		return err
	}
	
	if currentStatus == "accepted" || currentStatus == "assigned" || currentStatus == "cancelled" {
		return fmt.Errorf("booking cannot be assigned in status %s", currentStatus)
	}

	_, err = tx.Exec(ctx, `UPDATE booking_matching_attempts SET status = 'cancelled' WHERE booking_request_id = $1 AND status IN ('created', 'notified')`, bookingID)
	if err != nil {
		return err
	}
	
	_, err = tx.Exec(ctx, `
		UPDATE booking_requests 
		SET status = 'accepted', 
		    assigned_therapist_profile_id = $2, 
		    assignment_source = 'admin_manual', 
		    assigned_by_user_id = $3, 
		    admin_intervention_reason = $4,
		    assigned_at = NOW(),
		    updated_at = NOW()
		WHERE id = $1
	`, bookingID, therapistID, adminUserID, reason)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO booking_assignment_history 
		(booking_request_id, therapist_profile_id, assignment_type, assigned_by_user_id, reason, status) 
		VALUES ($1, $2, 'admin_manual', $3, $4, 'active')
	`, bookingID, therapistID, adminUserID, reason)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO booking_request_status_history 
		(booking_request_id, old_status, new_status, changed_by_user_id, change_source, reason) 
		VALUES ($1, $2, 'accepted', $3, 'admin_manual', $4)
	`, bookingID, currentStatus, adminUserID, reason)
	if err != nil {
		return err
	}
	
	return tx.Commit(ctx)
}

func (r *adminBookingRepoImpl) AdminCancelBooking(ctx context.Context, bookingID, adminUserID, reason string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var currentStatus string
	err = tx.QueryRow(ctx, `SELECT status FROM booking_requests WHERE id = $1 FOR UPDATE`, bookingID).Scan(&currentStatus)
	if err != nil {
		return err
	}
	
	if currentStatus == "accepted" || currentStatus == "assigned" || currentStatus == "cancelled" {
		return fmt.Errorf("booking cannot be cancelled in status %s", currentStatus)
	}

	_, err = tx.Exec(ctx, `UPDATE booking_matching_attempts SET status = 'cancelled' WHERE booking_request_id = $1 AND status IN ('created', 'notified')`, bookingID)
	if err != nil {
		return err
	}
	
	_, err = tx.Exec(ctx, `
		UPDATE booking_requests 
		SET status = 'cancelled', 
		    cancelled_by_user_id = $2, 
		    cancellation_reason = $3,
		    cancelled_at = NOW(),
		    updated_at = NOW()
		WHERE id = $1
	`, bookingID, adminUserID, reason)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO booking_request_status_history 
		(booking_request_id, old_status, new_status, changed_by_user_id, change_source, reason) 
		VALUES ($1, $2, 'cancelled', $3, 'admin', $4)
	`, bookingID, currentStatus, adminUserID, reason)
	if err != nil {
		return err
	}
	
	return tx.Commit(ctx)
}
