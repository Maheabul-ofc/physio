package auth

import (
	"encoding/json"
	stderrors "errors"
	"io"
	"net"
	"net/http"
	"reflect"
	"strings"

	commonauth "github.com/elvis902/physio-backend/internal/common/auth"
	apperrors "github.com/elvis902/physio-backend/internal/common/errors"
	"github.com/elvis902/physio-backend/internal/common/response"

	"github.com/go-playground/validator/v10"
)

type Handler struct {
	service  Service
	validate *validator.Validate
}

func NewHandler(service Service) *Handler {
	return &Handler{
		service:  service,
		validate: validator.New(),
	}
}

func (h *Handler) RequestOTP(w http.ResponseWriter, r *http.Request) {
	var req OTPRequest

	if err := h.decodeAndValidate(r, &req); err != nil {
		response.Error(w, err)
		return
	}

	ip := getClientIP(r)
	deviceID := r.Header.Get("X-Device-ID")

	resp, err := h.service.RequestOTP(r.Context(), req, ip, deviceID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, resp, "OTP sent successfully")
}

func (h *Handler) VerifyOTP(w http.ResponseWriter, r *http.Request) {
	var req OTPVerifyRequest

	if err := h.decodeAndValidate(r, &req); err != nil {
		response.Error(w, err)
		return
	}

	ip := getClientIP(r)
	deviceID := r.Header.Get("X-Device-ID")
	platform := r.Header.Get("X-Platform")

	resp, err := h.service.VerifyOTP(r.Context(), req, platform, deviceID, ip)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, resp, "Login successful")
}

func (h *Handler) AdminLogin(w http.ResponseWriter, r *http.Request) {
	var req AdminLoginRequest

	if err := h.decodeAndValidate(r, &req); err != nil {
		response.Error(w, err)
		return
	}

	ip := getClientIP(r)
	deviceID := r.Header.Get("X-Device-ID")

	resp, err := h.service.AdminLogin(r.Context(), req, ip, deviceID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, resp, "Password verified. OTP sent to registered mobile number.")
}

func (h *Handler) AdminOTPVerify(w http.ResponseWriter, r *http.Request) {
	var req AdminOTPVerifyRequest

	if err := h.decodeAndValidate(r, &req); err != nil {
		response.Error(w, err)
		return
	}

	ip := getClientIP(r)
	deviceID := r.Header.Get("X-Device-ID")
	platform := r.Header.Get("X-Platform")

	resp, err := h.service.AdminOTPVerify(r.Context(), req, platform, deviceID, ip)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, resp, "Admin login successful")
}

func (h *Handler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req TokenRefreshRequest

	if err := h.decodeAndValidate(r, &req); err != nil {
		response.Error(w, err)
		return
	}

	resp, err := h.service.RefreshToken(r.Context(), req)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, resp, "Token refreshed successfully")
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	authUser, err := commonauth.RequireAuthUserFromRequest(r)
	if err != nil {
		response.Error(w, ErrAccessTokenMissing)
		return
	}

	if strings.TrimSpace(authUser.SessionID) == "" {
		response.Error(w, ErrSessionNotFound)
		return
	}

	resp, err := h.service.Logout(r.Context(), authUser.SessionID)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, resp, "Logged out successfully")
}

func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	authUser, err := commonauth.RequireAuthUserFromRequest(r)
	if err != nil {
		response.Error(w, ErrAccessTokenMissing)
		return
	}

	var req PasswordChangeRequest

	if err := h.decodeAndValidate(r, &req); err != nil {
		response.Error(w, err)
		return
	}

	resp, err := h.service.ChangePassword(
		r.Context(),
		authUser.UserID,
		req,
		authUser.SessionID,
	)
	if err != nil {
		response.Error(w, err)
		return
	}

	response.OK(w, resp, "Password changed successfully")
}

func (h *Handler) decodeAndValidate(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		if stderrors.Is(err, io.EOF) {
			return apperrors.ValidationError([]map[string]string{
				{
					"field":   "body",
					"message": "Request body is required",
				},
			})
		}

		return apperrors.ValidationError([]map[string]string{
			{
				"field":   "body",
				"message": "Invalid JSON body",
			},
		})
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return apperrors.ValidationError([]map[string]string{
			{
				"field":   "body",
				"message": "Only one JSON object is allowed",
			},
		})
	}

	if err := h.validate.Struct(dst); err != nil {
		return apperrors.ValidationError(formatValidationErrors(dst, err))
	}

	return nil
}

func formatValidationErrors(req any, err error) []map[string]string {
	var validationErrors validator.ValidationErrors

	if !stderrors.As(err, &validationErrors) {
		return []map[string]string{
			{
				"field":   "request",
				"message": "Invalid request data",
			},
		}
	}

	details := make([]map[string]string, 0, len(validationErrors))

	for _, fieldErr := range validationErrors {
		fieldName := jsonFieldName(req, fieldErr.Field())

		details = append(details, map[string]string{
			"field":   fieldName,
			"message": validationMessage(fieldErr),
		})
	}

	return details
}

func validationMessage(fieldErr validator.FieldError) string {
	switch fieldErr.Tag() {
	case "required":
		return "This field is required"
	case "email":
		return "Must be a valid email address"
	case "uuid":
		return "Must be a valid UUID"
	case "oneof":
		return "Invalid value"
	case "len":
		return "Invalid length"
	case "numeric":
		return "Must contain only numbers"
	case "min":
		return "Value is too short"
	case "max":
		return "Value is too long"
	default:
		return "Invalid value"
	}
}

func jsonFieldName(req any, structFieldName string) string {
	t := reflect.TypeOf(req)

	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	if t.Kind() != reflect.Struct {
		return structFieldName
	}

	field, ok := t.FieldByName(structFieldName)
	if !ok {
		return structFieldName
	}

	jsonTag := field.Tag.Get("json")
	if jsonTag == "" {
		return structFieldName
	}

	name := strings.Split(jsonTag, ",")[0]
	if name == "" || name == "-" {
		return structFieldName
	}

	return name
}

func getClientIP(r *http.Request) string {
	// If behind a trusted reverse proxy, the proxy appends the real client IP to the end.
	// We take the rightmost IP, as the leftmost can be easily spoofed by the client.
	forwardedFor := r.Header.Get("X-Forwarded-For")
	if forwardedFor != "" {
		parts := strings.Split(forwardedFor, ",")
		if len(parts) > 0 {
			return strings.TrimSpace(parts[len(parts)-1])
		}
	}

	// Note: X-Real-IP is only safe if your reverse proxy strictly overwrites it.
	// Otherwise, it can also be spoofed.
	realIP := strings.TrimSpace(r.Header.Get("X-Real-IP"))
	if realIP != "" {
		return realIP
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}

	return host
}