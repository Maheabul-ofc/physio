-- +goose Up
-- +goose StatementBegin

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE users (
    id UUID CONSTRAINT pk_users PRIMARY KEY DEFAULT gen_random_uuid(),

    phone_country_code VARCHAR(8) NOT NULL,
    phone_number VARCHAR(20) NOT NULL,
    phone_e164 VARCHAR(24) NOT NULL,

    email VARCHAR(150) NULL,

    primary_role VARCHAR(32) NOT NULL,

    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    is_phone_verified BOOLEAN NOT NULL DEFAULT FALSE,
    is_email_verified BOOLEAN NOT NULL DEFAULT FALSE,

    last_login_at TIMESTAMPTZ NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_users_primary_role CHECK (
        primary_role IN ('patient', 'therapist', 'admin', 'super_admin')
    ),

    CONSTRAINT chk_users_phone_country_code CHECK (
        phone_country_code ~ '^\\+[1-9][0-9]{0,6}$'
    ),

    CONSTRAINT chk_users_phone_number CHECK (
        phone_number ~ '^[0-9]{6,20}$'
    ),

    CONSTRAINT chk_users_phone_e164 CHECK (
        phone_e164 ~ '^\\+[1-9][0-9]{7,23}$'
    )
);

CREATE UNIQUE INDEX uq_users_phone_e164
ON users(phone_e164);

CREATE UNIQUE INDEX uq_users_email_lower
ON users(LOWER(email))
WHERE email IS NOT NULL;

CREATE INDEX idx_users_primary_role
ON users(primary_role);

CREATE INDEX idx_users_is_active
ON users(is_active);

CREATE TRIGGER trg_users_set_updated_at
BEFORE UPDATE ON users
FOR EACH ROW
EXECUTE FUNCTION set_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TRIGGER IF EXISTS trg_users_set_updated_at ON users;

DROP TABLE IF EXISTS users;

DROP FUNCTION IF EXISTS set_updated_at();

-- +goose StatementEnd