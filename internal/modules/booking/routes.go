package booking

import (
	"net/http"

	"github.com/elvis902/physio-backend/internal/modules/user"
	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r chi.Router, h *BookingHandler, auth func(http.Handler) http.Handler) {
	r.Route("/bookings", func(r chi.Router) {
		r.Use(auth)
		r.Use(user.RequireRole(user.RolePatient))

		r.Post("/", h.CreateBookingRequest)
		r.Get("/{id}", h.GetBooking)
		r.Get("/requests", h.ListBookingRequests)
	})
}
