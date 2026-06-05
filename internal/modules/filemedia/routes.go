package fileupload

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

// RegisterRoutes wires all general-purpose file-upload endpoints.
func RegisterRoutes(
	r chi.Router,
	generalHandler *Handler,
	auth func(http.Handler) http.Handler,
	localDir string,
) {
	r.Route("/files", func(r chi.Router) {
		// Serve local files for offline development
		if localDir != "" {
			fileServer := http.StripPrefix("/api/v1/files/local/", http.FileServer(http.Dir(localDir)))
			r.Get("/local/*", func(w http.ResponseWriter, r *http.Request) {
				// Strip query parameters before passing to FileServer
				if idx := strings.IndexByte(r.URL.Path, '?'); idx != -1 {
					r.URL.Path = r.URL.Path[:idx]
				}
				fileServer.ServeHTTP(w, r)
			})
		}

		// Authenticated API endpoints
		r.Group(func(r chi.Router) {
			r.Use(auth)

			// General file upload
			r.Post("/upload", generalHandler.UploadFile)

			// General-purpose file routes
			r.Get("/{fileId}/download-url", generalHandler.GetDownloadURL)
			r.Post("/{fileId}/replace", generalHandler.ReplaceFile)
			r.Get("/{fileId}", generalHandler.GetFileMetadata)
			r.Delete("/{fileId}", generalHandler.DeleteFile)
		})
	})
}
