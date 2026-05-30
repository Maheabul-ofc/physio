package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/cors"
)

const defaultAllowedOrigin = "http://localhost:3000"

// CORS configures cross-origin access for browser-based clients.
//
// Notes:
// - CORS mainly affects browser apps like Admin Web.
// - Mobile apps are not blocked by browser CORS policy.
// - Do not use "*" with AllowCredentials=true.
func CORS(allowedOrigins string) func(next http.Handler) http.Handler {
	origins := parseAllowedOrigins(allowedOrigins)

	return cors.Handler(cors.Options{
		AllowedOrigins: origins,

		AllowedMethods: []string{
			"GET",
			"POST",
			"PUT",
			"PATCH",
			"DELETE",
			"OPTIONS",
		},

		AllowedHeaders: []string{
			"Origin",
			"Accept",
			"Content-Type",
			"Authorization",
			"X-Request-ID",
		},

		ExposedHeaders: []string{
			"Content-Length",
			"X-Request-ID",
		},

		AllowCredentials: true,

		MaxAge: int((12 * time.Hour).Seconds()),
	})
}

func parseAllowedOrigins(value string) []string {
	if strings.TrimSpace(value) == "" {
		return []string{defaultAllowedOrigin}
	}

	parts := strings.Split(value, ",")
	origins := make([]string, 0, len(parts))

	for _, part := range parts {
		origin := strings.TrimSpace(part)
		if origin != "" {
			origins = append(origins, origin)
		}
	}

	if len(origins) == 0 {
		return []string{defaultAllowedOrigin}
	}

	return origins
}