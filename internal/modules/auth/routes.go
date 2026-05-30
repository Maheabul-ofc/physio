package auth

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Middleware func(http.Handler) http.Handler

func RegisterRoutes(
	r chi.Router,
	handler *Handler,
	authMiddleware Middleware,
) {
	r.Route("/auth", func(r chi.Router) {
		// Public auth endpoints
		r.Post("/otp/request", handler.RequestOTP)
		r.Post("/otp/verify", handler.VerifyOTP)

		r.Post("/admin/login", handler.AdminLogin)
		r.Post("/admin/otp/verify", handler.AdminOTPVerify)

		r.Post("/token/refresh", handler.RefreshToken)

		// Protected auth endpoints
		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)

			r.Post("/logout", handler.Logout)
			r.Post("/password/change", handler.ChangePassword)
		})
	})
}