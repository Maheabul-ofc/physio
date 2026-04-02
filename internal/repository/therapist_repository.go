package repository

import (
	"context"
)

type TherapistRepository interface {
	GetBalanceByTherapistID(ctx context.Context, therapistID string) (int64, error)
	GetMissedSessionsCount(ctx context.Context, therapistID string) (int, error)
}
