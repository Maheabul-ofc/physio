package handler

import (
	"io"
	"net/http"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/middleware"
	"github.com/elvis902/physio-backend/internal/service"
	"github.com/go-chi/chi/v5"
)

// DocumentHandler handles HTTP requests for therapist documents.
type DocumentHandler struct {
	svc service.DocumentService
}

// NewDocumentHandler creates a new instance of DocumentHandler.
func NewDocumentHandler(svc service.DocumentService) *DocumentHandler {
	return &DocumentHandler{
		svc: svc,
	}
}

// Upload handles the multipart form upload of a therapist document.
func (h *DocumentHandler) Upload(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(middleware.UserContextKey).(*domain.User)

	if err := r.ParseMultipartForm(domain.MaxFileSize); err != nil {
		writeJSON(w, http.StatusBadRequest, H{"error": "File exceeds maximum size or invalid form"})
		return
	}

	_, fileHeader, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, H{"error": "File is required"})
		return
	}

	docType := r.FormValue("document_type") // LLD uses snake_case
	if docType == "" {
		writeJSON(w, http.StatusBadRequest, H{"error": "document_type is required"})
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": "Failed to open uploaded file"})
		return
	}
	defer file.Close()

	buffer := make([]byte, 512)
	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		writeJSON(w, http.StatusInternalServerError, H{"error": "Failed to read file for validation"})
		return
	}

	contentType := http.DetectContentType(buffer[:n])
	if contentType != "application/pdf" {
		writeJSON(w, http.StatusBadRequest, H{"error": "Validation failed: Only PDF documents are allowed"})
		return
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": "Failed to process file content"})
		return
	}

	content, err := io.ReadAll(file)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": "Failed to read full file content"})
		return
	}

	doc, err := h.svc.UploadDocument(r.Context(), user.ID, docType, fileHeader.Filename, content)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, doc)
}

func (h *DocumentHandler) List(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(middleware.UserContextKey).(*domain.User)

	docs, err := h.svc.ListDocuments(r.Context(), user.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": err.Error()})
		return
	}

	// Return empty array instead of null
	if docs == nil {
		docs = []*domain.TherapistDocument{}
	}

	writeJSON(w, http.StatusOK, docs)
}

func (h *DocumentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	docID := chi.URLParam(r, "documentId")
	if docID == "" {
		writeJSON(w, http.StatusBadRequest, H{"error": "documentId is required"})
		return
	}

	err := h.svc.DeleteDocument(r.Context(), docID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, H{"message": "document deleted successfully"})
}
