package user

import (
	"context"
	"errors"
	"time"

	"github.com/elvis902/physio-backend/internal/logger"
	"go.uber.org/zap"
)

type UserService interface {
	GetUserProfile(ctx context.Context, userID string) (*UserProfileResponse, error)
	UpdateUserProfile(ctx context.Context, userID string, req *UpdateUserProfileRequest) (*UserProfileResponse, error)
	AdminUpdateUser(ctx context.Context, userID string, req *AdminUpdateUserRequest) (*UserProfileResponse, error)
}

type userService struct {
	userRepo UserRepository
}

func NewUserService(userRepo UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

func (s *userService) GetUserProfile(ctx context.Context, userID string) (*UserProfileResponse, error) {
	u, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		logger.Error("Failed to fetch user profile", zap.Error(err), zap.String("userID", userID))
		return nil, ErrUserNotFound
	}

	return s.mapToProfile(u), nil
}

func (s *userService) UpdateUserProfile(ctx context.Context, userID string, req *UpdateUserProfileRequest) (*UserProfileResponse, error) {
	if req.FullName == nil && req.Email == nil && req.Gender == nil && req.DateOfBirth == nil && req.ProfilePhotoURL == nil {
		return nil, ErrInvalidInput
	}

	if req.Email != nil && *req.Email != "" {
		if len(*req.Email) < 3 {
			return nil, errors.New("invalid email format")
		}
	}

	if req.DateOfBirth != nil && *req.DateOfBirth != "" {
		dob, err := time.Parse("2006-01-02", *req.DateOfBirth)
		if err != nil {
			return nil, errors.New("invalid date format, use YYYY-MM-DD")
		}
		if dob.After(time.Now()) {
			return nil, errors.New("date of birth cannot be in the future")
		}
	}

	updatedUser, err := s.userRepo.UpdateSharedProfile(ctx, userID, req)
	if err != nil {
		logger.Error("Failed to update user profile", zap.Error(err), zap.String("userID", userID))
		return nil, ErrUpdateFailed
	}

	logger.Info("User profile updated", zap.String("userID", userID))
	return s.mapToProfile(updatedUser), nil
}

func (s *userService) AdminUpdateUser(ctx context.Context, userID string, req *AdminUpdateUserRequest) (*UserProfileResponse, error) {
	if req.FullName == nil && req.Email == nil && req.Role == nil && req.Status == nil && req.IsProfileCompleted == nil {
		return nil, ErrInvalidInput
	}

	updatedUser, err := s.userRepo.AdminUpdate(ctx, userID, req)
	if err != nil {
		logger.Error("Admin failed to update user", zap.Error(err), zap.String("userID", userID))
		return nil, ErrUpdateFailed
	}

	logger.Info("Admin updated user profile", zap.String("userID", userID))
	return s.mapToProfile(updatedUser), nil
}

func (s *userService) mapToProfile(u *User) *UserProfileResponse {
	p := &UserProfileResponse{
		UserID:                   u.ID,
		Role:                     string(u.Role),
		PhoneE164:                u.Phone,
		Email:                    u.Email,
		Status:                   u.Status,
		IsProfileCompleted:       u.IsProfileCompleted,
		ProfileCompletionPercent: u.ProfileCompletionPercent,
		CreatedAt:                u.CreatedAt,
		UpdatedAt:                u.UpdatedAt,
	}

	if u.Name != nil {
		p.FullName = *u.Name
	}
	if u.Gender != nil {
		p.Gender = *u.Gender
	}
	if u.ProfilePicURL != nil {
		p.ProfilePhotoURL = *u.ProfilePicURL
	}
	if u.DateOfBirth != nil {
		dateStr := u.DateOfBirth.Format("2006-01-02")
		p.DateOfBirth = &dateStr
	}

	return p
}
