package fileupload

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/elvis902/physio-backend/internal/modules/user"
	"github.com/go-chi/chi/v5"
)

// RegisterRoutes wires all general-purpose and specialized file-upload endpoints.
func RegisterRoutes(
	r chi.Router,
	generalHandler *Handler,
	docHandler *DocumentHandler,
	auth func(http.Handler) http.Handler,
	localDir string,
) {
	r.Route("/files", func(r chi.Router) {
		// Serve local files for offline development
		if localDir != "" {
			fileServer := http.StripPrefix("/v1/files/local/", http.FileServer(http.Dir(localDir)))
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

			// Unified Upload Route:
			// Routes to DocumentHandler.Upload if 'document_type' is present, otherwise Handler.UploadFile.
			r.Post("/upload", func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseMultipartForm(MaxUploadBytes); err == nil {
					if docType := r.FormValue("document_type"); docType != "" {
						userVal, ok := r.Context().Value(user.UserContextKey).(*user.User)
						if !ok || userVal == nil || userVal.Role != user.RoleTherapist {
							w.Header().Set("Content-Type", "application/json")
							w.WriteHeader(http.StatusForbidden)
							json.NewEncoder(w).Encode(map[string]string{
								"error": "Only therapists can upload verification documents",
							}) //nolint:errcheck
							return
						}
						docHandler.Upload(w, r)
						return
					}
				}
				generalHandler.UploadFile(w, r)
			})

			// Therapist specialized list endpoint
			r.With(user.RequireRole(user.RoleTherapist)).Get("/list", docHandler.List)

			// General-purpose file routes
			r.Get("/{fileId}/download-url", generalHandler.GetDownloadURL)
			r.Post("/{fileId}/replace", generalHandler.ReplaceFile)
			r.Get("/{fileId}", generalHandler.GetFileMetadata)

			// Unified Delete Route:
			// Tries general soft delete first; falls back to therapist document delete if not found.
			r.Delete("/{fileId}", func(w http.ResponseWriter, r *http.Request) {
				fileID := chi.URLParam(r, "fileId")
				
				// Try general soft delete (we pass empty userID/role to let the service retrieve metadata first)
				err := generalHandler.svc.SoftDelete(r.Context(), "", "ADMIN", fileID)
				if err != nil && (errors.Is(err, ErrFileNotFound) || strings.Contains(err.Error(), "not found")) {
					userVal, ok := r.Context().Value(user.UserContextKey).(*user.User)
					if ok && userVal != nil && userVal.Role == user.RoleTherapist {
						// Pass request to specialized therapist document delete
						r.URL.RawPath = strings.Replace(r.URL.RawPath, fileID, fileID, 1)
						// chi.URLParam expects "documentId" for DocumentHandler.Delete
						rctx := chi.RouteContext(r.Context())
						rctx.URLParams.Add("documentId", fileID)
						docHandler.Delete(w, r)
						return
					}
				}

				// Otherwise, call general delete handler to handle permission checking and standard response
				generalHandler.DeleteFile(w, r)
			})
		})
	})
}
