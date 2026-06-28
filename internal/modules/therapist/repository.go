package therapist

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

// ─── Repository Sentinel Errors ───────────────────────────────────────────────
// These are returned by the repository for known business-rule violations.
// The service layer detects them with errors.Is() — never by string matching.
var (
	ErrRepoInvalidOnboardingStatus      = errors.New("invalid onboarding status for this action")
	ErrRepoProfileIncompleteForApproval = errors.New("cannot approve: therapist profile is incomplete")
	ErrRepoUnauthorizedStatusChange     = errors.New("only super admins can perform this status change")
	ErrRepoSameOperationalStatus        = errors.New("therapist is already in the requested operational status")
)

type TherapistRepository interface {
	GetBalanceByTherapistID(ctx context.Context, therapistID string) (decimal.Decimal, error)
	GetProfileByUserID(ctx context.Context, userID string) (*TherapistProfile, error)
	UpsertProfile(ctx context.Context, userID string, req *UpdateTherapistProfileRequest) (*TherapistProfile, error)
	SubmitProfile(ctx context.Context, userID string, note string) error
	GetAvailability(ctx context.Context, userID string) ([]TherapistAvailabilityWindow, error)
	ReplaceAvailability(ctx context.Context, userID string, windows []AvailabilityWindowDto) error
	GetByUserID(ctx context.Context, userID string) (*Therapist, error)
	AdminListTherapists(ctx context.Context, filters *AdminListTherapistsFilters) ([]AdminTherapistListItem, int, error)
	AdminGetTherapistByProfileID(ctx context.Context, profileID string) (*AdminTherapistDetailResponse, error)
	AdminApproveByProfileID(ctx context.Context, profileID string, adminUserID string, reviewNote string) (*AdminApproveTherapistResponse, error)
	AdminRejectByProfileID(ctx context.Context, profileID string, adminUserID string, reason string) (*AdminRejectTherapistResponse, error)
	AdminRequestResubmissionByProfileID(ctx context.Context, profileID string, adminUserID string, reason string) (*AdminRequestResubmissionResponse, error)
	AdminUpdateOperationalStatus(ctx context.Context, profileID string, newStatus string, reason string, adminUserID string, isSuperAdmin bool) (*AdminUpdateOperationalStatusResponse, error)
	AdminGetTherapistReviewHistory(ctx context.Context, profileID string) ([]AdminTherapistReviewDto, error)
	AdminGetTherapistStatusHistory(ctx context.Context, profileID string) ([]AdminTherapistStatusHistoryDto, error)

	GetOnboardingStatusData(ctx context.Context, userID string) (*OnboardingStatusResponseData, error)
	UpdateTherapyTypes(ctx context.Context, userID string, codes []string) error
	SetPendingReReview(ctx context.Context, profileID string, reason string) error

	// Document management (using uploaded_files + therapist_documents + file_attachments)
	AddDocument(ctx context.Context, profileID string, req *AddDocumentRequest) (*TherapistDocument, error)
	ListDocuments(ctx context.Context, profileID string) ([]*TherapistDocument, error)
	GetDocumentByID(ctx context.Context, documentID string) (*TherapistDocument, error)
	ReplaceDocument(ctx context.Context, documentID, newUploadedFileID, profileID string) (*TherapistDocument, error)
	ValidateUploadedFileOwnership(ctx context.Context, uploadedFileID, userID string) (bool, error)
}

type therapistRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewTherapistRepository(db *pgxpool.Pool) TherapistRepository {
	return &therapistRepositoryImpl{db: db}
}

func (r *therapistRepositoryImpl) GetBalanceByTherapistID(ctx context.Context, therapistID string) (decimal.Decimal, error) {
	// TODO: Query therapist_commission_balances once the table is created in a later migration step
	// For MVP onboarding, simply return 0
	return decimal.Zero, nil
}

func (r *therapistRepositoryImpl) GetProfileByUserID(ctx context.Context, userID string) (*TherapistProfile, error) {
	var p TherapistProfile
	var onboardingStatus string
	var operationalStatus string

	err := r.db.QueryRow(ctx, `
		SELECT 
			id, user_id, full_name, gender, date_of_birth, email, 
			profile_photo_file_id, qualification, years_of_experience, 
			registration_number, bio, COALESCE(languages_known, '[]'::jsonb), 
			current_address_line1, current_address_line2, city, state, pincode, 
			base_location_address, base_latitude, base_longitude, 
			preferred_service_radius_km, onboarding_status, operational_status, 
			is_profile_complete, approved_at, approved_by_user_id, 
			rejected_at, rejection_reason, created_at, updated_at
		FROM therapist_profiles 
		WHERE user_id = $1
	`, userID).Scan(
		&p.ID, &p.UserID, &p.FullName, &p.Gender, &p.DateOfBirth, &p.Email,
		&p.ProfilePhotoFileID, &p.Qualification, &p.YearsOfExperience,
		&p.RegistrationNumber, &p.Bio, &p.LanguagesKnown,
		&p.CurrentAddressLine1, &p.CurrentAddressLine2, &p.City, &p.State, &p.Pincode,
		&p.BaseLocationAddress, &p.BaseLatitude, &p.BaseLongitude,
		&p.PreferredServiceRadiusKM, &onboardingStatus, &operationalStatus,
		&p.IsProfileComplete, &p.ApprovedAt, &p.ApprovedByUserID,
		&p.RejectedAt, &p.RejectionReason, &p.CreatedAt, &p.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTherapistNotFound
		}
		return nil, err
	}

	p.OnboardingStatus = OnboardingStatus(onboardingStatus)
	p.OperationalStatus = OperationalStatus(operationalStatus)

	// Fetch therapy types
	rows, err := r.db.Query(ctx, "SELECT therapy_type_code FROM therapist_therapy_types WHERE therapist_profile_id = $1 AND is_active = true", p.ID)
	if err == nil {
		defer rows.Close()
		p.TherapyTypes = []string{}
		for rows.Next() {
			var code string
			if rows.Scan(&code) == nil {
				p.TherapyTypes = append(p.TherapyTypes, code)
			}
		}
	}

	return &p, nil
}

func (r *therapistRepositoryImpl) UpsertProfile(ctx context.Context, userID string, req *UpdateTherapistProfileRequest) (*TherapistProfile, error) {
	dob, err := time.Parse("2006-01-02", req.DateOfBirth)
	if err != nil || dob.After(time.Now()) {
		return nil, ErrInvalidInput
	}

	// 1. Fetch current profile if exists to check status & critical updates
	var current struct {
		ID                  string
		OnboardingStatus    string
		OperationalStatus   string
		Qualification       string
		RegistrationNumber  string
		BaseLocationAddress string
		BaseLatitude        float64
		BaseLongitude       float64
	}

	err = r.db.QueryRow(ctx, `
		SELECT id, onboarding_status, operational_status, qualification, 
		       COALESCE(registration_number, ''), base_location_address, 
		       base_latitude, base_longitude
		FROM therapist_profiles
		WHERE user_id = $1
	`, userID).Scan(
		&current.ID, &current.OnboardingStatus, &current.OperationalStatus,
		&current.Qualification, &current.RegistrationNumber, &current.BaseLocationAddress,
		&current.BaseLatitude, &current.BaseLongitude,
	)

	onboardingStatus := OnboardingStatusProfileIncomplete
	operationalStatus := OperationalStatusInactive

	if err == nil {
		onboardingStatus = OnboardingStatus(current.OnboardingStatus)
		operationalStatus = OperationalStatus(current.OperationalStatus)

		// Critical Update Rule: If approved, check if critical fields changed
		if onboardingStatus == OnboardingStatusApproved {
			isCriticalFieldChanged := (current.Qualification != req.Qualification) ||
				(req.RegistrationNumber != nil && current.RegistrationNumber != *req.RegistrationNumber) ||
				(current.BaseLocationAddress != req.BaseLocationAddress) ||
				(req.BaseLatitude != nil && current.BaseLatitude != *req.BaseLatitude) ||
				(req.BaseLongitude != nil && current.BaseLongitude != *req.BaseLongitude)

			if isCriticalFieldChanged {
				onboardingStatus = OnboardingStatusPendingReReview
				operationalStatus = OperationalStatusInactive
			}
		}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	// Determine if profile complete
	isProfileComplete := (req.FullName != "") &&
		(req.Gender == "male" || req.Gender == "female" || req.Gender == "other") &&
		(req.Qualification != "") &&
		(req.YearsOfExperience >= 0) &&
		(req.CurrentAddressLine1 != "") &&
		(req.BaseLocationAddress != "") &&
		(req.BaseLatitude != nil) &&
		(req.BaseLongitude != nil) &&
		(req.PreferredServiceRadiusKM > 0) &&
		(!dob.IsZero())

	languagesJSON, _ := json.Marshal(req.LanguagesKnown)

	// Perform Upsert
	_, err = r.db.Exec(ctx, `
		INSERT INTO therapist_profiles (
			user_id, full_name, gender, date_of_birth, email, 
			qualification, years_of_experience, registration_number, bio, 
			languages_known, current_address_line1, current_address_line2, 
			city, state, pincode, base_location_address, base_latitude, 
			base_longitude, preferred_service_radius_km, onboarding_status, 
			operational_status, is_profile_complete, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, 
			$16, $17, $18, $19, $20, $21, $22, NOW()
		)
		ON CONFLICT (user_id) DO UPDATE SET
			full_name = EXCLUDED.full_name,
			gender = EXCLUDED.gender,
			date_of_birth = EXCLUDED.date_of_birth,
			email = EXCLUDED.email,
			qualification = EXCLUDED.qualification,
			years_of_experience = EXCLUDED.years_of_experience,
			registration_number = EXCLUDED.registration_number,
			bio = EXCLUDED.bio,
			languages_known = EXCLUDED.languages_known,
			current_address_line1 = EXCLUDED.current_address_line1,
			current_address_line2 = EXCLUDED.current_address_line2,
			city = EXCLUDED.city,
			state = EXCLUDED.state,
			pincode = EXCLUDED.pincode,
			base_location_address = EXCLUDED.base_location_address,
			base_latitude = EXCLUDED.base_latitude,
			base_longitude = EXCLUDED.base_longitude,
			preferred_service_radius_km = EXCLUDED.preferred_service_radius_km,
			onboarding_status = EXCLUDED.onboarding_status,
			operational_status = EXCLUDED.operational_status,
			is_profile_complete = EXCLUDED.is_profile_complete,
			updated_at = NOW()
	`,
		userID, req.FullName, req.Gender, dob, req.Email,
		req.Qualification, req.YearsOfExperience, req.RegistrationNumber, req.Bio,
		languagesJSON, req.CurrentAddressLine1, req.CurrentAddressLine2,
		req.City, req.State, req.Pincode, req.BaseLocationAddress, req.BaseLatitude,
		req.BaseLongitude, req.PreferredServiceRadiusKM, string(onboardingStatus),
		string(operationalStatus), isProfileComplete,
	)

	if err != nil {
		return nil, err
	}

	return r.GetProfileByUserID(ctx, userID)
}

func (r *therapistRepositoryImpl) SubmitProfile(ctx context.Context, userID string, note string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var p struct {
		ID               string
		OnboardingStatus string
	}
	err = tx.QueryRow(ctx, `
		SELECT id, onboarding_status
		FROM therapist_profiles 
		WHERE user_id = $1
	`, userID).Scan(&p.ID, &p.OnboardingStatus)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrTherapistNotFound
		}
		return err
	}

	if p.OnboardingStatus != string(OnboardingStatusProfileIncomplete) &&
		p.OnboardingStatus != string(OnboardingStatusRejected) &&
		p.OnboardingStatus != string(OnboardingStatusPendingReReview) {
		return errors.New("cannot submit profile in current state")
	}

	reviewType := "initial_review"
	if p.OnboardingStatus == string(OnboardingStatusPendingReReview) {
		reviewType = "re_review"
	}

	_, err = tx.Exec(ctx, `
		UPDATE therapist_profiles 
		SET onboarding_status = 'pending_review', updated_at = NOW() 
		WHERE id = $1
	`, p.ID)
	if err != nil {
		return err
	}

	var reviewNote *string
	if note != "" {
		reviewNote = &note
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO therapist_onboarding_reviews (
			therapist_profile_id, review_type, status, submitted_at, review_note, created_at, updated_at
		) VALUES (
			$1, $2, 'pending', NOW(), $3, NOW(), NOW()
		)
	`, p.ID, reviewType, reviewNote)

	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *therapistRepositoryImpl) GetAvailability(ctx context.Context, userID string) ([]TherapistAvailabilityWindow, error) {
	var p struct{ ID string }
	err := r.db.QueryRow(ctx, "SELECT id FROM therapist_profiles WHERE user_id = $1", userID).Scan(&p.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTherapistNotFound
		}
		return nil, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT id, therapist_profile_id, day_of_week, start_time::text, end_time::text, is_active, created_at, updated_at
		FROM therapist_availability_windows
		WHERE therapist_profile_id = $1 AND is_active = true
		ORDER BY day_of_week, start_time
	`, p.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var windows []TherapistAvailabilityWindow
	for rows.Next() {
		var w TherapistAvailabilityWindow
		if err := rows.Scan(&w.ID, &w.TherapistProfileID, &w.DayOfWeek, &w.StartTime, &w.EndTime, &w.IsActive, &w.CreatedAt, &w.UpdatedAt); err != nil {
			return nil, err
		}
		windows = append(windows, w)
	}
	return windows, nil
}

func (r *therapistRepositoryImpl) ReplaceAvailability(ctx context.Context, userID string, windows []AvailabilityWindowDto) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var p struct{ ID string }
	err = tx.QueryRow(ctx, "SELECT id FROM therapist_profiles WHERE user_id = $1", userID).Scan(&p.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrTherapistNotFound
		}
		return err
	}

	_, err = tx.Exec(ctx, "DELETE FROM therapist_availability_windows WHERE therapist_profile_id = $1", p.ID)
	if err != nil {
		return err
	}

	for _, w := range windows {
		_, err = tx.Exec(ctx, `
			INSERT INTO therapist_availability_windows (
				therapist_profile_id, day_of_week, start_time, end_time, is_active, created_at, updated_at
			) VALUES (
				$1, $2, $3::time, $4::time, true, NOW(), NOW()
			)
		`, p.ID, w.DayOfWeek, w.StartTime, w.EndTime)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *therapistRepositoryImpl) GetByUserID(ctx context.Context, userID string) (*Therapist, error) {
	var t Therapist
	var onboardingStatus string
	err := r.db.QueryRow(ctx, `
		SELECT user_id, onboarding_status, is_profile_complete, created_at, updated_at
		FROM therapist_profiles
		WHERE user_id = $1
	`, userID).Scan(
		&t.UserID, &onboardingStatus, &t.IsVerified, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTherapistNotFound
		}
		return nil, err
	}
	t.Status = strings.ToUpper(onboardingStatus)
	t.ID = t.UserID
	t.IsVerified = (onboardingStatus == "approved")

	// Fetch balance
	balance, _ := r.GetBalanceByTherapistID(ctx, userID)
	t.Balance = balance

	return &t, nil
}

func (r *therapistRepositoryImpl) AdminListTherapists(ctx context.Context, filters *AdminListTherapistsFilters) ([]AdminTherapistListItem, int, error) {
	offset := (filters.Page - 1) * filters.PageSize

	// Build dynamic WHERE clause
	baseQuery := `
		FROM therapist_profiles tp
		JOIN users u ON u.id = tp.user_id
		LEFT JOIN (
			SELECT DISTINCT ON (therapist_profile_id) therapist_profile_id, submitted_at
			FROM therapist_onboarding_reviews
			ORDER BY therapist_profile_id, submitted_at DESC
		) latest_review ON latest_review.therapist_profile_id = tp.id
		WHERE 1=1
	`
	var args []interface{}
	argID := 1

	if filters.OnboardingStatus != nil && *filters.OnboardingStatus != "" {
		baseQuery += fmt.Sprintf(" AND tp.onboarding_status = $%d", argID)
		args = append(args, *filters.OnboardingStatus)
		argID++
	}
	if filters.OperationalStatus != nil && *filters.OperationalStatus != "" {
		baseQuery += fmt.Sprintf(" AND tp.operational_status = $%d", argID)
		args = append(args, *filters.OperationalStatus)
		argID++
	}
	if filters.TherapyTypeCode != nil && *filters.TherapyTypeCode != "" {
		baseQuery += fmt.Sprintf(" AND EXISTS (SELECT 1 FROM therapist_therapy_types ttt WHERE ttt.therapist_profile_id = tp.id AND ttt.therapy_type_code = $%d AND ttt.is_active = true)", argID)
		args = append(args, *filters.TherapyTypeCode)
		argID++
	}
	if filters.Search != nil && *filters.Search != "" {
		searchPattern := "%" + strings.ToLower(*filters.Search) + "%"
		baseQuery += fmt.Sprintf(" AND (LOWER(tp.full_name) LIKE $%d OR u.phone_e164 LIKE $%d)", argID, argID)
		args = append(args, searchPattern)
		argID++
	}

	var total int
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) `+baseQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	if total == 0 {
		return []AdminTherapistListItem{}, 0, nil
	}

	query := `
		SELECT 
			tp.id, tp.full_name, u.phone_e164,
			tp.qualification, tp.years_of_experience,
			tp.onboarding_status, tp.operational_status,
			latest_review.submitted_at
	` + baseQuery + `
		ORDER BY tp.created_at DESC
		LIMIT ` + fmt.Sprintf("$%d", argID) + ` OFFSET ` + fmt.Sprintf("$%d", argID+1)

	args = append(args, filters.PageSize, offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []AdminTherapistListItem
	for rows.Next() {
		var item AdminTherapistListItem
		if err := rows.Scan(
			&item.TherapistProfileID, &item.FullName, &item.PhoneE164,
			&item.Qualification, &item.YearsOfExperience,
			&item.OnboardingStatus, &item.OperationalStatus,
			&item.SubmittedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	if items == nil {
		items = []AdminTherapistListItem{}
	}

	return items, total, nil
}

func (r *therapistRepositoryImpl) AdminGetTherapistByProfileID(ctx context.Context, profileID string) (*AdminTherapistDetailResponse, error) {
	var p TherapistProfile
	var onboardingStatus, operationalStatus string
	var phoneE164 string

	err := r.db.QueryRow(ctx, `
		SELECT 
			tp.id, tp.user_id, tp.full_name, tp.gender, tp.date_of_birth, tp.email, 
			tp.profile_photo_file_id, tp.qualification, tp.years_of_experience, 
			tp.registration_number, tp.bio, COALESCE(tp.languages_known, '[]'::jsonb), 
			tp.current_address_line1, tp.current_address_line2, tp.city, tp.state, tp.pincode, 
			tp.base_location_address, tp.base_latitude, tp.base_longitude, 
			tp.preferred_service_radius_km, tp.onboarding_status, tp.operational_status, 
			tp.is_profile_complete, tp.approved_at, tp.approved_by_user_id, 
			tp.rejected_at, tp.rejection_reason, tp.created_at, tp.updated_at,
			u.phone_e164
		FROM therapist_profiles tp
		JOIN users u ON u.id = tp.user_id
		WHERE tp.id = $1
	`, profileID).Scan(
		&p.ID, &p.UserID, &p.FullName, &p.Gender, &p.DateOfBirth, &p.Email,
		&p.ProfilePhotoFileID, &p.Qualification, &p.YearsOfExperience,
		&p.RegistrationNumber, &p.Bio, &p.LanguagesKnown,
		&p.CurrentAddressLine1, &p.CurrentAddressLine2, &p.City, &p.State, &p.Pincode,
		&p.BaseLocationAddress, &p.BaseLatitude, &p.BaseLongitude,
		&p.PreferredServiceRadiusKM, &onboardingStatus, &operationalStatus,
		&p.IsProfileComplete, &p.ApprovedAt, &p.ApprovedByUserID,
		&p.RejectedAt, &p.RejectionReason, &p.CreatedAt, &p.UpdatedAt,
		&phoneE164,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTherapistNotFound
		}
		return nil, err
	}
	p.OnboardingStatus = OnboardingStatus(onboardingStatus)
	p.OperationalStatus = OperationalStatus(operationalStatus)

	// Fetch therapy types
	typeRows, err := r.db.Query(ctx, "SELECT therapy_type_code FROM therapist_therapy_types WHERE therapist_profile_id = $1 AND is_active = true", p.ID)
	if err == nil {
		defer typeRows.Close()
		p.TherapyTypes = []string{}
		for typeRows.Next() {
			var code string
			if typeRows.Scan(&code) == nil {
				p.TherapyTypes = append(p.TherapyTypes, code)
			}
		}
	}

	// Fetch documents
	docRows, err := r.db.Query(ctx, `
		SELECT id, document_type, uploaded_file_id, document_number, status, uploaded_at
		FROM therapist_documents
		WHERE therapist_profile_id = $1
		ORDER BY uploaded_at DESC
	`, p.ID)
	var documents []AdminTherapistDetailDocument
	if err == nil {
		defer docRows.Close()
		for docRows.Next() {
			var doc AdminTherapistDetailDocument
			if scanErr := docRows.Scan(&doc.ID, &doc.DocumentType, &doc.FileID, &doc.DocumentNumber, &doc.Status, &doc.UploadedAt); scanErr == nil {
				documents = append(documents, doc)
			}
		}
	}
	if documents == nil {
		documents = []AdminTherapistDetailDocument{}
	}

	// Fetch availability windows
	winRows, err := r.db.Query(ctx, `
		SELECT id, therapist_profile_id, day_of_week, start_time::text, end_time::text, is_active, created_at, updated_at
		FROM therapist_availability_windows
		WHERE therapist_profile_id = $1 AND is_active = true
		ORDER BY day_of_week, start_time
	`, p.ID)
	var windows []TherapistAvailabilityWindow
	if err == nil {
		defer winRows.Close()
		for winRows.Next() {
			var w TherapistAvailabilityWindow
			if scanErr := winRows.Scan(&w.ID, &w.TherapistProfileID, &w.DayOfWeek, &w.StartTime, &w.EndTime, &w.IsActive, &w.CreatedAt, &w.UpdatedAt); scanErr == nil {
				windows = append(windows, w)
			}
		}
	}
	if windows == nil {
		windows = []TherapistAvailabilityWindow{}
	}

	// Fetch review history — propagate error instead of silently swallowing it
	reviews, err := r.AdminGetTherapistReviewHistory(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	if reviews == nil {
		reviews = []AdminTherapistReviewDto{}
	}

	// Fetch status history — propagate error instead of silently swallowing it
	statusHistory, err := r.AdminGetTherapistStatusHistory(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	if statusHistory == nil {
		statusHistory = []AdminTherapistStatusHistoryDto{}
	}

	return &AdminTherapistDetailResponse{
		Profile:             &p,
		PhoneE164:           phoneE164,
		Documents:           documents,
		AvailabilityWindows: windows,
		ReviewHistory:       reviews,
		StatusHistory:       statusHistory,
	}, nil
}

func (r *therapistRepositoryImpl) AdminApproveByProfileID(ctx context.Context, profileID string, adminUserID string, reviewNote string) (*AdminApproveTherapistResponse, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var p struct {
		OnboardingStatus  string
		OperationalStatus string
		UserID            string
	}
	err = tx.QueryRow(ctx, `
		SELECT onboarding_status, operational_status, user_id 
		FROM therapist_profiles 
		WHERE id = $1 FOR UPDATE
	`, profileID).Scan(&p.OnboardingStatus, &p.OperationalStatus, &p.UserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTherapistNotFound
		}
		return nil, err
	}

	// Issue 1: only allow approval from pending_review or pending_re_review
	allowedForApprove := p.OnboardingStatus == string(OnboardingStatusPendingReview) ||
		p.OnboardingStatus == string(OnboardingStatusPendingReReview)
	if !allowedForApprove {
		return nil, fmt.Errorf("%w: must be pending_review or pending_re_review", ErrRepoInvalidOnboardingStatus)
	}

	newOperationalStatus := p.OperationalStatus
	if p.OperationalStatus != string(OperationalStatusSuspended) {
		newOperationalStatus = string(OperationalStatusActive)
	}

	var approvedAt time.Time
	err = tx.QueryRow(ctx, `
		UPDATE therapist_profiles 
		SET 
			operational_status = $1,
			onboarding_status = 'approved', 
			approved_at = NOW(),
			approved_by_user_id = $2,
			rejection_reason = NULL,
			updated_at = NOW() 
		WHERE id = $3
		RETURNING approved_at
	`, newOperationalStatus, adminUserID, profileID).Scan(&approvedAt)
	if err != nil {
		return nil, err
	}

	// Store review_note when updating the review row
	var notePtr *string
	if reviewNote != "" {
		notePtr = &reviewNote
	}
	_, err = tx.Exec(ctx, `
		UPDATE therapist_onboarding_reviews
		SET status = 'approved', reviewed_by_user_id = $1, reviewed_at = NOW(), review_note = $2, updated_at = NOW()
		WHERE therapist_profile_id = $3 AND status = 'pending'
	`, adminUserID, notePtr, profileID)
	if err != nil {
		return nil, err
	}

	if newOperationalStatus != p.OperationalStatus {
		_, err = tx.Exec(ctx, `
			INSERT INTO therapist_status_history (
				therapist_profile_id, old_status, new_status, reason, changed_by_user_id, change_source, created_at
			) VALUES (
				$1, $2, $3, 'Approved onboarding', $4, 'admin', NOW()
			)
		`, profileID, p.OperationalStatus, newOperationalStatus, adminUserID)
		if err != nil {
			return nil, err
		}
	}

	// Pre-approval completeness check (LLD §13.3): verify profile, documents,
	// therapy types, and availability are all present before approving.
	var preCheckFailed bool
	var hasTherapyTypesCheck bool
	err = tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM therapist_therapy_types
			WHERE therapist_profile_id = $1 AND is_active = true
		)
	`, profileID).Scan(&hasTherapyTypesCheck)
	if err != nil {
		return nil, err
	}

	var hasAvailabilityCheck bool
	err = tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM therapist_availability_windows
			WHERE therapist_profile_id = $1 AND is_active = true
		)
	`, profileID).Scan(&hasAvailabilityCheck)
	if err != nil {
		return nil, err
	}

	var mandDocCount int
	err = tx.QueryRow(ctx, `
		SELECT COUNT(DISTINCT document_type)
		FROM therapist_documents
		WHERE therapist_profile_id = $1
		  AND status = 'submitted'
		  AND document_type IN ('government_id', 'qualification_certificate', 'profile_photo')
	`, profileID).Scan(&mandDocCount)
	if err != nil {
		return nil, err
	}

	var isProfileCompleteCheck bool
	err = tx.QueryRow(ctx, `SELECT is_profile_complete FROM therapist_profiles WHERE id = $1`, profileID).Scan(&isProfileCompleteCheck)
	if err != nil {
		return nil, err
	}

	if !isProfileCompleteCheck || !hasTherapyTypesCheck || mandDocCount < 3 || !hasAvailabilityCheck {
		preCheckFailed = true
	}
	if preCheckFailed {
		return nil, fmt.Errorf("%w: missing required documents, therapy types, or availability windows", ErrRepoProfileIncompleteForApproval)
	}

	// Initialize commission balance row on first approval
	// TODO: also assign default commission_profiles row once migration 023 (commission_profiles) is added.
	//       INSERT INTO therapist_commission_profile_history (therapist_profile_id, commission_profile_id, assigned_at, assigned_by_user_id)
	//       SELECT $1, id, NOW(), $2 FROM commission_profiles WHERE is_default = true LIMIT 1
	//       ON CONFLICT DO NOTHING
	_, err = tx.Exec(ctx, `
		INSERT INTO therapist_commission_balances (therapist_profile_id, balance, created_at, updated_at)
		VALUES ($1, 0, NOW(), NOW())
		ON CONFLICT (therapist_profile_id) DO NOTHING
	`, profileID)
	if err != nil {
		return nil, err
	}

	// include old_values/new_values in audit log
	oldApproveValuesJSON := fmt.Sprintf(`{"onboarding_status": "%s", "operational_status": "%s"}`, p.OnboardingStatus, p.OperationalStatus)
	newApproveValuesJSON := fmt.Sprintf(`{"onboarding_status": "approved", "operational_status": "%s"}`, newOperationalStatus)

	_, err = tx.Exec(ctx, `
		INSERT INTO audit_logs (
			actor_user_id, actor_role_code, action_code, action_summary, 
			subject_type, subject_id, reason, old_values, new_values, created_at
		) VALUES (
			$1, 'admin', 'therapist.approve', 'Admin approved therapist onboarding', 
			'therapist_profile', $2, 'Onboarding review completed', $3::jsonb, $4::jsonb, NOW()
		)
	`, adminUserID, profileID, oldApproveValuesJSON, newApproveValuesJSON)
	if err != nil {
		return nil, err
	}

	// Issue 5: notify therapist of approval
	_, err = tx.Exec(ctx, `
		INSERT INTO notifications (
			recipient_user_id, notification_type, channel, title, body, priority, status, created_at, updated_at
		) VALUES (
			$1, 'onboarding_approved', 'in_app', 'Profile Approved',
			'Your therapist profile has been approved. You can now start receiving bookings once your balance is funded.',
			'high', 'created', NOW(), NOW()
		)
	`, p.UserID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &AdminApproveTherapistResponse{
		TherapistProfileID: profileID,
		OnboardingStatus:   string(OnboardingStatusApproved),
		OperationalStatus:  newOperationalStatus,
		ApprovedAt:         approvedAt,
	}, nil
}

func (r *therapistRepositoryImpl) AdminRejectByProfileID(ctx context.Context, profileID string, adminUserID string, reason string) (*AdminRejectTherapistResponse, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var p struct {
		OnboardingStatus string
		UserID           string
	}
	err = tx.QueryRow(ctx, `
		SELECT onboarding_status, user_id 
		FROM therapist_profiles 
		WHERE id = $1 FOR UPDATE
	`, profileID).Scan(&p.OnboardingStatus, &p.UserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTherapistNotFound
		}
		return nil, err
	}

	// Issue 2: only allow rejection from pending_review or pending_re_review
	allowedForReject := p.OnboardingStatus == string(OnboardingStatusPendingReview) ||
		p.OnboardingStatus == string(OnboardingStatusPendingReReview)
	if !allowedForReject {
		return nil, fmt.Errorf("%w: must be pending_review or pending_re_review", ErrRepoInvalidOnboardingStatus)
	}

	var rejectedAt time.Time
	err = tx.QueryRow(ctx, `
		UPDATE therapist_profiles 
		SET 
			onboarding_status = 'rejected', 
			rejected_at = NOW(),
			rejection_reason = $1,
			updated_at = NOW() 
		WHERE id = $2
		RETURNING rejected_at
	`, reason, profileID).Scan(&rejectedAt)
	if err != nil {
		return nil, err
	}

	_, err = tx.Exec(ctx, `
		UPDATE therapist_onboarding_reviews
		SET status = 'rejected', rejection_reason = $1, reviewed_by_user_id = $2, reviewed_at = NOW(), updated_at = NOW()
		WHERE therapist_profile_id = $3 AND status = 'pending'
	`, reason, adminUserID, profileID)
	if err != nil {
		return nil, err
	}

	// Issue 6: include old_values/new_values in audit log
	oldRejectValuesJSON := fmt.Sprintf(`{"onboarding_status": "%s"}`, p.OnboardingStatus)
	_, err = tx.Exec(ctx, `
		INSERT INTO audit_logs (
			actor_user_id, actor_role_code, action_code, action_summary, 
			subject_type, subject_id, reason, old_values, new_values, created_at
		) VALUES (
			$1, 'admin', 'therapist.reject', 'Admin rejected therapist onboarding', 
			'therapist_profile', $2, $3, $4::jsonb, '{"onboarding_status": "rejected"}'::jsonb, NOW()
		)
	`, adminUserID, profileID, reason, oldRejectValuesJSON)
	if err != nil {
		return nil, err
	}

	// Issue 5: notify therapist of rejection
	_, err = tx.Exec(ctx, `
		INSERT INTO notifications (
			recipient_user_id, notification_type, channel, title, body, priority, status, created_at, updated_at
		) VALUES (
			$1, 'onboarding_rejected', 'in_app', 'Profile Rejected',
			'Your therapist profile was rejected. Please review the reason and resubmit.',
			'high', 'created', NOW(), NOW()
		)
	`, p.UserID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &AdminRejectTherapistResponse{
		TherapistProfileID: profileID,
		OnboardingStatus:   string(OnboardingStatusRejected),
		RejectedAt:         rejectedAt,
	}, nil
}

func (r *therapistRepositoryImpl) AdminRequestResubmissionByProfileID(ctx context.Context, profileID string, adminUserID string, reason string) (*AdminRequestResubmissionResponse, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var p struct {
		OnboardingStatus string
		UserID           string
	}
	err = tx.QueryRow(ctx, `
		SELECT onboarding_status, user_id 
		FROM therapist_profiles 
		WHERE id = $1 FOR UPDATE
	`, profileID).Scan(&p.OnboardingStatus, &p.UserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTherapistNotFound
		}
		return nil, err
	}

	if p.OnboardingStatus != string(OnboardingStatusPendingReview) && p.OnboardingStatus != string(OnboardingStatusPendingReReview) {
		return nil, fmt.Errorf("%w: must be pending_review or pending_re_review", ErrRepoInvalidOnboardingStatus)
	}

	// Issue 3: LLD §11.8 recommends `rejected` status (not `profile_incomplete`) for simpler lifecycle
	_, err = tx.Exec(ctx, `
		UPDATE therapist_profiles 
		SET 
			onboarding_status = 'rejected', 
			rejected_at = NOW(),
			rejection_reason = $1,
			updated_at = NOW() 
		WHERE id = $2
	`, reason, profileID)
	if err != nil {
		return nil, err
	}

	_, err = tx.Exec(ctx, `
		UPDATE therapist_onboarding_reviews
		SET status = 'resubmission_requested', review_note = $1, reviewed_by_user_id = $2, reviewed_at = NOW(), updated_at = NOW()
		WHERE therapist_profile_id = $3 AND status = 'pending'
	`, reason, adminUserID, profileID)
	if err != nil {
		return nil, err
	}

	// Issue 6: include old_values/new_values in audit log
	oldResubValuesJSON := fmt.Sprintf(`{"onboarding_status": "%s"}`, p.OnboardingStatus)
	_, err = tx.Exec(ctx, `
		INSERT INTO audit_logs (
			actor_user_id, actor_role_code, action_code, action_summary, 
			subject_type, subject_id, reason, old_values, new_values, created_at
		) VALUES (
			$1, 'admin', 'therapist.request_resubmission', 'Admin requested therapist onboarding resubmission', 
			'therapist_profile', $2, $3, $4::jsonb, '{"onboarding_status": "rejected"}'::jsonb, NOW()
		)
	`, adminUserID, profileID, reason, oldResubValuesJSON)
	if err != nil {
		return nil, err
	}

	// Issue 5: notify therapist of resubmission request
	_, err = tx.Exec(ctx, `
		INSERT INTO notifications (
			recipient_user_id, notification_type, channel, title, body, priority, status, created_at, updated_at
		) VALUES (
			$1, 'onboarding_resubmission_requested', 'in_app', 'Profile Changes Requested',
			'Admin has requested changes in your onboarding details. Please review and resubmit.',
			'high', 'created', NOW(), NOW()
		)
	`, p.UserID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	// Issue 3: return `rejected` status (LLD §11.8 recommendation)
	return &AdminRequestResubmissionResponse{
		TherapistProfileID: profileID,
		OnboardingStatus:   string(OnboardingStatusRejected),
		Message:            "Resubmission requested from therapist.",
	}, nil
}

func (r *therapistRepositoryImpl) AdminUpdateOperationalStatus(ctx context.Context, profileID string, newStatus string, reason string, adminUserID string, isSuperAdmin bool) (*AdminUpdateOperationalStatusResponse, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Issue 7 / Issue 5: also fetch user_id for notification and to determine actor context
	var currentStatus, therapistUserID string
	err = tx.QueryRow(ctx, `
		SELECT operational_status, user_id 
		FROM therapist_profiles 
		WHERE id = $1 FOR UPDATE
	`, profileID).Scan(&currentStatus, &therapistUserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTherapistNotFound
		}
		return nil, err
	}

	if currentStatus == newStatus {
		return nil, fmt.Errorf("%w", ErrRepoSameOperationalStatus)
	}

	// Rule Check
	if newStatus == string(OperationalStatusSuspended) && !isSuperAdmin {
		return nil, fmt.Errorf("%w: cannot suspend", ErrRepoUnauthorizedStatusChange)
	}
	if currentStatus == string(OperationalStatusSuspended) && !isSuperAdmin {
		return nil, fmt.Errorf("%w: cannot reactivate suspended therapist", ErrRepoUnauthorizedStatusChange)
	}

	_, err = tx.Exec(ctx, `
		UPDATE therapist_profiles 
		SET operational_status = $1, updated_at = NOW() 
		WHERE id = $2
	`, newStatus, profileID)
	if err != nil {
		return nil, err
	}

	// Issue 7: use correct change_source and actor_role_code based on role
	changeSource := "admin"
	actorRoleCode := "admin"
	if isSuperAdmin {
		changeSource = "super_admin"
		actorRoleCode = "super_admin"
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO therapist_status_history (
			therapist_profile_id, old_status, new_status, reason, changed_by_user_id, change_source, created_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, NOW()
		)
	`, profileID, currentStatus, newStatus, reason, adminUserID, changeSource)
	if err != nil {
		return nil, err
	}

	// Issue 6: include old_values/new_values in audit log
	oldOpValuesJSON := fmt.Sprintf(`{"operational_status": "%s"}`, currentStatus)
	newOpValuesJSON := fmt.Sprintf(`{"operational_status": "%s"}`, newStatus)

	_, err = tx.Exec(ctx, `
		INSERT INTO audit_logs (
			actor_user_id, actor_role_code, action_code, action_summary, 
			subject_type, subject_id, reason, old_values, new_values, created_at
		) VALUES (
			$1, $2, 'therapist.update_operational_status', 'Admin updated therapist operational status', 
			'therapist_profile', $3, $4, $5::jsonb, $6::jsonb, NOW()
		)
	`, adminUserID, actorRoleCode, profileID, reason, oldOpValuesJSON, newOpValuesJSON)
	if err != nil {
		return nil, err
	}

	// Issue 5: notify therapist of status change
	_, err = tx.Exec(ctx, `
		INSERT INTO notifications (
			recipient_user_id, notification_type, channel, title, body, priority, status, created_at, updated_at
		) VALUES (
			$1, 'operational_status_changed', 'in_app', 'Account Status Changed',
			'Your therapist account status has been updated.',
			'normal', 'created', NOW(), NOW()
		)
	`, therapistUserID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &AdminUpdateOperationalStatusResponse{
		TherapistProfileID: profileID,
		OldStatus:          currentStatus,
		NewStatus:          newStatus,
	}, nil
}

func (r *therapistRepositoryImpl) AdminGetTherapistReviewHistory(ctx context.Context, profileID string) ([]AdminTherapistReviewDto, error) {
	rows, err := r.db.Query(ctx, `
		SELECT 
			id, review_type, status, submitted_at, reviewed_at, review_note, rejection_reason
		FROM therapist_onboarding_reviews
		WHERE therapist_profile_id = $1
		ORDER BY submitted_at DESC
	`, profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reviews []AdminTherapistReviewDto
	for rows.Next() {
		var rev AdminTherapistReviewDto
		if err := rows.Scan(
			&rev.ID,
			&rev.ReviewType,
			&rev.Status,
			&rev.SubmittedAt,
			&rev.ReviewedAt,
			&rev.ReviewNote,
			&rev.RejectionReason,
		); err != nil {
			return nil, err
		}
		reviews = append(reviews, rev)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if reviews == nil {
		reviews = make([]AdminTherapistReviewDto, 0)
	}

	return reviews, nil
}

func (r *therapistRepositoryImpl) AdminGetTherapistStatusHistory(ctx context.Context, profileID string) ([]AdminTherapistStatusHistoryDto, error) {
	rows, err := r.db.Query(ctx, `
		SELECT 
			old_status, new_status, reason, change_source, created_at
		FROM therapist_status_history
		WHERE therapist_profile_id = $1
		ORDER BY created_at DESC
	`, profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []AdminTherapistStatusHistoryDto
	for rows.Next() {
		var hist AdminTherapistStatusHistoryDto
		if err := rows.Scan(
			&hist.OldStatus,
			&hist.NewStatus,
			&hist.Reason,
			&hist.ChangeSource,
			&hist.CreatedAt,
		); err != nil {
			return nil, err
		}
		history = append(history, hist)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if history == nil {
		history = make([]AdminTherapistStatusHistoryDto, 0)
	}

	return history, nil
}

func (r *therapistRepositoryImpl) GetOnboardingStatusData(ctx context.Context, userID string) (*OnboardingStatusResponseData, error) {
	var p struct {
		ID                string
		OnboardingStatus  string
		OperationalStatus string
		IsProfileComplete bool
	}

	err := r.db.QueryRow(ctx, `
		SELECT id, onboarding_status, operational_status, is_profile_complete
		FROM therapist_profiles
		WHERE user_id = $1
	`, userID).Scan(&p.ID, &p.OnboardingStatus, &p.OperationalStatus, &p.IsProfileComplete)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Profile does not exist yet (first-time login)
			return &OnboardingStatusResponseData{
				OnboardingStatus:     string(OnboardingStatusProfileIncomplete),
				OperationalStatus:    string(OperationalStatusInactive),
				IsProfileComplete:    false,
				HasRequiredDocuments: false,
				HasAvailability:      false,
				HasTherapyTypes:      false,
				CanSubmitForReview:   false,
				NextStep:             "complete_profile",
			}, nil
		}
		return nil, err
	}

	// Check therapy types
	var hasTherapyTypes bool
	err = r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM therapist_therapy_types
			WHERE therapist_profile_id = $1 AND is_active = true
		)
	`, p.ID).Scan(&hasTherapyTypes)
	if err != nil {
		return nil, err
	}

	// Check availability templates/windows
	var hasAvailability bool
	err = r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM therapist_availability_windows
			WHERE therapist_profile_id = $1 AND is_active = true
		)
	`, p.ID).Scan(&hasAvailability)
	if err != nil {
		return nil, err
	}

	// Check if required documents are uploaded
	// Issue 8: include profile_photo in mandatory doc check (LLD §8)
	var mandDocCount int
	err = r.db.QueryRow(ctx, `
		SELECT COUNT(DISTINCT document_type)
		FROM therapist_documents
		WHERE therapist_profile_id = $1 
		  AND status = 'submitted'
		  AND document_type IN ('government_id', 'qualification_certificate', 'profile_photo')
	`, p.ID).Scan(&mandDocCount)
	if err != nil {
		return nil, err
	}
	hasRequiredDocuments := (mandDocCount == 3)

	// Calculate state machine — include pending_re_review so re-review therapists can submit
	isSubmittableStatus := (p.OnboardingStatus == string(OnboardingStatusProfileIncomplete) ||
		p.OnboardingStatus == string(OnboardingStatusRejected) ||
		p.OnboardingStatus == string(OnboardingStatusPendingReReview))
	canSubmitForReview := isSubmittableStatus && p.IsProfileComplete && hasTherapyTypes && hasRequiredDocuments && hasAvailability
	nextStep := CalculateNextStep(OnboardingStatus(p.OnboardingStatus), p.IsProfileComplete, hasTherapyTypes, hasRequiredDocuments, hasAvailability)

	return &OnboardingStatusResponseData{
		OnboardingStatus:     p.OnboardingStatus,
		OperationalStatus:    p.OperationalStatus,
		IsProfileComplete:    p.IsProfileComplete,
		HasRequiredDocuments: hasRequiredDocuments,
		HasAvailability:      hasAvailability,
		HasTherapyTypes:      hasTherapyTypes,
		CanSubmitForReview:   canSubmitForReview,
		NextStep:             nextStep,
	}, nil
}

func (r *therapistRepositoryImpl) UpdateTherapyTypes(ctx context.Context, userID string, codes []string) error {
	uniqueMap := make(map[string]bool)
	for _, c := range codes {
		uniqueMap[c] = true
	}
	uniqueCodes := make([]string, 0, len(uniqueMap))
	for c := range uniqueMap {
		uniqueCodes = append(uniqueCodes, c)
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var p struct {
		ID               string
		OnboardingStatus string
	}
	err = tx.QueryRow(ctx, `
		SELECT id, onboarding_status
		FROM therapist_profiles
		WHERE user_id = $1
	`, userID).Scan(&p.ID, &p.OnboardingStatus)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrTherapistNotFound
		}
		return err
	}

	var activeCount int
	err = tx.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM therapy_types
		WHERE is_active = true AND code = ANY($1)
	`, uniqueCodes).Scan(&activeCount)
	if err != nil {
		return err
	}

	if activeCount != len(uniqueCodes) {
		return ErrInvalidInput
	}

	if OnboardingStatus(p.OnboardingStatus) == OnboardingStatusApproved {
		rows, err := tx.Query(ctx, `
			SELECT therapy_type_code
			FROM therapist_therapy_types
			WHERE therapist_profile_id = $1 AND is_active = true
		`, p.ID)
		if err != nil {
			return err
		}
		defer rows.Close()

		currentCodes := make(map[string]bool)
		for rows.Next() {
			var code string
			if err := rows.Scan(&code); err == nil {
				currentCodes[code] = true
			}
		}

		isDifferent := len(currentCodes) != len(uniqueCodes)
		if !isDifferent {
			for _, code := range uniqueCodes {
				if !currentCodes[code] {
					isDifferent = true
					break
				}
			}
		}

		if isDifferent {
			_, err = tx.Exec(ctx, `
				UPDATE therapist_profiles
				SET onboarding_status = 'pending_re_review', operational_status = 'inactive', updated_at = NOW()
				WHERE id = $1
			`, p.ID)
			if err != nil {
				return err
			}
		}
	}

	_, err = tx.Exec(ctx, `
		UPDATE therapist_therapy_types
		SET is_active = false, updated_at = NOW()
		WHERE therapist_profile_id = $1
	`, p.ID)
	if err != nil {
		return err
	}

	for _, code := range uniqueCodes {
		_, err = tx.Exec(ctx, `
			INSERT INTO therapist_therapy_types (therapist_profile_id, therapy_type_code, is_active, created_at, updated_at)
			VALUES ($1, $2, true, NOW(), NOW())
			ON CONFLICT (therapist_profile_id, therapy_type_code)
			DO UPDATE SET is_active = true, updated_at = NOW()
		`, p.ID, code)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

// ─── Document Management ──────────────────────────────────────────────────────

// ValidateUploadedFileOwnership checks that the uploaded_file exists in uploaded_files
// and is owned by the given userID.
func (r *therapistRepositoryImpl) ValidateUploadedFileOwnership(ctx context.Context, uploadedFileID, userID string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM uploaded_files
			WHERE id = $1
			  AND (uploaded_by_user_id = $2 OR owner_user_id = $2)
			  AND status = 'uploaded'
		)
	`, uploadedFileID, userID).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

// AddDocument creates a new therapist_documents row and a corresponding file_attachments row.
func (r *therapistRepositoryImpl) AddDocument(ctx context.Context, profileID string, req *AddDocumentRequest) (*TherapistDocument, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Parse optional dates
	var issuedDate *time.Time
	var expiryDate *time.Time
	if req.IssuedDate != nil && *req.IssuedDate != "" {
		t, err := time.Parse("2006-01-02", *req.IssuedDate)
		if err != nil {
			return nil, ErrInvalidInput
		}
		issuedDate = &t
	}
	if req.ExpiryDate != nil && *req.ExpiryDate != "" {
		t, err := time.Parse("2006-01-02", *req.ExpiryDate)
		if err != nil {
			return nil, ErrInvalidInput
		}
		expiryDate = &t
	}

	// Insert into therapist_documents
	var doc TherapistDocument
	err = tx.QueryRow(ctx, `
		INSERT INTO therapist_documents (
			therapist_profile_id, uploaded_file_id, document_type,
			document_number, issuing_authority, issued_date, expiry_date,
			status, uploaded_at, created_at, updated_at
		) VALUES (
			$1, $2, $3,
			$4, $5, $6, $7,
			'submitted', NOW(), NOW(), NOW()
		)
		RETURNING id, therapist_profile_id, uploaded_file_id, document_type,
		          document_number, issuing_authority, issued_date, expiry_date,
		          status, uploaded_at, created_at, updated_at
	`,
		profileID, req.UploadedFileID, req.DocumentType,
		req.DocumentNumber, req.IssuingAuthority, issuedDate, expiryDate,
	).Scan(
		&doc.ID, &doc.TherapistProfileID, &doc.UploadedFileID, &doc.DocumentType,
		&doc.DocumentNumber, &doc.IssuingAuthority, &doc.IssuedDate, &doc.ExpiryDate,
		&doc.Status, &doc.UploadedAt, &doc.CreatedAt, &doc.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	// Insert into file_attachments
	_, err = tx.Exec(ctx, `
		INSERT INTO file_attachments (file_id, subject_type, subject_id, attachment_type, created_by_user_id)
		VALUES ($1, 'therapist_profile', $2, $3, (
			SELECT user_id FROM therapist_profiles WHERE id = $2
		))
	`, req.UploadedFileID, profileID, req.DocumentType)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &doc, nil
}

// ListDocuments returns all non-replaced/removed documents for a therapist profile.
func (r *therapistRepositoryImpl) ListDocuments(ctx context.Context, profileID string) ([]*TherapistDocument, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, therapist_profile_id, uploaded_file_id, document_type,
		       document_number, issuing_authority, issued_date, expiry_date,
		       status, uploaded_at, created_at, updated_at
		FROM therapist_documents
		WHERE therapist_profile_id = $1
		  AND status = 'submitted'
		ORDER BY uploaded_at DESC
	`, profileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var docs []*TherapistDocument
	for rows.Next() {
		var doc TherapistDocument
		if err := rows.Scan(
			&doc.ID, &doc.TherapistProfileID, &doc.UploadedFileID, &doc.DocumentType,
			&doc.DocumentNumber, &doc.IssuingAuthority, &doc.IssuedDate, &doc.ExpiryDate,
			&doc.Status, &doc.UploadedAt, &doc.CreatedAt, &doc.UpdatedAt,
		); err != nil {
			return nil, err
		}
		docs = append(docs, &doc)
	}

	if docs == nil {
		docs = []*TherapistDocument{}
	}
	return docs, rows.Err()
}

// GetDocumentByID retrieves a single therapist_documents row.
func (r *therapistRepositoryImpl) GetDocumentByID(ctx context.Context, documentID string) (*TherapistDocument, error) {
	var doc TherapistDocument
	err := r.db.QueryRow(ctx, `
		SELECT id, therapist_profile_id, uploaded_file_id, document_type,
		       document_number, issuing_authority, issued_date, expiry_date,
		       status, uploaded_at, created_at, updated_at
		FROM therapist_documents
		WHERE id = $1 AND status != 'removed'
	`, documentID).Scan(
		&doc.ID, &doc.TherapistProfileID, &doc.UploadedFileID, &doc.DocumentType,
		&doc.DocumentNumber, &doc.IssuingAuthority, &doc.IssuedDate, &doc.ExpiryDate,
		&doc.Status, &doc.UploadedAt, &doc.CreatedAt, &doc.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrDocumentNotFound
		}
		return nil, err
	}
	return &doc, nil
}

// ReplaceDocument soft-deletes the old doc and creates a new one in a transaction.
// It also creates a new file_attachments row for the replacement file.
func (r *therapistRepositoryImpl) ReplaceDocument(ctx context.Context, documentID, newUploadedFileID, profileID string) (*TherapistDocument, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Fetch old document details
	var old TherapistDocument
	err = tx.QueryRow(ctx, `
		SELECT id, therapist_profile_id, document_type, status
		FROM therapist_documents
		WHERE id = $1 AND status = 'submitted'
	`, documentID).Scan(&old.ID, &old.TherapistProfileID, &old.DocumentType, &old.Status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrDocumentNotFound
		}
		return nil, err
	}

	// Mark old document as replaced
	_, err = tx.Exec(ctx, `
		UPDATE therapist_documents
		SET status = 'replaced', updated_at = NOW()
		WHERE id = $1
	`, documentID)
	if err != nil {
		return nil, err
	}

	// Insert new document with same type
	var newDoc TherapistDocument
	err = tx.QueryRow(ctx, `
		INSERT INTO therapist_documents (
			therapist_profile_id, uploaded_file_id, document_type,
			status, uploaded_at, created_at, updated_at
		) VALUES (
			$1, $2, $3,
			'submitted', NOW(), NOW(), NOW()
		)
		RETURNING id, therapist_profile_id, uploaded_file_id, document_type,
		          document_number, issuing_authority, issued_date, expiry_date,
		          status, uploaded_at, created_at, updated_at
	`, old.TherapistProfileID, newUploadedFileID, old.DocumentType,
	).Scan(
		&newDoc.ID, &newDoc.TherapistProfileID, &newDoc.UploadedFileID, &newDoc.DocumentType,
		&newDoc.DocumentNumber, &newDoc.IssuingAuthority, &newDoc.IssuedDate, &newDoc.ExpiryDate,
		&newDoc.Status, &newDoc.UploadedAt, &newDoc.CreatedAt, &newDoc.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	// Insert new file_attachment for replacement file
	_, err = tx.Exec(ctx, `
		INSERT INTO file_attachments (file_id, subject_type, subject_id, attachment_type, created_by_user_id)
		VALUES ($1, 'therapist_profile', $2, $3, (
			SELECT user_id FROM therapist_profiles WHERE id = $2
		))
	`, newUploadedFileID, old.TherapistProfileID, old.DocumentType)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &newDoc, nil
}

// SetPendingReReview updates the onboarding status of a profile to pending_re_review and logs the change.
func (r *therapistRepositoryImpl) SetPendingReReview(ctx context.Context, profileID string, reason string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var userID string
	err = tx.QueryRow(ctx, `
		UPDATE therapist_profiles
		SET onboarding_status = 'pending_re_review', operational_status = 'inactive', updated_at = NOW()
		WHERE id = $1
		RETURNING user_id
	`, profileID).Scan(&userID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO audit_logs (
			actor_user_id, actor_role_code, action_code, action_summary, 
			subject_type, subject_id, reason, created_at
		) VALUES (
			$1, 'system', 'therapist.pending_re_review', 'System moved profile to pending re-review', 
			'therapist_profile', $2, $3, NOW()
		)
	`, userID, profileID, reason)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}
