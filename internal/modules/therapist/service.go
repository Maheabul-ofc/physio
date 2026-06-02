package therapist

import (
	"context"

	"github.com/elvis902/physio-backend/internal/logger"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type TherapistService interface {
	GetTherapistBalance(ctx context.Context, therapistID string) (*BalanceResponse, error)
	GetTherapistProfile(ctx context.Context, userID string) (*TherapistProfile, error)
	UpdateTherapistProfile(ctx context.Context, userID string, req *UpdateTherapistProfileRequest) (*UpdateTherapistProfileResponse, error)
	SubmitProfile(ctx context.Context, userID string) error
	GetTherapist(ctx context.Context, userID string) (*Therapist, error)
	AdminUpdateTherapistProfile(ctx context.Context, userID string, req *AdminUpdateTherapistRequest) (*Therapist, error)
	Approve(ctx context.Context, userID string) error
	Reject(ctx context.Context, userID string, reason string) error
	Suspend(ctx context.Context, userID string, reason string) error
	GetOnboardingStatus(ctx context.Context, userID string) (*OnboardingStatusResponseData, error)
	UpdateTherapyTypes(ctx context.Context, userID string, req *UpdateTherapyTypesRequest) (*UpdateTherapyTypesResponse, error)
}

type therapistService struct {
	repo TherapistRepository
}

func NewTherapistService(repo TherapistRepository) TherapistService {
	return &therapistService{
		repo: repo,
	}
}

func (s *therapistService) GetTherapistBalance(ctx context.Context, therapistID string) (*BalanceResponse, error) {
	balance, err := s.repo.GetBalanceByTherapistID(ctx, therapistID)
	if err != nil {
		logger.Error("Failed to fetch therapist balance", zap.Error(err), zap.String("therapistID", therapistID))
		return nil, err
	}

	status := "ACTIVE"
	if balance.LessThan(decimal.Zero) {
		status = string(StatusLowBal)
	}

	return &BalanceResponse{
		Balance: balance,
		Status:  status,
	}, nil
}

func (s *therapistService) GetTherapistProfile(ctx context.Context, userID string) (*TherapistProfile, error) {
	return s.repo.GetProfileByUserID(ctx, userID)
}

func (s *therapistService) UpdateTherapistProfile(ctx context.Context, userID string, req *UpdateTherapistProfileRequest) (*UpdateTherapistProfileResponse, error) {
	logger.Info("Updating therapist profile", zap.String("userID", userID))
	
	profile, err := s.repo.UpsertProfile(ctx, userID, req)
	if err != nil {
		return nil, err
	}

	statusData, err := s.repo.GetOnboardingStatusData(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &UpdateTherapistProfileResponse{
		TherapistProfileID: profile.ID,
		OnboardingStatus:   string(profile.OnboardingStatus),
		IsProfileComplete:  profile.IsProfileComplete,
		NextStep:           statusData.NextStep,
	}, nil
}


func (s *therapistService) SubmitProfile(ctx context.Context, userID string) error {
	logger.Info("Submitting therapist profile for review", zap.String("userID", userID))

	statusData, err := s.repo.GetOnboardingStatusData(ctx, userID)
	if err != nil {
		return err
	}
	if !statusData.CanSubmitForReview {
		return ErrInvalidInput
	}

	return s.repo.SubmitProfile(ctx, userID)
}

func (s *therapistService) GetTherapist(ctx context.Context, userID string) (*Therapist, error) {
	return s.repo.GetByUserID(ctx, userID)
}

func (s *therapistService) AdminUpdateTherapistProfile(ctx context.Context, userID string, req *AdminUpdateTherapistRequest) (*Therapist, error) {
	logger.Info("Admin updating therapist profile", zap.String("userID", userID))
	return s.repo.AdminUpdate(ctx, userID, req)
}

func (s *therapistService) Approve(ctx context.Context, userID string) error {
	logger.Info("Admin approving therapist", zap.String("userID", userID))
	return s.repo.UpdateStatus(ctx, userID, StatusApproved, nil)
}

func (s *therapistService) Reject(ctx context.Context, userID string, reason string) error {
	logger.Info("Admin rejecting therapist", zap.String("userID", userID), zap.String("reason", reason))
	return s.repo.UpdateStatus(ctx, userID, StatusRejected, &reason)
}

func (s *therapistService) Suspend(ctx context.Context, userID string, reason string) error {
	logger.Info("Admin suspending therapist", zap.String("userID", userID), zap.String("reason", reason))
	return s.repo.UpdateStatus(ctx, userID, StatusSuspended, &reason)
}

func (s *therapistService) GetOnboardingStatus(ctx context.Context, userID string) (*OnboardingStatusResponseData, error) {
	logger.Info("Fetching onboarding status", zap.String("userID", userID))
	return s.repo.GetOnboardingStatusData(ctx, userID)
}

func (s *therapistService) UpdateTherapyTypes(ctx context.Context, userID string, req *UpdateTherapyTypesRequest) (*UpdateTherapyTypesResponse, error) {
	logger.Info("Updating therapist therapy types", zap.String("userID", userID))

	err := s.repo.UpdateTherapyTypes(ctx, userID, req.TherapyTypeCodes)
	if err != nil {
		return nil, err
	}

	statusData, err := s.repo.GetOnboardingStatusData(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &UpdateTherapyTypesResponse{
		TherapyTypeCodes: req.TherapyTypeCodes,
		NextStep:         statusData.NextStep,
	}, nil
}

