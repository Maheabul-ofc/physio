package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"time"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/repository"
	"github.com/jackc/pgx/v5/pgxpool"
)

// MatchInput holds the data needed to finalise a therapist match.
type MatchInput struct {
	BookingRequestID   string
	TherapistID        string
	SessionScheduledAt time.Time
}

// MatchResult contains the IDs and OTPs created during a successful match.
type MatchResult struct {
	TreatmentPlanID string
	SessionID       string
	StartOTP        string
	EndOTP          string
}

type MatchingService interface {
	Match(ctx context.Context, input MatchInput) (*MatchResult, error)
}

type matchingService struct {
	db                *pgxpool.Pool
	bookingRepo       repository.BookingRepository
	treatmentPlanRepo repository.TreatmentPlanRepository
	sessionRepo       repository.SessionRepository
}

func NewMatchingService(
	db *pgxpool.Pool,
	bookingRepo repository.BookingRepository,
	treatmentPlanRepo repository.TreatmentPlanRepository,
	sessionRepo repository.SessionRepository,
) MatchingService {
	return &matchingService{
		db:                db,
		bookingRepo:       bookingRepo,
		treatmentPlanRepo: treatmentPlanRepo,
		sessionRepo:       sessionRepo,
	}
}

// Match finalises a therapist match in a single atomic transaction:
//  1. Creates a treatment_plan (shell — total_sessions/frequency NULL)
//  2. Creates the first (diagnostic) session with generated OTPs
//  3. Updates the booking_request → ASSIGNED
func (s *matchingService) Match(ctx context.Context, input MatchInput) (*MatchResult, error) {
	// Fetch booking request to get patient_id and therapy_type
	booking, err := s.bookingRepo.GetByIDInternal(ctx, input.BookingRequestID)
	if err != nil {
		return nil, fmt.Errorf("booking request not found: %w", err)
	}
	if booking.Status != "PENDING" {
		return nil, errors.New("booking request is not in PENDING status")
	}

	// Generate 6-digit OTPs using crypto/rand
	startOTP, err := generateOTP()
	if err != nil {
		return nil, fmt.Errorf("failed to generate start OTP: %w", err)
	}
	endOTP, err := generateOTP()
	if err != nil {
		return nil, fmt.Errorf("failed to generate end OTP: %w", err)
	}

	// Begin transaction
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// 1. Create treatment plan (shell)
	plan := &domain.TreatmentPlan{
		BookingRequestID: input.BookingRequestID,
		PatientID:        booking.PatientID,
		TherapistID:      input.TherapistID,
		TherapyType:      booking.TherapyType,
		StartDate:        input.SessionScheduledAt,
	}
	plan, err = s.treatmentPlanRepo.Create(ctx, tx, plan)
	if err != nil {
		return nil, fmt.Errorf("failed to create treatment plan: %w", err)
	}

	// 2. Create first (diagnostic) session
	session := &domain.Session{
		TreatmentPlanID: plan.ID,
		PatientID:       booking.PatientID,
		TherapistID:     input.TherapistID,
		SessionNumber:   1,
		IsFirstSession:  true,
		ScheduledAt:     input.SessionScheduledAt,
		StartOTP:        &startOTP,
		EndOTP:          &endOTP,
	}
	session, err = s.sessionRepo.Create(ctx, tx, session)
	if err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	// 3. Mark booking request as ASSIGNED
	if err := s.bookingRepo.AssignTherapist(ctx, tx, input.BookingRequestID, input.TherapistID, plan.ID); err != nil {
		return nil, fmt.Errorf("failed to assign therapist: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit match transaction: %w", err)
	}

	return &MatchResult{
		TreatmentPlanID: plan.ID,
		SessionID:       session.ID,
		StartOTP:        startOTP,
		EndOTP:          endOTP,
	}, nil
}

// generateOTP returns a cryptographically random 6-digit numeric string.
func generateOTP() (string, error) {
	b := make([]byte, 3) // 3 bytes → up to 16M values, trim to 6 digits
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	n := int(b[0])<<16 | int(b[1])<<8 | int(b[2])
	return fmt.Sprintf("%06d", n%1000000), nil
}
