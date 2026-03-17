package service

import (
	"context"
	"errors"
	"time"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/repository"
	"github.com/jackc/pgx/v5/pgxpool"
)

// CreateBookingInput is the input DTO for creating a booking.
// Either AddressID (existing) or Address (new) must be set — not both, not neither.
type CreateBookingInput struct {
	PatientName        string // pre-filled from profile, overridable when booking for someone else
	TherapyType        string
	PatientGender      string
	AllowMaleTherapist *bool
	PreferredDate      time.Time
	TimeSlot           string
	Symptoms           *string

	AddressID *string          // set when patient selects an existing saved address
	Address   *NewAddressInput // set when patient enters a new address
}

// NewAddressInput holds inline address fields sent during booking.
type NewAddressInput struct {
	Line1   string
	Line2   *string
	City    string
	State   string
	Pincode string
	Lat     *float64
	Lng     *float64
}

type BookingService interface {
	CreateBookingRequest(ctx context.Context, patientID string, input CreateBookingInput) (*domain.BookingRequest, error)
	GetBookingRequestByID(ctx context.Context, patientID, bookingID string) (*domain.BookingRequest, error)
	ListBookingRequests(ctx context.Context, patientID string) ([]*domain.BookingRequestSummary, error)
}

type bookingService struct {
	db          *pgxpool.Pool
	bookingRepo repository.BookingRepository
	addressRepo repository.AddressRepository
}

func NewBookingService(
	db *pgxpool.Pool,
	bookingRepo repository.BookingRepository,
	addressRepo repository.AddressRepository,
) BookingService {
	return &bookingService{
		db:          db,
		bookingRepo: bookingRepo,
		addressRepo: addressRepo,
	}
}

// CreateBookingRequest creates a booking inside a single DB transaction.
// If an inline address is provided, it is saved to patient_saved_addresses first.
func (s *bookingService) CreateBookingRequest(
	ctx context.Context,
	patientID string,
	input CreateBookingInput,
) (*domain.BookingRequest, error) {

	// Validate: exactly one of AddressID or Address must be set
	if input.AddressID == nil && input.Address == nil {
		return nil, errors.New("either address_id or address must be provided")
	}
	if input.AddressID != nil && input.Address != nil {
		return nil, errors.New("provide either address_id or address, not both")
	}

	// Begin transaction — address save + booking insert are atomic
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx) // no-op if already committed

	// Resolve address_id
	var addressID string
	if input.AddressID != nil {
		// Validate the address exists and belongs to this patient (prevents IDOR)
		_, err := s.addressRepo.GetAddressByID(ctx, patientID, *input.AddressID)
		if err != nil {
			return nil, errors.New("address not found or does not belong to this patient")
		}
		addressID = *input.AddressID
	} else {
		// Save inline address and get its ID
		newAddr := &domain.Address{
			Line1:   input.Address.Line1,
			Line2:   input.Address.Line2,
			City:    input.Address.City,
			State:   input.Address.State,
			Pincode: input.Address.Pincode,
			Lat:     input.Address.Lat,
			Lng:     input.Address.Lng,
		}

		saved, err := s.addressRepo.CreateAddress(ctx, patientID, newAddr)
		if err != nil {
			return nil, err
		}
		addressID = saved.ID
	}

	// Insert booking request
	req := &domain.BookingRequest{
		PatientID:          patientID,
		AddressID:          addressID,
		PatientName:        input.PatientName,
		TherapyType:        input.TherapyType,
		PatientGender:      input.PatientGender,
		AllowMaleTherapist: input.AllowMaleTherapist,
		PreferredDate:      input.PreferredDate,
		TimeSlot:           input.TimeSlot,
		Symptoms:           input.Symptoms,
	}

	result, err := s.bookingRepo.Create(ctx, req)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return result, nil
}

// GetBookingRequestByID returns a booking request owned by the patient.
func (s *bookingService) GetBookingRequestByID(ctx context.Context, patientID, bookingID string) (*domain.BookingRequest, error) {
	return s.bookingRepo.GetByID(ctx, bookingID, patientID)
}

// ListBookingRequests returns all booking request summaries for the patient.
func (s *bookingService) ListBookingRequests(ctx context.Context, patientID string) ([]*domain.BookingRequestSummary, error) {
	return s.bookingRepo.ListByPatientID(ctx, patientID)
}
