package repository

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
)

type TherapistRepository interface {
	GetBalanceByTherapistID(ctx context.Context, therapistID uint64) (*domain.TherapistBalance, error)
}
