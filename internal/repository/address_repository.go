package repository

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
)

type AddressRepository interface {
	GetSavedAddresses(ctx context.Context, patientID string) ([]*domain.Address, error)
	GetAddressByID(ctx context.Context, patientID, addressID string) (*domain.Address, error)
	CreateAddress(ctx context.Context, patientID string, a *domain.Address) (*domain.Address, error)
}
