package fileupload

import (
	"io"
	"net/http"

	"github.com/elvis902/physio-backend/internal/logger"
	"github.com/elvis902/physio-backend/internal/modules/user"
	"github.com/elvis902/physio-backend/internal/response"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type DocumentHandler struct {
	svc DocumentService
}

func NewDocumentHandler(svc DocumentService) *DocumentHandler {
	return &DocumentHandler{svc: svc}
}

func (h *DocumentHandler) Upload(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(user.UserContextKey).(*user.User)
	logger.Info("Upload request received", zap.String("userID", user.ID))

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

	doc, err := h.svc.UploadDocument(r.Context(), user.ID, docType, fileHeader.Filename, content)
	if err != nil {
		logger.Error("Service upload failed", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, mapToDTO(doc), nil)
}

func (h *DocumentHandler) List(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(user.UserContextKey).(*user.User)

	docs, err := h.svc.ListDocuments(r.Context(), user.ID)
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
