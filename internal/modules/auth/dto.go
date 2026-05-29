package auth

import "time"

// Requests

type OTPRequest struct {
	PhoneCountryCode string `json:"phone_country_code" validate:"required"`
	PhoneNumber      string `json:"phone_number" validate:"required,min=6,max=15"`
	IntendedRole     string `json:"intended_role" validate:"required,oneof=PATIENT THERAPIST"`
}

type OTPVerifyRequest struct {
	OTPAttemptID string `json:"otp_attempt_id" validate:"required,uuid"`
	OTPCode      string `json:"otp_code" validate:"required,len=6,numeric"`
	IntendedRole string `json:"intended_role" validate:"required,oneof=PATIENT THERAPIST"`
}

type AdminLoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type AdminOTPVerifyRequest struct {
	AuthChallengeID string `json:"auth_challenge_id" validate:"required,uuid"`
	OTPCode         string `json:"otp_code" validate:"required,len=6,numeric"`
}

type TokenRefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" validate:"omitempty"`
}

type PasswordChangeRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=8,max=72"`
}

// Responses

type OTPRequestResponse struct {
	OTPAttemptID       string `json:"otp_attempt_id"`
	PhoneE164Masked    string `json:"phone_e164_masked"`
	ExpiresInSeconds   int    `json:"expires_in_seconds"`
	ResendAfterSeconds int    `json:"resend_after_seconds"`
}

type AdminLoginResponse struct {
	AuthChallengeID    string `json:"auth_challenge_id"`
	OTPAttemptID       string `json:"otp_attempt_id"`
	PhoneE164Masked    string `json:"phone_e164_masked"`
	ExpiresInSeconds   int    `json:"expires_in_seconds"`
	ResendAfterSeconds int    `json:"resend_after_seconds"`
}

type SessionResponse struct {
	AccessToken             string      `json:"access_token"`
	RefreshToken            string      `json:"refresh_token"`
	TokenType               string      `json:"token_type"`
	ExpiresInSeconds        int         `json:"expires_in_seconds"`
	RefreshExpiresInSeconds int         `json:"refresh_expires_in_seconds"`
	SessionID               string      `json:"session_id"`
	User                    UserSummary `json:"user"`
}

type UserSummary struct {
	ID          string   `json:"id"`
	PhoneE164   string   `json:"phone_e164,omitempty"`
	Email       string   `json:"email,omitempty"`
	PrimaryRole string   `json:"primary_role"`
	Roles       []string `json:"roles"`
	IsNewUser   bool     `json:"is_new_user,omitempty"`
}

type LogoutResponse struct {
	SessionID string `json:"session_id"`
	Revoked   bool   `json:"revoked"`
}

type PasswordChangeResponse struct {
	PasswordChangedAt time.Time `json:"password_changed_at"`
}