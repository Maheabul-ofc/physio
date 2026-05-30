package errors

import (
	"net/http"
)

type AppError struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	Details    any    `json:"details,omitempty"`

	// Internal fields, not exposed directly in API response
	StatusCode int   `json:"-"`
	Err        error `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}

	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func New(code string, message string, statusCode int) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		StatusCode: statusCode,
	}
}

func NewWithDetails(code string, message string, statusCode int, details any) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		StatusCode: statusCode,
		Details:    details,
	}
}

func Wrap(err error, code string, message string, statusCode int) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		StatusCode: statusCode,
		Err:        err,
	}
}

// Common reusable errors

func BadRequest(message string) *AppError {
	return New("BAD_REQUEST", message, http.StatusBadRequest)
}

func ValidationError(details any) *AppError {
	return NewWithDetails(
		"VALIDATION_ERROR",
		"Invalid request data",
		http.StatusBadRequest,
		details,
	)
}

func Unauthorized(message string) *AppError {
	if message == "" {
		message = "Authentication required"
	}

	return New("UNAUTHORIZED", message, http.StatusUnauthorized)
}

func InvalidToken() *AppError {
	return New(
		"INVALID_TOKEN",
		"Invalid or expired token",
		http.StatusUnauthorized,
	)
}

func Forbidden(message string) *AppError {
	if message == "" {
		message = "You do not have access to this resource"
	}

	return New("FORBIDDEN", message, http.StatusForbidden)
}

func NotFound(message string) *AppError {
	if message == "" {
		message = "Resource not found"
	}

	return New("NOT_FOUND", message, http.StatusNotFound)
}

func Conflict(message string) *AppError {
	return New("CONFLICT", message, http.StatusConflict)
}

func RateLimitExceeded() *AppError {
	return New(
		"RATE_LIMIT_EXCEEDED",
		"Too many requests. Please try again later.",
		http.StatusTooManyRequests,
	)
}

func InternalServerError() *AppError {
	return New(
		"INTERNAL_SERVER_ERROR",
		"Something went wrong. Please try again later.",
		http.StatusInternalServerError,
	)
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}