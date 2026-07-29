package booking

import (
	"context"
)

type AdminBookingService interface {
	ListBookings(ctx context.Context, status, therapyTypeCode, search string, page, pageSize int) (*AdminBookingListResponse, error)
	GetBookingDetails(ctx context.Context, bookingID string) (*AdminBookingDetailResponse, error)
	AssignTherapist(ctx context.Context, adminUserID, bookingID, therapistID, reason string) error
	CancelBooking(ctx context.Context, adminUserID, bookingID, reason string) error
}

type adminBookingServiceImpl struct {
	repo AdminBookingRepository
}

func NewAdminBookingService(repo AdminBookingRepository) AdminBookingService {
	return &adminBookingServiceImpl{repo: repo}
}

func (s *adminBookingServiceImpl) ListBookings(ctx context.Context, status, therapyTypeCode, search string, page, pageSize int) (*AdminBookingListResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	items, total, err := s.repo.ListAdminBookings(ctx, status, therapyTypeCode, search, page, pageSize)
	if err != nil {
		return nil, err
	}

	res := &AdminBookingListResponse{
		Items: items,
	}
	res.Pagination.Page = page
	res.Pagination.PageSize = pageSize
	res.Pagination.Total = total

	return res, nil
}

func (s *adminBookingServiceImpl) GetBookingDetails(ctx context.Context, bookingID string) (*AdminBookingDetailResponse, error) {
	return s.repo.GetAdminBookingDetail(ctx, bookingID)
}

func (s *adminBookingServiceImpl) AssignTherapist(ctx context.Context, adminUserID, bookingID, therapistID, reason string) error {
	return s.repo.AdminAssignTherapist(ctx, bookingID, therapistID, adminUserID, reason)
}

func (s *adminBookingServiceImpl) CancelBooking(ctx context.Context, adminUserID, bookingID, reason string) error {
	return s.repo.AdminCancelBooking(ctx, bookingID, adminUserID, reason)
}
