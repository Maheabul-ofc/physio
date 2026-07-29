package patient

import "time"

type AdminPatientListItem struct {
	PatientProfileID string    `json:"patient_profile_id"`
	FullName         *string   `json:"full_name"`
	PhoneE164        string    `json:"phone_e164"`
	Gender           *string   `json:"gender"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
}

type AdminPatientListResponse struct {
	Items      []AdminPatientListItem `json:"items"`
	Pagination Pagination             `json:"pagination"`
}

type Pagination struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Total    int `json:"total"`
}

type AdminPatientProfile struct {
	ID          string  `json:"id"`
	FullName    *string `json:"full_name"`
	PhoneE164   string  `json:"phone_e164"`
	Gender      *string `json:"gender"`
	DateOfBirth *string `json:"date_of_birth"`
	Status      string  `json:"status"`
}

type AdminPatientLocation struct {
	ID           string  `json:"id"`
	Label        *string `json:"label"`
	AddressLine1 string  `json:"address_line1"`
	City         *string `json:"city"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	IsDefault    bool    `json:"is_default"`
	IsActive     bool    `json:"is_active"`
}

type AdminPatientSummary struct {
	TotalBookingRequests    int `json:"total_booking_requests"`
	ActiveTreatmentPlans    int `json:"active_treatment_plans"`
	CompletedTreatmentPlans int `json:"completed_treatment_plans"`
	CancelledTreatmentPlans int `json:"cancelled_treatment_plans"`
}

type AdminPatientDetailResponse struct {
	Profile   AdminPatientProfile    `json:"profile"`
	Locations []AdminPatientLocation `json:"locations"`
	Summary   AdminPatientSummary    `json:"summary"`
}

type AdminUpdatePatientStatusRequest struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

type AdminUpdatePatientStatusResponse struct {
	PatientProfileID string `json:"patient_profile_id"`
	OldStatus        string `json:"old_status"`
	NewStatus        string `json:"new_status"`
}
