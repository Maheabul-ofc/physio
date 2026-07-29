package dashboard

import (
	"context"
)

type AdminService interface {
	GetDashboardOverview(ctx context.Context) (*DashboardOverviewResponse, error)
	GetOperationsQueue(ctx context.Context) (*OperationsQueueResponse, error)
}

type adminServiceImpl struct {
	repo AdminRepository
}

func NewAdminService(repo AdminRepository) AdminService {
	return &adminServiceImpl{repo: repo}
}

func (s *adminServiceImpl) GetDashboardOverview(ctx context.Context) (*DashboardOverviewResponse, error) {
	return s.repo.GetDashboardStats(ctx)
}

func (s *adminServiceImpl) GetOperationsQueue(ctx context.Context) (*OperationsQueueResponse, error) {
	return s.repo.GetOperationsQueue(ctx)
}
