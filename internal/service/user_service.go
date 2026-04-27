package service

import (
	"context"
	"errors"
	"time"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/repository"
)

type UserService interface {
	GetUserProfile(ctx context.Context, userID string) (*domain.UserProfile, error)
	UpdateUserProfile(ctx context.Context, userID string, req *domain.UpdateUserProfileRequest) (*domain.UserProfile, error)
	AdminUpdateUser(ctx context.Context, userID string, req *domain.AdminUpdateUserRequest) (*domain.UserProfile, error)
}

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

func (s *userService) GetUserProfile(ctx context.Context, userID string) (*domain.UserProfile, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return s.mapToProfile(user), nil
}

func (s *userService) UpdateUserProfile(ctx context.Context, userID string, req *domain.UpdateUserProfileRequest) (*domain.UserProfile, error) {
	if req.FullName == nil && req.Email == nil && req.Gender == nil && req.DateOfBirth == nil && req.ProfilePhotoURL == nil {
		return nil, errors.New("at least one field is required for update")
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
		return nil, err
	}

	return s.mapToProfile(updatedUser), nil
}

func (s *userService) AdminUpdateUser(ctx context.Context, userID string, req *domain.AdminUpdateUserRequest) (*domain.UserProfile, error) {
	if req.FullName == nil && req.Email == nil && req.Role == nil && req.Status == nil && req.IsProfileCompleted == nil {
		return nil, errors.New("at least one field is required for update")
	}

	if req.Email != nil && *req.Email != "" {
		if len(*req.Email) < 3 {
			return nil, errors.New("invalid email format")
		}
	}

	updatedUser, err := s.userRepo.AdminUpdate(ctx, userID, req)
	if err != nil {
		return nil, err
	}

	return s.mapToProfile(updatedUser), nil
}

func (s *userService) mapToProfile(u *domain.User) *domain.UserProfile {
	p := &domain.UserProfile{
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
