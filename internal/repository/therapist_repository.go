package repository

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/shopspring/decimal"
)

type TherapistRepository interface {
	GetBalanceByTherapistID(ctx context.Context, therapistID string) (decimal.Decimal, error)
	GetMissedSessionsCount(ctx context.Context, therapistID string) (int, error)
	GetProfileByUserID(ctx context.Context, userID string) (*domain.TherapistProfile, error)
	UpsertProfile(ctx context.Context, userID string, req *domain.UpdateTherapistProfileRequest) error
	SubmitProfile(ctx context.Context, userID string) error
	GetByUserID(ctx context.Context, userID string) (*domain.Therapist, error)
	AdminUpdate(ctx context.Context, userID string, req *domain.AdminUpdateTherapistRequest) (*domain.Therapist, error)
	UpdateStatus(ctx context.Context, userID string, status domain.TherapistStatus, reason *string) error
}
