package repository

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
)

type DocumentRepository interface {
	Create(ctx context.Context, doc *domain.TherapistDocument) error
}
