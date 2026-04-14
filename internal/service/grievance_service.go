package service

import (
	"context"
	"errors"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/repository"
)

type GrievanceService interface {
	CreateGrievance(ctx context.Context, grievance *domain.Grievance) (*domain.Grievance, error)
	GetGrievances(ctx context.Context, therapistID string, status string) ([]*domain.Grievance, error)
}

type grievanceService struct {
	repo repository.GrievanceRepository
}

func NewGrievanceService(repo repository.GrievanceRepository) GrievanceService {
	return &grievanceService{
		repo: repo,
	}
}

func (s *grievanceService) CreateGrievance(ctx context.Context, grievance *domain.Grievance) (*domain.Grievance, error) {
	if grievance.Subject == "" {
		return nil, errors.New("subject is required")
	}
	if grievance.Description == "" {
		return nil, errors.New("description is required")
	}

	// Hardcode status to OPEN for new submissions
	grievance.Status = domain.GrievanceStatusOpen

	return s.repo.Create(ctx, grievance)
}

func (s *grievanceService) GetGrievances(ctx context.Context, therapistID string, status string) ([]*domain.Grievance, error) {
	return s.repo.FindAll(ctx, therapistID, status)
}
