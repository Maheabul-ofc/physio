package repository

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/jackc/pgx/v5"
)

type SessionRepository interface {
	Create(ctx context.Context, tx pgx.Tx, session *domain.Session) (*domain.Session, error)
	ListByTreatmentPlanID(ctx context.Context, treatmentPlanID string) ([]*domain.Session, error)
	// ShiftFutureSessions shifts all SCHEDULED sessions forward by the given duration (used on resume).
	ShiftFutureSessions(ctx context.Context, treatmentPlanID string, shiftDays int) error
	// CancelFutureSessions marks all future SCHEDULED sessions as CANCELLED (used on plan cancel).
	CancelFutureSessions(ctx context.Context, treatmentPlanID string) error
}
