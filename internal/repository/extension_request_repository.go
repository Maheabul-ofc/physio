package repository

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
)

type ExtensionRequestRepository interface {
	Create(ctx context.Context, req *domain.ExtensionRequest) (*domain.ExtensionRequest, error)
	Respond(ctx context.Context, requestID string, therapistID string, status string, denialReason *string) error
	GetByID(ctx context.Context, id string) (*domain.ExtensionRequest, error)
}
