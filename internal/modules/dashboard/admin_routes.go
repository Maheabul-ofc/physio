package dashboard

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func RegisterAdminRoutes(r chi.Router, h *AdminHandler, authMiddleware func(http.Handler) http.Handler) {
	r.Route("/admin/dashboard", func(r chi.Router) {
		r.Use(authMiddleware)
		
		r.Get("/overview", h.GetDashboardOverview)
		r.Get("/operations-queue", h.GetOperationsQueue)
	})
}
