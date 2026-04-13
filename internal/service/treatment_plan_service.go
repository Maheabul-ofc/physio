package service

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/repository"
)

// TherapistInfo holds the minimal therapist data shown on the treatment plan page.
type TherapistInfo struct {
	ID            string
	Name          *string
	ProfilePicURL *string
}

// TreatmentPlanWithSessions combines a plan, its sessions, and therapist info for the detail view.
type TreatmentPlanWithSessions struct {
	Plan      *domain.TreatmentPlan
	Sessions  []*domain.Session
	Therapist *TherapistInfo
}

type TreatmentPlanService interface {
	GetTreatmentPlan(ctx context.Context, planID, patientID string) (*TreatmentPlanWithSessions, error)
	Pause(ctx context.Context, planID, patientID string, pauseUntil *time.Time) error
	Resume(ctx context.Context, planID, patientID string) error
	Cancel(ctx context.Context, planID, patientID string) error
	CreateExtensionRequest(ctx context.Context, req *domain.ExtensionRequest, patientID string) (*domain.ExtensionRequest, error)
	GetStats(ctx context.Context, therapistID string) (*domain.TreatmentPlanStats, error)

	GetActivePlans(ctx context.Context, therapistID string) ([]*domain.ActiveTreatmentPlanDTO, error)
}

type treatmentPlanService struct {
	treatmentPlanRepo    repository.TreatmentPlanRepository
	sessionRepo          repository.SessionRepository
	userRepo             repository.UserRepository
	extensionRequestRepo repository.ExtensionRequestRepository
	therapistRepo        repository.TherapistRepository
}

func NewTreatmentPlanService(
	treatmentPlanRepo repository.TreatmentPlanRepository,
	sessionRepo repository.SessionRepository,
	userRepo repository.UserRepository,
	extensionRequestRepo repository.ExtensionRequestRepository,
	therapistRepo repository.TherapistRepository,
) TreatmentPlanService {
	return &treatmentPlanService{
		treatmentPlanRepo:    treatmentPlanRepo,
		sessionRepo:          sessionRepo,
		userRepo:             userRepo,
		extensionRequestRepo: extensionRequestRepo,
		therapistRepo:        therapistRepo,
	}
}

// GetTreatmentPlan fetches plan (with ownership check), sessions, and therapist basic info.
func (s *treatmentPlanService) GetTreatmentPlan(ctx context.Context, planID, patientID string) (*TreatmentPlanWithSessions, error) {
	plan, err := s.treatmentPlanRepo.GetByIDForPatient(ctx, planID, patientID)
	if err != nil {
		return nil, err
	}

	sessions, err := s.sessionRepo.ListByTreatmentPlanID(ctx, planID)
	if err != nil {
		return nil, err
	}
	if sessions == nil {
		sessions = []*domain.Session{}
	}

	// Fetch therapist name + profile pic from users table
	therapistUser, err := s.userRepo.GetByID(ctx, plan.TherapistID)
	if err != nil {
		return nil, err
	}

	return &TreatmentPlanWithSessions{
		Plan:     plan,
		Sessions: sessions,
		Therapist: &TherapistInfo{
			ID:            therapistUser.ID,
			Name:          therapistUser.Name,
			ProfilePicURL: therapistUser.ProfilePicURL,
		},
	}, nil
}

// Pause sets the plan to PAUSED status.
func (s *treatmentPlanService) Pause(ctx context.Context, planID, patientID string, pauseUntil *time.Time) error {
	err := s.treatmentPlanRepo.Pause(ctx, planID, patientID, pauseUntil)
	if errors.Is(err, repository.ErrTreatmentPlanNotEligible) {
		return err
	}
	return err
}

// Resume resumes a PAUSED plan and shifts all future sessions by the pause duration.
func (s *treatmentPlanService) Resume(ctx context.Context, planID, patientID string) error {
	// Resume returns the plan with paused_at so we can compute the shift.
	plan, err := s.treatmentPlanRepo.Resume(ctx, planID, patientID)
	if err != nil {
		return err
	}

	// Compute how many days the plan was paused.
	if plan.PausedAt != nil {
		pauseDuration := time.Since(*plan.PausedAt)
		shiftDays := int(math.Ceil(pauseDuration.Hours() / 24))
		if shiftDays > 0 {
			if err := s.sessionRepo.ShiftFutureSessions(ctx, planID, shiftDays); err != nil {
				return err
			}
		}
	}
	return nil
}

// Cancel cancels the plan and all its future scheduled sessions.
func (s *treatmentPlanService) Cancel(ctx context.Context, planID, patientID string) error {
	// Cancel sessions first (soft-delete), then cancel the plan.
	if err := s.sessionRepo.CancelFutureSessions(ctx, planID); err != nil {
		return err
	}
	return s.treatmentPlanRepo.Cancel(ctx, planID, patientID)
}

// CreateExtensionRequest validates the plan is ACTIVE then inserts a new extension request.
func (s *treatmentPlanService) CreateExtensionRequest(ctx context.Context, req *domain.ExtensionRequest, patientID string) (*domain.ExtensionRequest, error) {
	// Verify plan belongs to patient and is ACTIVE.
	plan, err := s.treatmentPlanRepo.GetByIDForPatient(ctx, req.TreatmentPlanID, patientID)
	if err != nil {
		return nil, err
	}
	if plan.Status != "ACTIVE" {
		return nil, errors.New("extension requests can only be made on active treatment plans")
	}

	req.Type = "PATIENT_INITIATED"
	return s.extensionRequestRepo.Create(ctx, req)
}

func (s *treatmentPlanService) GetStats(ctx context.Context, therapistID string) (*domain.TreatmentPlanStats, error) {
	// Business logic can be added here later if needed (e.g., verifying therapist status)
	return s.treatmentPlanRepo.GetStats(ctx, therapistID)
}

// GetStats fetches treatment plan statistics for a therapist.
// func (s *treatmentPlanService) GetStats(ctx context.Context, therapistID string) (*domain.TreatmentPlanStats, error) {
// 	active, completed, err := s.treatmentPlanRepo.GetStatsByTherapistID(ctx, therapistID)
// 	if err != nil {
// 		return nil, err
// 	}

// 	missed, err := s.therapistRepo.GetMissedSessionsCount(ctx, therapistID)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return &domain.TreatmentPlanStats{
// 		ActivePlans:    active,
// 		CompletedPlans: completed,
// 		MissedSessions: missed,
// 	}, nil
// }

// GetActivePlans retrieves a list of active treatment plans for the therapist dashboard.
func (s *treatmentPlanService) GetActivePlans(ctx context.Context, therapistID string) ([]*domain.ActiveTreatmentPlanDTO, error) {
	return s.treatmentPlanRepo.GetActivePlansByTherapistID(ctx, therapistID)
}
