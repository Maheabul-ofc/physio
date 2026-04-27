package domain

import "time"

// PatientProfile represents the patient-specific profile data (as per LLD Section 8.2)
type PatientProfile struct {
	UserID                    string    `json:"user_id"`
	AddressLine1              string    `json:"address_line_1"`
	AddressLine2              string    `json:"address_line_2"`
	Landmark                  string    `json:"landmark"`
	City                      string    `json:"city"`
	State                     string    `json:"state"`
	PostalCode                string    `json:"postal_code"`
	Latitude                  float64   `json:"latitude"`
	Longitude                 float64   `json:"longitude"`
	MedicalHistory            string    `json:"medical_history"`
	EmergencyContactName      string    `json:"emergency_contact_name"`
	EmergencyContactPhoneE164 string    `json:"emergency_contact_phone"`
	PreferredTherapistGender  string    `json:"preferred_therapist_gender"`
	CreatedAt                 time.Time `json:"created_at"`
	UpdatedAt                 time.Time `json:"updated_at"`
}

// UpdatePatientProfileRequest represents the payload for PATCH /v1/patient-profile/me
type UpdatePatientProfileRequest struct {
	AddressLine1              *string  `json:"address_line_1"`
	AddressLine2              *string  `json:"address_line_2"`
	Landmark                  *string  `json:"landmark"`
	City                      *string  `json:"city"`
	State                     *string  `json:"state"`
	PostalCode                *string  `json:"postal_code"`
	Latitude                  *float64 `json:"latitude"`
	Longitude                 *float64 `json:"longitude"`
	MedicalHistory            *string  `json:"medical_history"`
	EmergencyContactName      *string  `json:"emergency_contact_name"`
	EmergencyContactPhoneE164 *string  `json:"emergency_contact_phone"`
	PreferredTherapistGender  *string  `json:"preferred_therapist_gender"`
}
