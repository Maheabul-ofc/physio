package service

import (
	"context"
	"errors"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/infrastructure/firebase"
	"github.com/elvis902/physio-backend/internal/repository"
)

var ErrForbidden = errors.New("forbidden")

type AuthService interface {
	CreatePatientSession(ctx context.Context, idToken string) (*domain.User, error)
	CreateTherapistSession(ctx context.Context, idToken string) (*domain.User, error)
	CreateAdminSession(ctx context.Context, idToken string) (*domain.User, error)
}

type authService struct {
	userRepo repository.UserRepository
}

func NewAuthService(userRepo repository.UserRepository) AuthService {
	return &authService{userRepo: userRepo}
}

func (s *authService) verifyToken(ctx context.Context, idToken string) (uid, phone string, err error) {
	token, err := firebase.AuthClient.VerifyIDToken(ctx, idToken)
	if err != nil {
		return "", "", err
	}

	uid = token.UID

	// Firebase phone auth stores the phone number in the token claims
	if p, ok := token.Claims["phone_number"].(string); ok {
		phone = p
	}

	return uid, phone, nil
}

// CreatePatientSession verifies the Firebase token and finds or creates a PATIENT.
func (s *authService) CreatePatientSession(ctx context.Context, idToken string) (*domain.User, error) {
	uid, phone, err := s.verifyToken(ctx, idToken)
	if err != nil {
		return nil, err
	}
	return s.userRepo.FindOrCreatePatient(ctx, uid, phone)
}

// CreateTherapistSession verifies the Firebase token and finds or creates a THERAPIST.
func (s *authService) CreateTherapistSession(ctx context.Context, idToken string) (*domain.User, error) {
	uid, phone, err := s.verifyToken(ctx, idToken)
	if err != nil {
		return nil, err
	}
	return s.userRepo.FindOrCreateTherapist(ctx, uid, phone)
}

// CreateAdminSession verifies the Firebase token and only allows pre-existing ADMIN users.
func (s *authService) CreateAdminSession(ctx context.Context, idToken string) (*domain.User, error) {
	uid, _, err := s.verifyToken(ctx, idToken)
	if err != nil {
		return nil, err
	}

	user, err := s.userRepo.GetByFirebaseUID(ctx, uid)
	if err != nil {
		// User not found in DB — admins are pre-provisioned, never auto-created.
		return nil, ErrForbidden
	}

	if user.Role != domain.RoleAdmin {
		return nil, ErrForbidden
	}

	return user, nil
}

// Dummy Comment
