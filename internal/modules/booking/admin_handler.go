package booking

import (
	"encoding/json"
	"net/http"
	"strconv"

	commonauth "github.com/elvis902/physio-backend/internal/common/auth"
	commonresponse "github.com/elvis902/physio-backend/internal/common/response"
	"github.com/go-chi/chi/v5"
)

type AdminHandler struct {
	svc AdminBookingService
}

func NewAdminHandler(svc AdminBookingService) *AdminHandler {
	return &AdminHandler{svc: svc}
}

func (h *AdminHandler) List(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	therapyTypeCode := r.URL.Query().Get("therapy_type_code")
	search := r.URL.Query().Get("search")
	
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))

	res, err := h.svc.ListBookings(r.Context(), status, therapyTypeCode, search, page, pageSize)
	if err != nil {
		commonresponse.Error(w, err)
		return
	}

	commonresponse.OK(w, res, "Bookings retrieved successfully")
}

func (h *AdminHandler) GetDetail(w http.ResponseWriter, r *http.Request) {
	bookingID := chi.URLParam(r, "id")

	res, err := h.svc.GetBookingDetails(r.Context(), bookingID)
	if err != nil {
		commonresponse.Error(w, err)
		return
	}

	commonresponse.OK(w, res, "Booking details retrieved successfully")
}

func (h *AdminHandler) AssignTherapist(w http.ResponseWriter, r *http.Request) {
	authUser, err := commonauth.RequireAuthUserFromRequest(r)
	if err != nil {
		commonresponse.Error(w, err)
		return
	}

	bookingID := chi.URLParam(r, "id")

	var req AdminAssignTherapistRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.svc.AssignTherapist(r.Context(), authUser.UserID, bookingID, req.TherapistProfileID, req.Reason); err != nil {
		commonresponse.Error(w, err)
		return
	}

	commonresponse.OK(w, map[string]string{
		"booking_request_id": bookingID,
		"assigned_therapist_profile_id": req.TherapistProfileID,
		"booking_status": "accepted",
		"message": "Therapist assigned. Treatment plan creation has been triggered.",
	}, "Success")
}

func (h *AdminHandler) CancelBooking(w http.ResponseWriter, r *http.Request) {
	authUser, err := commonauth.RequireAuthUserFromRequest(r)
	if err != nil {
		commonresponse.Error(w, err)
		return
	}

	bookingID := chi.URLParam(r, "id")

	var req AdminCancelBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := h.svc.CancelBooking(r.Context(), authUser.UserID, bookingID, req.Reason); err != nil {
		commonresponse.Error(w, err)
		return
	}

	commonresponse.OK(w, map[string]string{
		"booking_request_id": bookingID,
		"status": "cancelled",
	}, "Booking cancelled successfully")
}
