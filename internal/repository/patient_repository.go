package repository

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
)

type PatientRepository interface {
	GetByID(ctx context.Context, userID string) (*domain.PatientProfile, error)
	Upsert(ctx context.Context, profile *domain.PatientProfile) error
}
