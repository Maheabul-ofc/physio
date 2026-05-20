package support

import (
	"context"

	"github.com/elvis902/physio-backend/internal/logger"
	"go.uber.org/zap"
)

type SupportService interface {
	CreateGrievance(ctx context.Context, therapistID string, req CreateGrievanceRequest) (*Grievance, error)
	GetGrievances(ctx context.Context, therapistID string, status string) ([]*Grievance, error)
	RespondToGrievance(ctx context.Context, id string, req AdminRespondRequest) error
}

type supportService struct {
	repo SupportRepository
}

func NewSupportService(repo SupportRepository) SupportService {
	return &supportService{repo: repo}
}

func (s *supportService) CreateGrievance(ctx context.Context, therapistID string, req CreateGrievanceRequest) (*Grievance, error) {
	logger.Info("Creating new grievance", zap.String("therapistID", therapistID), zap.String("category", req.Category))
	
	g := &Grievance{
		TherapistID: therapistID,
		Category:    GrievanceCategory(req.Category),
		Subject:     req.Subject,
		Description: req.Description,
		Status:      StatusOpen,
	}
	
	if err := s.repo.Create(ctx, g); err != nil {
		logger.Error("Failed to create grievance", zap.Error(err))
		return nil, err
	}
	return g, nil
}

func (s *supportService) GetGrievances(ctx context.Context, therapistID string, status string) ([]*Grievance, error) {
	return s.repo.ListByTherapist(ctx, therapistID, status)
}

func (s *supportService) RespondToGrievance(ctx context.Context, id string, req AdminRespondRequest) error {
	logger.Info("Admin responding to grievance", zap.String("grievanceID", id), zap.String("status", req.Status))
	return s.repo.UpdateStatus(ctx, id, GrievanceStatus(req.Status), &req.AdminNotes)
}
