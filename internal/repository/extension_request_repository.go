package repository

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
)

type ExtensionRequestRepository interface {
	Create(ctx context.Context, req *domain.ExtensionRequest) (*domain.ExtensionRequest, error)
}
