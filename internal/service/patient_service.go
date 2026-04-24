package service

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/repository"
)

type PatientService interface {
	GetSavedAddresses(ctx context.Context, patientID string) ([]*domain.Address, error)

	// New patient-specific profile methods
	GetPatientProfile(ctx context.Context, userID string) (*domain.PatientProfile, error)
	UpdatePatientProfileDetails(ctx context.Context, userID string, req *domain.UpdatePatientProfileRequest) (*domain.PatientProfile, error)
}

type patientService struct {
	userRepo    repository.UserRepository
	addressRepo repository.AddressRepository
	patientRepo repository.PatientRepository
}

func NewPatientService(
	userRepo repository.UserRepository,
	addressRepo repository.AddressRepository,
	patientRepo repository.PatientRepository,
) PatientService {
	return &patientService{
		userRepo:    userRepo,
		addressRepo: addressRepo,
		patientRepo: patientRepo,
	}
}

// GetSavedAddresses returns all saved addresses for the authenticated patient.
func (s *patientService) GetSavedAddresses(ctx context.Context, patientID string) ([]*domain.Address, error) {
	return s.addressRepo.GetSavedAddresses(ctx, patientID)
}

func (s *patientService) GetPatientProfile(ctx context.Context, userID string) (*domain.PatientProfile, error) {
	profile, err := s.patientRepo.GetByID(ctx, userID)
	if err != nil {
		// If not found, return empty profile instead of error
		if err.Error() == "patient profile not found" {
			return &domain.PatientProfile{UserID: userID}, nil
		}
		return nil, err
	}
	return profile, nil
}

func (s *patientService) UpdatePatientProfileDetails(ctx context.Context, userID string, req *domain.UpdatePatientProfileRequest) (*domain.PatientProfile, error) {
	// 1. Fetch current profile or start with empty
	profile, err := s.patientRepo.GetByID(ctx, userID)
	if err != nil {
		if err.Error() == "patient profile not found" {
			profile = &domain.PatientProfile{UserID: userID}
		} else {
			return nil, err
		}
	}

	// 2. Apply updates from request
	if req.AddressLine1 != nil {
		profile.AddressLine1 = *req.AddressLine1
	}
	if req.AddressLine2 != nil {
		profile.AddressLine2 = *req.AddressLine2
	}
	if req.Landmark != nil {
		profile.Landmark = *req.Landmark
	}
	if req.City != nil {
		profile.City = *req.City
	}
	if req.State != nil {
		profile.State = *req.State
	}
	if req.PostalCode != nil {
		profile.PostalCode = *req.PostalCode
	}
	if req.Latitude != nil {
		profile.Latitude = *req.Latitude
	}
	if req.Longitude != nil {
		profile.Longitude = *req.Longitude
	}
	if req.MedicalHistory != nil {
		profile.MedicalHistory = *req.MedicalHistory
	}
	if req.EmergencyContactName != nil {
		profile.EmergencyContactName = *req.EmergencyContactName
	}
	if req.EmergencyContactPhoneE164 != nil {
		profile.EmergencyContactPhoneE164 = *req.EmergencyContactPhoneE164
	}
	if req.PreferredTherapistGender != nil {
		profile.PreferredTherapistGender = *req.PreferredTherapistGender
	}

	// 3. Persist
	if err := s.patientRepo.Upsert(ctx, profile); err != nil {
		return nil, err
	}

	// 4. Return updated
	return s.patientRepo.GetByID(ctx, userID)
}
