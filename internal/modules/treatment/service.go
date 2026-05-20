package treatment

import (
	"context"
	"math"
	"time"

	"github.com/elvis902/physio-backend/internal/logger"
	session "github.com/elvis902/physio-backend/internal/modules/session"
	user "github.com/elvis902/physio-backend/internal/modules/user"
	"go.uber.org/zap"
)

type TreatmentService interface {
	GetTreatmentPlan(ctx context.Context, id, patientID string) (*TreatmentPlanResponse, error)
	Pause(ctx context.Context, id, patientID string, pauseUntil *time.Time) error
	Resume(ctx context.Context, id, patientID string) error
	Cancel(ctx context.Context, id, patientID string) error
	CreateExtensionRequest(ctx context.Context, planID, patientID string, req ExtensionRequestDTO) error
	RespondToExtension(ctx context.Context, extensionID, therapistID string, req RespondExtensionRequestDTO) error
}

type treatmentService struct {
	repo        TreatmentRepository
	sessionRepo session.SessionRepository
	userRepo    user.UserRepository
}

func NewTreatmentService(
	repo TreatmentRepository,
	sessionRepo session.SessionRepository,
	userRepo user.UserRepository,
) TreatmentService {
	return &treatmentService{
		repo:        repo,
		sessionRepo: sessionRepo,
		userRepo:    userRepo,
	}
}

func (s *treatmentService) GetTreatmentPlan(ctx context.Context, id, patientID string) (*TreatmentPlanResponse, error) {
	plan, err := s.repo.GetByIDForPatient(ctx, id, patientID)
	if err != nil { return nil, err }

	sessions, _ := s.sessionRepo.ListByTreatmentPlanID(ctx, id)
	
	therapist, _ := s.userRepo.GetByID(ctx, plan.TherapistID)

	res := &TreatmentPlanResponse{
		ID:                    plan.ID,
		Status:                string(plan.Status),
		TherapyType:           plan.TherapyType,
		Therapist:             therapist,
		TotalSessions:         plan.TotalSessions,
		SessionsCompleted:     plan.SessionsCompleted,
		FrequencyIntervalDays: plan.FrequencyIntervalDays,
		StartDate:             plan.StartDate.Format("2006-01-02"),
		CreatedAt:             plan.CreatedAt,
		Sessions:              sessions,
	}
	if plan.EndDate != nil {
		d := plan.EndDate.Format("2006-01-02")
		res.EndDate = &d
	}
	if plan.PauseUntil != nil {
		t := plan.PauseUntil.Format(time.RFC3339)
		res.PauseUntil = &t
	}

	return res, nil
}

func (s *treatmentService) Pause(ctx context.Context, id, patientID string, pauseUntil *time.Time) error {
	logger.Info("Pausing treatment plan", zap.String("planID", id), zap.String("patientID", patientID))
	return s.repo.Pause(ctx, id, patientID, pauseUntil)
}

func (s *treatmentService) Resume(ctx context.Context, id, patientID string) error {
	logger.Info("Resuming treatment plan", zap.String("planID", id), zap.String("patientID", patientID))
	plan, err := s.repo.Resume(ctx, id, patientID)
	if err != nil { return err }

	if plan.PausedAt != nil {
		pauseDuration := time.Since(*plan.PausedAt)
		shiftDays := int(math.Ceil(pauseDuration.Hours() / 24))
		if shiftDays > 0 {
			logger.Info("Shifting future sessions due to pause duration", zap.Int("shiftDays", shiftDays))
			return s.sessionRepo.ShiftFutureSessions(ctx, id, shiftDays)
		}
	}
	return nil
}

func (s *treatmentService) Cancel(ctx context.Context, id, patientID string) error {
	logger.Info("Cancelling treatment plan", zap.String("planID", id), zap.String("patientID", patientID))
	if err := s.sessionRepo.CancelFutureSessions(ctx, id); err != nil {
		return err
	}
	return s.repo.Cancel(ctx, id, patientID)
}

func (s *treatmentService) CreateExtensionRequest(ctx context.Context, planID, patientID string, req ExtensionRequestDTO) error {
	logger.Info("Creating extension request", zap.String("planID", planID))
	
	startDate, _ := time.Parse("2006-01-02", req.FirstSessionStartDate)
	
	ext := &ExtensionRequest{
		TreatmentPlanID:       planID,
		RequestedSessions:     req.RequestedSessions,
		FrequencyIntervalDays: req.FrequencyIntervalDays,
		FirstSessionStartDate: startDate,
		Reason:                req.Reason,
	}
	return s.repo.CreateExtension(ctx, ext)
}

func (s *treatmentService) RespondToExtension(ctx context.Context, extensionID, therapistID string, req RespondExtensionRequestDTO) error {
	logger.Info("Responding to extension request", zap.String("extensionID", extensionID), zap.String("status", req.Status))
	return s.repo.UpdateExtensionStatus(ctx, extensionID, ExtensionStatus(req.Status), req.RejectReason)
}
