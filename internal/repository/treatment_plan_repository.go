package repository

import (
	"context"
	"time"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/jackc/pgx/v5"
)

type TreatmentPlanRepository interface {
	Create(ctx context.Context, tx pgx.Tx, plan *domain.TreatmentPlan) (*domain.TreatmentPlan, error)
	GetByIDForPatient(ctx context.Context, id, patientID string) (*domain.TreatmentPlan, error)
	// Pause sets status=PAUSED and records paused_at + optional pause_until.
	Pause(ctx context.Context, id, patientID string, pauseUntil *time.Time) error
	// Resume sets status=ACTIVE and clears pause fields.
	Resume(ctx context.Context, id, patientID string) (*domain.TreatmentPlan, error)
	// Cancel sets status=CANCELLED.
	Cancel(ctx context.Context, id, patientID string) error
	// Get treatment plan stats
	GetStats(ctx context.Context, therapistID string) (*domain.TreatmentPlanStats, error)
	// UpdateSchedule adds more sessions and modifies frequency
	UpdateSchedule(ctx context.Context, planID string, additionalSessions int, frequencyIntervalDays int) error
	// GetStatsByTherapistID(ctx context.Context, therapistID string) (active int, completed int, err error)
	GetActivePlansByTherapistID(ctx context.Context, therapistID string) ([]*domain.ActiveTreatmentPlanDTO, error)
}
