package matching

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"

	"github.com/elvis902/physio-backend/internal/logger"
	"github.com/elvis902/physio-backend/internal/modules/booking"
	"github.com/elvis902/physio-backend/internal/modules/session"
	"github.com/elvis902/physio-backend/internal/modules/treatment"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type MatchingService interface {
	Match(ctx context.Context, input MatchRequest) (*MatchResult, error)
}

type matchingService struct {
	db                *pgxpool.Pool
	matchingRepo      MatchingRepository
	bookingRepo       booking.BookingRepository
	treatmentPlanRepo treatment.TreatmentRepository
	sessionRepo       session.SessionRepository
}

func NewMatchingService(
	db *pgxpool.Pool,
	matchingRepo MatchingRepository,
	bookingRepo booking.BookingRepository,
	treatmentPlanRepo treatment.TreatmentRepository,
	sessionRepo session.SessionRepository,
) MatchingService {
	return &matchingService{
		db:                db,
		matchingRepo:      matchingRepo,
		bookingRepo:       bookingRepo,
		treatmentPlanRepo: treatmentPlanRepo,
		sessionRepo:       sessionRepo,
	}
}

func (s *matchingService) Match(ctx context.Context, input MatchRequest) (*MatchResult, error) {
	logger.Info("Starting final matching process", 
		zap.String("bookingID", input.BookingRequestID), 
		zap.String("therapistID", input.TherapistID))

	b, err := s.bookingRepo.GetByIDInternal(ctx, input.BookingRequestID)
	if err != nil {
		logger.Error("Failed to fetch booking for matching", zap.Error(err), zap.String("bookingID", input.BookingRequestID))
		return nil, fmt.Errorf("booking request not found: %w", err)
	}
	if b.Status != booking.StatusPending {
		logger.Warn("Booking is not in PENDING status for matching", zap.String("bookingID", input.BookingRequestID), zap.String("status", string(b.Status)))
		return nil, errors.New("booking request is not in PENDING status")
	}

	startOTP, _ := generateOTP()
	endOTP, _ := generateOTP()

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	plan := &treatment.TreatmentPlan{
		BookingRequestID: input.BookingRequestID,
		PatientID:        b.PatientID,
		TherapistID:      input.TherapistID,
		TherapyType:      b.TherapyType,
		StartDate:        input.SessionScheduledAt,
		TotalSessions:    12, // Default
		FrequencyIntervalDays: 2, // Default
	}
	plan, err = s.treatmentPlanRepo.Create(ctx, tx, plan)
	if err != nil {
		logger.Error("Failed to create treatment plan during match", zap.Error(err))
		return nil, err
	}

	sess := &session.Session{
		TreatmentPlanID: plan.ID,
		PatientID:       b.PatientID,
		TherapistID:     input.TherapistID,
		SessionNumber:   1,
		IsFirstSession:  true,
		ScheduledAt:     input.SessionScheduledAt,
		StartOTP:        &startOTP,
		EndOTP:          &endOTP,
	}
	sess, err = s.sessionRepo.CreateWithTx(ctx, tx, sess)
	if err != nil {
		logger.Error("Failed to create session during match", zap.Error(err))
		return nil, err
	}

	if err := s.bookingRepo.AssignTherapist(ctx, tx, input.BookingRequestID, input.TherapistID, plan.ID); err != nil {
		logger.Error("Failed to update booking assignment", zap.Error(err))
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	logger.Info("Matching finalized successfully", 
		zap.String("bookingID", input.BookingRequestID), 
		zap.String("planID", plan.ID))

	return &MatchResult{
		TreatmentPlanID: plan.ID,
		SessionID:       sess.ID,
		StartOTP:        startOTP,
		EndOTP:          endOTP,
	}, nil
}

func generateOTP() (string, error) {
	b := make([]byte, 3)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	n := int(b[0])<<16 | int(b[1])<<8 | int(b[2])
	return fmt.Sprintf("%06d", n%1000000), nil
}
