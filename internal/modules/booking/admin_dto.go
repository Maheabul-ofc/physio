package booking

import "time"

type AdminBookingListItem struct {
	BookingRequestID     string    `json:"booking_request_id"`
	BookingCode          string    `json:"booking_code"`
	PatientName          string    `json:"patient_name"`
	PatientPhone         string    `json:"patient_phone"`
	TherapyTypeCode      string    `json:"therapy_type_code"`
	PreferredSessionDate string    `json:"preferred_session_date"`
	PreferredStartTime   string    `json:"preferred_start_time"`
	Status               string    `json:"status"`
	CreatedAt            time.Time `json:"created_at"`
}

type AdminBookingListResponse struct {
	Items      []AdminBookingListItem `json:"items"`
	Pagination struct {
		Page     int `json:"page"`
		PageSize int `json:"page_size"`
		Total    int `json:"total"`
	} `json:"pagination"`
}

type AdminBookingDetailResponse struct {
	Booking struct {
		ID                   string  `json:"id"`
		BookingCode          string  `json:"booking_code"`
		Status               string  `json:"status"`
		TherapyTypeCode      string  `json:"therapy_type_code"`
		TherapyFeeAmount     float64 `json:"therapy_fee_amount"`
		PreferredSessionDate string  `json:"preferred_session_date"`
		PreferredStartTime   string  `json:"preferred_start_time"`
		Symptoms             string  `json:"symptoms"`
	} `json:"booking"`
	Patient struct {
		PatientProfileID string `json:"patient_profile_id"`
		FullName         string `json:"full_name"`
		PhoneE164        string `json:"phone_e164"`
	} `json:"patient"`
	Location struct {
		Address   string  `json:"address"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"location"`
	AssignedTherapist *struct {
		TherapistProfileID string `json:"therapist_profile_id"`
		FullName           string `json:"full_name"`
	} `json:"assigned_therapist"`
}

type AdminAssignTherapistRequest struct {
	TherapistProfileID string `json:"therapist_profile_id"`
	Reason             string `json:"reason"`
}

type AdminCancelBookingRequest struct {
	Reason string `json:"reason"`
}
