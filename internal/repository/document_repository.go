package repository

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
)

type DocumentRepository interface {
	Create(ctx context.Context, doc *domain.TherapistDocument) error
	ListByProfileID(ctx context.Context, profileID string) ([]*domain.TherapistDocument, error)
	DeleteById(ctx context.Context, id string) error
}
