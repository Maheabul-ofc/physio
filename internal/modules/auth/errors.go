package auth

import (
	"net/http"

	apperrors "github.com/elvis902/physio-backend/internal/common/errors"
)

// Auth module specific errors.
// These errors are safe to expose to API clients.
var (
	ErrOTPInvalid = apperrors.New(
		"AUTH_OTP_INVALID",
		"Invalid OTP",
		http.StatusBadRequest,
	)

	ErrOTPExpired = apperrors.New(
		"AUTH_OTP_EXPIRED",
		"OTP has expired",
		http.StatusBadRequest,
	)

	ErrOTPAlreadyUsed = apperrors.New(
		"AUTH_OTP_ALREADY_USED",
		"OTP has already been used",
		http.StatusBadRequest,
	)

	ErrOTPAttemptsExceeded = apperrors.New(
		"AUTH_OTP_ATTEMPTS_EXCEEDED",
		"Maximum OTP verification attempts exceeded",
		http.StatusTooManyRequests,
	)

	ErrOTPProviderFailed = apperrors.New(
		"AUTH_OTP_PROVIDER_FAILED",
		"Unable to send OTP. Please try again later.",
		http.StatusBadGateway,
	)

	ErrOTPResendTooSoon = apperrors.New(
		"AUTH_OTP_RESEND_TOO_SOON",
		"Please wait before requesting another OTP",
		http.StatusTooManyRequests,
	)

	ErrChallengeNotFound = apperrors.New(
		"AUTH_CHALLENGE_NOT_FOUND",
		"Authentication challenge not found",
		http.StatusBadRequest,
	)

	ErrChallengeExpired = apperrors.New(
		"AUTH_CHALLENGE_EXPIRED",
		"Authentication challenge has expired",
		http.StatusBadRequest,
	)

	ErrChallengeAlreadyUsed = apperrors.New(
		"AUTH_CHALLENGE_ALREADY_USED",
		"Authentication challenge has already been used",
		http.StatusBadRequest,
	)

	ErrPasswordPolicyFailed = apperrors.New(
		"AUTH_PASSWORD_POLICY_FAILED",
		"Password does not meet security requirements",
		http.StatusBadRequest,
	)

	ErrInvalidCredentials = apperrors.New(
		"AUTH_INVALID_CREDENTIALS",
		"Invalid email or password",
		http.StatusUnauthorized,
	)

	ErrAccountLocked = apperrors.New(
		"AUTH_ACCOUNT_LOCKED",
		"Account is temporarily locked. Please try again later.",
		http.StatusLocked,
	)

	ErrAccessTokenMissing = apperrors.New(
		"AUTH_ACCESS_TOKEN_MISSING",
		"Access token is required",
		http.StatusUnauthorized,
	)

	ErrAccessTokenInvalid = apperrors.New(
		"AUTH_ACCESS_TOKEN_INVALID",
		"Invalid access token",
		http.StatusUnauthorized,
	)

	ErrAccessTokenExpired = apperrors.New(
		"AUTH_ACCESS_TOKEN_EXPIRED",
		"Access token has expired",
		http.StatusUnauthorized,
	)

	ErrRefreshTokenInvalid = apperrors.New(
		"AUTH_REFRESH_TOKEN_INVALID",
		"Invalid refresh token",
		http.StatusUnauthorized,
	)

	ErrSessionExpired = apperrors.New(
		"AUTH_SESSION_EXPIRED",
		"Session has expired",
		http.StatusUnauthorized,
	)

	ErrSessionRevoked = apperrors.New(
		"AUTH_SESSION_REVOKED",
		"Session has been revoked",
		http.StatusUnauthorized,
	)

	ErrSessionNotFound = apperrors.New(
		"AUTH_SESSION_NOT_FOUND",
		"Session not found",
		http.StatusUnauthorized,
	)

	ErrUserInactive = apperrors.New(
		"AUTH_USER_INACTIVE",
		"User account is inactive",
		http.StatusForbidden,
	)

	ErrRoleNotAllowed = apperrors.New(
		"AUTH_ROLE_NOT_ALLOWED",
		"This role is not allowed for this operation",
		http.StatusForbidden,
	)

	ErrAdminAccessRequired = apperrors.New(
		"AUTH_ADMIN_ACCESS_REQUIRED",
		"Admin access is required",
		http.StatusForbidden,
	)

	ErrRateLimited = apperrors.New(
		"AUTH_RATE_LIMITED",
		"Too many requests. Please try again later.",
		http.StatusTooManyRequests,
	)
)