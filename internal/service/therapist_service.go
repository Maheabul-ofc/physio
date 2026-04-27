package service

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/repository"
	"github.com/shopspring/decimal"
)

type TherapistService interface {
	GetTherapistBalance(ctx context.Context, therapistID string) (*domain.BalanceResponse, error)
	GetTherapistProfile(ctx context.Context, userID string) (*domain.TherapistProfile, error)
	UpdateTherapistProfile(ctx context.Context, userID string, req *domain.UpdateTherapistProfileRequest) error
	SubmitProfile(ctx context.Context, userID string) error
}

type therapistService struct {
	repo repository.TherapistRepository
}

func NewTherapistService(repo repository.TherapistRepository) TherapistService {
	return &therapistService{
		repo: repo,
	}
}

func (s *therapistService) GetTherapistBalance(ctx context.Context, therapistID string) (*domain.BalanceResponse, error) {
	balance, err := s.repo.GetBalanceByTherapistID(ctx, therapistID)
	if err != nil {
		return nil, err
	}

	// Default status if balance is fine
	status := "ACTIVE"

	// TODO: The threshold check should not be hardcoded to 0.
	// It will be some threshold value defined by the admin (e.g., 100).
	// We need to store this value in a DB table and fetch it here in the future.
	if balance.LessThan(decimal.Zero) {
		status = string(domain.StatusLowBal)
	}

	return &domain.BalanceResponse{
		Balance: balance,
		Status:  status,
	}, nil
}

func (s *therapistService) GetTherapistProfile(ctx context.Context, userID string) (*domain.TherapistProfile, error) {
	return s.repo.GetProfileByUserID(ctx, userID)
}

func (s *therapistService) UpdateTherapistProfile(ctx context.Context, userID string, req *domain.UpdateTherapistProfileRequest) error {
	// TODO: Add LLD business validations (Section 9.3)
	// - years_of_experience: 0..60
	// - radius: 1..50
	// - etc.
	return s.repo.UpsertProfile(ctx, userID, req)
}

func (s *therapistService) SubmitProfile(ctx context.Context, userID string) error {
	return s.repo.SubmitProfile(ctx, userID)
}
