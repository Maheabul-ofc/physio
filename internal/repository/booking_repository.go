package repository

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/jackc/pgx/v5"
)

type BookingRepository interface {
	Create(ctx context.Context, req *domain.BookingRequest) (*domain.BookingRequest, error)
	GetByID(ctx context.Context, id, patientID string) (*domain.BookingRequest, error)
	GetByIDInternal(ctx context.Context, id string) (*domain.BookingRequest, error) // no ownership check, for internal use
	ListByPatientID(ctx context.Context, patientID string) ([]*domain.BookingRequestSummary, error)
	// AssignTherapist atomically sets matched fields and status=ASSIGNED within a transaction.
	AssignTherapist(ctx context.Context, tx pgx.Tx, bookingID, therapistID, treatmentPlanID string) error
}
