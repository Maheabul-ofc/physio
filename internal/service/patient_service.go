package service

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/repository"
)

type PatientService interface {
	GetProfile(ctx context.Context, userID string) (*domain.User, error)
	UpdatePatientProfile(ctx context.Context, userID string, name, gender *string) (*domain.User, error)
	GetSavedAddresses(ctx context.Context, patientID string) ([]*domain.Address, error)
}

type patientService struct {
	userRepo    repository.UserRepository
	addressRepo repository.AddressRepository
}

func NewPatientService(userRepo repository.UserRepository, addressRepo repository.AddressRepository) PatientService {
	return &patientService{
		userRepo:    userRepo,
		addressRepo: addressRepo,
	}
}

// GetProfile loads the patient's own profile by their internal user ID.
func (s *patientService) GetProfile(ctx context.Context, userID string) (*domain.User, error) {
	return s.userRepo.GetByID(ctx, userID)
}

// UpdatePatientProfile updates name and/or gender for the authenticated patient.
// userID comes from the session context — never from the HTTP request body.
func (s *patientService) UpdatePatientProfile(ctx context.Context, userID string, name, gender *string) (*domain.User, error) {
	return s.userRepo.UpdatePatientProfile(ctx, userID, name, gender)
}

// GetSavedAddresses returns all saved addresses for the authenticated patient.
func (s *patientService) GetSavedAddresses(ctx context.Context, patientID string) ([]*domain.Address, error) {
	return s.addressRepo.GetSavedAddresses(ctx, patientID)
}
