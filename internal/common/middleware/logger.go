package middleware

import (
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

// Logger logs basic HTTP request/response information.
//
// It logs:
// - request_id
// - method
// - path
// - status
// - latency
// - client_ip
// - user_agent
//
// Important:
// Do not log request body, OTP, password, JWT token, or sensitive patient data.
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		ww := chimiddleware.NewWrapResponseWriter(w, r.ProtoMajor)

		defer func() {
			status := ww.Status()
			if status == 0 {
				status = http.StatusOK
			}

			latency := time.Since(start)

			log.Printf(
				"request_id=%s method=%s path=%s status=%d bytes=%d latency_ms=%d client_ip=%s user_agent=%q",
				GetRequestID(r),
				r.Method,
				r.URL.Path,
				status,
				ww.BytesWritten(),
				latency.Milliseconds(),
				getClientIP(r),
				r.UserAgent(),
			)
		}()

		next.ServeHTTP(ww, r)
	})
}

func getClientIP(r *http.Request) string {
	// If app is behind Nginx/reverse proxy, X-Forwarded-For may contain:
	// client, proxy1, proxy2
	forwardedFor := r.Header.Get("X-Forwarded-For")
	if forwardedFor != "" {
		parts := strings.Split(forwardedFor, ",")
		if len(parts) > 0 {
			return strings.TrimSpace(parts[0])
		}
	}

	realIP := strings.TrimSpace(r.Header.Get("X-Real-IP"))
	if realIP != "" {
		return realIP
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}

	return host
}