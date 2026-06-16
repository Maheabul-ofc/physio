package auth

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	apperrors "github.com/elvis902/physio-backend/internal/common/errors"
	"github.com/elvis902/physio-backend/internal/logger"

	"golang.org/x/crypto/bcrypt"
)

const (
	otpProviderMSG91 = "MSG91"

	otpPurposeLogin    = "login"
	otpPurposeAdmin2FA = "admin_2fa"

	otpStatusSent     = "sent"
	otpStatusVerified = "verified"
	otpStatusExpired  = "expired"
	otpStatusFailed   = "failed"

	challengeTypeAdminLogin2FA = "ADMIN_LOGIN_2FA"

	challengeStatusOTPSent   = "OTP_SENT"
	challengeStatusCompleted = "COMPLETED"
	challengeStatusExpired   = "EXPIRED"

	authStrengthPhoneOTP        = "PHONE_OTP"
	authStrengthPasswordPlusOTP = "PASSWORD_PLUS_OTP"

	roleAdmin      = "ADMIN"
	roleSuperAdmin = "SUPER_ADMIN"

	otpTTL                = 5 * time.Minute
	otpResendAfterSeconds = 60
	otpMaxVerifyAttempts  = 3

	otpRequestRateLimitCount  = 3
	otpRequestRateLimitWindow = 10 * time.Minute

	otpVerifyRateLimitCount   = 5
	otpVerifyRateLimitWindow  = 10 * time.Minute

	adminLoginRateLimitCount  = 5
	adminLoginRateLimitWindow = 15 * time.Minute

	adminAccountLockThreshold = 5
	adminAccountLockDuration  = 15 * time.Minute

	changePasswordRateLimitCount  = 5
	changePasswordRateLimitWindow = 15 * time.Minute

	// passwordHashingCost specifies the bcrypt cost factor for password hashing.
	// OWASP recommends a work factor of at least 12 for new systems (bcrypt.DefaultCost is 10).
	// This should be reviewed periodically to adjust for hardware performance improvements.
	passwordHashingCost = 12
)

type Service interface {
	RequestOTP(ctx context.Context, req OTPRequest, ip, deviceID string) (*OTPRequestResponse, error)
	VerifyOTP(ctx context.Context, req OTPVerifyRequest, platform, deviceID, ip string) (*SessionResponse, error)

	AdminLogin(ctx context.Context, req AdminLoginRequest, ip, deviceID string) (*AdminLoginResponse, error)
	AdminOTPVerify(ctx context.Context, req AdminOTPVerifyRequest, platform, deviceID, ip string) (*SessionResponse, error)

	RefreshToken(ctx context.Context, req TokenRefreshRequest) (*SessionResponse, error)
	Logout(ctx context.Context, sessionID string) (*LogoutResponse, error)
	ChangePassword(ctx context.Context, userID string, req PasswordChangeRequest, sessionID string) (*PasswordChangeResponse, error)
}

type serviceImpl struct {
	repo            Repository
	otpProvider     OTPProvider
	tokenManager    *TokenManager
	rateLimiter     RateLimiter
	msg91Login      string
	msg91Admin      string
	refreshTokenTTL time.Duration
}

func NewService(
	repo Repository,
	otpProvider OTPProvider,
	tokenManager *TokenManager,
	rateLimiter RateLimiter,
	msg91Login string,
	msg91Admin string,
	refreshTTL time.Duration,
) Service {
	if rateLimiter == nil {
		if strings.ToLower(os.Getenv("APP_ENV")) == "production" {
			logger.Fatal("RateLimiter is nil in production environment!")
		}
		logger.Warn("RateLimiter was nil; substituting NoopRateLimiter. This is unsafe for production environments.")
		rateLimiter = NewNoopRateLimiter()
	}

	return &serviceImpl{
		repo:            repo,
		otpProvider:     otpProvider,
		tokenManager:    tokenManager,
		rateLimiter:     rateLimiter,
		msg91Login:      msg91Login,
		msg91Admin:      msg91Admin,
		refreshTokenTTL: refreshTTL,
	}
}

func (s *serviceImpl) RequestOTP(
	ctx context.Context,
	req OTPRequest,
	ip string,
	deviceID string,
) (*OTPRequestResponse, error) {
	phoneCountryCode, phoneNumber, phoneE164 := normalizePhone(req.PhoneCountryCode, req.PhoneNumber)

	if err := s.allowRateLimit(ctx, "otp:"+phoneE164, otpRequestRateLimitCount, otpRequestRateLimitWindow); err != nil {
		return nil, err
	}

	providerReqID, err := s.otpProvider.SendOTP(ctx, phoneE164, s.msg91Login)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrOTPProviderFailed, err)
	}

	expiresAt := time.Now().Add(otpTTL)

	attemptID, err := s.repo.CreateOTPAttempt(
		ctx,
		phoneE164,
		otpProviderMSG91,
		providerReqID,
		otpPurposeLogin,
		ip,
		deviceID,
		expiresAt,
	)
	if err != nil {
		return nil, err
	}

	_ = phoneCountryCode
	_ = phoneNumber

	return &OTPRequestResponse{
		OTPAttemptID:       attemptID,
		PhoneE164Masked:    maskPhoneE164(phoneE164),
		ExpiresInSeconds:   int(otpTTL.Seconds()),
		ResendAfterSeconds: otpResendAfterSeconds,
	}, nil
}

func (s *serviceImpl) VerifyOTP(
	ctx context.Context,
	req OTPVerifyRequest,
	platform string,
	deviceID string,
	ip string,
) (*SessionResponse, error) {
	if err := s.allowRateLimit(ctx, "otp_verify:"+req.OTPAttemptID, otpVerifyRateLimitCount, otpVerifyRateLimitWindow); err != nil {
		return nil, err
	}

	attempt, err := s.repo.GetOTPAttempt(ctx, req.OTPAttemptID)
	if err != nil {
		return nil, err
	}

	if attempt == nil {
		return nil, ErrOTPInvalid
	}

	if attempt.Purpose != otpPurposeLogin {
		return nil, ErrOTPInvalid
	}

	if attempt.Status != otpStatusSent {
		return nil, ErrOTPAlreadyUsed
	}

	if time.Now().After(attempt.ExpiresAt) {
		if err := s.repo.UpdateOTPAttempt(ctx, attempt.ID, otpStatusExpired, attempt.VerifyAttemptCount, nil); err != nil {
			return nil, err
		}

		return nil, ErrOTPExpired
	}

	if attempt.VerifyAttemptCount >= otpMaxVerifyAttempts {
		if err := s.repo.UpdateOTPAttempt(ctx, attempt.ID, otpStatusFailed, attempt.VerifyAttemptCount, nil); err != nil {
			return nil, err
		}

		return nil, ErrOTPAttemptsExceeded
	}

	isValid, err := s.otpProvider.VerifyOTP(ctx, attempt.PhoneE164, req.OTPCode, attempt.ProviderRequestID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrOTPProviderFailed, err)
	}

	verifyCount := attempt.VerifyAttemptCount + 1

	if !isValid {
		status := otpStatusSent
		if verifyCount >= otpMaxVerifyAttempts {
			status = otpStatusFailed
		}

		if err := s.repo.UpdateOTPAttempt(ctx, attempt.ID, status, verifyCount, nil); err != nil {
			return nil, err
		}

		if status == otpStatusFailed {
			return nil, ErrOTPAttemptsExceeded
		}

		return nil, ErrOTPInvalid
	}

	now := time.Now()
	if err := s.repo.UpdateOTPAttempt(ctx, attempt.ID, otpStatusVerified, verifyCount, &now); err != nil {
		return nil, err
	}

	user, err := s.repo.GetUserByPhone(ctx, attempt.PhoneE164)
	if err != nil {
		return nil, err
	}

	isNewUser := false

	if user == nil {
		isNewUser = true

		phoneCountryCode, phoneNumber := splitPhoneE164BestEffort(attempt.PhoneE164)

		user, err = s.repo.CreateUser(
			ctx,
			phoneCountryCode,
			phoneNumber,
			attempt.PhoneE164,
			strings.ToLower(req.IntendedRole),
		)
		if err != nil {
			return nil, err
		}
	} else {
		if !user.IsActive {
			return nil, ErrUserInactive
		}

		if !hasRole(user.Roles, req.IntendedRole) {
			return nil, ErrRoleNotAllowed
		}
	}

	if err := s.repo.UpdateUserLogin(ctx, user.ID); err != nil {
		return nil, err
	}

	return s.createSessionForUser(
		ctx,
		user,
		authStrengthPhoneOTP,
		platform,
		deviceID,
		ip,
		isNewUser,
	)
}

func (s *serviceImpl) AdminLogin(
	ctx context.Context,
	req AdminLoginRequest,
	ip string,
	deviceID string,
) (*AdminLoginResponse, error) {
	email := strings.TrimSpace(strings.ToLower(req.Email))

	if err := s.allowRateLimit(ctx, "admin_login:"+email, adminLoginRateLimitCount, adminLoginRateLimitWindow); err != nil {
		return nil, err
	}

	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, ErrInvalidCredentials
	}

	if !user.IsActive {
		return nil, ErrUserInactive
	}

	if !hasAnyRole(user.Roles, roleAdmin, roleSuperAdmin) {
		// Keep this generic to avoid leaking whether the email belongs to a non-admin user.
		return nil, ErrInvalidCredentials
	}

	if strings.TrimSpace(user.PhoneE164) == "" {
		return nil, ErrInvalidCredentials
	}

	creds, err := s.repo.GetPasswordCredentials(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	if creds == nil {
		return nil, ErrInvalidCredentials
	}

	if creds.LockedUntil != nil && time.Now().Before(*creds.LockedUntil) {
		return nil, ErrAccountLocked
	}

	if err := bcrypt.CompareHashAndPassword([]byte(creds.PasswordHash), []byte(req.Password)); err != nil {
		failedAttempts := creds.FailedAttemptCount + 1

		var lockedUntil *time.Time
		if failedAttempts >= adminAccountLockThreshold {
			lockedAt := time.Now().Add(adminAccountLockDuration)
			lockedUntil = &lockedAt
		}

		if updateErr := s.repo.UpdatePasswordCredentials(ctx, user.ID, failedAttempts, lockedUntil); updateErr != nil {
			return nil, updateErr
		}

		if lockedUntil != nil {
			return nil, ErrAccountLocked
		}

		return nil, ErrInvalidCredentials
	}

	if err := s.repo.UpdatePasswordCredentials(ctx, user.ID, 0, nil); err != nil {
		return nil, err
	}

	providerReqID, err := s.otpProvider.SendOTP(ctx, user.PhoneE164, s.msg91Admin)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrOTPProviderFailed, err)
	}

	expiresAt := time.Now().Add(otpTTL)

	attemptID, err := s.repo.CreateOTPAttempt(
		ctx,
		user.PhoneE164,
		otpProviderMSG91,
		providerReqID,
		otpPurposeAdmin2FA,
		ip,
		deviceID,
		expiresAt,
	)
	if err != nil {
		return nil, err
	}

	challengeID, err := s.repo.CreateAuthChallenge(
		ctx,
		user.ID,
		challengeTypeAdminLogin2FA,
		challengeStatusOTPSent,
		&attemptID,
		expiresAt,
	)
	if err != nil {
		return nil, err
	}

	return &AdminLoginResponse{
		AuthChallengeID:    challengeID,
		PhoneE164Masked:    maskPhoneE164(user.PhoneE164),
		ExpiresInSeconds:   int(otpTTL.Seconds()),
		ResendAfterSeconds: otpResendAfterSeconds,
	}, nil
}

func (s *serviceImpl) AdminOTPVerify(
	ctx context.Context,
	req AdminOTPVerifyRequest,
	platform string,
	deviceID string,
	ip string,
) (*SessionResponse, error) {
	challenge, err := s.repo.GetAuthChallenge(ctx, req.AuthChallengeID)
	if err != nil {
		return nil, err
	}

	if challenge == nil {
		return nil, ErrChallengeNotFound
	}

	if challenge.Status == challengeStatusCompleted {
		return nil, ErrChallengeAlreadyUsed
	}

	if time.Now().After(challenge.ExpiresAt) {
		now := time.Now()
		if err := s.repo.UpdateAuthChallenge(ctx, challenge.ID, challengeStatusExpired, &now); err != nil {
			return nil, err
		}

		return nil, ErrChallengeExpired
	}

	if challenge.OTPAttemptID == nil {
		return nil, ErrChallengeNotFound
	}

	attempt, err := s.repo.GetOTPAttempt(ctx, *challenge.OTPAttemptID)
	if err != nil {
		return nil, err
	}

	if attempt == nil {
		return nil, ErrOTPInvalid
	}

	if attempt.Purpose != otpPurposeAdmin2FA {
		return nil, ErrOTPInvalid
	}

	if attempt.Status != otpStatusSent {
		return nil, ErrOTPAlreadyUsed
	}

	if time.Now().After(attempt.ExpiresAt) {
		if err := s.repo.UpdateOTPAttempt(ctx, attempt.ID, otpStatusExpired, attempt.VerifyAttemptCount, nil); err != nil {
			return nil, err
		}

		return nil, ErrOTPExpired
	}

	if attempt.VerifyAttemptCount >= otpMaxVerifyAttempts {
		if err := s.repo.UpdateOTPAttempt(ctx, attempt.ID, otpStatusFailed, attempt.VerifyAttemptCount, nil); err != nil {
			return nil, err
		}

		return nil, ErrOTPAttemptsExceeded
	}

	isValid, err := s.otpProvider.VerifyOTP(ctx, attempt.PhoneE164, req.OTPCode, attempt.ProviderRequestID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrOTPProviderFailed, err)
	}

	verifyCount := attempt.VerifyAttemptCount + 1

	if !isValid {
		status := otpStatusSent
		if verifyCount >= otpMaxVerifyAttempts {
			status = otpStatusFailed
		}

		if err := s.repo.UpdateOTPAttempt(ctx, attempt.ID, status, verifyCount, nil); err != nil {
			return nil, err
		}

		if status == otpStatusFailed {
			return nil, ErrOTPAttemptsExceeded
		}

		return nil, ErrOTPInvalid
	}

	now := time.Now()

	if err := s.repo.UpdateOTPAttempt(ctx, attempt.ID, otpStatusVerified, verifyCount, &now); err != nil {
		return nil, err
	}

	if err := s.repo.UpdateAuthChallenge(ctx, challenge.ID, challengeStatusCompleted, &now); err != nil {
		return nil, err
	}

	user, err := s.repo.GetUserByID(ctx, challenge.UserID)
	if err != nil {
		return nil, err
	}

	if user == nil || !user.IsActive {
		return nil, ErrUserInactive
	}

	if !hasAnyRole(user.Roles, roleAdmin, roleSuperAdmin) {
		return nil, ErrAdminAccessRequired
	}

	if err := s.repo.UpdateUserLogin(ctx, user.ID); err != nil {
		return nil, err
	}

	return s.createSessionForUser(
		ctx,
		user,
		authStrengthPasswordPlusOTP,
		platform,
		deviceID,
		ip,
		false,
	)
}

func (s *serviceImpl) RefreshToken(ctx context.Context, req TokenRefreshRequest) (*SessionResponse, error) {
	refreshToken := strings.TrimSpace(req.RefreshToken)
	if refreshToken == "" {
		return nil, ErrRefreshTokenInvalid
	}

	refreshHash := HashRefreshToken(refreshToken)

	session, err := s.repo.GetSessionByRefreshHash(ctx, refreshHash)
	if err != nil {
		return nil, err
	}

	if session == nil {
		return nil, ErrRefreshTokenInvalid
	}

	if session.PreviousRefreshTokenHash != nil && *session.PreviousRefreshTokenHash == refreshHash {
		// Token Rotation Theft Detection:
		// A previously used refresh token was presented. This strongly indicates the token was stolen
		// and the legitimate user and attacker are racing to use it.
		// Immediately revoke the entire session.
		_ = s.repo.RevokeSession(ctx, session.ID)
		return nil, ErrSessionRevoked
	}

	if session.RefreshTokenHash != refreshHash {
		return nil, ErrRefreshTokenInvalid
	}

	if session.RevokedAt != nil {
		return nil, ErrSessionRevoked
	}

	if time.Now().After(session.ExpiresAt) {
		return nil, ErrSessionExpired
	}

	user, err := s.repo.GetUserByID(ctx, session.UserID)
	if err != nil {
		return nil, err
	}

	if user == nil || !user.IsActive {
		return nil, ErrUserInactive
	}

	newRawRefresh, err := GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	newRefreshHash := HashRefreshToken(newRawRefresh)
	newExpiresAt := time.Now().Add(s.refreshTokenTTL)

	if err := s.repo.UpdateSession(ctx, session.ID, newRefreshHash, newExpiresAt); err != nil {
		return nil, err
	}

	accessToken, accessExpiresIn, err := s.tokenManager.GenerateAccessToken(
		user.ID,
		session.ID,
		user.PrimaryRole,
		user.Roles,
		session.AuthStrength,
	)
	if err != nil {
		return nil, err
	}

	return &SessionResponse{
		AccessToken:             accessToken,
		RefreshToken:            newRawRefresh,
		TokenType:               "Bearer",
		ExpiresInSeconds:        accessExpiresIn,
		RefreshExpiresInSeconds: int(s.refreshTokenTTL.Seconds()),
		SessionID:               session.ID,
		User:                    buildUserSummary(user, false),
	}, nil
}

func (s *serviceImpl) Logout(ctx context.Context, sessionID string) (*LogoutResponse, error) {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return nil, ErrSessionNotFound
	}

	if err := s.repo.RevokeSession(ctx, sessionID); err != nil {
		return nil, err
	}

	return &LogoutResponse{
		SessionID: sessionID,
		Revoked:   true,
	}, nil
}

func (s *serviceImpl) ChangePassword(
	ctx context.Context,
	userID string,
	req PasswordChangeRequest,
	sessionID string,
) (*PasswordChangeResponse, error) {
	if err := s.allowRateLimit(ctx, "change_password:"+userID, changePasswordRateLimitCount, changePasswordRateLimitWindow); err != nil {
		return nil, err
	}

	creds, err := s.repo.GetPasswordCredentials(ctx, userID)
	if err != nil {
		return nil, err
	}

	if creds == nil {
		return nil, ErrInvalidCredentials
	}

	if creds.LockedUntil != nil && time.Now().Before(*creds.LockedUntil) {
		return nil, ErrAccountLocked
	}

	if err := bcrypt.CompareHashAndPassword([]byte(creds.PasswordHash), []byte(req.CurrentPassword)); err != nil {
		failedAttempts := creds.FailedAttemptCount + 1

		var lockedUntil *time.Time
		if failedAttempts >= adminAccountLockThreshold {
			lockedAt := time.Now().Add(adminAccountLockDuration)
			lockedUntil = &lockedAt
		}

		if updateErr := s.repo.UpdatePasswordCredentials(ctx, userID, failedAttempts, lockedUntil); updateErr != nil {
			return nil, updateErr
		}

		if lockedUntil != nil {
			return nil, ErrAccountLocked
		}

		return nil, ErrInvalidCredentials
	}

	newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), passwordHashingCost)
	if err != nil {
		return nil, err
	}

	if err := s.repo.ChangePassword(ctx, userID, string(newHash)); err != nil {
		return nil, err
	}

	if err := s.repo.RevokeOtherSessions(ctx, userID, sessionID); err != nil {
		return nil, err
	}

	return &PasswordChangeResponse{
		PasswordChangedAt: time.Now(),
	}, nil
}

func (s *serviceImpl) createSessionForUser(
	ctx context.Context,
	user *User,
	authStrength string,
	platform string,
	deviceID string,
	ip string,
	isNewUser bool,
) (*SessionResponse, error) {
	rawRefreshToken, err := GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	refreshHash := HashRefreshToken(rawRefreshToken)
	sessionExpiresAt := time.Now().Add(s.refreshTokenTTL)

	sessionID, err := s.repo.CreateSession(
		ctx,
		user.ID,
		refreshHash,
		authStrength,
		platform,
		deviceID,
		ip,
		sessionExpiresAt,
	)
	if err != nil {
		return nil, err
	}

	accessToken, accessExpiresIn, err := s.tokenManager.GenerateAccessToken(
		user.ID,
		sessionID,
		user.PrimaryRole,
		user.Roles,
		authStrength,
	)
	if err != nil {
		return nil, err
	}

	return &SessionResponse{
		AccessToken:             accessToken,
		RefreshToken:            rawRefreshToken,
		TokenType:               "Bearer",
		ExpiresInSeconds:        accessExpiresIn,
		RefreshExpiresInSeconds: int(s.refreshTokenTTL.Seconds()),
		SessionID:               sessionID,
		User:                    buildUserSummary(user, isNewUser),
	}, nil
}

func (s *serviceImpl) allowRateLimit(
	ctx context.Context,
	key string,
	limit int,
	window time.Duration,
) error {
	if s.rateLimiter == nil {
		return nil
	}

	allowed, err := s.rateLimiter.Allow(ctx, key, limit, window)
	if err != nil {
		return err
	}

	if !allowed {
		return ErrRateLimited
	}

	return nil
}

func buildUserSummary(user *User, isNewUser bool) UserSummary {
	if user == nil {
		return UserSummary{}
	}

	return UserSummary{
		ID:          user.ID,
		PhoneE164:   user.PhoneE164,
		Email:       user.Email,
		PrimaryRole: user.PrimaryRole,
		Roles:       user.Roles,
		IsNewUser:   isNewUser,
	}
}

func normalizePhone(countryCode string, phoneNumber string) (string, string, string) {
	countryCode = strings.TrimSpace(countryCode)
	phoneNumber = strings.TrimSpace(phoneNumber)

	countryCode = strings.ReplaceAll(countryCode, " ", "")
	phoneNumber = strings.ReplaceAll(phoneNumber, " ", "")
	phoneNumber = strings.ReplaceAll(phoneNumber, "-", "")

	if !strings.HasPrefix(countryCode, "+") {
		countryCode = "+" + countryCode
	}

	phoneE164 := countryCode + phoneNumber

	return countryCode, phoneNumber, phoneE164
}

func splitPhoneE164BestEffort(phoneE164 string) (string, string) {
	phoneE164 = strings.TrimSpace(phoneE164)

	// Since your initial target market is India, this safely handles +91 numbers.
	if strings.HasPrefix(phoneE164, "+91") && len(phoneE164) > 3 {
		return "+91", phoneE164[3:]
	}

	// Fallback for non-India numbers.
	// Later, use a proper phone parsing library if you expand multi-country support.
	return "", phoneE164
}

func maskPhoneE164(phoneE164 string) string {
	phoneE164 = strings.TrimSpace(phoneE164)

	if len(phoneE164) <= 4 {
		return "****"
	}

	if len(phoneE164) <= 8 {
		return phoneE164[:2] + "****"
	}

	return phoneE164[:4] + "****" + phoneE164[len(phoneE164)-4:]
}

func hasRole(roles []string, requiredRole string) bool {
	for _, role := range roles {
		if strings.EqualFold(role, requiredRole) {
			return true
		}
	}

	return false
}

func hasAnyRole(roles []string, allowedRoles ...string) bool {
	for _, allowedRole := range allowedRoles {
		if hasRole(roles, allowedRole) {
			return true
		}
	}

	return false
}

func invalidRequest(message string) error {
	return apperrors.BadRequest(message)
}