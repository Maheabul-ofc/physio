package handler

import (
	"net/http"

	"github.com/elvis902/physio-backend/internal/domain"
	"github.com/elvis902/physio-backend/internal/middleware"
	"github.com/elvis902/physio-backend/internal/service"
	"github.com/go-chi/chi/v5"
)

type ExtensionRequestHandler struct {
	extensionReqService service.ExtensionRequestService
}

func NewExtensionRequestHandler(extReqService service.ExtensionRequestService) *ExtensionRequestHandler {
	return &ExtensionRequestHandler{
		extensionReqService: extReqService,
	}
}

// RespondToRequest handles POST /api/therapist/extension-requests/{id}/respond
func (h *ExtensionRequestHandler) RespondToRequest(w http.ResponseWriter, r *http.Request) {
	// Get the authenticated therapist from the context
	ctxUser := r.Context().Value(middleware.UserContextKey)
	if ctxUser == nil {
		writeJSON(w, http.StatusUnauthorized, H{"error": "unauthorized"})
		return
	}
	therapist := ctxUser.(*domain.User)

	// Extract the Request ID from the URL path
	requestID := chi.URLParam(r, "id")
	if requestID == "" {
		writeJSON(w, http.StatusBadRequest, H{"error": "extension request ID is required"})
		return
	}

	// Bind and validate the JSON payload
	var req domain.RespondExtensionRequestDTO
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, H{"error": "invalid request body: " + err.Error()})
		return
	}

	// Call the Service layer
	err := h.extensionReqService.RespondToRequest(r.Context(), requestID, therapist.ID, req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, H{"error": err.Error()})
		return
	}

	// Success response
	writeJSON(w, http.StatusOK, H{
		"message": "Extension request successfully " + req.Status,
	})
}
