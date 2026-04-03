package repository

import (
	"context"

	"github.com/shopspring/decimal"
)

type TherapistRepository interface {
	GetBalanceByTherapistID(ctx context.Context, therapistID string) (decimal.Decimal, error)
	GetMissedSessionsCount(ctx context.Context, therapistID string) (int, error)
}
