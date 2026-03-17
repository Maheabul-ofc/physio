package domain

import "time"

// Address represents a patient's saved delivery/visit address.
type Address struct {
	ID        string
	PatientID string
	Line1     string
	Line2     *string // apartment, floor — optional
	City      string
	State     string
	Pincode   string
	Lat       *float64 // nil if address was saved without GPS
	Lng       *float64
	CreatedAt time.Time
}
