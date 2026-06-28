package therapist

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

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

// maxPageSize is the upper limit for page_size query parameter on list endpoints.
const maxPageSize = 100

func (h *TherapistHandler) AdminListTherapists(w http.ResponseWriter, r *http.Request) {
	// Issue 9: extract authUser for logging/auditing consistency (auth is already enforced by middleware)
	authUser, _ := commonauth.RequireAuthUserFromRequest(r)
	_ = authUser // available for logging; not needed for the list query itself

	// Build filters from all supported query params
	filters := &AdminListTherapistsFilters{}

	if v := r.URL.Query().Get("onboarding_status"); v != "" {
		filters.OnboardingStatus = &v
	}
	if v := r.URL.Query().Get("operational_status"); v != "" {
		filters.OperationalStatus = &v
	}
	if v := r.URL.Query().Get("therapy_type_code"); v != "" {
		filters.TherapyTypeCode = &v
	}
	if v := r.URL.Query().Get("search"); v != "" {
		filters.Search = &v
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}

	// TC-11-11: Explicitly reject invalid page_size values instead of silently defaulting.
	pageSizeStr := r.URL.Query().Get("page_size")
	pageSize := 20 // default
	if pageSizeStr != "" {
		var err error
		pageSize, err = strconv.Atoi(pageSizeStr)
		if err != nil || pageSize < 1 {
			response.Error(w, apperrors.BadRequest("page_size must be a positive integer"))
			return
		}
		if pageSize > maxPageSize {
			response.Error(w, apperrors.BadRequest(fmt.Sprintf("page_size must not exceed %d", maxPageSize)))
			return
		}
	}

	filters.Page = page
	filters.PageSize = pageSize

	res, err := h.svc.AdminListTherapists(r.Context(), filters)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, res, "Therapists retrieved successfully")
}

func (h *TherapistHandler) AdminGetTherapistByProfileID(w http.ResponseWriter, r *http.Request) {
	profileID := chi.URLParam(r, "therapist_profile_id")
	if profileID == "" {
		response.Error(w, apperrors.BadRequest("therapist profile id is required"))
		return
	}

	res, err := h.svc.AdminGetTherapistByProfileID(r.Context(), profileID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, res, "Therapist retrieved successfully")
}

func (h *TherapistHandler) AdminApproveByProfileID(w http.ResponseWriter, r *http.Request) {
	profileID := chi.URLParam(r, "therapist_profile_id")
	if profileID == "" {
		response.Error(w, apperrors.BadRequest("therapist profile id is required"))
		return
	}

	// Auth first, before any body processing
	authUser, err := commonauth.RequireAuthUserFromRequest(r)
	if err != nil {
		response.Error(w, apperrors.Unauthorized(""))
		return
	}

	var req AdminApproveTherapistRequest
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}

	res, err := h.svc.AdminApproveByProfileID(r.Context(), profileID, authUser.UserID, req.ReviewNote)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, res, "Therapist approved successfully")
}

func (h *TherapistHandler) AdminRejectByProfileID(w http.ResponseWriter, r *http.Request) {
	profileID := chi.URLParam(r, "therapist_profile_id")
	if profileID == "" {
		response.Error(w, apperrors.BadRequest("therapist profile id is required"))
		return
	}

	// Auth first
	authUser, err := commonauth.RequireAuthUserFromRequest(r)
	if err != nil {
		response.Error(w, apperrors.Unauthorized(""))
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

	res, err := h.svc.AdminRejectByProfileID(r.Context(), profileID, authUser.UserID, req.Reason)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, res, "Therapist rejected successfully")
}

func (h *TherapistHandler) AdminRequestResubmissionByProfileID(w http.ResponseWriter, r *http.Request) {
	profileID := chi.URLParam(r, "therapist_profile_id")
	if profileID == "" {
		response.Error(w, apperrors.BadRequest("therapist profile id is required"))
		return
	}

	// Auth first
	authUser, err := commonauth.RequireAuthUserFromRequest(r)
	if err != nil {
		response.Error(w, apperrors.Unauthorized(""))
		return
	}

	var req AdminRequestResubmissionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.BadRequest("invalid request body"))
		return
	}

	if err := h.validate.Struct(&req); err != nil {
		response.Error(w, apperrors.ValidationError(err.Error()))
		return
	}

	res, err := h.svc.AdminRequestResubmissionByProfileID(r.Context(), profileID, authUser.UserID, req.Reason)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, res, "Resubmission requested successfully")
}

func (h *TherapistHandler) AdminUpdateOperationalStatus(w http.ResponseWriter, r *http.Request) {
	profileID := chi.URLParam(r, "therapist_profile_id")
	if profileID == "" {
		response.Error(w, apperrors.BadRequest("therapist profile id is required"))
		return
	}

	// Auth first
	authUser, err := commonauth.RequireAuthUserFromRequest(r)
	if err != nil {
		response.Error(w, apperrors.Unauthorized(""))
		return
	}

	var req AdminUpdateOperationalStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.BadRequest("invalid request body"))
		return
	}

	if err := h.validate.Struct(&req); err != nil {
		response.Error(w, apperrors.ValidationError(err.Error()))
		return
	}

	res, err := h.svc.AdminUpdateOperationalStatus(r.Context(), profileID, &req, authUser)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, res, "Therapist operational status updated successfully")
}

func (h *TherapistHandler) AdminGetTherapistReviewHistory(w http.ResponseWriter, r *http.Request) {
	profileID := chi.URLParam(r, "therapist_profile_id")
	if profileID == "" {
		response.Error(w, apperrors.BadRequest("therapist profile id is required"))
		return
	}

	res, err := h.svc.AdminGetTherapistReviewHistory(r.Context(), profileID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, res, "Therapist review history retrieved successfully")
}

func (h *TherapistHandler) AdminGetTherapistStatusHistory(w http.ResponseWriter, r *http.Request) {
	profileID := chi.URLParam(r, "therapist_profile_id")
	if profileID == "" {
		response.Error(w, apperrors.BadRequest("therapist profile id is required"))
		return
	}

	res, err := h.svc.AdminGetTherapistStatusHistory(r.Context(), profileID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, res, "Therapist status history retrieved successfully")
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
