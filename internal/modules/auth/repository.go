package auth

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	CreateOTPAttempt(ctx context.Context, phoneE164, provider, providerRequestID, purpose, ip, deviceID string, expiresAt time.Time) (string, error)
	GetOTPAttempt(ctx context.Context, id string) (*OTPAttempt, error)
	UpdateOTPAttempt(ctx context.Context, id, status string, verifyAttempts int, verifiedAt *time.Time) error

	GetUserByPhone(ctx context.Context, phoneE164 string) (*User, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	GetUserByID(ctx context.Context, id string) (*User, error)
	GetUserRolesAndPermissions(ctx context.Context, userID string) ([]string, []string, error)

	CreateUser(ctx context.Context, phoneCountryCode, phoneNumber, phoneE164, primaryRole string) (*User, error)
	AssignRole(ctx context.Context, userID, roleName string) error
	UpdateUserLogin(ctx context.Context, userID string) error

	GetPasswordCredentials(ctx context.Context, userID string) (*PasswordCredentials, error)
	UpdatePasswordCredentials(ctx context.Context, userID string, failedAttempts int, lockedUntil *time.Time) error
	ChangePassword(ctx context.Context, userID, newHash string) error

	CreateAuthChallenge(ctx context.Context, userID, challengeType, status string, otpAttemptID *string, expiresAt time.Time) (string, error)
	GetAuthChallenge(ctx context.Context, id string) (*AuthChallenge, error)
	UpdateAuthChallenge(ctx context.Context, id, status string, completedAt *time.Time) error

	CreateSession(ctx context.Context, userID, refreshHash, authStrength, platform, deviceID, ip string, expiresAt time.Time) (string, error)
	GetSessionByRefreshHash(ctx context.Context, refreshHash string) (*Session, error)
	GetSessionByID(ctx context.Context, id string) (*Session, error)
	UpdateSession(ctx context.Context, id, newRefreshHash string, newExpiresAt time.Time) error
	RevokeSession(ctx context.Context, id string) error
	RevokeOtherSessions(ctx context.Context, userID, exceptSessionID string) error

	WithTx(ctx context.Context, fn func(tx pgx.Tx) error) error
}

type OTPAttempt struct {
	ID                 string
	PhoneE164          string
	Provider           string
	ProviderRequestID  string
	Purpose            string
	Status             string
	ExpiresAt          time.Time
	VerifyAttemptCount int
}

type User struct {
	ID               string
	PhoneCountryCode string
	PhoneNumber      string
	PhoneE164        string
	Email            string
	PrimaryRole      string
	IsPhoneVerified  bool
	IsActive         bool
	Roles            []string
}

type PasswordCredentials struct {
	UserID             string
	PasswordHash       string
	FailedAttemptCount int
	LockedUntil        *time.Time
}

type AuthChallenge struct {
	ID            string
	UserID        string
	ChallengeType string
	Status        string
	OTPAttemptID  *string
	ExpiresAt     time.Time
}

type Session struct {
	ID                       string
	UserID                   string
	RefreshTokenHash         string
	PreviousRefreshTokenHash *string
	AuthStrength             string
	ExpiresAt                time.Time
	RevokedAt                *time.Time
}

type repositoryImpl struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &repositoryImpl{db: db}
}

func (r *repositoryImpl) WithTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}

	defer func() {
		_ = tx.Rollback(ctx)
	}()

	if err := fn(tx); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *repositoryImpl) CreateOTPAttempt(
	ctx context.Context,
	phoneE164, provider, providerRequestID, purpose, ip, deviceID string,
	expiresAt time.Time,
) (string, error) {
	query := `
		INSERT INTO otp_attempts (
			phone_e164,
			provider,
			provider_request_id,
			purpose,
			status,
			expires_at,
			ip_address,
			device_id
		)
		VALUES ($1, $2, $3, $4, 'SENT', $5, $6, $7)
		RETURNING id
	`

	var id string
	err := r.db.QueryRow(
		ctx,
		query,
		phoneE164,
		provider,
		providerRequestID,
		purpose,
		expiresAt,
		ip,
		deviceID,
	).Scan(&id)

	return id, err
}

func (r *repositoryImpl) GetOTPAttempt(ctx context.Context, id string) (*OTPAttempt, error) {
	query := `
		SELECT
			id,
			phone_e164,
			provider,
			COALESCE(provider_request_id, ''),
			purpose,
			status,
			expires_at,
			verify_attempt_count
		FROM otp_attempts
		WHERE id = $1
	`

	var attempt OTPAttempt

	err := r.db.QueryRow(ctx, query, id).Scan(
		&attempt.ID,
		&attempt.PhoneE164,
		&attempt.Provider,
		&attempt.ProviderRequestID,
		&attempt.Purpose,
		&attempt.Status,
		&attempt.ExpiresAt,
		&attempt.VerifyAttemptCount,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, err
	}

	return &attempt, nil
}

func (r *repositoryImpl) UpdateOTPAttempt(
	ctx context.Context,
	id, status string,
	verifyAttempts int,
	verifiedAt *time.Time,
) error {
	query := `
		UPDATE otp_attempts
		SET
			status = $1,
			verify_attempt_count = $2,
			verified_at = $3,
			updated_at = NOW()
		WHERE id = $4
	`

	cmdTag, err := r.db.Exec(ctx, query, status, verifyAttempts, verifiedAt, id)
	if err != nil {
		return err
	}

	if cmdTag.RowsAffected() == 0 {
		return ErrOTPInvalid
	}

	return nil
}

func (r *repositoryImpl) GetUserByPhone(ctx context.Context, phoneE164 string) (*User, error) {
	query := `
		SELECT
			id,
			COALESCE(phone_country_code, ''),
			COALESCE(phone_number, ''),
			COALESCE(phone_e164, ''),
			COALESCE(email, ''),
			COALESCE(primary_role, ''),
			is_phone_verified,
			is_active
		FROM users
		WHERE phone_e164 = $1
	`

	var user User

	err := r.db.QueryRow(ctx, query, phoneE164).Scan(
		&user.ID,
		&user.PhoneCountryCode,
		&user.PhoneNumber,
		&user.PhoneE164,
		&user.Email,
		&user.PrimaryRole,
		&user.IsPhoneVerified,
		&user.IsActive,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, err
	}

	roles, err := r.getUserRoles(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	user.Roles = roles

	return &user, nil
}

func (r *repositoryImpl) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	query := `
		SELECT
			id,
			COALESCE(phone_country_code, ''),
			COALESCE(phone_number, ''),
			COALESCE(phone_e164, ''),
			COALESCE(email, ''),
			COALESCE(primary_role, ''),
			is_phone_verified,
			is_active
		FROM users
		WHERE lower(email) = lower($1)
	`

	var user User

	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.PhoneCountryCode,
		&user.PhoneNumber,
		&user.PhoneE164,
		&user.Email,
		&user.PrimaryRole,
		&user.IsPhoneVerified,
		&user.IsActive,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, err
	}

	roles, err := r.getUserRoles(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	user.Roles = roles

	return &user, nil
}

func (r *repositoryImpl) GetUserByID(ctx context.Context, id string) (*User, error) {
	query := `
		SELECT
			id,
			COALESCE(phone_country_code, ''),
			COALESCE(phone_number, ''),
			COALESCE(phone_e164, ''),
			COALESCE(email, ''),
			COALESCE(primary_role, ''),
			is_phone_verified,
			is_active
		FROM users
		WHERE id = $1
	`

	var user User

	err := r.db.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.PhoneCountryCode,
		&user.PhoneNumber,
		&user.PhoneE164,
		&user.Email,
		&user.PrimaryRole,
		&user.IsPhoneVerified,
		&user.IsActive,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, err
	}

	roles, err := r.getUserRoles(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	user.Roles = roles

	return &user, nil
}

func (r *repositoryImpl) getUserRoles(ctx context.Context, userID string) ([]string, error) {
	query := `
		SELECT r.name
		FROM roles r
		JOIN user_roles ur ON r.id = ur.role_id
		WHERE ur.user_id = $1
	`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []string

	for rows.Next() {
		var role string

		if err := rows.Scan(&role); err != nil {
			return nil, err
		}

		roles = append(roles, role)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return roles, nil
}

func (r *repositoryImpl) GetUserRolesAndPermissions(ctx context.Context, userID string) ([]string, []string, error) {
	roleQuery := `
		SELECT DISTINCT r.name
		FROM roles r
		JOIN user_roles ur ON r.id = ur.role_id
		WHERE ur.user_id = $1
	`

	roleRows, err := r.db.Query(ctx, roleQuery, userID)
	if err != nil {
		return nil, nil, err
	}
	defer roleRows.Close()

	var roles []string

	for roleRows.Next() {
		var role string

		if err := roleRows.Scan(&role); err != nil {
			return nil, nil, err
		}

		roles = append(roles, role)
	}

	if err := roleRows.Err(); err != nil {
		return nil, nil, err
	}

	permissionQuery := `
		SELECT DISTINCT p.code
		FROM permissions p
		JOIN role_permissions rp ON p.id = rp.permission_id
		JOIN user_roles ur ON rp.role_id = ur.role_id
		WHERE ur.user_id = $1
	`

	permissionRows, err := r.db.Query(ctx, permissionQuery, userID)
	if err != nil {
		return nil, nil, err
	}
	defer permissionRows.Close()

	var permissions []string

	for permissionRows.Next() {
		var permission string

		if err := permissionRows.Scan(&permission); err != nil {
			return nil, nil, err
		}

		permissions = append(permissions, permission)
	}

	if err := permissionRows.Err(); err != nil {
		return nil, nil, err
	}

	return roles, permissions, nil
}

func (r *repositoryImpl) CreateUser(
	ctx context.Context,
	phoneCountryCode, phoneNumber, phoneE164, primaryRole string,
) (*User, error) {
	var userID string

	err := r.WithTx(ctx, func(tx pgx.Tx) error {
		userQuery := `
			INSERT INTO users (
				phone_country_code,
				phone_number,
				phone_e164,
				primary_role,
				is_phone_verified,
				is_active
			)
			VALUES ($1, $2, $3, $4, true, true)
			RETURNING id
		`

		if err := tx.QueryRow(
			ctx,
			userQuery,
			phoneCountryCode,
			phoneNumber,
			phoneE164,
			primaryRole,
		).Scan(&userID); err != nil {
			return err
		}

		roleQuery := `
			INSERT INTO user_roles (user_id, role_id)
			SELECT $1, id
			FROM roles
			WHERE name = $2
		`

		cmdTag, err := tx.Exec(ctx, roleQuery, userID, primaryRole)
		if err != nil {
			return err
		}

		if cmdTag.RowsAffected() == 0 {
			return ErrRoleNotAllowed
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return r.GetUserByID(ctx, userID)
}

func (r *repositoryImpl) AssignRole(ctx context.Context, userID, roleName string) error {
	roleQuery := `
		INSERT INTO user_roles (user_id, role_id)
		SELECT $1, id
		FROM roles
		WHERE name = $2
		ON CONFLICT (user_id, role_id) DO NOTHING
	`

	cmdTag, err := r.db.Exec(ctx, roleQuery, userID, roleName)
	if err != nil {
		return err
	}

	if cmdTag.RowsAffected() == 0 {
		// Either they already have the role, or the role doesn't exist
		// To distinguish, we check if the role exists
		var roleID string
		err = r.db.QueryRow(ctx, "SELECT id::text FROM roles WHERE name = $1", roleName).Scan(&roleID)
		if err != nil {
			return ErrRoleNotAllowed
		}
	}

	return nil
}

func (r *repositoryImpl) UpdateUserLogin(ctx context.Context, userID string) error {
	query := `
		UPDATE users
		SET
			last_login_at = NOW(),
			is_phone_verified = true,
			updated_at = NOW()
		WHERE id = $1
	`

	cmdTag, err := r.db.Exec(ctx, query, userID)
	if err != nil {
		return err
	}

	if cmdTag.RowsAffected() == 0 {
		return ErrInvalidCredentials
	}

	return nil
}

func (r *repositoryImpl) GetPasswordCredentials(ctx context.Context, userID string) (*PasswordCredentials, error) {
	query := `
		SELECT
			user_id,
			password_hash,
			failed_attempt_count,
			locked_until
		FROM password_credentials
		WHERE user_id = $1
	`

	var credentials PasswordCredentials

	err := r.db.QueryRow(ctx, query, userID).Scan(
		&credentials.UserID,
		&credentials.PasswordHash,
		&credentials.FailedAttemptCount,
		&credentials.LockedUntil,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, err
	}

	return &credentials, nil
}

func (r *repositoryImpl) UpdatePasswordCredentials(
	ctx context.Context,
	userID string,
	failedAttempts int,
	lockedUntil *time.Time,
) error {
	query := `
		UPDATE password_credentials
		SET
			failed_attempt_count = $1,
			locked_until = $2,
			updated_at = NOW()
		WHERE user_id = $3
	`

	cmdTag, err := r.db.Exec(ctx, query, failedAttempts, lockedUntil, userID)
	if err != nil {
		return err
	}

	if cmdTag.RowsAffected() == 0 {
		return ErrInvalidCredentials
	}

	return nil
}

func (r *repositoryImpl) ChangePassword(ctx context.Context, userID, newHash string) error {
	query := `
		UPDATE password_credentials
		SET
			password_hash = $1,
			password_changed_at = NOW(),
			password_reset_required = false,
			failed_attempt_count = 0,
			locked_until = NULL,
			updated_at = NOW()
		WHERE user_id = $2
	`

	cmdTag, err := r.db.Exec(ctx, query, newHash, userID)
	if err != nil {
		return err
	}

	if cmdTag.RowsAffected() == 0 {
		return ErrInvalidCredentials
	}

	return nil
}

func (r *repositoryImpl) CreateAuthChallenge(
	ctx context.Context,
	userID, challengeType, status string,
	otpAttemptID *string,
	expiresAt time.Time,
) (string, error) {
	query := `
		INSERT INTO auth_challenges (
			user_id,
			challenge_type,
			status,
			otp_attempt_id,
			expires_at
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`

	var id string

	err := r.db.QueryRow(
		ctx,
		query,
		userID,
		challengeType,
		status,
		otpAttemptID,
		expiresAt,
	).Scan(&id)

	return id, err
}

func (r *repositoryImpl) GetAuthChallenge(ctx context.Context, id string) (*AuthChallenge, error) {
	query := `
		SELECT
			id,
			user_id,
			challenge_type,
			status,
			otp_attempt_id,
			expires_at
		FROM auth_challenges
		WHERE id = $1
	`

	var challenge AuthChallenge

	err := r.db.QueryRow(ctx, query, id).Scan(
		&challenge.ID,
		&challenge.UserID,
		&challenge.ChallengeType,
		&challenge.Status,
		&challenge.OTPAttemptID,
		&challenge.ExpiresAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, err
	}

	return &challenge, nil
}

func (r *repositoryImpl) UpdateAuthChallenge(ctx context.Context, id, status string, completedAt *time.Time) error {
	query := `
		UPDATE auth_challenges
		SET
			status = $1,
			completed_at = $2,
			updated_at = NOW()
		WHERE id = $3
	`

	cmdTag, err := r.db.Exec(ctx, query, status, completedAt, id)
	if err != nil {
		return err
	}

	if cmdTag.RowsAffected() == 0 {
		return ErrChallengeNotFound
	}

	return nil
}

func (r *repositoryImpl) CreateSession(
	ctx context.Context,
	userID, refreshHash, authStrength, platform, deviceID, ip string,
	expiresAt time.Time,
) (string, error) {
	query := `
		INSERT INTO user_sessions (
			user_id,
			refresh_token_hash,
			auth_strength,
			platform,
			device_id,
			ip_address,
			expires_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`

	var id string

	err := r.db.QueryRow(
		ctx,
		query,
		userID,
		refreshHash,
		authStrength,
		platform,
		deviceID,
		ip,
		expiresAt,
	).Scan(&id)

	return id, err
}

func (r *repositoryImpl) GetSessionByRefreshHash(ctx context.Context, refreshHash string) (*Session, error) {
	query := `
		SELECT
			id,
			user_id,
			refresh_token_hash,
			previous_refresh_token_hash,
			auth_strength,
			expires_at,
			revoked_at
		FROM user_sessions
		WHERE refresh_token_hash = $1 OR previous_refresh_token_hash = $1
	`

	var session Session

	err := r.db.QueryRow(ctx, query, refreshHash).Scan(
		&session.ID,
		&session.UserID,
		&session.RefreshTokenHash,
		&session.PreviousRefreshTokenHash,
		&session.AuthStrength,
		&session.ExpiresAt,
		&session.RevokedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, err
	}

	return &session, nil
}

func (r *repositoryImpl) GetSessionByID(ctx context.Context, id string) (*Session, error) {
	query := `
		SELECT
			id,
			user_id,
			refresh_token_hash,
			previous_refresh_token_hash,
			auth_strength,
			expires_at,
			revoked_at
		FROM user_sessions
		WHERE id = $1
	`

	var session Session

	err := r.db.QueryRow(ctx, query, id).Scan(
		&session.ID,
		&session.UserID,
		&session.RefreshTokenHash,
		&session.PreviousRefreshTokenHash,
		&session.AuthStrength,
		&session.ExpiresAt,
		&session.RevokedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, err
	}

	return &session, nil
}

func (r *repositoryImpl) UpdateSession(ctx context.Context, id, newRefreshHash string, newExpiresAt time.Time) error {
	query := `
		UPDATE user_sessions
		SET
			previous_refresh_token_hash = refresh_token_hash,
			refresh_token_hash = $1,
			expires_at = $2,
			last_used_at = NOW(),
			updated_at = NOW()
		WHERE id = $3
			AND revoked_at IS NULL
	`

	cmdTag, err := r.db.Exec(ctx, query, newRefreshHash, newExpiresAt, id)
	if err != nil {
		return err
	}

	if cmdTag.RowsAffected() == 0 {
		return ErrSessionNotFound
	}

	return nil
}

func (r *repositoryImpl) RevokeSession(ctx context.Context, id string) error {
	query := `
		UPDATE user_sessions
		SET
			revoked_at = NOW(),
			updated_at = NOW()
		WHERE id = $1
			AND revoked_at IS NULL
	`

	cmdTag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if cmdTag.RowsAffected() == 0 {
		return ErrSessionNotFound
	}

	return nil
}

func (r *repositoryImpl) RevokeOtherSessions(ctx context.Context, userID, exceptSessionID string) error {
	query := `
		UPDATE user_sessions
		SET
			revoked_at = NOW(),
			updated_at = NOW()
		WHERE user_id = $1
			AND id != $2
			AND revoked_at IS NULL
	`

	_, err := r.db.Exec(ctx, query, userID, exceptSessionID)
	return err
}