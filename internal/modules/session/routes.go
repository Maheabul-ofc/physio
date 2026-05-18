package session

import (
	"net/http"

	"github.com/elvis902/physio-backend/internal/modules/user"
	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r chi.Router, h *SessionHandler, auth func(http.Handler) http.Handler) {
	r.Route("/sessions", func(r chi.Router) {
		r.Use(auth)
		r.Get("/{id}", h.GetSession)
		
		r.Group(func(r chi.Router) {
			r.Use(user.RequireRole(user.RoleTherapist))
			r.Post("/{id}/start", h.StartSession)
			r.Post("/{id}/end", h.EndSession)
		})
	})
}
