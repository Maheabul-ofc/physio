package therapist

import (
	"encoding/json"
	"net/http"

	commonauth "github.com/elvis902/physio-backend/internal/common/auth"
	apperrors "github.com/elvis902/physio-backend/internal/common/errors"
	"github.com/elvis902/physio-backend/internal/common/response"
	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
)

type TherapistHandler struct {
	svc      TherapistService
	validate *validator.Validate
}

func NewTherapistHandler(svc TherapistService) *TherapistHandler {
	return &TherapistHandler{
		svc:      svc,
		validate: validator.New(),
	}
}

func (h *TherapistHandler) GetBalance(w http.ResponseWriter, r *http.Request) {
	authUser, err := commonauth.RequireAuthUserFromRequest(r)
	if err != nil {
		response.Error(w, apperrors.Unauthorized(""))
		return
	}

	res, err := h.svc.GetTherapistBalance(r.Context(), authUser.UserID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, res, "Balance retrieved successfully")
}

func (h *TherapistHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	authUser, err := commonauth.RequireAuthUserFromRequest(r)
	if err != nil {
		response.Error(w, apperrors.Unauthorized(""))
		return
	}

	profile, err := h.svc.GetTherapistProfile(r.Context(), authUser.UserID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, profile, "Profile retrieved successfully")
}

func (h *TherapistHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	authUser, err := commonauth.RequireAuthUserFromRequest(r)
	if err != nil {
		response.Error(w, apperrors.Unauthorized(""))
		return
	}

	var req UpdateTherapistProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.BadRequest("invalid request body"))
		return
	}

	if err := h.validate.Struct(&req); err != nil {
		response.Error(w, apperrors.ValidationError(err.Error()))
		return
	}

	res, err := h.svc.UpdateTherapistProfile(r.Context(), authUser.UserID, &req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, res, "Profile updated successfully")
}

func (h *TherapistHandler) SubmitProfile(w http.ResponseWriter, r *http.Request) {
	authUser, err := commonauth.RequireAuthUserFromRequest(r)
	if err != nil {
		response.Error(w, apperrors.Unauthorized(""))
		return
	}

	res, err := h.svc.SubmitOnboarding(r.Context(), authUser.UserID, &SubmitOnboardingRequest{})
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, map[string]string{
		"message": "profile submitted successfully for review",
		"status":  res.OnboardingStatus,
	}, "Profile submitted successfully")
}

func (h *TherapistHandler) GetAvailability(w http.ResponseWriter, r *http.Request) {
	authUser, err := commonauth.RequireAuthUserFromRequest(r)
	if err != nil {
		response.Error(w, apperrors.Unauthorized(""))
		return
	}

	windows, err := h.svc.GetAvailability(r.Context(), authUser.UserID)
	if err != nil {
		response.Error(w, err)
		return
	}

	if windows == nil {
		windows = []TherapistAvailabilityWindow{}
	}

	response.OK(w, map[string]interface{}{
		"availability_windows": windows,
	}, "Availability retrieved successfully")
}

func (h *TherapistHandler) UpdateAvailability(w http.ResponseWriter, r *http.Request) {
	authUser, err := commonauth.RequireAuthUserFromRequest(r)
	if err != nil {
		response.Error(w, apperrors.Unauthorized(""))
		return
	}

	var req UpdateAvailabilityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.BadRequest("invalid request body"))
		return
	}

	if err := h.validate.Struct(&req); err != nil {
		response.Error(w, apperrors.ValidationError(err.Error()))
		return
	}

	res, err := h.svc.UpdateAvailability(r.Context(), authUser.UserID, &req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, res, "Availability updated successfully")
}

func (h *TherapistHandler) SubmitOnboarding(w http.ResponseWriter, r *http.Request) {
	authUser, err := commonauth.RequireAuthUserFromRequest(r)
	if err != nil {
		response.Error(w, apperrors.Unauthorized(""))
		return
	}

	var req SubmitOnboardingRequest
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}

	res, err := h.svc.SubmitOnboarding(r.Context(), authUser.UserID, &req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, res, "Profile submitted successfully")
}

func (h *TherapistHandler) AdminGetProfile(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userId")
	if userID == "" {
		response.Error(w, apperrors.BadRequest("user id is required"))
		return
	}

	profile, err := h.svc.GetTherapistProfile(r.Context(), userID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, profile, "Therapist profile retrieved successfully")
}

func (h *TherapistHandler) AdminUpdateProfileDetails(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userId")
	if userID == "" {
		response.Error(w, apperrors.BadRequest("user id is required"))
		return
	}

	var req AdminUpdateTherapistRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.BadRequest("invalid request body"))
		return
	}

	updated, err := h.svc.AdminUpdateTherapistProfile(r.Context(), userID, &req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, updated, "Therapist profile updated successfully")
}

func (h *TherapistHandler) AdminApprove(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userId")
	if userID == "" {
		response.Error(w, apperrors.BadRequest("user id is required"))
		return
	}

	if err := h.svc.Approve(r.Context(), userID); err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, map[string]string{"message": "therapist approved successfully"}, "Therapist approved successfully")
}

func (h *TherapistHandler) AdminReject(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userId")
	if userID == "" {
		response.Error(w, apperrors.BadRequest("user id is required"))
		return
	}

	var req AdminRejectTherapistRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.BadRequest("invalid request body"))
		return
	}

	if err := h.validate.Struct(&req); err != nil {
		response.Error(w, apperrors.ValidationError(err.Error()))
		return
	}

	if err := h.svc.Reject(r.Context(), userID, req.Reason); err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, map[string]string{"message": "therapist rejected successfully"}, "Therapist rejected successfully")
}

func (h *TherapistHandler) AdminSuspend(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userId")
	if userID == "" {
		response.Error(w, apperrors.BadRequest("user id is required"))
		return
	}

	var req AdminSuspendTherapistRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.BadRequest("invalid request body"))
		return
	}

	if err := h.validate.Struct(&req); err != nil {
		response.Error(w, apperrors.ValidationError(err.Error()))
		return
	}

	if err := h.svc.Suspend(r.Context(), userID, req.Reason); err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, map[string]string{"message": "therapist suspended successfully"}, "Therapist suspended successfully")
}

func (h *TherapistHandler) GetOnboardingStatus(w http.ResponseWriter, r *http.Request) {
	authUser, err := commonauth.RequireAuthUserFromRequest(r)
	if err != nil {
		response.Error(w, apperrors.Unauthorized(""))
		return
	}

	res, err := h.svc.GetOnboardingStatus(r.Context(), authUser.UserID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, res, "Onboarding status retrieved successfully")
}

func (h *TherapistHandler) UpdateTherapyTypes(w http.ResponseWriter, r *http.Request) {
	authUser, err := commonauth.RequireAuthUserFromRequest(r)
	if err != nil {
		response.Error(w, apperrors.Unauthorized(""))
		return
	}

	var req UpdateTherapyTypesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.BadRequest("invalid request body"))
		return
	}

	if err := h.validate.Struct(&req); err != nil {
		response.Error(w, apperrors.ValidationError(err.Error()))
		return
	}

	res, err := h.svc.UpdateTherapyTypes(r.Context(), authUser.UserID, &req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, res, "Therapy types updated successfully")
}

// ─── Document Handlers ────────────────────────────────────────────────────────

// AddDocument handles POST /api/v1/therapist/documents
func (h *TherapistHandler) AddDocument(w http.ResponseWriter, r *http.Request) {
	authUser, err := commonauth.RequireAuthUserFromRequest(r)
	if err != nil {
		response.Error(w, apperrors.Unauthorized(""))
		return
	}

	var req AddDocumentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.BadRequest("invalid request body"))
		return
	}

	if err := h.validate.Struct(&req); err != nil {
		response.Error(w, apperrors.ValidationError(err.Error()))
		return
	}

	res, err := h.svc.AddDocument(r.Context(), authUser.UserID, &req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.Created(w, res, "Document added successfully")
}

// ListDocuments handles GET /api/v1/therapist/documents
func (h *TherapistHandler) ListDocuments(w http.ResponseWriter, r *http.Request) {
	authUser, err := commonauth.RequireAuthUserFromRequest(r)
	if err != nil {
		response.Error(w, apperrors.Unauthorized(""))
		return
	}

	res, err := h.svc.ListDocuments(r.Context(), authUser.UserID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, res, "Documents retrieved successfully")
}

// ReplaceDocument handles PATCH /api/v1/therapist/documents/{document_id}/replace
func (h *TherapistHandler) ReplaceDocument(w http.ResponseWriter, r *http.Request) {
	authUser, err := commonauth.RequireAuthUserFromRequest(r)
	if err != nil {
		response.Error(w, apperrors.Unauthorized(""))
		return
	}

	documentID := chi.URLParam(r, "document_id")
	if documentID == "" {
		response.Error(w, apperrors.BadRequest("document_id is required"))
		return
	}

	var req ReplaceDocumentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.BadRequest("invalid request body"))
		return
	}

	if err := h.validate.Struct(&req); err != nil {
		response.Error(w, apperrors.ValidationError(err.Error()))
		return
	}

	res, err := h.svc.ReplaceDocument(r.Context(), authUser.UserID, documentID, &req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, res, "Document replaced successfully")
}
