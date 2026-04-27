package repository

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
)

type UserRepository interface {
	GetByFirebaseUID(ctx context.Context, uid string) (*domain.User, error)
	GetByID(ctx context.Context, id string) (*domain.User, error)
	Create(ctx context.Context, user *domain.User) error
	FindOrCreatePatient(ctx context.Context, uid, phone string) (*domain.User, error)
	FindOrCreateTherapist(ctx context.Context, uid, phone string) (*domain.User, error)
	UpdatePatientProfile(ctx context.Context, id string, name, gender *string) (*domain.User, error)
	UpdateSharedProfile(ctx context.Context, id string, req *domain.UpdateUserProfileRequest) (*domain.User, error)
	AdminUpdate(ctx context.Context, id string, req *domain.AdminUpdateUserRequest) (*domain.User, error)
}
