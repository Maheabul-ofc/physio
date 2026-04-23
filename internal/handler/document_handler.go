package handler

import (
	"io"
	"net/http"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/middleware"
	"github.com/elvis902/physio-backend/internal/service"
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
	// Step 1: Get User: Retrieve the authenticated therapist from context.
	user := r.Context().Value(middleware.UserContextKey).(*domain.User)

	// Step 2: Parse Form: Use domain.MaxFileSize to handle the file upload limit.
	if err := r.ParseMultipartForm(domain.MaxFileSize); err != nil {
		writeJSON(w, http.StatusBadRequest, H{"error": "File exceeds maximum size or invalid form"})
		return
	}

	// Step 3: Get File: Retrieve the file and the documentType.
	_, fileHeader, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, H{"error": "File is required"})
		return
	}

	docType := r.FormValue("documentType")
	if docType == "" {
		writeJSON(w, http.StatusBadRequest, H{"error": "documentType is required"})
		return
	}

	// Step 4: PDF Verification: Open the file and read the first 512 bytes for type detection.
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

	// Use http.DetectContentType to ensure it is application/pdf.
	contentType := http.DetectContentType(buffer[:n])
	if contentType != "application/pdf" {
		writeJSON(w, http.StatusBadRequest, H{"error": "Validation failed: Only PDF documents are allowed"})
		return
	}

	// Reset file pointer to beginning to read full content.
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		writeJSON(w, http.StatusInternalServerError, H{"error": "Failed to process file content"})
		return
	}

	// Step 5: Call Service: Read the full file content and call the upload service.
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

	// Step 6: Response: Return the saved document object in a JSON response.
	writeJSON(w, http.StatusOK, doc)
}
