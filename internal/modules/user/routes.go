package user

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r chi.Router, h *UserHandler, auth func(http.Handler) http.Handler) {
	r.Route("/users", func(r chi.Router) {
		r.Use(auth)
		r.Get("/me", h.GetMe)
		r.Patch("/me", h.UpdateMe)
		
		r.Route("/admin", func(r chi.Router) {
			r.Use(RequireRole(RoleAdmin))
			r.Get("/users/{userId}", h.AdminGetByID)
			r.Patch("/users/{userId}", h.AdminUpdate)
		})
	})
}
