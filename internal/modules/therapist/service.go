package therapist

import (
	"context"
	"time"

	commonauth "github.com/elvis902/physio-backend/internal/common/auth"
	"github.com/elvis902/physio-backend/internal/logger"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type TherapistService interface {
	GetTherapistBalance(ctx context.Context, therapistID string) (*BalanceResponse, error)
	GetTherapistProfile(ctx context.Context, userID string) (*TherapistProfile, error)
	UpdateTherapistProfile(ctx context.Context, userID string, req *UpdateTherapistProfileRequest) (*UpdateTherapistProfileResponse, error)
	SubmitOnboarding(ctx context.Context, userID string, req *SubmitOnboardingRequest) (*SubmitOnboardingResponse, error)
	GetAvailability(ctx context.Context, userID string) ([]TherapistAvailabilityWindow, error)
	UpdateAvailability(ctx context.Context, userID string, req *UpdateAvailabilityRequest) (*UpdateAvailabilityResponse, error)
	GetTherapist(ctx context.Context, userID string) (*Therapist, error)
	AdminListTherapists(ctx context.Context, filters *AdminListTherapistsFilters) (*AdminListTherapistsResponse, error)
	AdminGetTherapistByProfileID(ctx context.Context, profileID string) (*AdminTherapistDetailResponse, error)
	AdminApproveByProfileID(ctx context.Context, profileID string, adminUserID string, reviewNote string) (*AdminApproveTherapistResponse, error)
	AdminRejectByProfileID(ctx context.Context, profileID string, adminUserID string, reason string) (*AdminRejectTherapistResponse, error)
	AdminRequestResubmissionByProfileID(ctx context.Context, profileID string, adminUserID string, reason string) (*AdminRequestResubmissionResponse, error)
	AdminUpdateOperationalStatus(ctx context.Context, profileID string, req *AdminUpdateOperationalStatusRequest, authUser *commonauth.AuthUser) (*AdminUpdateOperationalStatusResponse, error)
	AdminGetTherapistReviewHistory(ctx context.Context, profileID string) (*AdminTherapistReviewHistoryResponse, error)
	AdminGetTherapistStatusHistory(ctx context.Context, profileID string) (*AdminTherapistStatusHistoryResponse, error)

	GetOnboardingStatus(ctx context.Context, userID string) (*OnboardingStatusResponseData, error)
	UpdateTherapyTypes(ctx context.Context, userID string, req *UpdateTherapyTypesRequest) (*UpdateTherapyTypesResponse, error)
}

type therapistService struct {
	repo TherapistRepository
}

func NewTherapistService(repo TherapistRepository) TherapistService {
	return &therapistService{
		repo: repo,
	}
}

func (s *therapistService) GetTherapistBalance(ctx context.Context, therapistID string) (*BalanceResponse, error) {
	balance, err := s.repo.GetBalanceByTherapistID(ctx, therapistID)
	if err != nil {
		logger.Error("Failed to fetch therapist balance", zap.Error(err), zap.String("therapistID", therapistID))
		return nil, err
	}

	status := "ACTIVE"
	if balance.LessThan(decimal.Zero) {
		status = "LOW_BALANCE"
	}

	return &BalanceResponse{
		Balance: balance,
		Status:  status,
	}, nil
}

func (s *therapistService) GetTherapistProfile(ctx context.Context, userID string) (*TherapistProfile, error) {
	return s.repo.GetProfileByUserID(ctx, userID)
}

func (s *therapistService) UpdateTherapistProfile(ctx context.Context, userID string, req *UpdateTherapistProfileRequest) (*UpdateTherapistProfileResponse, error) {
	logger.Info("Updating therapist profile", zap.String("userID", userID))
	
	profile, err := s.repo.UpsertProfile(ctx, userID, req)
	if err != nil {
		return nil, err
	}

	statusData, err := s.repo.GetOnboardingStatusData(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &UpdateTherapistProfileResponse{
		TherapistProfileID: profile.ID,
		OnboardingStatus:   string(profile.OnboardingStatus),
		IsProfileComplete:  profile.IsProfileComplete,
		NextStep:           statusData.NextStep,
	}, nil
}


func (s *therapistService) SubmitOnboarding(ctx context.Context, userID string, req *SubmitOnboardingRequest) (*SubmitOnboardingResponse, error) {
	logger.Info("Submitting therapist onboarding", zap.String("userID", userID))

	statusData, err := s.repo.GetOnboardingStatusData(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !statusData.CanSubmitForReview {
		return nil, ErrInvalidInput
	}

	err = s.repo.SubmitProfile(ctx, userID, req.SubmissionNote)
	if err != nil {
		return nil, err
	}

	return &SubmitOnboardingResponse{
		OnboardingStatus: "pending_review",
		SubmittedAt:      time.Now().UTC(),
		Message:          "Your profile has been submitted for admin review.",
	}, nil
}

func (s *therapistService) GetAvailability(ctx context.Context, userID string) ([]TherapistAvailabilityWindow, error) {
	return s.repo.GetAvailability(ctx, userID)
}

func (s *therapistService) UpdateAvailability(ctx context.Context, userID string, req *UpdateAvailabilityRequest) (*UpdateAvailabilityResponse, error) {
	logger.Info("Updating therapist availability", zap.String("userID", userID))

	for i, w1 := range req.AvailabilityWindows {
		for j, w2 := range req.AvailabilityWindows {
			if i != j && w1.DayOfWeek == w2.DayOfWeek {
				if w1.StartTime < w2.EndTime && w2.StartTime < w1.EndTime {
					return nil, ErrInvalidInput
				}
			}
		}
	}

	err := s.repo.ReplaceAvailability(ctx, userID, req.AvailabilityWindows)
	if err != nil {
		return nil, err
	}

	statusData, err := s.repo.GetOnboardingStatusData(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &UpdateAvailabilityResponse{
		AvailabilityCount: len(req.AvailabilityWindows),
		NextStep:          statusData.NextStep,
	}, nil
}

func (s *therapistService) GetTherapist(ctx context.Context, userID string) (*Therapist, error) {
	return s.repo.GetByUserID(ctx, userID)
}

func (s *therapistService) AdminListTherapists(ctx context.Context, filters *AdminListTherapistsFilters) (*AdminListTherapistsResponse, error) {
	if filters.Page < 1 {
		filters.Page = 1
	}
	if filters.PageSize < 1 || filters.PageSize > 100 {
		filters.PageSize = 20
	}

	logger.Info("Admin fetching therapists list", zap.Int("page", filters.Page), zap.Int("pageSize", filters.PageSize))

	items, total, err := s.repo.AdminListTherapists(ctx, filters)
	if err != nil {
		return nil, err
	}

	if items == nil {
		items = []AdminTherapistListItem{}
	}

	return &AdminListTherapistsResponse{
		Items: items,
		Pagination: AdminListTherapistsPagination{
			Page:     filters.Page,
			PageSize: filters.PageSize,
			Total:    total,
		},
	}, nil
}

func (s *therapistService) AdminGetTherapistByProfileID(ctx context.Context, profileID string) (*AdminTherapistDetailResponse, error) {
	logger.Info("Admin fetching therapist by profile ID", zap.String("profileID", profileID))
	return s.repo.AdminGetTherapistByProfileID(ctx, profileID)
}

func (s *therapistService) AdminApproveByProfileID(ctx context.Context, profileID string, adminUserID string, reviewNote string) (*AdminApproveTherapistResponse, error) {
	logger.Info("Admin approving therapist profile", zap.String("profileID", profileID), zap.String("adminUserID", adminUserID))
	return s.repo.AdminApproveByProfileID(ctx, profileID, adminUserID, reviewNote)
}

func (s *therapistService) AdminRejectByProfileID(ctx context.Context, profileID string, adminUserID string, reason string) (*AdminRejectTherapistResponse, error) {
	logger.Info("Admin rejecting therapist profile", zap.String("profileID", profileID), zap.String("adminUserID", adminUserID), zap.String("reason", reason))
	return s.repo.AdminRejectByProfileID(ctx, profileID, adminUserID, reason)
}

func (s *therapistService) AdminRequestResubmissionByProfileID(ctx context.Context, profileID string, adminUserID string, reason string) (*AdminRequestResubmissionResponse, error) {
	logger.Info("Admin requesting resubmission for therapist profile", zap.String("profileID", profileID), zap.String("adminUserID", adminUserID), zap.String("reason", reason))
	return s.repo.AdminRequestResubmissionByProfileID(ctx, profileID, adminUserID, reason)
}

func (s *therapistService) AdminUpdateOperationalStatus(ctx context.Context, profileID string, req *AdminUpdateOperationalStatusRequest, authUser *commonauth.AuthUser) (*AdminUpdateOperationalStatusResponse, error) {
	logger.Info("Admin updating therapist operational status", zap.String("profileID", profileID), zap.String("newStatus", req.Status), zap.String("adminUserID", authUser.UserID))
	isSuperAdmin := authUser.HasRole(commonauth.RoleSuperAdmin)
	return s.repo.AdminUpdateOperationalStatus(ctx, profileID, req.Status, req.Reason, authUser.UserID, isSuperAdmin)
}

func (s *therapistService) AdminGetTherapistReviewHistory(ctx context.Context, profileID string) (*AdminTherapistReviewHistoryResponse, error) {
	reviews, err := s.repo.AdminGetTherapistReviewHistory(ctx, profileID)
	if err != nil {
		return nil, err
	}

	return &AdminTherapistReviewHistoryResponse{
		Reviews: reviews,
	}, nil
}

func (s *therapistService) AdminGetTherapistStatusHistory(ctx context.Context, profileID string) (*AdminTherapistStatusHistoryResponse, error) {
	history, err := s.repo.AdminGetTherapistStatusHistory(ctx, profileID)
	if err != nil {
		return nil, err
	}

	return &AdminTherapistStatusHistoryResponse{
		History: history,
	}, nil
}



func (s *therapistService) GetOnboardingStatus(ctx context.Context, userID string) (*OnboardingStatusResponseData, error) {
	logger.Info("Fetching onboarding status", zap.String("userID", userID))
	return s.repo.GetOnboardingStatusData(ctx, userID)
}

func (s *therapistService) UpdateTherapyTypes(ctx context.Context, userID string, req *UpdateTherapyTypesRequest) (*UpdateTherapyTypesResponse, error) {
	logger.Info("Updating therapist therapy types", zap.String("userID", userID))

	err := s.repo.UpdateTherapyTypes(ctx, userID, req.TherapyTypeCodes)
	if err != nil {
		return nil, err
	}

	statusData, err := s.repo.GetOnboardingStatusData(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &UpdateTherapyTypesResponse{
		TherapyTypeCodes: req.TherapyTypeCodes,
		NextStep:         statusData.NextStep,
	}, nil
}

