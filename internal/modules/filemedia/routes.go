package fileupload

import (
	"net/http"

	"github.com/elvis902/physio-backend/internal/modules/user"
	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r chi.Router, h *DocumentHandler, auth func(http.Handler) http.Handler) {
	r.Route("/files", func(r chi.Router) {
		r.Use(auth)
		r.Use(user.RequireRole(user.RoleTherapist))
		r.Post("/upload", h.Upload)
		r.Get("/list", h.List)
		r.Delete("/{documentId}", h.Delete)
	})
}
