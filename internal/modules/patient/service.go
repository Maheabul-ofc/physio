package patient

import (
	"context"

	"github.com/elvis902/physio-backend/internal/logger"
	"go.uber.org/zap"
)

type PatientService interface {
	GetSavedAddresses(ctx context.Context, patientID string) ([]*Address, error)
	GetPatientProfile(ctx context.Context, userID string) (*PatientProfile, error)
	UpdatePatientProfileDetails(ctx context.Context, userID string, req *UpdatePatientProfileRequest) (*PatientProfile, error)
}

type patientService struct {
	patientRepo PatientRepository
	addressRepo AddressRepository
}

func NewPatientService(patientRepo PatientRepository, addressRepo AddressRepository) PatientService {
	return &patientService{
		patientRepo: patientRepo,
		addressRepo: addressRepo,
	}
}

func (s *patientService) GetSavedAddresses(ctx context.Context, patientID string) ([]*Address, error) {
	return s.addressRepo.GetSavedAddresses(ctx, patientID)
}

func (s *patientService) GetPatientProfile(ctx context.Context, userID string) (*PatientProfile, error) {
	profile, err := s.patientRepo.GetByID(ctx, userID)
	if err != nil {
		if err.Error() == "patient profile not found" {
			return &PatientProfile{UserID: userID}, nil
		}
		logger.Error("Failed to fetch patient profile", zap.Error(err), zap.String("userID", userID))
		return nil, err
	}
	return profile, nil
}

func (s *patientService) UpdatePatientProfileDetails(ctx context.Context, userID string, req *UpdatePatientProfileRequest) (*PatientProfile, error) {
	logger.Info("Updating patient profile", zap.String("userID", userID))

	profile, err := s.patientRepo.GetByID(ctx, userID)
	if err != nil {
		if err.Error() == "patient profile not found" {
			profile = &PatientProfile{UserID: userID}
		} else {
			logger.Error("Failed to fetch patient profile for update", zap.Error(err), zap.String("userID", userID))
			return nil, err
		}
	}

	if req.AddressLine1 != nil { profile.AddressLine1 = *req.AddressLine1 }
	if req.AddressLine2 != nil { profile.AddressLine2 = *req.AddressLine2 }
	if req.Landmark != nil { profile.Landmark = *req.Landmark }
	if req.City != nil { profile.City = *req.City }
	if req.State != nil { profile.State = *req.State }
	if req.PostalCode != nil { profile.PostalCode = *req.PostalCode }
	if req.Latitude != nil { profile.Latitude = req.Latitude }
	if req.Longitude != nil { profile.Longitude = req.Longitude }
	if req.MedicalHistory != nil { profile.MedicalHistory = *req.MedicalHistory }
	if req.EmergencyContactName != nil { profile.EmergencyContactName = *req.EmergencyContactName }
	if req.EmergencyContactPhoneE164 != nil { profile.EmergencyContactPhoneE164 = *req.EmergencyContactPhoneE164 }
	if req.PreferredTherapistGender != nil { profile.PreferredTherapistGender = *req.PreferredTherapistGender }

	if err := s.patientRepo.Upsert(ctx, profile); err != nil {
		logger.Error("Failed to upsert patient profile", zap.Error(err), zap.String("userID", userID))
		return nil, err
	}

	logger.Info("Patient profile updated successfully", zap.String("userID", userID))
	return s.patientRepo.GetByID(ctx, userID)
}
