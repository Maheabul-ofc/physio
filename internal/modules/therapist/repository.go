package therapist

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

type TherapistRepository interface {
	GetBalanceByTherapistID(ctx context.Context, therapistID string) (decimal.Decimal, error)
	GetProfileByUserID(ctx context.Context, userID string) (*TherapistProfile, error)
	UpsertProfile(ctx context.Context, userID string, req *UpdateTherapistProfileRequest) (*TherapistProfile, error)
	SubmitProfile(ctx context.Context, userID string, note string) error
	GetAvailability(ctx context.Context, userID string) ([]TherapistAvailabilityWindow, error)
	ReplaceAvailability(ctx context.Context, userID string, windows []AvailabilityWindowDto) error
	GetByUserID(ctx context.Context, userID string) (*Therapist, error)
	Approve(ctx context.Context, userID string) error
	Reject(ctx context.Context, userID string, reason *string) error
	Suspend(ctx context.Context, userID string, reason *string) error
	AdminUpdate(ctx context.Context, userID string, req *AdminUpdateTherapistRequest) (*Therapist, error)
	GetOnboardingStatusData(ctx context.Context, userID string) (*OnboardingStatusResponseData, error)
	UpdateTherapyTypes(ctx context.Context, userID string, codes []string) error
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
		ID                   string
		OnboardingStatus     string
		OperationalStatus    string
		Qualification        string
		RegistrationNumber   string
		BaseLocationAddress  string
		BaseLatitude         float64
		BaseLongitude        float64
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

func (r *therapistRepositoryImpl) Approve(ctx context.Context, userID string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE therapist_profiles 
		SET 
			operational_status = CASE 
				WHEN onboarding_status = 'pending_re_review' THEN 'active'
				ELSE operational_status
			END,
			onboarding_status = 'approved', 
			approved_at = NOW(),
			updated_at = NOW() 
		WHERE user_id = $1
	`, userID)
	return err
}

func (r *therapistRepositoryImpl) Reject(ctx context.Context, userID string, reason *string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE therapist_profiles 
		SET onboarding_status = 'rejected', rejection_reason = $2, rejected_at = NOW(), updated_at = NOW() 
		WHERE user_id = $1
	`, userID, reason)
	return err
}

func (r *therapistRepositoryImpl) Suspend(ctx context.Context, userID string, reason *string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE therapist_profiles 
		SET operational_status = 'suspended', updated_at = NOW() 
		WHERE user_id = $1
	`, userID)
	return err
}

func (r *therapistRepositoryImpl) AdminUpdate(ctx context.Context, userID string, req *AdminUpdateTherapistRequest) (*Therapist, error) {
	var dbStatus *string
	if req.Status != nil {
		s := strings.ToLower(*req.Status)
		dbStatus = &s
	}
	query := `
		UPDATE therapist_profiles
		SET
			onboarding_status = COALESCE($2, onboarding_status),
			is_profile_complete = COALESCE($3, is_profile_complete),
			updated_at          = NOW()
		WHERE user_id = $1
	`
	_, err := r.db.Exec(ctx, query, userID, dbStatus, req.IsVerified)
	if err != nil {
		return nil, err
	}
	return r.GetByUserID(ctx, userID)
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
	var mandDocCount int
	err = r.db.QueryRow(ctx, `
		SELECT COUNT(DISTINCT document_type)
		FROM therapist_documents
		WHERE therapist_profile_id = $1 
		  AND status = 'submitted'
		  AND document_type IN ('government_id', 'qualification_certificate')
	`, p.ID).Scan(&mandDocCount)
	if err != nil {
		return nil, err
	}
	hasRequiredDocuments := (mandDocCount == 2)

	// Calculate state machine
	isSubmittableStatus := (p.OnboardingStatus == string(OnboardingStatusProfileIncomplete) || p.OnboardingStatus == string(OnboardingStatusRejected))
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

