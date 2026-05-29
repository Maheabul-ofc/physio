package response

import (
	"encoding/json"
	stderrors "errors"
	"net/http"

	apperrors "github.com/elvis902/physio-backend/internal/common/errors"
)

type SuccessResponse struct {
	Success bool   `json:"success"`
	Data    any    `json:"data"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Success bool         `json:"success"`
	Error   ErrorPayload `json:"error"`
}

type ErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any   `json:"details"`
}

func JSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	_ = json.NewEncoder(w).Encode(payload)
}

func Success(w http.ResponseWriter, statusCode int, data any, message string) {
	if data == nil {
		data = map[string]any{}
	}

	if message == "" {
		message = "Success"
	}

	JSON(w, statusCode, SuccessResponse{
		Success: true,
		Data:    data,
		Message: message,
	})
}

func OK(w http.ResponseWriter, data any, message string) {
	Success(w, http.StatusOK, data, message)
}

func Created(w http.ResponseWriter, data any, message string) {
	Success(w, http.StatusCreated, data, message)
}

func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

func Error(w http.ResponseWriter, err error) {
	appErr := toAppError(err)

	details := appErr.Details
	if details == nil {
		details = map[string]any{}
	}

	JSON(w, appErr.StatusCode, ErrorResponse{
		Success: false,
		Error: ErrorPayload{
			Code:    appErr.Code,
			Message: appErr.Message,
			Details: details,
		},
	})
}

func toAppError(err error) *apperrors.AppError {
	if err == nil {
		return apperrors.InternalServerError()
	}

	var appErr *apperrors.AppError
	if stderrors.As(err, &appErr) {
		return appErr
	}

	return apperrors.InternalServerError()
}