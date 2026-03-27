package service

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/repository"
)

type TherapistService interface {
	GetTherapistBalance(ctx context.Context, therapistID uint64) (*domain.BalanceResponse, error)
}

type therapistService struct {
	repo repository.TherapistRepository
}

func NewTherapistService(repo repository.TherapistRepository) TherapistService {
	return &therapistService{
		repo: repo,
	}
}

func (s *therapistService) GetTherapistBalance(ctx context.Context, therapistID uint64) (*domain.BalanceResponse, error) {
	balance, err := s.repo.GetBalanceByTherapistID(ctx, therapistID)
	if err != nil {
		return nil, err
	}

	var finalBalance float64
	if balance == nil {
		finalBalance = 0.0
	} else {
		finalBalance = balance.Balance
	}

	status := "ACTIVE"
	if finalBalance < 0 {
		status = "INACTIVE"
	}

	return &domain.BalanceResponse{
		Balance: finalBalance,
		Status:  status,
	}, nil
}
