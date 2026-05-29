// Package fileupload — HTTP handlers for general file and therapist document operations.
package fileupload

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/elvis902/physio-backend/internal/logger"
	"github.com/elvis902/physio-backend/internal/modules/user"
	"github.com/elvis902/physio-backend/internal/response"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// ─── General-Purpose File Upload Handler ─────────────────────────────────────

// Handler holds all general-purpose file-upload HTTP handlers.
type Handler struct {
	svc Service
}

// NewHandler creates a general file upload Handler.
func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// UploadFile handles general multipart file upload.
func (h *Handler) UploadFile(w http.ResponseWriter, r *http.Request) {
	userObj, ok := r.Context().Value(user.UserContextKey).(*user.User)
	if !ok || userObj == nil {
		h.writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "not authenticated")
		return
	}
	userID := userObj.ID
	role := strings.ToUpper(string(userObj.Role))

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

// GetFileMetadata returns metadata for a single file.
func (h *Handler) GetFileMetadata(w http.ResponseWriter, r *http.Request) {
	userObj, ok := r.Context().Value(user.UserContextKey).(*user.User)
	if !ok || userObj == nil {
		h.writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "not authenticated")
		return
	}
	userID := userObj.ID
	role := strings.ToUpper(string(userObj.Role))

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

// GetDownloadURL generates a pre-signed S3 download URL.
func (h *Handler) GetDownloadURL(w http.ResponseWriter, r *http.Request) {
	userObj, ok := r.Context().Value(user.UserContextKey).(*user.User)
	if !ok || userObj == nil {
		h.writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "not authenticated")
		return
	}
	userID := userObj.ID
	role := strings.ToUpper(string(userObj.Role))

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

// ReplaceFile replaces an existing file with a new upload.
func (h *Handler) ReplaceFile(w http.ResponseWriter, r *http.Request) {
	userObj, ok := r.Context().Value(user.UserContextKey).(*user.User)
	if !ok || userObj == nil {
		h.writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "not authenticated")
		return
	}
	userID := userObj.ID
	role := strings.ToUpper(string(userObj.Role))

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

// DeleteFile performs a soft delete of a file.
func (h *Handler) DeleteFile(w http.ResponseWriter, r *http.Request) {
	userObj, ok := r.Context().Value(user.UserContextKey).(*user.User)
	if !ok || userObj == nil {
		h.writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "not authenticated")
		return
	}
	userID := userObj.ID
	role := strings.ToUpper(string(userObj.Role))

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

// handleError maps general service errors to HTTP responses.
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

// ─── Therapist Specialized Document Handler ──────────────────────────────────

type DocumentHandler struct {
	svc DocumentService
}

func NewDocumentHandler(svc DocumentService) *DocumentHandler {
	return &DocumentHandler{svc: svc}
}

func (h *DocumentHandler) Upload(w http.ResponseWriter, r *http.Request) {
	userVal := r.Context().Value(user.UserContextKey).(*user.User)
	logger.Info("Upload request received", zap.String("userID", userVal.ID))

	if err := r.ParseMultipartForm(MaxFileSize); err != nil {
		logger.Warn("Failed to parse multipart form", zap.Error(err))
		response.Error(w, http.StatusBadRequest, "File exceeds maximum size or invalid form")
		return
	}

	_, fileHeader, err := r.FormFile("file")
	if err != nil {
		logger.Warn("File missing in request")
		response.Error(w, http.StatusBadRequest, "File is required")
		return
	}

	docType := r.FormValue("document_type")
	if docType == "" {
		logger.Warn("Document type missing in request")
		response.Error(w, http.StatusBadRequest, "document_type is required")
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		logger.Error("Failed to open fileHeader", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "Failed to open uploaded file")
		return
	}
	defer file.Close()

	buffer := make([]byte, 512)
	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		logger.Error("Failed to read file buffer", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "Failed to read file for validation")
		return
	}

	contentType := http.DetectContentType(buffer[:n])
	if contentType != "application/pdf" {
		logger.Warn("Invalid content type", zap.String("type", contentType))
		response.Error(w, http.StatusBadRequest, "Validation failed: Only PDF documents are allowed")
		return
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		logger.Error("Failed to seek file", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "Failed to process file content")
		return
	}

	content, err := io.ReadAll(file)
	if err != nil {
		logger.Error("Failed to read full file", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "Failed to read full file content")
		return
	}

	doc, err := h.svc.UploadDocument(r.Context(), userVal.ID, docType, fileHeader.Filename, content)
	if err != nil {
		logger.Error("Service upload failed", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, mapToDTO(doc), nil)
}

func (h *DocumentHandler) List(w http.ResponseWriter, r *http.Request) {
	userVal := r.Context().Value(user.UserContextKey).(*user.User)

	docs, err := h.svc.ListDocuments(r.Context(), userVal.ID)
	if err != nil {
		logger.Error("Service list failed", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	dtos := make([]*DocumentResponse, 0)
	for _, d := range docs {
		dtos = append(dtos, mapToDTO(d))
	}

	response.Success(w, http.StatusOK, dtos, nil)
}

func (h *DocumentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	docID := chi.URLParam(r, "documentId")
	if docID == "" {
		response.Error(w, http.StatusBadRequest, "documentId is required")
		return
	}

	err := h.svc.DeleteDocument(r.Context(), docID)
	if err != nil {
		logger.Error("Service delete failed", zap.Error(err), zap.String("docID", docID))
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, MessageResponse{Message: "document deleted successfully"}, nil)
}

func mapToDTO(doc *Document) *DocumentResponse {
	return &DocumentResponse{
		ID:                 doc.ID,
		TherapistProfileID: doc.TherapistProfileID,
		DocumentType:       doc.DocumentType,
		FileName:           doc.FileName,
		FileURL:            doc.FileURL,
		FileSize:           doc.FileSize,
		VerificationStatus: doc.VerificationStatus,
		UploadedAt:         doc.UploadedAt,
	}
}
