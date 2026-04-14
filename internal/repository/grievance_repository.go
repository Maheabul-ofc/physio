package repository

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
)

type GrievanceRepository interface {
	Create(ctx context.Context, grievance *domain.Grievance) (*domain.Grievance, error)
	FindAll(ctx context.Context, therapistID string, status string) ([]*domain.Grievance, error)
}
