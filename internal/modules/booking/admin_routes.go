package booking

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func RegisterAdminRoutes(r chi.Router, h *AdminHandler, authMiddleware func(http.Handler) http.Handler) {
	r.Route("/admin/bookings", func(r chi.Router) {
		r.Use(authMiddleware)
		
		r.Get("/", h.List)
		r.Get("/{id}", h.GetDetail)
		r.Post("/{id}/assign-therapist", h.AssignTherapist)
		r.Post("/{id}/cancel", h.CancelBooking)
	})
}
