package patient

import (
	"context"

	apperrors "github.com/elvis902/physio-backend/internal/common/errors"
)

type AdminService interface {
	ListPatients(ctx context.Context, search string, status string, page int, pageSize int) (*AdminPatientListResponse, error)
	GetPatientDetail(ctx context.Context, id string) (*AdminPatientDetailResponse, error)
	UpdatePatientStatus(ctx context.Context, adminUserID string, id string, req AdminUpdatePatientStatusRequest) (*AdminUpdatePatientStatusResponse, error)
}

type adminServiceImpl struct {
	repo AdminRepository
}

func NewAdminService(repo AdminRepository) AdminService {
	return &adminServiceImpl{repo: repo}
}

func (s *adminServiceImpl) ListPatients(ctx context.Context, search string, status string, page int, pageSize int) (*AdminPatientListResponse, error) {
	items, total, err := s.repo.ListAdminPatients(ctx, search, status, page, pageSize)
	if err != nil {
		return nil, err
	}

	if items == nil {
		items = []AdminPatientListItem{}
	}

	return &AdminPatientListResponse{
		Items: items,
		Pagination: Pagination{
			Page:     page,
			PageSize: pageSize,
			Total:    total,
		},
	}, nil
}

func (s *adminServiceImpl) GetPatientDetail(ctx context.Context, id string) (*AdminPatientDetailResponse, error) {
	profile, err := s.repo.GetAdminPatientProfile(ctx, id)
	if err != nil {
		return nil, apperrors.NotFound("Patient profile not found")
	}

	locations, err := s.repo.GetAdminPatientLocations(ctx, id)
	if err != nil {
		return nil, err
	}
	if locations == nil {
		locations = []AdminPatientLocation{}
	}

	summary, err := s.repo.GetAdminPatientSummary(ctx, id)
	if err != nil {
		return nil, err
	}

	return &AdminPatientDetailResponse{
		Profile:   *profile,
		Locations: locations,
		Summary:   summary,
	}, nil
}

func (s *adminServiceImpl) UpdatePatientStatus(ctx context.Context, adminUserID string, id string, req AdminUpdatePatientStatusRequest) (*AdminUpdatePatientStatusResponse, error) {
	if req.Status == "" {
		return nil, apperrors.BadRequest("Status is required")
	}
	if req.Status != "active" && req.Status != "inactive" && req.Status != "blocked" {
		return nil, apperrors.BadRequest("Invalid status")
	}
	if (req.Status == "inactive" || req.Status == "blocked") && req.Reason == "" {
		return nil, apperrors.BadRequest("Reason is required when status is inactive or blocked")
	}

	_, err := s.repo.GetAdminPatientProfile(ctx, id)
	if err != nil {
		return nil, apperrors.NotFound("Patient profile not found")
	}

	oldStatus, err := s.repo.UpdateAdminPatientStatus(ctx, adminUserID, id, req.Status, req.Reason)
	if err != nil {
		return nil, err
	}

	return &AdminUpdatePatientStatusResponse{
		PatientProfileID: id,
		OldStatus:        oldStatus,
		NewStatus:        req.Status,
	}, nil
}
