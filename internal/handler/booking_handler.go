package handler

import (
	"net/http"
	"time"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/middleware"
	"github.com/elvis902/physio-backend/internal/service"
	"github.com/go-chi/chi/v5"
)

type BookingHandler struct {
	bookingService service.BookingService
}

func NewBookingHandler(bookingService service.BookingService) *BookingHandler {
	return &BookingHandler{bookingService: bookingService}
}

// bookingAddressInput holds inline address fields for a new address.
type bookingAddressInput struct {
	Line1   string   `json:"line1"`
	Line2   *string  `json:"line2"`
	City    string   `json:"city"`
	State   string   `json:"state"`
	Pincode string   `json:"pincode"`
	Lat     *float64 `json:"lat"`
	Lng     *float64 `json:"lng"`
}

// createBookingRequest is the JSON body for POST /api/patient/treatments/book.
type createBookingRequest struct {
	PatientName        string               `json:"patient_name"`
	TherapyType        string               `json:"therapy_type"`
	PatientGender      string               `json:"patient_gender"`
	AllowMaleTherapist *bool                `json:"allow_male_therapist"`
	PreferredDate      string               `json:"preferred_date"`
	TimeSlot           string               `json:"time_slot"`
	Symptoms           *string              `json:"symptoms"`
	AddressID          *string              `json:"address_id"`
	Address            *bookingAddressInput `json:"address"`
}

// CreateBookingRequest handles POST /api/patient/treatments/book
func (h *BookingHandler) CreateBookingRequest(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(middleware.UserContextKey).(*domain.User)

	var req createBookingRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, H{"error": err.Error()})
		return
	}

	// Validate required fields
	if req.PatientName == "" || req.TherapyType == "" || req.PatientGender == "" || req.PreferredDate == "" || req.TimeSlot == "" {
		writeJSON(w, http.StatusBadRequest, H{"error": "patient_name, therapy_type, patient_gender, preferred_date, and time_slot are required"})
		return
	}

	// Parse preferred date
	preferredDate, err := time.Parse("2006-01-02", req.PreferredDate)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, H{"error": "preferred_date must be in YYYY-MM-DD format"})
		return
	}

	// Build service input
	input := service.CreateBookingInput{
		PatientName:        req.PatientName,
		TherapyType:        req.TherapyType,
		PatientGender:      req.PatientGender,
		AllowMaleTherapist: req.AllowMaleTherapist,
		PreferredDate:      preferredDate,
		TimeSlot:           req.TimeSlot,
		Symptoms:           req.Symptoms,
		AddressID:          req.AddressID,
	}

	if req.Address != nil {
		input.Address = &service.NewAddressInput{
			Line1:   req.Address.Line1,
			Line2:   req.Address.Line2,
			City:    req.Address.City,
			State:   req.Address.State,
			Pincode: req.Address.Pincode,
			Lat:     req.Address.Lat,
			Lng:     req.Address.Lng,
		}
	}

	booking, err := h.bookingService.CreateBookingRequest(r.Context(), ctxUser.ID, input)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, H{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, H{
		"id":        booking.ID,
		"status":    booking.Status,
		"createdAt": booking.CreatedAt,
	})
}

// GetBooking handles GET /api/patient/bookings/{id}
func (h *BookingHandler) GetBooking(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(middleware.UserContextKey).(*domain.User)
	bookingID := chi.URLParam(r, "id")

	booking, err := h.bookingService.GetBookingRequestByID(r.Context(), ctxUser.ID, bookingID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, H{"error": "booking not found"})
		return
	}

	writeJSON(w, http.StatusOK, H{
		"id":                 booking.ID,
		"status":             booking.Status,
		"patientName":        booking.PatientName,
		"therapyType":        booking.TherapyType,
		"patientGender":      booking.PatientGender,
		"allowMaleTherapist": booking.AllowMaleTherapist,
		"preferredDate":      booking.PreferredDate.Format("2006-01-02"),
		"timeSlot":           booking.TimeSlot,
		"symptoms":           booking.Symptoms,
		"addressId":          booking.AddressID,
		"matchedTherapistId": booking.MatchedTherapistID,
		"treatmentPlanId":    booking.TreatmentPlanID,
		"matchedAt":          booking.MatchedAt,
		"createdAt":          booking.CreatedAt,
	})
}

// ListBookingRequests handles GET /api/patient/booking-requests
func (h *BookingHandler) ListBookingRequests(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(middleware.UserContextKey).(*domain.User)

	bookings, err := h.bookingService.ListBookingRequests(r.Context(), ctxUser.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": "failed to fetch booking requests"})
		return
	}

	// Return empty array instead of null when patient has no bookings
	if bookings == nil {
		bookings = []*domain.BookingRequestSummary{}
	}

	// Map to response shape
	type item struct {
		ID              string  `json:"id"`
		Status          string  `json:"status"`
		TherapyType     string  `json:"therapyType"`
		PreferredDate   string  `json:"preferredDate"`
		TimeSlot        string  `json:"timeSlot"`
		TreatmentPlanID *string `json:"treatmentPlanId"`
		TherapistName   *string `json:"therapistName"`
		CreatedAt       string  `json:"createdAt"`
	}

	result := make([]item, len(bookings))
	for i, b := range bookings {
		result[i] = item{
			ID:              b.ID,
			Status:          b.Status,
			TherapyType:     b.TherapyType,
			PreferredDate:   b.PreferredDate.Format("2006-01-02"),
			TimeSlot:        b.TimeSlot,
			TreatmentPlanID: b.TreatmentPlanID,
			TherapistName:   b.TherapistName,
			CreatedAt:       b.CreatedAt.Format(time.RFC3339),
		}
	}

	writeJSON(w, http.StatusOK, H{"bookingRequests": result})
}
