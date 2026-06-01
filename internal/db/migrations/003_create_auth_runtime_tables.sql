-- +goose Up
-- +goose StatementBegin

CREATE TABLE password_credentials (
    id UUID CONSTRAINT pk_password_credentials PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL REFERENCES users(id),

    password_hash TEXT NOT NULL,
    password_changed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    password_reset_required BOOLEAN NOT NULL DEFAULT FALSE,

    failed_attempt_count INTEGER NOT NULL DEFAULT 0,
    locked_until TIMESTAMPTZ NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX uq_password_credentials_user_id
ON password_credentials(user_id);

CREATE TRIGGER trg_password_credentials_set_updated_at
BEFORE UPDATE ON password_credentials
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();


CREATE TABLE otp_attempts (
    id UUID CONSTRAINT pk_otp_attempts PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NULL REFERENCES users(id),
    phone_e164 VARCHAR(24) NOT NULL,

    purpose VARCHAR(64) NOT NULL,
    provider VARCHAR(64) NOT NULL,
    provider_request_id VARCHAR(150) NULL,

    otp_hash TEXT NULL,

    status VARCHAR(32) NOT NULL,

    send_attempt_count INTEGER NOT NULL DEFAULT 1,
    verify_attempt_count INTEGER NOT NULL DEFAULT 0,

    expires_at TIMESTAMPTZ NOT NULL,
    verified_at TIMESTAMPTZ NULL,

    ip_address INET NULL,
    user_agent TEXT NULL,
    device_id VARCHAR(128) NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_otp_attempts_status CHECK (
        status IN ('sent', 'verified', 'failed', 'expired', 'SENT', 'VERIFIED', 'FAILED', 'EXPIRED')
    ),

    CONSTRAINT chk_otp_attempts_purpose CHECK (
        purpose ~ '^[a-zA-Z][a-zA-Z0-9_]*$'
    )
);

CREATE INDEX idx_otp_attempts_phone_created
ON otp_attempts(phone_e164, created_at DESC);

CREATE INDEX idx_otp_attempts_user_created
ON otp_attempts(user_id, created_at DESC);

CREATE INDEX idx_otp_attempts_status
ON otp_attempts(status);

CREATE INDEX idx_otp_attempts_expires_at
ON otp_attempts(expires_at);

CREATE TRIGGER trg_otp_attempts_set_updated_at
BEFORE UPDATE ON otp_attempts
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();


CREATE TABLE auth_challenges (
    id UUID CONSTRAINT pk_auth_challenges PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL REFERENCES users(id),
    challenge_type VARCHAR(64) NOT NULL,
    status VARCHAR(32) NOT NULL,

    otp_attempt_id UUID NULL REFERENCES otp_attempts(id),

    ip_address INET NULL,
    device_id VARCHAR(128) NULL,
    user_agent TEXT NULL,

    expires_at TIMESTAMPTZ NOT NULL,
    completed_at TIMESTAMPTZ NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_auth_challenges_status CHECK (
        status IN ('pending', 'otp_sent', 'completed', 'expired', 'failed', 'PENDING', 'OTP_SENT', 'COMPLETED', 'EXPIRED', 'FAILED')
    )
);

CREATE INDEX idx_auth_challenges_user_created
ON auth_challenges(user_id, created_at DESC);

CREATE INDEX idx_auth_challenges_status
ON auth_challenges(status);

CREATE INDEX idx_auth_challenges_expires_at
ON auth_challenges(expires_at);

CREATE TRIGGER trg_auth_challenges_set_updated_at
BEFORE UPDATE ON auth_challenges
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();


CREATE TABLE user_sessions (
    id UUID CONSTRAINT pk_user_sessions PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL REFERENCES users(id),

    refresh_token_hash TEXT NOT NULL,
    auth_strength VARCHAR(64) NOT NULL,

    platform VARCHAR(32) NULL,
    device_id VARCHAR(128) NULL,
    device_name VARCHAR(150) NULL,

    ip_address INET NULL,
    user_agent TEXT NULL,

    expires_at TIMESTAMPTZ NOT NULL,
    last_used_at TIMESTAMPTZ NULL,

    revoked_at TIMESTAMPTZ NULL,
    revoked_reason VARCHAR(120) NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_user_sessions_user_id
ON user_sessions(user_id, created_at DESC);

CREATE INDEX idx_user_sessions_expires_at
ON user_sessions(expires_at);

CREATE INDEX idx_user_sessions_revoked_at
ON user_sessions(revoked_at);

CREATE TRIGGER trg_user_sessions_set_updated_at
BEFORE UPDATE ON user_sessions
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS trg_user_sessions_set_updated_at ON user_sessions;
DROP TABLE IF EXISTS user_sessions;

DROP TRIGGER IF EXISTS trg_auth_challenges_set_updated_at ON auth_challenges;
DROP TABLE IF EXISTS auth_challenges;

DROP TRIGGER IF EXISTS trg_otp_attempts_set_updated_at ON otp_attempts;
DROP TABLE IF EXISTS otp_attempts;

DROP TRIGGER IF EXISTS trg_password_credentials_set_updated_at ON password_credentials;
DROP TABLE IF EXISTS password_credentials;

-- +goose StatementEnd
