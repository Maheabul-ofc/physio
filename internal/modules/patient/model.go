package patient

import "time"

type PatientProfile struct {
	UserID                   string    `json:"user_id"`
	AddressLine1             string    `json:"address_line1"`
	AddressLine2             string    `json:"address_line2"`
	Landmark                 string    `json:"landmark"`
	City                     string    `json:"city"`
	State                    string    `json:"state"`
	PostalCode               string    `json:"postal_code"`
	Latitude                 *float64  `json:"latitude"`
	Longitude                *float64  `json:"longitude"`
	MedicalHistory           string    `json:"medical_history"`
	EmergencyContactName     string    `json:"emergency_contact_name"`
	EmergencyContactPhoneE164 string   `json:"emergency_contact_phone_e164"`
	PreferredTherapistGender string    `json:"preferred_therapist_gender"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}

type Address struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	Label       string    `json:"label"`
	FullAddress string    `json:"full_address"`
	Landmark    string    `json:"landmark"`
	City        string    `json:"city"`
	PostalCode  string    `json:"postal_code"`
	Latitude    *float64  `json:"latitude"`
	Longitude   *float64  `json:"longitude"`
	IsDefault   bool      `json:"is_default"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
