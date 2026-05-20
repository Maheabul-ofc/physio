package booking

import (
	"encoding/json"
	"net/http"

	"github.com/elvis902/physio-backend/internal/modules/user"
	"github.com/elvis902/physio-backend/internal/response"
	"github.com/go-chi/chi/v5"
)

type BookingHandler struct {
	svc BookingService
}

func NewBookingHandler(svc BookingService) *BookingHandler {
	return &BookingHandler{svc: svc}
}

func (h *BookingHandler) CreateBookingRequest(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(user.UserContextKey).(*user.User)

	var req CreateBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	booking, err := h.svc.CreateBookingRequest(r.Context(), ctxUser.ID, req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusCreated, BookingResponse{
		ID:        booking.ID,
		Status:    string(booking.Status),
		CreatedAt: booking.CreatedAt,
	}, nil)
}

func (h *BookingHandler) GetBooking(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(user.UserContextKey).(*user.User)
	bookingID := chi.URLParam(r, "id")

	booking, err := h.svc.GetBookingRequestByID(r.Context(), ctxUser.ID, bookingID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "booking not found")
		return
	}

	response.Success(w, http.StatusOK, BookingDetailResponse{
		ID:                 booking.ID,
		Status:             string(booking.Status),
		PatientName:        booking.PatientName,
		TherapyType:        booking.TherapyType,
		PatientGender:      booking.PatientGender,
		AllowMaleTherapist: booking.AllowMaleTherapist,
		PreferredDate:      booking.PreferredDate.Format("2006-01-02"),
		TimeSlot:           booking.TimeSlot,
		Symptoms:           booking.Symptoms,
		AddressId:          booking.AddressID,
		MatchedTherapistId: booking.MatchedTherapistID,
		TreatmentPlanId:    booking.TreatmentPlanID,
		MatchedAt:          booking.MatchedAt,
		CreatedAt:          booking.CreatedAt,
	}, nil)
}

func (h *BookingHandler) ListBookingRequests(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(user.UserContextKey).(*user.User)

	bookings, err := h.svc.ListBookingRequests(r.Context(), ctxUser.ID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to fetch booking requests")
		return
	}

	response.Success(w, http.StatusOK, map[string]interface{}{"bookingRequests": bookings}, nil)
}
