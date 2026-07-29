package patient

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AdminRepository interface {
	ListAdminPatients(ctx context.Context, search string, status string, page int, pageSize int) ([]AdminPatientListItem, int, error)
	GetAdminPatientProfile(ctx context.Context, id string) (*AdminPatientProfile, error)
	GetAdminPatientLocations(ctx context.Context, id string) ([]AdminPatientLocation, error)
	GetAdminPatientSummary(ctx context.Context, id string) (AdminPatientSummary, error)
	UpdateAdminPatientStatus(ctx context.Context, adminUserID string, id string, status string, reason string) (string, error)
}

type adminRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewAdminRepository(db *pgxpool.Pool) AdminRepository {
	return &adminRepositoryImpl{db: db}
}

func (r *adminRepositoryImpl) ListAdminPatients(ctx context.Context, search string, status string, page int, pageSize int) ([]AdminPatientListItem, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	baseQuery := `
		FROM patient_profiles p
		JOIN users u ON p.user_id = u.id
		WHERE 1=1
	`
	var args []interface{}
	argID := 1

	if search != "" {
		baseQuery += fmt.Sprintf(" AND (p.full_name ILIKE $%d OR u.phone_e164 ILIKE $%d)", argID, argID+1)
		args = append(args, "%"+search+"%", "%"+search+"%")
		argID += 2
	}

	if status != "" {
		baseQuery += fmt.Sprintf(" AND p.status = $%d", argID)
		args = append(args, status)
		argID++
	}

	countQuery := "SELECT COUNT(*) " + baseQuery
	var total int
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	selectQuery := `
		SELECT p.id, p.full_name, u.phone_e164, p.gender, p.status, p.created_at
	` + baseQuery + fmt.Sprintf(" ORDER BY p.created_at DESC LIMIT $%d OFFSET $%d", argID, argID+1)
	args = append(args, pageSize, offset)

	rows, err := r.db.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []AdminPatientListItem
	for rows.Next() {
		var item AdminPatientListItem
		err := rows.Scan(&item.PatientProfileID, &item.FullName, &item.PhoneE164, &item.Gender, &item.Status, &item.CreatedAt)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}

	return items, total, nil
}

func (r *adminRepositoryImpl) GetAdminPatientProfile(ctx context.Context, id string) (*AdminPatientProfile, error) {
	query := `
		SELECT p.id, p.full_name, u.phone_e164, p.gender, TO_CHAR(p.date_of_birth, 'YYYY-MM-DD'), p.status
		FROM patient_profiles p
		JOIN users u ON p.user_id = u.id
		WHERE p.id = $1
	`
	var profile AdminPatientProfile
	err := r.db.QueryRow(ctx, query, id).Scan(
		&profile.ID,
		&profile.FullName,
		&profile.PhoneE164,
		&profile.Gender,
		&profile.DateOfBirth,
		&profile.Status,
	)
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *adminRepositoryImpl) GetAdminPatientLocations(ctx context.Context, id string) ([]AdminPatientLocation, error) {
	query := `
		SELECT id, label, address_line1, city, latitude, longitude, is_default, is_active
		FROM patient_locations
		WHERE patient_profile_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.db.Query(ctx, query, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var locations []AdminPatientLocation
	for rows.Next() {
		var loc AdminPatientLocation
		err := rows.Scan(&loc.ID, &loc.Label, &loc.AddressLine1, &loc.City, &loc.Latitude, &loc.Longitude, &loc.IsDefault, &loc.IsActive)
		if err != nil {
			return nil, err
		}
		locations = append(locations, loc)
	}
	return locations, nil
}

func (r *adminRepositoryImpl) GetAdminPatientSummary(ctx context.Context, id string) (AdminPatientSummary, error) {
	var summary AdminPatientSummary

	err := r.db.QueryRow(ctx, "SELECT COUNT(*) FROM booking_requests WHERE patient_profile_id = $1", id).Scan(&summary.TotalBookingRequests)
	if err != nil {
		return summary, err
	}

	err = r.db.QueryRow(ctx, "SELECT COUNT(*) FROM treatment_plans WHERE patient_profile_id = $1 AND status = 'active'", id).Scan(&summary.ActiveTreatmentPlans)
	if err != nil {
		return summary, err
	}

	err = r.db.QueryRow(ctx, "SELECT COUNT(*) FROM treatment_plans WHERE patient_profile_id = $1 AND status = 'completed'", id).Scan(&summary.CompletedTreatmentPlans)
	if err != nil {
		return summary, err
	}

	err = r.db.QueryRow(ctx, "SELECT COUNT(*) FROM treatment_plans WHERE patient_profile_id = $1 AND status = 'cancelled'", id).Scan(&summary.CancelledTreatmentPlans)
	if err != nil {
		return summary, err
	}

	return summary, nil
}

func (r *adminRepositoryImpl) UpdateAdminPatientStatus(ctx context.Context, adminUserID string, id string, status string, reason string) (string, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	var oldStatus string
	err = tx.QueryRow(ctx, "SELECT status FROM patient_profiles WHERE id = $1 FOR UPDATE", id).Scan(&oldStatus)
	if err != nil {
		return "", err
	}

	_, err = tx.Exec(ctx, "UPDATE patient_profiles SET status = $1, updated_at = $2 WHERE id = $3", status, time.Now(), id)
	if err != nil {
		return "", err
	}

	auditQuery := `
		INSERT INTO audit_logs (actor_user_id, action_code, action_summary, subject_type, subject_id, reason, old_values, new_values)
		VALUES ($1, 'patient.status.update', 'Admin updated patient status', 'patient_profile', $2, $3, $4, $5)
	`
	oldVals := fmt.Sprintf(`{"status": "%s"}`, oldStatus)
	newVals := fmt.Sprintf(`{"status": "%s"}`, status)
	_, err = tx.Exec(ctx, auditQuery, adminUserID, id, reason, oldVals, newVals)
	if err != nil {
		return "", err
	}

	if err = tx.Commit(ctx); err != nil {
		return "", err
	}

	return oldStatus, nil
}
