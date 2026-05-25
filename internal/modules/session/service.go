package session

import (
	"context"

	"github.com/elvis902/physio-backend/internal/logger"
	"go.uber.org/zap"
)

type SessionService interface {
	GetSession(ctx context.Context, id string) (*Session, error)
	StartSession(ctx context.Context, id, otp string) error
	EndSession(ctx context.Context, id, otp string, notes *string) error
}

type sessionService struct {
	repo SessionRepository
}

func NewSessionService(repo SessionRepository) SessionService {
	return &sessionService{repo: repo}
}

func (s *sessionService) GetSession(ctx context.Context, id string) (*Session, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *sessionService) StartSession(ctx context.Context, id, otp string) error {
	logger.Info("Attempting to start session with OTP", zap.String("sessionID", id))
	// OTP logic here
	return s.repo.VerifyStartOTP(ctx, id, otp)
}

func (s *sessionService) EndSession(ctx context.Context, id, otp string, notes *string) error {
	logger.Info("Attempting to end session with OTP", zap.String("sessionID", id))
	return s.repo.VerifyEndOTP(ctx, id, otp, notes)
}
