package service

import (
	"context"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/repository"
)

type ExtensionRequestService interface {
	RespondToRequest(ctx context.Context, requestID string, therapistID string, req domain.RespondExtensionRequestDTO) error
}

type extensionRequestService struct {
	extensionReqRepo  repository.ExtensionRequestRepository
	treatmentPlanRepo repository.TreatmentPlanRepository
}

// NewExtensionRequestService injects both repositories so we can manage requests and the plans they belong to.
func NewExtensionRequestService(
	extReqRepo repository.ExtensionRequestRepository,
	tpRepo repository.TreatmentPlanRepository,
) ExtensionRequestService {
	return &extensionRequestService{
		extensionReqRepo:  extReqRepo,
		treatmentPlanRepo: tpRepo,
	}
}

func (s *extensionRequestService) RespondToRequest(ctx context.Context, requestID string, therapistID string, req domain.RespondExtensionRequestDTO) error {
	// Fetch the request details so we know what we are approving
	extReq, err := s.extensionReqRepo.GetByID(ctx, requestID)
	if err != nil {
		return err
	}

	// Call the repository to update the status in the extension_requests table
	err = s.extensionReqRepo.Respond(ctx, requestID, therapistID, req.Status, req.DenialReason)
	if err != nil {
		return err
	}

	// Business Logic: If approved, push the new schedule to the treatment plan
	if req.Status == "APPROVED" {
		err = s.treatmentPlanRepo.UpdateSchedule(
			ctx,
			extReq.TreatmentPlanID,
			extReq.RequestedSessions,
			extReq.FrequencyIntervalDays,
		)
		if err != nil {
			return err
		}
	}

	return nil
}
