package treatment

import (
	"encoding/json"
	"net/http"

	"github.com/elvis902/physio-backend/internal/modules/user"
	"github.com/elvis902/physio-backend/internal/response"
	"github.com/go-chi/chi/v5"
)

type TreatmentHandler struct {
	svc TreatmentService
}

func NewTreatmentHandler(svc TreatmentService) *TreatmentHandler {
	return &TreatmentHandler{svc: svc}
}

func (h *TreatmentHandler) GetTreatmentPlan(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(user.UserContextKey).(*user.User)
	planID := chi.URLParam(r, "id")

	plan, err := h.svc.GetTreatmentPlan(r.Context(), planID, ctxUser.ID)
	if err != nil {
		response.Error(w, http.StatusNotFound, "treatment plan not found")
		return
	}

	response.Success(w, http.StatusOK, plan, nil)
}

func (h *TreatmentHandler) PauseTreatment(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(user.UserContextKey).(*user.User)
	planID := chi.URLParam(r, "id")

	var req PauseTreatmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.svc.Pause(r.Context(), planID, ctxUser.ID, req.PauseUntil); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]string{"message": "treatment paused"}, nil)
}

func (h *TreatmentHandler) ResumeTreatment(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(user.UserContextKey).(*user.User)
	planID := chi.URLParam(r, "id")

	if err := h.svc.Resume(r.Context(), planID, ctxUser.ID); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]string{"message": "treatment resumed"}, nil)
}

func (h *TreatmentHandler) CancelTreatment(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(user.UserContextKey).(*user.User)
	planID := chi.URLParam(r, "id")

	if err := h.svc.Cancel(r.Context(), planID, ctxUser.ID); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]string{"message": "treatment cancelled"}, nil)
}

func (h *TreatmentHandler) CreateExtensionRequest(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(user.UserContextKey).(*user.User)
	planID := chi.URLParam(r, "id")

	var req ExtensionRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.svc.CreateExtensionRequest(r.Context(), planID, ctxUser.ID, req); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusCreated, map[string]string{"message": "extension request created"}, nil)
}

func (h *TreatmentHandler) RespondToExtensionRequest(w http.ResponseWriter, r *http.Request) {
	ctxUser := r.Context().Value(user.UserContextKey).(*user.User)
	extensionID := chi.URLParam(r, "extensionId")

	var req RespondExtensionRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.svc.RespondToExtension(r.Context(), extensionID, ctxUser.ID, req); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, map[string]string{"message": "responded to extension request"}, nil)
}
