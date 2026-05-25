// Package fileupload — HTTP handlers for file upload operations.
//
// Handler rules:
//   - Parse and validate the request (multipart form or URL params).
//   - Call the service — never call the repository or S3 directly.
//   - Map service errors to HTTP status codes.
//   - Use self-contained JSON output helpers to maintain modularity.
package fileupload

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/middleware"
	"github.com/go-chi/chi/v5"
)

// Handler holds all file-upload HTTP handlers.
type Handler struct {
	svc Service
}

// NewHandler creates a file upload Handler.
func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// ── POST /api/v1/files/upload ────────────────────────────────────────────────

// UploadFile handles multipart file upload.
//
// Form fields:
//   - file          : the file (required)
//   - file_category : one of the FileCategory enum values
//   - entity_type   : one of the EntityType enum values
//   - entity_id     : UUID of the entity (optional for some categories)
func (h *Handler) UploadFile(w http.ResponseWriter, r *http.Request) {
	userObj, ok := r.Context().Value(middleware.UserContextKey).(*domain.User)
	if !ok || userObj == nil {
		h.writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "not authenticated")
		return
	}
	userID := userObj.ID
	role := string(userObj.Role)

	// Reject requests that don't look like multipart/form-data.
	ct := r.Header.Get("Content-Type")
	if ct == "" || !strings.Contains(ct, "multipart/form-data") {
		h.writeError(w, http.StatusBadRequest, "COMMON_VALIDATION_ERROR",
			"Content-Type must be multipart/form-data.")
		return
	}
	if !strings.Contains(ct, "boundary=") {
		h.writeError(w, http.StatusBadRequest, "COMMON_VALIDATION_ERROR",
			"Content-Type header is 'multipart/form-data' but missing boundary parameter.")
		return
	}

	// Limit request body to MaxUploadBytes + 1 MB headroom for form overhead
	r.Body = http.MaxBytesReader(w, r.Body, MaxUploadBytes+1024*1024)

	if err := r.ParseMultipartForm(MaxUploadBytes); err != nil {
		h.writeError(w, http.StatusBadRequest, "COMMON_VALIDATION_ERROR",
			"failed to parse multipart form: ensure file is within 10 MB — "+err.Error())
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		// Robust fallback: check for case-insensitive matches or trailing spaces in keys
		var receivedKeys []string
		if r.MultipartForm != nil {
			for k := range r.MultipartForm.File {
				receivedKeys = append(receivedKeys, k)
				if strings.EqualFold(strings.TrimSpace(k), "file") {
					file, header, err = r.FormFile(k)
					break
				}
			}
		}

		if err != nil {
			msg := fmt.Sprintf("file field is required: ensure form field is named 'file'. Received keys: %v — %v", receivedKeys, err)
			h.writeError(w, http.StatusBadRequest, "COMMON_VALIDATION_ERROR", msg)
			return
		}
	}
	defer file.Close()

	// Trim spaces and newlines from text fields to prevent validation failures
	category := strings.TrimSpace(r.FormValue("file_category"))
	entityType := strings.TrimSpace(r.FormValue("entity_type"))
	entityID := strings.TrimSpace(r.FormValue("entity_id"))

	if category == "" || entityType == "" {
		h.writeError(w, http.StatusBadRequest, "COMMON_VALIDATION_ERROR", "file_category and entity_type are required")
		return
	}

	resp, err := h.svc.Upload(r.Context(), userID, role, file, header, category, entityType, entityID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusCreated, resp)
}

// ── GET /api/v1/files/{fileId} ───────────────────────────────────────────────

// GetFileMetadata returns metadata for a single file.
func (h *Handler) GetFileMetadata(w http.ResponseWriter, r *http.Request) {
	userObj, ok := r.Context().Value(middleware.UserContextKey).(*domain.User)
	if !ok || userObj == nil {
		h.writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "not authenticated")
		return
	}
	userID := userObj.ID
	role := string(userObj.Role)

	fileID := chi.URLParam(r, "fileId")
	if fileID == "" {
		h.writeError(w, http.StatusBadRequest, "COMMON_VALIDATION_ERROR", "fileId is required")
		return
	}

	resp, err := h.svc.GetMetadata(r.Context(), userID, role, fileID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusOK, resp)
}

// ── GET /api/v1/files/{fileId}/download-url ──────────────────────────────────

// GetDownloadURL generates a pre-signed S3 download URL.
func (h *Handler) GetDownloadURL(w http.ResponseWriter, r *http.Request) {
	userObj, ok := r.Context().Value(middleware.UserContextKey).(*domain.User)
	if !ok || userObj == nil {
		h.writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "not authenticated")
		return
	}
	userID := userObj.ID
	role := string(userObj.Role)

	fileID := chi.URLParam(r, "fileId")
	if fileID == "" {
		h.writeError(w, http.StatusBadRequest, "COMMON_VALIDATION_ERROR", "fileId is required")
		return
	}

	resp, err := h.svc.GenerateDownloadURL(r.Context(), userID, role, fileID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusOK, resp)
}

// ── POST /api/v1/files/{fileId}/replace ──────────────────────────────────────

// ReplaceFile replaces an existing file with a new upload.
func (h *Handler) ReplaceFile(w http.ResponseWriter, r *http.Request) {
	userObj, ok := r.Context().Value(middleware.UserContextKey).(*domain.User)
	if !ok || userObj == nil {
		h.writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "not authenticated")
		return
	}
	userID := userObj.ID
	role := string(userObj.Role)

	fileID := chi.URLParam(r, "fileId")
	if fileID == "" {
		h.writeError(w, http.StatusBadRequest, "COMMON_VALIDATION_ERROR", "fileId is required")
		return
	}

	// Limit body
	r.Body = http.MaxBytesReader(w, r.Body, MaxUploadBytes+1024*1024)

	if err := r.ParseMultipartForm(MaxUploadBytes); err != nil {
		h.writeError(w, http.StatusBadRequest, "COMMON_VALIDATION_ERROR", "failed to parse multipart form: file may be too large")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		// Robust fallback
		if r.MultipartForm != nil {
			for k := range r.MultipartForm.File {
				if strings.EqualFold(strings.TrimSpace(k), "file") {
					file, header, err = r.FormFile(k)
					break
				}
			}
		}
		if err != nil {
			h.writeError(w, http.StatusBadRequest, "COMMON_VALIDATION_ERROR", "file field is required — "+err.Error())
			return
		}
	}
	defer file.Close()

	resp, err := h.svc.Replace(r.Context(), userID, role, fileID, file, header)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusCreated, resp)
}

// ── DELETE /api/v1/files/{fileId} ────────────────────────────────────────────

// DeleteFile performs a soft delete of a file.
func (h *Handler) DeleteFile(w http.ResponseWriter, r *http.Request) {
	userObj, ok := r.Context().Value(middleware.UserContextKey).(*domain.User)
	if !ok || userObj == nil {
		h.writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "not authenticated")
		return
	}
	userID := userObj.ID
	role := string(userObj.Role)

	fileID := chi.URLParam(r, "fileId")
	if fileID == "" {
		h.writeError(w, http.StatusBadRequest, "COMMON_VALIDATION_ERROR", "fileId is required")
		return
	}

	if err := h.svc.SoftDelete(r.Context(), userID, role, fileID); err != nil {
		h.handleError(w, err)
		return
	}

	h.writeSuccess(w, http.StatusOK, map[string]string{
		"message": "File deleted successfully",
	})
}

// ─── Error Mapping ───────────────────────────────────────────────────────────

// handleError maps service errors to HTTP responses.
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrFileNotFound):
		h.writeError(w, http.StatusNotFound, "FILE_NOT_FOUND", "file not found")
	case errors.Is(err, ErrFileTooLarge):
		h.writeError(w, http.StatusBadRequest, "FILE_TOO_LARGE", err.Error())
	case errors.Is(err, ErrInvalidFileType):
		h.writeError(w, http.StatusBadRequest, "INVALID_FILE_TYPE", err.Error())
	case errors.Is(err, ErrInvalidCategory):
		h.writeError(w, http.StatusBadRequest, "INVALID_FILE_CATEGORY", err.Error())
	case errors.Is(err, ErrInvalidEntityType):
		h.writeError(w, http.StatusBadRequest, "INVALID_ENTITY_TYPE", err.Error())
	case errors.Is(err, ErrPermissionDenied):
		h.writeError(w, http.StatusForbidden, "FORBIDDEN", err.Error())
	case errors.Is(err, ErrUploadFailed):
		h.writeError(w, http.StatusInternalServerError, "UPLOAD_FAILED", "file upload failed")
	default:
		h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred")
	}
}

// ─── JSON Utility Helpers ───────────────────────────────────────────────────

func (h *Handler) writeSuccess(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data) //nolint:errcheck
}

func (h *Handler) writeError(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{
		"code":    code,
		"error":   msg,
		"message": msg,
	}) //nolint:errcheck
}
