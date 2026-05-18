package auth

import (
	"context"

	"github.com/elvis902/physio-backend/internal/infrastructure/firebase"
	"github.com/elvis902/physio-backend/internal/logger"
	"github.com/elvis902/physio-backend/internal/modules/user"
	"go.uber.org/zap"
)

type AuthService interface {
	CreatePatientSession(ctx context.Context, idToken string) (*user.User, error)
	CreateTherapistSession(ctx context.Context, idToken string) (*user.User, error)
	CreateAdminSession(ctx context.Context, idToken string) (*user.User, error)
	VerifyToken(ctx context.Context, idToken string) (string, string, error)
}

type authService struct {
	userRepo user.UserRepository
}

func NewAuthService(userRepo user.UserRepository) AuthService {
	return &authService{userRepo: userRepo}
}

func (s *authService) VerifyToken(ctx context.Context, idToken string) (uid, phone string, err error) {
	token, err := firebase.AuthClient.VerifyIDToken(ctx, idToken)
	if err != nil {
		logger.Warn("Token verification failed", zap.Error(err))
		return "", "", ErrInvalidToken
	}

	uid = token.UID
	if p, ok := token.Claims["phone_number"].(string); ok {
		phone = p
	}

	return uid, phone, nil
}

func (s *authService) CreatePatientSession(ctx context.Context, idToken string) (*user.User, error) {
	uid, phone, err := s.VerifyToken(ctx, idToken)
	if err != nil {
		return nil, err
	}

	u, err := s.userRepo.FindOrCreatePatient(ctx, uid, phone)
	if err != nil {
		logger.Error("Failed to find or create patient", zap.Error(err), zap.String("uid", uid))
		return nil, err
	}

	logger.Info("Patient session created", zap.String("userID", u.ID))
	return u, nil
}

func (s *authService) CreateTherapistSession(ctx context.Context, idToken string) (*user.User, error) {
	uid, phone, err := s.VerifyToken(ctx, idToken)
	if err != nil {
		return nil, err
	}

	u, err := s.userRepo.FindOrCreateTherapist(ctx, uid, phone)
	if err != nil {
		logger.Error("Failed to find or create therapist", zap.Error(err), zap.String("uid", uid))
		return nil, err
	}

	logger.Info("Therapist session created", zap.String("userID", u.ID))
	return u, nil
}

func (s *authService) CreateAdminSession(ctx context.Context, idToken string) (*user.User, error) {
	uid, _, err := s.VerifyToken(ctx, idToken)
	if err != nil {
		return nil, err
	}

	u, err := s.userRepo.GetByFirebaseUID(ctx, uid)
	if err != nil {
		logger.Warn("Admin login attempt failed: user not found", zap.String("uid", uid))
		return nil, ErrForbidden
	}

	if u.Role != user.RoleAdmin {
		logger.Warn("Admin login attempt failed: incorrect role", zap.String("userID", u.ID), zap.String("role", string(u.Role)))
		return nil, ErrForbidden
	}

	logger.Info("Admin session created", zap.String("userID", u.ID))
	return u, nil
}
