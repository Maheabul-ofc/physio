package service

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/repository"
	"github.com/shopspring/decimal"
)

type TherapistService interface {
	GetTherapistBalance(ctx context.Context, therapistID string) (*domain.BalanceResponse, error)
	GetTherapistProfile(ctx context.Context, userID string) (*domain.Therapist, error)
	AdminUpdateTherapistProfile(ctx context.Context, userID string, req *domain.AdminUpdateTherapistRequest) (*domain.Therapist, error)
	Approve(ctx context.Context, userID string) error
	Reject(ctx context.Context, userID string, reason string) error
	Suspend(ctx context.Context, userID string, reason string) error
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

func (s *therapistService) GetTherapistProfile(ctx context.Context, userID string) (*domain.Therapist, error) {
	return s.repo.GetByUserID(ctx, userID)
}

func (s *therapistService) AdminUpdateTherapistProfile(ctx context.Context, userID string, req *domain.AdminUpdateTherapistRequest) (*domain.Therapist, error) {
	return s.repo.AdminUpdate(ctx, userID, req)
}

func (s *therapistService) Approve(ctx context.Context, userID string) error {
	return s.repo.UpdateStatus(ctx, userID, domain.StatusApproved, nil)
}

func (s *therapistService) Reject(ctx context.Context, userID string, reason string) error {
	return s.repo.UpdateStatus(ctx, userID, domain.StatusRejected, &reason)
}

func (s *therapistService) Suspend(ctx context.Context, userID string, reason string) error {
	return s.repo.UpdateStatus(ctx, userID, domain.StatusSuspended, &reason)
}
