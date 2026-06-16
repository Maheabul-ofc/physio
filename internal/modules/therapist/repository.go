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

func (r *therapistRepositoryImpl) Approve(ctx context.Context, userID string) error {
	// Always set operational_status = active on approval (first approval or re-review).
	// Exception: if already suspended, keep it suspended (admin must unsuspend explicitly).
	_, err := r.db.Exec(ctx, `
		UPDATE therapist_profiles 
		SET 
			operational_status = CASE
				WHEN operational_status = 'suspended' THEN 'suspended'
				ELSE 'active'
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
		SET operational_status = 'suspended', rejection_reason = $2, updated_at = NOW() 
		WHERE user_id = $1
	`, userID, reason)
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

	// Check if required documents are uploaded using therapist_documents
	// Mandatory types per LLD §8: government_id, qualification_certificate, profile_photo
	// professional_registration_certificate is "if applicable" so excluded from hard gate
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
