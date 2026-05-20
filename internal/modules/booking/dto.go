package booking

import "time"

type CreateBookingRequest struct {
	PatientName        string               `json:"patient_name"`
	TherapyType        string               `json:"therapy_type"`
	PatientGender      string               `json:"patient_gender"`
	AllowMaleTherapist *bool                `json:"allow_male_therapist"`
	PreferredDate      string               `json:"preferred_date"`
	TimeSlot           string               `json:"time_slot"`
	Symptoms           *string              `json:"symptoms"`
	AddressID          *string              `json:"address_id"`
	Address            *BookingAddressInput `json:"address"`
}

type BookingAddressInput struct {
	Line1   string   `json:"line1"`
	Line2   *string  `json:"line2"`
	City    string   `json:"city"`
	State   string   `json:"state"`
	Pincode string   `json:"pincode"`
	Lat     *float64 `json:"lat"`
	Lng     *float64 `json:"lng"`
}

type BookingResponse struct {
	ID        string    `json:"id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

type BookingDetailResponse struct {
	ID                 string     `json:"id"`
	Status             string     `json:"status"`
	PatientName        string     `json:"patientName"`
	TherapyType        string     `json:"therapyType"`
	PatientGender      string     `json:"patientGender"`
	AllowMaleTherapist *bool      `json:"allowMaleTherapist"`
	PreferredDate      string     `json:"preferredDate"`
	TimeSlot           string     `json:"timeSlot"`
	Symptoms           *string    `json:"symptoms"`
	AddressId          string     `json:"addressId"`
	MatchedTherapistId *string    `json:"matchedTherapistId"`
	TreatmentPlanId    *string    `json:"treatmentPlanId"`
	MatchedAt          *time.Time `json:"matchedAt"`
	CreatedAt          time.Time  `json:"createdAt"`
}
