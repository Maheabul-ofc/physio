// Package fileupload — route registration for the file upload module.
//
// Call RegisterRoutes from the application router to wire all file endpoints.
package fileupload

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

// RegisterRoutes wires all file-upload endpoints onto the provided chi.Router.
func RegisterRoutes(
	r chi.Router,
	h *Handler,
	requireAuth func(http.Handler) http.Handler,
	localDir string,
) {
	r.Route("/files", func(r chi.Router) {
		// All standard API endpoints require authentication
		r.Group(func(r chi.Router) {
			r.Use(requireAuth)

			r.Post("/upload", h.UploadFile)
			r.Get("/{fileId}", h.GetFileMetadata)
			r.Get("/{fileId}/download-url", h.GetDownloadURL)
			r.Post("/{fileId}/replace", h.ReplaceFile)
			r.Delete("/{fileId}", h.DeleteFile)
		})

		// Serve local files for offline development (does not require auth by design,
		// mimicking public/private cloud S3 GET logic).
		if localDir != "" {
			fileServer := http.StripPrefix("/v1/files/local/", http.FileServer(http.Dir(localDir)))
			r.Get("/local/*", func(w http.ResponseWriter, r *http.Request) {
				// Strip query parameters (like ?expires=...) before passing to FileServer
				if idx := strings.IndexByte(r.URL.Path, '?'); idx != -1 {
					r.URL.Path = r.URL.Path[:idx]
				}
				fileServer.ServeHTTP(w, r)
			})
		}
	})
}
